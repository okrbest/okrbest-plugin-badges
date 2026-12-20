package main

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/stretchr/testify/require"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// Tests for GET /points/me (specs/017-points-foundation/contracts/api.md §2).

func pointsMePath(teamID, cursor string) string {
	path := "/points/me?team_id=" + teamID
	if cursor != "" {
		path += "&cursor=" + cursor
	}
	return path
}

func (e *cardEnv) turnPointsOn(t *testing.T) {
	t.Helper()
	settings, err := e.mem.GetTeamRecognitionSettings(rrTeam)
	require.NoError(t, err)
	settings.Points.Enabled = true
	require.NoError(t, e.mem.SaveTeamRecognitionSettings(settings))
}

func (e *cardEnv) addPointEntry(userID string, entry *sqlstore.PointEntry) {
	key := rrTeam + ":" + userID
	if e.flow.store.pointEntries == nil {
		e.flow.store.pointEntries = map[string][]*sqlstore.PointEntry{}
	}
	e.flow.store.pointEntries[key] = append(e.flow.store.pointEntries[key], entry)
}

func TestMyPointsChecksTheRequest(t *testing.T) {
	env := newCardEnv(t)
	env.addCelebrationPeople()
	env.turnPointsOn(t)

	requireRecognitionError(t, env.do(http.MethodGet, pointsMePath("team", ""), rrMember, nil), http.StatusBadRequest, "rr.request.invalid", "")
	requireRecognitionError(t, env.do(http.MethodGet, pointsMePath(rrTeam, "12_x"), rrMember, nil), http.StatusBadRequest, "rr.request.invalid", "")
	requireRecognitionError(t, env.do(http.MethodGet, pointsMePath(rrTeam, ""), rrOutsider, nil), http.StatusForbidden, "rr.forbidden", "")
	requireRecognitionError(t, env.do(http.MethodGet, pointsMePath(rrTeam, ""), rrGuest, nil), http.StatusForbidden, "rr.forbidden", "")
}

func TestMyPointsWhenOff(t *testing.T) {
	env := newCardEnv(t)

	rec := env.do(http.MethodGet, pointsMePath(rrTeam, ""), rrMember, nil)

	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.JSONEq(t, `{"enabled":false,"open_redemptions":0}`, rec.Body.String())

	// 018 research R12: requests still open keep the rewards tab, also with points off.
	env.flow.store.redemptions.items = []*sqlstore.Redemption{
		{ID: "d1", TeamID: rrTeam, UserID: rrMember, Status: sqlstore.RedemptionApproved},
		{ID: "d2", TeamID: rrTeam, UserID: rrMember, Status: sqlstore.RedemptionFulfilled},
	}
	rec = env.do(http.MethodGet, pointsMePath(rrTeam, ""), rrMember, nil)
	require.JSONEq(t, `{"enabled":false,"open_redemptions":1}`, rec.Body.String())
}

func TestMyPointsRedemptions(t *testing.T) {
	env := newCardEnv(t)
	env.turnPointsOn(t)
	env.flow.store.balances = map[string]int{rrTeam + ":" + rrMember: 100}
	env.flow.store.redemptions.redeemable = map[string]int{rrMember: 70}
	env.flow.store.redemptions.pending = map[string]int{rrMember: 30}
	env.flow.store.redemptions.items = []*sqlstore.Redemption{
		{ID: "d1", TeamID: rrTeam, UserID: rrMember, Status: sqlstore.RedemptionRequested},
		{ID: "d2", TeamID: rrTeam, UserID: rrMember, Status: sqlstore.RedemptionApproved},
		{ID: "d3", TeamID: rrTeam, UserID: rrMember, Status: sqlstore.RedemptionRejected},
		{ID: "d4", TeamID: rrOtherTeamID, UserID: rrMember, Status: sqlstore.RedemptionRequested},
	}
	env.addPointEntry(rrMember, &sqlstore.PointEntry{ID: "l1aaaaaaaaaaaaaaaaaaaaaaaa", Kind: sqlstore.PointKindRedemption, Delta: -50,
		ActorID: model.NewPointer(rrMember), RewardName: model.NewPointer("Coffee"), CreatedAt: 1000})

	body := decodeJSON(t, env.do(http.MethodGet, pointsMePath(rrTeam, ""), rrMember, nil))
	require.Equal(t, float64(70), body["redeemable"])
	require.Equal(t, float64(30), body["pending_recent"])
	require.Equal(t, float64(2), body["open_redemptions"], "requested and approved in this team")
	require.Equal(t, map[string]any{
		"id": "l1aaaaaaaaaaaaaaaaaaaaaaaa", "kind": "redemption", "delta": float64(-50), "actor_id": rrMember,
		"recognition_id": nil, "permalink": nil, "reward_name": "Coffee", "created_at": float64(1000),
	}, body["entries"].([]any)[0], "an exchange line names the item and links nothing")
}

func TestMyPointsSummaryAndEntries(t *testing.T) {
	env := newCardEnv(t)
	env.turnPointsOn(t)
	env.readAccess(chPublic, sdJunho, true)

	// junho got 10 in a visible public recognition, 5 in a thank-you message, and 7 in one that is gone.
	public := env.freshRecognition()
	public.Points = 10
	thanks := privateRecognition()
	thanks.ID = "recthanksaaaaaaaaaaaaaaaaa"
	thanks.Points = 5
	env.storeRecognition(thanks)
	require.NoError(t, env.store.AddRecognitionPost(thanks.ID, "junhocard", sqlstore.RecognitionPostPrivateCard, sdJunho))
	gone := "recgoneaaaaaaaaaaaaaaaaaaa"
	env.flow.store.balances = map[string]int{rrTeam + ":" + sdJunho: 15}
	env.addPointEntry(sdJunho, &sqlstore.PointEntry{ID: "l3aaaaaaaaaaaaaaaaaaaaaaaa", Kind: sqlstore.PointKindRecognitionCancel, Delta: -7, ActorID: model.NewPointer(rrMember), RecognitionID: &gone, CreatedAt: 3000})
	env.addPointEntry(sdJunho, &sqlstore.PointEntry{ID: "l2aaaaaaaaaaaaaaaaaaaaaaaa", Kind: sqlstore.PointKindRecognition, Delta: 5, ActorID: model.NewPointer(rrMember), RecognitionID: &thanks.ID, CreatedAt: 2000})
	env.addPointEntry(sdJunho, &sqlstore.PointEntry{ID: "l1aaaaaaaaaaaaaaaaaaaaaaaa", Kind: sqlstore.PointKindRecognition, Delta: 10, ActorID: model.NewPointer(rrMember), RecognitionID: &public.ID, CreatedAt: 1000})

	rec := env.do(http.MethodGet, pointsMePath(rrTeam, ""), sdJunho, nil)

	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	body := decodeJSON(t, rec)
	require.Equal(t, true, body["enabled"])
	require.Equal(t, float64(15), body["balance"])
	require.Equal(t, float64(100), body["allowance"])
	require.Equal(t, float64(0), body["used"], "junho sent nothing")
	require.Equal(t, float64(100), body["remaining"])
	require.Equal(t, float64(30), body["per_recipient_max"])
	require.Equal(t, "", body["next_cursor"])
	entries := body["entries"].([]any)
	require.Len(t, entries, 3)
	first := entries[0].(map[string]any)
	require.Equal(t, map[string]any{
		"id": "l3aaaaaaaaaaaaaaaaaaaaaaaa", "kind": "recognition_cancel", "delta": float64(-7), "actor_id": rrMember,
		"recognition_id": gone, "permalink": nil, "created_at": float64(3000),
	}, first, "a recognition that is gone has no link")
	require.Equal(t, env.p.permalink(rrTeam, "junhocard"), entries[1].(map[string]any)["permalink"], "a thank-you message links the reader's own card")
	require.Equal(t, env.p.permalink(rrTeam, "cardpost"), entries[2].(map[string]any)["permalink"], "a public one links its card")
}

func TestMyPointsHidesLinksTheViewerCannotSee(t *testing.T) {
	env := newCardEnv(t)
	env.turnPointsOn(t)
	env.readAccess(chPublic, sdJunho, false)
	r := env.freshRecognition()
	env.addPointEntry(sdJunho, &sqlstore.PointEntry{ID: "l1aaaaaaaaaaaaaaaaaaaaaaaa", Kind: sqlstore.PointKindRecognition, Delta: 10, RecognitionID: &r.ID, CreatedAt: 1000})

	body := decodeJSON(t, env.do(http.MethodGet, pointsMePath(rrTeam, ""), sdJunho, nil))

	require.Nil(t, body["entries"].([]any)[0].(map[string]any)["permalink"])
}

func TestMyPointsPages(t *testing.T) {
	env := newCardEnv(t)
	env.turnPointsOn(t)
	for i := 21; i >= 1; i-- {
		env.addPointEntry(rrMember, &sqlstore.PointEntry{ID: fmt.Sprintf("l%025d", i), Kind: sqlstore.PointKindRecognition, Delta: 1, CreatedAt: int64(1000 + i)})
	}

	body := decodeJSON(t, env.do(http.MethodGet, pointsMePath(rrTeam, ""), rrMember, nil))
	require.Len(t, body["entries"], 20)
	require.Equal(t, fmt.Sprintf("1002_l%025d", 2), body["next_cursor"])

	body = decodeJSON(t, env.do(http.MethodGet, pointsMePath(rrTeam, body["next_cursor"].(string)), rrMember, nil))
	require.Len(t, body["entries"], 1)
	require.Equal(t, "", body["next_cursor"])
	require.Equal(t, float64(100), body["allowance"], "the summary comes with every page")
}

func TestMyPointsShowAdjustments(t *testing.T) {
	env := newCardEnv(t)
	env.addCelebrationPeople()
	env.turnPointsOn(t)
	env.addPointEntry(rrMember, &sqlstore.PointEntry{ID: "l2aaaaaaaaaaaaaaaaaaaaaaaa", Kind: sqlstore.PointKindAdjustment, Delta: -5,
		ActorID: model.NewPointer(rrAdmin), Memo: "double paid", CreatedAt: 2000})
	env.addPointEntry(rrMember, &sqlstore.PointEntry{ID: "l1aaaaaaaaaaaaaaaaaaaaaaaa", Kind: sqlstore.PointKindRedemption, Delta: -50,
		ActorID: model.NewPointer(rrMember), RewardName: model.NewPointer("Coffee"), CreatedAt: 1000})

	entries := decodeJSON(t, env.do(http.MethodGet, pointsMePath(rrTeam, ""), rrMember, nil))["entries"].([]any)
	require.Len(t, entries, 2)
	// FR-010: the person sees who adjusted their points and why.
	require.Equal(t, map[string]any{
		"id": "l2aaaaaaaaaaaaaaaaaaaaaaaa", "kind": "adjustment", "delta": float64(-5), "actor_id": rrAdmin,
		"recognition_id": nil, "permalink": nil, "reason": "double paid", "created_at": float64(2000),
	}, entries[0])
	require.NotContains(t, entries[1], "reason", "only an adjustment has a reason")
}

// Someone who was settled and came back sees that it happened, not who did it or the note
// (specs/022-departed-points/research.md R8).
func TestMyPointsShowADepartedSettlement(t *testing.T) {
	env := newCardEnv(t)
	env.turnPointsOn(t)
	env.addPointEntry(rrMember, &sqlstore.PointEntry{ID: "l1aaaaaaaaaaaaaaaaaaaaaaaa", Kind: sqlstore.PointKindDepartedSettlement, Delta: -80,
		ActorID: model.NewPointer(rrAdmin), Memo: "x", CreatedAt: 1000})
	entries := decodeJSON(t, env.do(http.MethodGet, pointsMePath(rrTeam, ""), rrMember, nil))["entries"].([]any)
	require.Equal(t, []any{map[string]any{
		"id": "l1aaaaaaaaaaaaaaaaaaaaaaaa", "kind": "departed_settlement", "delta": float64(-80), "actor_id": nil,
		"recognition_id": nil, "permalink": nil, "created_at": float64(1000),
	}}, entries)
}

// 020 FR-021: a person whose team turned points off still sees what they have, without the
// allowance or the exchange fields (specs/020-krw-settlement/research.md R12).
func TestMyPointsWhenOffKeepWhatIsLeft(t *testing.T) {
	adjustment := &sqlstore.PointEntry{ID: "l2aaaaaaaaaaaaaaaaaaaaaaaa", Kind: sqlstore.PointKindAdjustment, Delta: 10,
		ActorID: model.NewPointer(rrAdmin), Memo: "missed event prize", CreatedAt: 2000}
	line := map[string]any{
		"id": "l2aaaaaaaaaaaaaaaaaaaaaaaa", "kind": "adjustment", "delta": float64(10), "actor_id": rrAdmin,
		"recognition_id": nil, "permalink": nil, "reason": "missed event prize", "created_at": float64(2000),
	}
	for name, tc := range map[string]struct {
		balance int
		entries []*sqlstore.PointEntry
		want    []any
	}{
		"a balance and lines":       {60, []*sqlstore.PointEntry{adjustment}, []any{line}},
		"lines that add up to none": {0, []*sqlstore.PointEntry{adjustment}, []any{line}},
		"a balance without lines":   {60, nil, []any{}},
		"a negative balance":        {-5, nil, []any{}},
	} {
		t.Run(name, func(t *testing.T) {
			env := newCardEnv(t)
			env.flow.store.balances = map[string]int{rrTeam + ":" + rrMember: tc.balance}
			for _, e := range tc.entries {
				env.addPointEntry(rrMember, e)
			}

			rec := env.do(http.MethodGet, pointsMePath(rrTeam, ""), rrMember, nil)

			require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
			require.Equal(t, map[string]any{
				"enabled": false, "open_redemptions": float64(0), "balance": float64(tc.balance),
				"entries": tc.want, "next_cursor": "",
			}, decodeJSON(t, rec))
		})
	}
}

func TestMyPointsWhenOffPages(t *testing.T) {
	env := newCardEnv(t)
	for i := 21; i >= 1; i-- {
		env.addPointEntry(rrMember, &sqlstore.PointEntry{ID: fmt.Sprintf("l%025d", i), Kind: sqlstore.PointKindRecognition, Delta: 1, CreatedAt: int64(1000 + i)})
	}

	body := decodeJSON(t, env.do(http.MethodGet, pointsMePath(rrTeam, ""), rrMember, nil))
	require.Len(t, body["entries"], 20)
	require.Equal(t, fmt.Sprintf("1002_l%025d", 2), body["next_cursor"])

	body = decodeJSON(t, env.do(http.MethodGet, pointsMePath(rrTeam, body["next_cursor"].(string)), rrMember, nil))
	require.Equal(t, false, body["enabled"])
	require.Len(t, body["entries"], 1)
	require.Equal(t, "", body["next_cursor"])
}
