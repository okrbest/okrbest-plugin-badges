package main

import (
	"errors"
	"net/http"
	"net/url"
	"strings"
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
	err   error
	// settled are the settlements asked for.
	settled []sqlstore.DepartedSettlementRequest
}

func (m *memSendStore) ListDeparted(_ string, after *sqlstore.DepartedCursor, limit int) ([]*sqlstore.DepartedBalance, error) {
	m.departed.after = after
	return m.departed.items[:min(limit, len(m.departed.items))], nil
}

func (m *memSendStore) IsDeparted(_, userID string) (bool, error) {
	return m.departed.left[userID], nil
}

func (m *memSendStore) SettleDeparted(req sqlstore.DepartedSettlementRequest) error {
	if m.departed.err != nil {
		return m.departed.err
	}
	m.departed.settled = append(m.departed.settled, req)
	return nil
}

func (m *memRecognitionStore) DepartedOutstanding(string) (int64, error) {
	return m.settlement.departed, nil
}

func departedPath(teamID, cursor string) string {
	return "/points/departed?" + url.Values{"team_id": {teamID}, "cursor": {cursor}}.Encode()
}

func departedPersonPath(teamID, userID, cursor string) string {
	return "/points/departed/" + userID + "?" + url.Values{"team_id": {teamID}, "cursor": {cursor}}.Encode()
}

func settleBody(outcome string, points any, note string) map[string]any {
	return map[string]any{"outcome": outcome, "points": points, "note": note}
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
			env.do(http.MethodPost, departedPersonPath(team, sdInactive, ""), caller, settleBody("paid", 5, "")).Code,
		}
	}
	for name, caller := range map[string]string{
		"reward manager": rrHR1, "member": rrMember, "guest": rrGuest, "outsider": rrOutsider, "left the team": rrLeftMember,
	} {
		require.Equal(t, []int{403, 403, 403}, call(rrTeam, caller), name)
	}
	require.Equal(t, []int{403, 403, 403}, call(rrOtherTeamID, rrAdmin), "a team admin of another team")
	require.Empty(t, env.flow.store.departed.settled)
	require.Equal(t, []int{200, 200, 204}, call(rrTeam, rrAdmin))
	require.Equal(t, []int{200, 200, 204}, call(rrTeam, rrSysadmin))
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

func TestSettleDepartedChecksTheRequest(t *testing.T) {
	env := newDepartedEnv(t)
	path := departedPersonPath(rrTeam, sdInactive, "")
	for name, body := range map[string]any{
		"no outcome":      map[string]any{"points": 5},
		"other outcome":   settleBody("kept", 5, ""),
		"no points":       map[string]any{"outcome": "paid"},
		"zero points":     settleBody("paid", 0, ""),
		"minus points":    settleBody("paid", -5, ""),
		"fraction points": settleBody("paid", 5.5, ""),
		"text points":     settleBody("paid", "5", ""),
		"not an object":   "x",
	} {
		t.Run(name, func(t *testing.T) {
			requireRecognitionError(t, env.do(http.MethodPost, path, rrAdmin, body), http.StatusBadRequest, "rr.request.invalid", "")
		})
	}
	for name, p := range map[string]string{
		"team":   departedPersonPath("team", sdInactive, ""),
		"person": departedPersonPath(rrTeam, "nobody", ""),
	} {
		t.Run(name, func(t *testing.T) {
			requireRecognitionError(t, env.do(http.MethodPost, p, rrAdmin, settleBody("paid", 5, "")), http.StatusBadRequest, "rr.request.invalid", "")
		})
	}
	requireRecognitionError(t, env.do(http.MethodPost, path, rrAdmin, settleBody("paid", 5, strings.Repeat("가", 501))),
		http.StatusBadRequest, "rr.departed.note_length", "note")
	require.Empty(t, env.flow.store.departed.settled)
}

func TestSettleDepartedPerson(t *testing.T) {
	env := newDepartedEnv(t)
	rec := env.do(http.MethodPost, departedPersonPath(rrTeam, sdInactive, ""), rrAdmin, settleBody("paid", 80, "  12월 급여 \n"))
	require.Equal(t, http.StatusNoContent, rec.Code, rec.Body.String())
	require.Empty(t, rec.Body.String())
	require.Equal(t, []sqlstore.DepartedSettlementRequest{{
		TeamID: rrTeam, UserID: sdInactive, ActorID: rrAdmin, Outcome: sqlstore.DepartedPaid, Points: 80, Note: "12월 급여",
		RecentWindow: recognitionEditWindow,
	}}, env.flow.store.departed.settled)
	require.Empty(t, *env.flow.posts, "no one is told")

	require.Equal(t, http.StatusNoContent, env.do(http.MethodPost, departedPersonPath(rrTeam, sdInactive, ""), rrAdmin,
		settleBody("none", 80, strings.Repeat("가", 500))).Code)
}

func TestSettleDepartedPersonRefusals(t *testing.T) {
	env := newDepartedEnv(t)
	for _, admin := range []string{rrAdmin, rrSysadmin} {
		requireRecognitionError(t, env.do(http.MethodPost, departedPersonPath(rrTeam, admin, ""), admin, settleBody("paid", 5, "")),
			http.StatusForbidden, "rr.departed.self", "")
	}
	for _, c := range []struct {
		err    error
		status int
		id     string
	}{
		{sqlstore.ErrDepartedReturned, http.StatusConflict, "rr.departed.returned"},
		{sqlstore.ErrDepartedChanged, http.StatusConflict, "rr.departed.changed"},
		{sqlstore.ErrDepartedRecent, http.StatusConflict, "rr.departed.recent"},
		{errors.New("db"), http.StatusInternalServerError, "rr.internal"},
	} {
		env.flow.store.departed.err = c.err
		requireRecognitionError(t, env.do(http.MethodPost, departedPersonPath(rrTeam, sdInactive, ""), rrAdmin, settleBody("paid", 5, "")), c.status, c.id, "")
	}
	require.Empty(t, env.flow.store.departed.settled)
}

func TestAuditTakesTheDepartureCategory(t *testing.T) {
	env := newPointsAdminEnv(t)
	env.addAuditLine(&sqlstore.AuditLine{ID: "x1aaaaaaaaaaaaaaaaaaaaaaaa", TeamID: rrTeam, ActorID: rrAdmin, SubjectID: sdInactive,
		Category: sqlstore.AuditCategoryDeparture, Action: sqlstore.AuditActionDepartedSettled, EntityType: "departed_settlement", EntityID: "s1", CreatedAt: 1})
	items := decodeJSON(t, env.do(http.MethodGet, auditPath(rrTeam, "departure", "", ""), rrAdmin, nil))["items"].([]any)
	require.Len(t, items, 1)
}

func TestSettlementTellsDepartedPaymentsApart(t *testing.T) {
	env := newSettlementEnv(t)
	env.usersByIDs(minsu())
	left := payout("d1", rrMember, 80, novAt(5, 12, 0), 100)
	left.RewardName, left.Departed = "", true
	env.mem.settlement.payouts = []*sqlstore.Payout{left, payout("p1", rrMember, 40, novAt(3, 12, 0), 100)}

	rec := env.do(http.MethodGet, "/settlement?month=2026-11&team_id="+rrTeam, rrHR2, nil)
	body := decodeJSON(t, rec)
	require.NotContains(t, body, "departed", "nothing more is said when no one who left has points")
	items := body["items"].([]any)
	require.Equal(t, true, items[0].(map[string]any)["departed"])
	require.Equal(t, "", items[0].(map[string]any)["reward_name"])
	require.NotContains(t, items[1], "departed")

	env.mem.settlement.departed = 300
	body = decodeJSON(t, env.do(http.MethodGet, "/settlement?month=2026-11&team_id="+rrTeam, rrHR2, nil))
	require.Equal(t, map[string]any{"points": float64(300), "krw_amount": float64(36000)}, body["departed"])
	env.setRewardPoints(true, nil)
	body = decodeJSON(t, env.do(http.MethodGet, "/settlement?month=2026-11&team_id="+rrTeam, rrHR2, nil))
	require.Equal(t, map[string]any{"points": float64(300), "krw_amount": nil}, body["departed"])
}

func TestSettlementFileNamesDepartedPayments(t *testing.T) {
	env := newSettlementEnv(t)
	env.usersByIDs(minsu())
	left := payout("d1", rrMember, 80, novAt(5, 12, 0), 100)
	left.RewardName, left.Departed = "", true
	env.mem.settlement.payouts = []*sqlstore.Payout{left}
	require.Equal(t, "떠난 사람 정산", readCSV(t, env.getSettlementCSV(rrHR2, "2026-11").Body.Bytes())[1][5])
	require.Equal(t, "Departed member settlement", readCSV(t, env.getSettlementCSV(rrSysadmin, "2026-11").Body.Bytes())[1][5])
}
