package main

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/mattermost/mattermost/server/public/model"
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
