package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// Tests for the points admin API (specs/019-audit-adjustment/contracts/api.md).

func personPointsPath(teamID, userID, cursor string) string {
	path := "/points/people/" + userID + "?team_id=" + teamID
	if cursor != "" {
		path += "&cursor=" + cursor
	}
	return path
}

// newPointsAdminEnv has a team admin, a reward manager (rrHR1), members, a guest, a bot, an
// inactive user and people outside the team.
func newPointsAdminEnv(t *testing.T) *cardEnv {
	t.Helper()
	env := newCardEnv(t)
	env.addCelebrationPeople()
	env.mem.rewardManagers = map[string][]string{rrTeam: {rrHR1}}
	return env
}

func TestPersonPointsChecksTheCaller(t *testing.T) {
	env := newPointsAdminEnv(t)

	for name, caller := range map[string]string{
		"reward manager": rrHR1,
		"member":         rrMember,
		"guest":          rrGuest,
		"outsider":       rrOutsider,
		"left the team":  rrLeftMember,
	} {
		t.Run(name, func(t *testing.T) {
			requireRecognitionError(t, env.do(http.MethodGet, personPointsPath(rrTeam, sdJunho, ""), caller, nil), http.StatusForbidden, "rr.forbidden", "")
		})
	}
	// A team admin of another team.
	requireRecognitionError(t, env.do(http.MethodGet, personPointsPath(rrOtherTeamID, sdJunho, ""), rrAdmin, nil),
		http.StatusForbidden, "rr.forbidden", "")

	require.Equal(t, http.StatusOK, env.do(http.MethodGet, personPointsPath(rrTeam, sdJunho, ""), rrAdmin, nil).Code)
	require.Equal(t, http.StatusOK, env.do(http.MethodGet, personPointsPath(rrTeam, sdJunho, ""), rrSysadmin, nil).Code,
		"a system admin need not be a team member")
}

func TestPersonPointsChecksTheRequest(t *testing.T) {
	env := newPointsAdminEnv(t)

	requireRecognitionError(t, env.do(http.MethodGet, personPointsPath("team", sdJunho, ""), rrAdmin, nil), http.StatusBadRequest, "rr.request.invalid", "")
	requireRecognitionError(t, env.do(http.MethodGet, personPointsPath(rrTeam, sdJunho, "12_x"), rrAdmin, nil), http.StatusBadRequest, "rr.request.invalid", "")
	requireRecognitionError(t, env.do(http.MethodGet, personPointsPath(rrTeam, "nobody", ""), rrAdmin, nil), http.StatusBadRequest, "rr.request.invalid", "")

	for name, target := range map[string]string{
		"bot":           sdBot,
		"guest":         sdGuest,
		"inactive":      sdInactive,
		"outsider":      rrOutsider,
		"left the team": rrLeftMember,
	} {
		t.Run(name, func(t *testing.T) {
			requireRecognitionError(t, env.do(http.MethodGet, personPointsPath(rrTeam, target, ""), rrAdmin, nil),
				http.StatusNotFound, "rr.points.person_not_found", "")
		})
	}
}

func TestPersonPointsHidesTheSenderOfThankYouMessages(t *testing.T) {
	env := newPointsAdminEnv(t)
	env.readAccess(chPublic, rrAdmin, true)
	public := env.freshRecognition()
	thanks := privateRecognition()
	thanks.ID = "recthanksaaaaaaaaaaaaaaaaa"
	env.storeRecognition(thanks)
	require.NoError(t, env.store.AddRecognitionPost(thanks.ID, "junhocard", sqlstore.RecognitionPostPrivateCard, sdJunho))

	env.flow.store.balances = map[string]int{rrTeam + ":" + sdJunho: 60}
	env.flow.store.redemptions.redeemable = map[string]int{sdJunho: 40}
	env.flow.store.redemptions.pending = map[string]int{sdJunho: 20}
	env.addPointEntry(sdJunho, &sqlstore.PointEntry{ID: "l4aaaaaaaaaaaaaaaaaaaaaaaa", Kind: sqlstore.PointKindAdjustment, Delta: 10,
		ActorID: model.NewPointer(rrAdmin), Memo: "missed prize", CreatedAt: 4000})
	env.addPointEntry(sdJunho, &sqlstore.PointEntry{ID: "l3aaaaaaaaaaaaaaaaaaaaaaaa", Kind: sqlstore.PointKindRedemption, Delta: -50,
		ActorID: model.NewPointer(sdJunho), RewardName: model.NewPointer("Coffee"), CreatedAt: 3000})
	env.addPointEntry(sdJunho, &sqlstore.PointEntry{ID: "l2aaaaaaaaaaaaaaaaaaaaaaaa", Kind: sqlstore.PointKindRecognition, Delta: 20,
		ActorID: model.NewPointer(rrMember), RecognitionID: &thanks.ID, Private: true, CreatedAt: 2000})
	env.addPointEntry(sdJunho, &sqlstore.PointEntry{ID: "l1aaaaaaaaaaaaaaaaaaaaaaaa", Kind: sqlstore.PointKindRecognition, Delta: 30,
		ActorID: model.NewPointer(rrMember), RecognitionID: &public.ID, CreatedAt: 1000})

	rec := env.do(http.MethodGet, personPointsPath(rrTeam, sdJunho, ""), rrAdmin, nil)

	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.NotContains(t, rec.Body.String(), thanks.ID, "the thank-you message is not named anywhere")
	body := decodeJSON(t, rec)
	require.Equal(t, sdJunho, body["user_id"])
	require.Equal(t, float64(60), body["balance"])
	require.Equal(t, float64(40), body["redeemable"])
	require.Equal(t, float64(20), body["pending_recent"])
	require.Equal(t, "", body["next_cursor"])
	entries := body["entries"].([]any)
	require.Len(t, entries, 4)
	require.Equal(t, map[string]any{
		"id": "l4aaaaaaaaaaaaaaaaaaaaaaaa", "kind": "adjustment", "delta": float64(10), "actor_id": rrAdmin,
		"recognition_id": nil, "permalink": nil, "private": false, "reason": "missed prize", "created_at": float64(4000),
	}, entries[0], "an adjustment names who made it and why")
	require.Equal(t, map[string]any{
		"id": "l3aaaaaaaaaaaaaaaaaaaaaaaa", "kind": "redemption", "delta": float64(-50), "actor_id": sdJunho,
		"recognition_id": nil, "permalink": nil, "private": false, "reward_name": "Coffee", "created_at": float64(3000),
	}, entries[1], "an exchange names the item")
	require.Equal(t, map[string]any{
		"id": "l2aaaaaaaaaaaaaaaaaaaaaaaa", "kind": "recognition", "delta": float64(20), "actor_id": nil,
		"recognition_id": nil, "permalink": nil, "private": true, "created_at": float64(2000),
	}, entries[2], "a thank-you message shows only the amount and time (FR-004)")
	first := entries[3].(map[string]any)
	require.Equal(t, rrMember, first["actor_id"], "a public recognition names the sender")
	require.Equal(t, public.ID, first["recognition_id"])
	require.NotNil(t, first["permalink"], "the admin can see the card")
	require.Equal(t, false, first["private"])
}

func TestPersonPointsLinksOnlyCardsTheAdminCanSee(t *testing.T) {
	env := newPointsAdminEnv(t)
	env.readAccess(chPublic, rrAdmin, false)
	public := env.freshRecognition()
	env.addPointEntry(sdJunho, &sqlstore.PointEntry{ID: "l1aaaaaaaaaaaaaaaaaaaaaaaa", Kind: sqlstore.PointKindRecognition, Delta: 30,
		ActorID: model.NewPointer(rrMember), RecognitionID: &public.ID, CreatedAt: 1000})

	body := decodeJSON(t, env.do(http.MethodGet, personPointsPath(rrTeam, sdJunho, ""), rrAdmin, nil))
	entry := body["entries"].([]any)[0].(map[string]any)
	require.Nil(t, entry["permalink"])
	require.Equal(t, rrMember, entry["actor_id"])
}

func TestPersonPointsWhenPointsAreOff(t *testing.T) {
	env := newPointsAdminEnv(t)
	env.flow.store.redemptions.redeemable = map[string]int{sdJunho: 15}
	env.addPointEntry(sdJunho, &sqlstore.PointEntry{ID: "l1aaaaaaaaaaaaaaaaaaaaaaaa", Kind: sqlstore.PointKindRecognition, Delta: 15,
		ActorID: model.NewPointer(rrMember), CreatedAt: 1000})

	rec := env.do(http.MethodGet, personPointsPath(rrTeam, sdJunho, ""), rrAdmin, nil)

	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	body := decodeJSON(t, rec)
	require.Equal(t, float64(15), body["balance"], "what is left stays visible with points off")
	require.Len(t, body["entries"], 1)
}

func TestPersonPointsPages(t *testing.T) {
	env := newPointsAdminEnv(t)
	for i := 21; i >= 1; i-- {
		env.addPointEntry(sdJunho, &sqlstore.PointEntry{ID: fmt.Sprintf("l%02daaaaaaaaaaaaaaaaaaaaaaa", i), Kind: sqlstore.PointKindRecognition,
			Delta: 1, ActorID: model.NewPointer(rrMember), CreatedAt: int64(i * 1000)})
	}

	body := decodeJSON(t, env.do(http.MethodGet, personPointsPath(rrTeam, sdJunho, ""), rrAdmin, nil))
	require.Len(t, body["entries"], 20)
	cursor := body["next_cursor"].(string)
	require.NotEmpty(t, cursor)

	body = decodeJSON(t, env.do(http.MethodGet, personPointsPath(rrTeam, sdJunho, cursor), rrAdmin, nil))
	entries := body["entries"].([]any)
	require.Len(t, entries, 1)
	require.Equal(t, "l01aaaaaaaaaaaaaaaaaaaaaaa", entries[0].(map[string]any)["id"])
	require.Equal(t, "", body["next_cursor"])
}

// memAdjustments are the adjustments a test made, keyed by team, admin and request key.
type memAdjustments struct {
	byKey map[string]*sqlstore.Adjustment
	audit []*sqlstore.AuditLine
}

// AdjustPoints follows the SQL store: a lowering takes at most what the person can spend now,
// and a request key used again returns the first adjustment.
func (m *memSendStore) AdjustPoints(req sqlstore.AdjustmentRequest) (*sqlstore.Adjustment, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	key := req.TeamID + ":" + req.ActorID + ":" + req.RequestKey
	if a := m.adjustments.byKey[key]; a != nil {
		c := *a
		return &c, false, nil
	}
	if m.redemptions.redeemable == nil {
		m.redemptions.redeemable = map[string]int{}
	}
	redeemable := m.redemptions.redeemable[req.UserID]
	if req.Delta < 0 && -req.Delta > redeemable {
		return nil, false, sqlstore.ErrAdjustmentExceedsRedeemable
	}
	m.redemptions.redeemable[req.UserID] = redeemable + req.Delta
	a := &sqlstore.Adjustment{
		ID: model.NewId(), LineID: model.NewId(), TeamID: req.TeamID, UserID: req.UserID, ActorID: req.ActorID,
		Delta: req.Delta, Reason: req.Reason, BalanceAfter: redeemable + req.Delta + m.redemptions.pending[req.UserID],
		CreatedAt: model.GetMillis(),
	}
	if m.adjustments.byKey == nil {
		m.adjustments.byKey = map[string]*sqlstore.Adjustment{}
	}
	m.adjustments.byKey[key] = a
	if m.pointEntries == nil {
		m.pointEntries = map[string][]*sqlstore.PointEntry{}
	}
	ledger := req.TeamID + ":" + req.UserID
	m.pointEntries[ledger] = append([]*sqlstore.PointEntry{{
		ID: a.LineID, Kind: sqlstore.PointKindAdjustment, Delta: a.Delta, ActorID: model.NewPointer(a.ActorID),
		Memo: a.Reason, CreatedAt: a.CreatedAt,
	}}, m.pointEntries[ledger]...)
	m.adjustments.audit = append(m.adjustments.audit, &sqlstore.AuditLine{
		ID: a.ID, TeamID: a.TeamID, ActorID: a.ActorID, SubjectID: a.UserID,
		Category: sqlstore.AuditCategoryAdjustment, Action: sqlstore.AuditActionPointsAdjusted,
		EntityType: "adjustment", EntityID: a.ID, RequestKey: req.RequestKey, CreatedAt: a.CreatedAt,
		Detail: map[string]any{"delta": a.Delta, "reason": a.Reason, "balance_after": a.BalanceAfter},
	})
	c := *a
	return &c, true, nil
}

const adjustKey = "adjust-key-0123456789abcdef"

func adjustPath(teamID string) string { return "/points/adjustments?team_id=" + teamID }

func adjustBody(userID string, delta any, reason, key string) map[string]any {
	return map[string]any{"user_id": userID, "delta": delta, "reason": reason, "request_key": key}
}

// dmsTo returns the messages the bot sent to userID in this environment.
func (e *cardEnv) dmsTo(userID string) []string {
	e.mu.Lock()
	defer e.mu.Unlock()
	out := []string{}
	for _, post := range *e.flow.posts {
		if post.ChannelId == "dm-"+userID {
			out = append(out, post.Message)
		}
	}
	return out
}

func TestAdjustPointsChecksTheCaller(t *testing.T) {
	env := newPointsAdminEnv(t)
	body := adjustBody(sdJunho, 10, "누락", adjustKey)

	for name, caller := range map[string]string{
		"reward manager": rrHR1,
		"member":         rrMember,
		"guest":          rrGuest,
		"outsider":       rrOutsider,
		"left the team":  rrLeftMember,
	} {
		t.Run(name, func(t *testing.T) {
			requireRecognitionError(t, env.do(http.MethodPost, adjustPath(rrTeam), caller, body), http.StatusForbidden, "rr.forbidden", "")
		})
	}
	requireRecognitionError(t, env.do(http.MethodPost, adjustPath(rrOtherTeamID), rrAdmin, body), http.StatusForbidden, "rr.forbidden", "")
	require.Empty(t, env.flow.store.adjustments.byKey, "SC-005: nothing changed")
	require.Equal(t, http.StatusOK, env.do(http.MethodPost, adjustPath(rrTeam), rrSysadmin, body).Code)
}

func TestAdjustPointsChecksTheRequest(t *testing.T) {
	env := newPointsAdminEnv(t)
	post := func(body any) *httptest.ResponseRecorder {
		return env.do(http.MethodPost, adjustPath(rrTeam), rrAdmin, body)
	}

	requireRecognitionError(t, env.do(http.MethodPost, adjustPath("team"), rrAdmin, adjustBody(sdJunho, 10, "누락", adjustKey)),
		http.StatusBadRequest, "rr.request.invalid", "")
	requireRecognitionError(t, post("not an object"), http.StatusBadRequest, "rr.request.invalid", "")
	requireRecognitionError(t, post(adjustBody("nobody", 10, "누락", adjustKey)), http.StatusBadRequest, "rr.request.invalid", "")
	requireRecognitionError(t, post(map[string]any{"user_id": sdJunho, "delta": 10, "reason": "누락"}), http.StatusBadRequest, "rr.request.invalid", "")
	requireRecognitionError(t, post(adjustBody(sdJunho, 10, "누락", "short")), http.StatusBadRequest, "rr.request.invalid", "")

	for name, delta := range map[string]any{"zero": 0, "fraction": 1.5, "text": "10", "too much": 100001, "too little": -100001, "missing": nil} {
		t.Run(name, func(t *testing.T) {
			requireRecognitionError(t, post(adjustBody(sdJunho, delta, "누락", adjustKey)), http.StatusBadRequest, "rr.adjust.amount_invalid", "delta")
		})
	}
	requireRecognitionError(t, post(adjustBody(sdJunho, 10, "   ", adjustKey)), http.StatusBadRequest, "rr.adjust.reason_required", "reason")
	requireRecognitionError(t, post(adjustBody(sdJunho, 10, strings.Repeat("가", 501), adjustKey)), http.StatusBadRequest, "rr.adjust.reason_length", "reason")
	requireRecognitionError(t, post(adjustBody(rrAdmin, 10, "누락", adjustKey)), http.StatusForbidden, "rr.adjust.self", "")

	for name, target := range map[string]string{
		"bot":           sdBot,
		"guest":         sdGuest,
		"inactive":      sdInactive,
		"outsider":      rrOutsider,
		"left the team": rrLeftMember,
	} {
		t.Run(name, func(t *testing.T) {
			requireRecognitionError(t, post(adjustBody(target, 10, "누락", adjustKey)), http.StatusNotFound, "rr.points.person_not_found", "")
		})
	}
	require.Empty(t, env.flow.store.adjustments.byKey)
	require.Empty(t, *env.flow.posts, "no DM for a refused adjustment")
}

func TestAdjustPointsRaisesAndLowers(t *testing.T) {
	env := newPointsAdminEnv(t)
	// Points are off in this team: the adjustment still works (FR-007).
	env.flow.store.redemptions.redeemable = map[string]int{sdJunho: 40, sdSora: 30}
	env.flow.store.redemptions.pending = map[string]int{sdJunho: 20}

	rec := env.do(http.MethodPost, adjustPath(rrTeam), rrAdmin, adjustBody(sdJunho, 10, "  행사 상품 누락 ", adjustKey))
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	body := decodeJSON(t, rec)
	entry := body["entry"].(map[string]any)
	require.NotEmpty(t, entry["id"])
	require.NotZero(t, entry["created_at"])
	delete(entry, "id")
	delete(entry, "created_at")
	require.Equal(t, map[string]any{
		"kind": "adjustment", "delta": float64(10), "actor_id": rrAdmin, "recognition_id": nil, "permalink": nil,
		"private": false, "reason": "행사 상품 누락",
	}, entry)
	require.Equal(t, sdJunho, body["user_id"])
	require.Equal(t, float64(70), body["balance"])
	require.Equal(t, float64(50), body["redeemable"])
	// FR-009: who, how much, why and the points now, in the person's language.
	require.Equal(t, []string{"teamadmin 님이 포인트를 10P 늘렸어요. 지금 포인트는 70P예요.\n> 사유: 행사 상품 누락"}, env.dmsTo(sdJunho))

	// The same key again: the first result, nothing changed, no DM.
	again := env.do(http.MethodPost, adjustPath(rrTeam), rrAdmin, adjustBody(sdJunho, 10, "행사 상품 누락", adjustKey))
	require.Equal(t, http.StatusOK, again.Code, again.Body.String())
	require.Equal(t, rec.Body.String(), again.Body.String())
	require.Len(t, env.dmsTo(sdJunho), 1)

	rec = env.do(http.MethodPost, adjustPath(rrTeam), rrAdmin, adjustBody(sdSora, -5, "double paid", adjustKey+"-2"))
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Equal(t, float64(-5), decodeJSON(t, rec)["entry"].(map[string]any)["delta"])
	require.Equal(t, []string{"teamadmin removed 5P from your points. You now have 25P.\n> Reason: double paid"}, env.dmsTo(sdSora))

	// A lowering above what Sora can spend now (25P).
	refused := requireRecognitionError(t, env.do(http.MethodPost, adjustPath(rrTeam), rrAdmin, adjustBody(sdSora, -26, "too much", adjustKey+"-3")),
		http.StatusConflict, "rr.adjust.not_enough_redeemable", "")
	for _, amount := range []string{"26", "25"} {
		require.NotContains(t, refused["message"], amount, "no amount in the message")
	}
	require.Len(t, env.dmsTo(sdSora), 1)
}

func TestAdjustmentDMSkipsTheNotificationGate(t *testing.T) {
	env := newPointsAdminEnv(t)
	off := model.Preferences{}
	for _, kind := range []string{"recognition", "weekly_thanks", "celebration", "weekly_summary"} {
		off = append(off, model.Preference{UserId: sdJunho, Category: notificationPreferenceCategory(), Name: notificationPreferenceName(kind), Value: "off"})
	}
	env.api.On("GetPreferencesForUser", sdJunho).Return(off, nil).Maybe()

	require.Equal(t, http.StatusOK, env.do(http.MethodPost, adjustPath(rrTeam), rrAdmin, adjustBody(sdJunho, 10, "누락", adjustKey)).Code)
	// FR-009: notifications turned off or a reached daily cap do not hold the DM back.
	require.Len(t, env.dmsTo(sdJunho), 1)
	env.api.AssertNotCalled(t, "GetPreferencesForUser", mock.Anything)
}

func TestAdjustmentDMFailureKeepsTheAdjustment(t *testing.T) {
	env := newPointsAdminEnv(t)
	env.api.ExpectedCalls = removeCalls(env.api.ExpectedCalls, "GetDirectChannel")
	env.api.On("GetDirectChannel", "bot", mock.Anything).
		Return(nil, model.NewAppError("GetDirectChannel", "x", nil, "", http.StatusInternalServerError))

	rec := env.do(http.MethodPost, adjustPath(rrTeam), rrAdmin, adjustBody(sdJunho, 37, "secret reason", adjustKey))
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Len(t, env.flow.store.adjustments.byKey, 1)

	warnings := strings.Join(env.loggedWarnings(), "\n")
	require.Contains(t, warnings, "Failed to send an adjustment DM")
	require.Contains(t, warnings, sdJunho)
	require.Contains(t, warnings, "increased")
	// FR-019: no amount, balance or reason in the log.
	for _, secret := range []string{"37", "secret reason"} {
		require.NotContains(t, warnings, secret)
	}
}
