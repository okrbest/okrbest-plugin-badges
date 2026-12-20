package main

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/stretchr/testify/require"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// Tests for the departed members API (specs/022-departed-points/contracts/api.md).

// memDeparted answers with what a test put in and keeps what it was asked. Who left is decided
// and tested in the SQL store.
type memDeparted struct {
	items []*sqlstore.DepartedBalance
	left  map[string]bool
	after *sqlstore.DepartedCursor
}

func (m *memSendStore) ListDeparted(_ string, after *sqlstore.DepartedCursor, limit int) ([]*sqlstore.DepartedBalance, error) {
	m.departed.after = after
	return m.departed.items[:min(limit, len(m.departed.items))], nil
}

func (m *memSendStore) IsDeparted(_, userID string) (bool, error) {
	return m.departed.left[userID], nil
}

func departedPath(teamID, cursor string) string {
	return "/points/departed?" + url.Values{"team_id": {teamID}, "cursor": {cursor}}.Encode()
}

func departedPersonPath(teamID, userID, cursor string) string {
	return "/points/departed/" + userID + "?" + url.Values{"team_id": {teamID}, "cursor": {cursor}}.Encode()
}

func newDepartedEnv(t *testing.T) *cardEnv {
	t.Helper()
	env := newPointsAdminEnv(t)
	env.flow.store.departed.left = map[string]bool{sdInactive: true, rrLeftMember: true}
	return env
}

func TestDepartedChecksTheCaller(t *testing.T) {
	env := newDepartedEnv(t)
	call := func(team, caller string) []int {
		return []int{
			env.do(http.MethodGet, departedPath(team, ""), caller, nil).Code,
			env.do(http.MethodGet, departedPersonPath(team, sdInactive, ""), caller, nil).Code,
		}
	}
	for name, caller := range map[string]string{
		"reward manager": rrHR1, "member": rrMember, "guest": rrGuest, "outsider": rrOutsider, "left the team": rrLeftMember,
	} {
		require.Equal(t, []int{403, 403}, call(rrTeam, caller), name)
	}
	require.Equal(t, []int{403, 403}, call(rrOtherTeamID, rrAdmin), "a team admin of another team")
	require.Equal(t, []int{200, 200}, call(rrTeam, rrAdmin))
	require.Equal(t, []int{200, 200}, call(rrTeam, rrSysadmin))
}

func TestDepartedChecksTheRequest(t *testing.T) {
	env := newDepartedEnv(t)
	for name, path := range map[string]string{
		"team":          departedPath("team", ""),
		"cursor":        departedPath(rrTeam, "5"),
		"cursor time":   departedPath(rrTeam, "x_"+sdInactive),
		"cursor minus":  departedPath(rrTeam, "-1_"+sdInactive),
		"cursor person": departedPath(rrTeam, "5_x"),
		"person team":   departedPersonPath("team", sdInactive, ""),
		"person":        departedPersonPath(rrTeam, "nobody", ""),
		"person cursor": departedPersonPath(rrTeam, sdInactive, "5_x"),
	} {
		t.Run(name, func(t *testing.T) {
			requireRecognitionError(t, env.do(http.MethodGet, path, rrAdmin, nil), http.StatusBadRequest, "rr.request.invalid", "")
		})
	}
}

func TestDepartedList(t *testing.T) {
	env := newDepartedEnv(t)
	env.setRewardPoints(false, model.NewPointer(100))
	env.flow.store.departed.items = []*sqlstore.DepartedBalance{
		{UserID: sdInactive, Balance: 80, LeftAt: 900, OpenRequests: 1},
		{UserID: rrSysadmin, Balance: 5},
	}
	rec := env.do(http.MethodGet, departedPath(rrTeam, ""), rrSysadmin, nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Equal(t, map[string]any{
		"krw_value": float64(100),
		"items": []any{
			map[string]any{"user_id": sdInactive, "balance": float64(80), "krw_amount": float64(8000), "left_at": float64(900),
				"open_requests": float64(1), "can_settle": true},
			map[string]any{"user_id": rrSysadmin, "balance": float64(5), "krw_amount": float64(500), "left_at": nil,
				"open_requests": float64(0), "can_settle": false},
		},
		"next_cursor": "",
	}, decodeJSON(t, rec), "also with points off, and no one settles their own")

	env.setRewardPoints(true, nil)
	body := decodeJSON(t, env.do(http.MethodGet, departedPath(rrTeam, ""), rrAdmin, nil))
	require.Nil(t, body["krw_value"])
	require.Nil(t, body["items"].([]any)[0].(map[string]any)["krw_amount"], "no won value is not 0 won")
}

func TestDepartedListPages(t *testing.T) {
	env := newDepartedEnv(t)
	body := decodeJSON(t, env.do(http.MethodGet, departedPath(rrTeam, ""), rrAdmin, nil))
	require.Equal(t, []any{}, body["items"])

	for i := range 51 {
		env.flow.store.departed.items = append(env.flow.store.departed.items, &sqlstore.DepartedBalance{UserID: sdInactive, Balance: 1, LeftAt: int64(50 - i)})
	}
	body = decodeJSON(t, env.do(http.MethodGet, departedPath(rrTeam, ""), rrAdmin, nil))
	require.Len(t, body["items"], 50)
	require.Equal(t, http.StatusOK, env.do(http.MethodGet, departedPath(rrTeam, body["next_cursor"].(string)), rrAdmin, nil).Code)
	require.Equal(t, &sqlstore.DepartedCursor{LeftAt: 1, UserID: sdInactive}, env.flow.store.departed.after)
}

func TestDepartedPersonHistory(t *testing.T) {
	env := newDepartedEnv(t)
	thanks := privateRecognition()
	env.flow.store.balances = map[string]int{rrTeam + ":" + sdInactive: 60}
	env.flow.store.redemptions.redeemable = map[string]int{sdInactive: 60}
	env.addPointEntry(sdInactive, &sqlstore.PointEntry{ID: "l2aaaaaaaaaaaaaaaaaaaaaaaa", Kind: sqlstore.PointKindAdjustment, Delta: 40,
		ActorID: model.NewPointer(rrAdmin), Memo: "missed prize", CreatedAt: 2000})
	env.addPointEntry(sdInactive, &sqlstore.PointEntry{ID: "l1aaaaaaaaaaaaaaaaaaaaaaaa", Kind: sqlstore.PointKindRecognition, Delta: 20,
		ActorID: model.NewPointer(rrMember), RecognitionID: &thanks.ID, Private: true, CreatedAt: 1000})

	rec := env.do(http.MethodGet, departedPersonPath(rrTeam, sdInactive, ""), rrAdmin, nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.NotContains(t, rec.Body.String(), rrMember, "the sender of a thank-you message stays hidden")
	body := decodeJSON(t, rec)
	require.Equal(t, sdInactive, body["user_id"])
	require.Equal(t, float64(60), body["balance"])
	entries := body["entries"].([]any)
	require.Len(t, entries, 2)
	require.Equal(t, "missed prize", entries[0].(map[string]any)["reason"])
	require.Equal(t, true, entries[1].(map[string]any)["private"])

	requireRecognitionError(t, env.do(http.MethodGet, departedPersonPath(rrTeam, sdJunho, ""), rrAdmin, nil),
		http.StatusConflict, "rr.departed.returned", "")
	requireRecognitionError(t, env.do(http.MethodGet, personPointsPath(rrTeam, sdInactive, ""), rrAdmin, nil),
		http.StatusNotFound, "rr.points.person_not_found", "")
}
