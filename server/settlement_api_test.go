package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// memSettlement is what a team owes and paid, as tests set it. Payouts are kept newest first.
type memSettlement struct {
	totals  sqlstore.Settlement
	payouts []*sqlstore.Payout
	// departed is what people who left still have (022).
	departed int64
}

func (m *memRecognitionStore) GetSettlement(teamID string, start, end int64, limit int) (*sqlstore.Settlement, error) {
	out := m.settlement.totals
	if s := m.settings[teamID]; s.Points != nil {
		out.KRWValue = s.Points.KRWValue
	}
	if n := len(m.settlement.payouts); n > 0 {
		out.FirstFulfilledAt = &m.settlement.payouts[n-1].FulfilledAt
	}
	all, _ := m.ListPayouts(teamID, start, end, nil, 0)
	for _, p := range all {
		out.Paid.Count++
		out.Paid.Points += int64(p.Price)
		switch {
		case p.KRWAmount != nil:
			sum := *p.KRWAmount + model.SafeDereference(out.Paid.KRWAmount)
			out.Paid.KRWAmount = &sum
		case p.KRWRecorded:
			out.Paid.NoneCount++
		default:
			out.Paid.UnknownCount++
		}
	}
	out.Payouts, _ = m.ListPayouts(teamID, start, end, nil, limit)
	return &out, nil
}

func (m *memRecognitionStore) ListPayouts(_ string, start, end int64, before *sqlstore.PayoutCursor, limit int) ([]*sqlstore.Payout, error) {
	out := []*sqlstore.Payout{}
	for _, p := range m.settlement.payouts {
		if p.FulfilledAt < start || p.FulfilledAt >= end ||
			(before != nil && (p.FulfilledAt > before.FulfilledAt || (p.FulfilledAt == before.FulfilledAt && p.ID >= before.ID))) {
			continue
		}
		if limit > 0 && len(out) == limit {
			break
		}
		out = append(out, p)
	}
	return out, nil
}

// Payout states for test data.
const (
	wonUnknown = int64(-1)
	wonNone    = int64(0)
)

func payout(id, user string, price int, at time.Time, won int64) *sqlstore.Payout {
	p := &sqlstore.Payout{
		ID: (id + strings.Repeat("a", 26))[:26], UserID: user, RewardName: "커피 쿠폰", Price: price,
		FulfilledBy: rrHR1, FulfilledAt: at.UnixMilli(), KRWRecorded: won != wonUnknown,
	}
	if won > 0 {
		amount := won * int64(price)
		p.KRWValue, p.KRWAmount = &won, &amount
	}
	return p
}

var seoulZone = time.FixedZone("KST", 9*60*60)

func novAt(d, h, m int) time.Time { return time.Date(2026, 11, d, h, m, 0, 0, seoulZone) }

// newSettlementEnv has a settlement manager (rrHR2) and a reward manager (rrHR1) in a Seoul team
// where a point is worth 120 won now. Users are read in one batch from what addUser added.
func newSettlementEnv(t *testing.T) *recognitionEnv {
	t.Helper()
	env := newRecognitionEnv(t)
	env.addCelebrationPeople()
	env.mem.rewardManagers = map[string][]string{rrTeam: {rrHR1}}
	env.api.On("GetTeam", rrTeam).Return(&model.Team{Id: rrTeam, Name: "dev-team"}, nil).Maybe()
	env.mem.settlementManagers = map[string][]string{rrTeam: {rrHR2}}
	points := sqlstore.DefaultPointSettings()
	points.Enabled, points.KRWValue = true, model.NewPointer(120)
	env.mem.settings[rrTeam] = sqlstore.TeamRecognitionSettings{TeamID: rrTeam, Timezone: "Asia/Seoul", Points: &points}
	env.mem.settlement.totals = sqlstore.Settlement{
		Outstanding: 12340,
		Requested:   sqlstore.SettlementCount{Count: 2, Points: 80},
		Approved:    sqlstore.SettlementCount{Count: 3, Points: 120},
	}
	return env
}

// usersByIDs answers GetUsersByIds with the users given, leaving out the others as the host does
// for people deleted for good.
func (e *recognitionEnv) usersByIDs(users ...*model.User) {
	e.api.On("GetUsersByIds", mock.Anything).Return(func(ids []string) []*model.User {
		out := []*model.User{}
		for _, id := range ids {
			for _, u := range users {
				if u.Id == id {
					out = append(out, u)
				}
			}
		}
		return out
	}, nil)
}

func minsu() *model.User {
	return &model.User{Id: rrMember, Username: "minsu", Nickname: "김민수", Email: "minsu@example.com"}
}

func (e *recognitionEnv) getSettlement(userID, query string) *httptest.ResponseRecorder {
	return e.do(http.MethodGet, "/settlement?team_id="+rrTeam+query, userID, nil)
}

// settlementCalls are the calls only settlement people may make.
var settlementCalls = []string{"/settlement?month=2026-11", "/settlement/payouts?month=2026-11&cursor=1_" + rrTeam, "/settlement/payouts.csv?month=2026-11"}

func TestSettlementCallsCheckTheCaller(t *testing.T) {
	env := newSettlementEnv(t)
	env.usersByIDs(minsu())
	env.mem.settlement.payouts = []*sqlstore.Payout{payout("p1", rrMember, 40, novAt(3, 12, 0), 100)}

	for _, path := range settlementCalls {
		for name, caller := range map[string]string{
			"reward manager": rrHR1, "member": rrMember, "guest": rrGuest, "bot": rrBotID,
			"outsider": rrOutsider, "left the team": rrLeftMember,
		} {
			rec := env.do(http.MethodGet, path+"&team_id="+rrTeam, caller, nil)
			require.Equal(t, http.StatusForbidden, rec.Code, "%s %s", name, path)
			require.Equal(t, "rr.forbidden", decodeJSON(t, rec)["id"])
		}
		require.Equal(t, http.StatusForbidden, env.do(http.MethodGet, path+"&team_id="+rrOtherTeamID, rrAdmin, nil).Code, "another team's admin")
		for _, caller := range []string{rrHR2, rrAdmin, rrSysadmin} {
			rec := env.do(http.MethodGet, path+"&team_id="+rrTeam, caller, nil)
			require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		}
	}
}

func TestSettlementChecksTheRequest(t *testing.T) {
	env := newSettlementEnv(t)
	cursor := "1_" + rrTeam
	for _, path := range []string{
		"/settlement",
		"/settlement?team_id=team",
		"/settlement?team_id=" + rrTeam + "&month=2026-13",
		"/settlement?team_id=" + rrTeam + "&month=11",
		"/settlement/payouts?month=2026-11&cursor=" + cursor,
		"/settlement/payouts?team_id=" + rrTeam + "&cursor=" + cursor,
		"/settlement/payouts?team_id=" + rrTeam + "&month=2026-1&cursor=" + cursor,
		"/settlement/payouts?team_id=" + rrTeam + "&month=2026-11",
		"/settlement/payouts?team_id=" + rrTeam + "&month=2026-11&cursor=x",
		"/settlement/payouts.csv?month=2026-11",
		"/settlement/payouts.csv?team_id=" + rrTeam,
		"/settlement/payouts.csv?team_id=" + rrTeam + "&month=2026-11-01",
	} {
		rec := env.do(http.MethodGet, path, rrAdmin, nil)
		require.Equal(t, http.StatusBadRequest, rec.Code, path)
		require.Equal(t, "rr.request.invalid", decodeJSON(t, rec)["id"])
	}
}

func TestSettlementOfAMonth(t *testing.T) {
	env := newSettlementEnv(t)
	env.mem.org = memOrg{available: true,
		profiles: []sqlstore.OrgProfile{{UserID: rrMember, UnitID: "dev"}},
		units:    []sqlstore.OrgUnit{{ID: "dev", Name: "개발팀"}}}
	left := &model.User{Id: rrLeftMember, Username: "left", DeleteAt: 5, Email: "left@example.com"}
	env.usersByIDs(minsu(), left)
	const erased = "erasedaaaaaaaaaaaaaaaaaaaa"
	env.mem.settlement.payouts = []*sqlstore.Payout{
		payout("dec", rrMember, 70, time.Date(2026, 12, 1, 0, 1, 0, 0, seoulZone), 120),
		payout("p4", rrMember, 40, novAt(30, 23, 59), 100),
		payout("p3", rrLeftMember, 40, novAt(20, 9, 0), 100),
		payout("p2", erased, 40, novAt(10, 9, 0), wonNone),
		payout("p1", rrMember, 40, novAt(1, 0, 0), wonUnknown),
		payout("oct", rrMember, 70, time.Date(2026, 10, 31, 23, 59, 0, 0, seoulZone), 100),
	}

	rec := env.getSettlement(rrHR2, "&month=2026-11")

	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	for _, secret := range []string{"example.com", rrHR1, "hrone", "memo", "fulfilled_by", "balance"} {
		require.NotContains(t, rec.Body.String(), secret, "SC-005")
	}
	body := decodeJSON(t, rec)
	require.Equal(t, time.Now().In(seoulZone).Format("2006-01"), body["current_month"])
	delete(body, "current_month")
	items := body["items"].([]any)
	delete(body, "items")
	require.Equal(t, map[string]any{
		"month": "2026-11", "first_month": "2026-10", "krw_value": float64(120),
		"outstanding": map[string]any{"points": float64(12340), "krw_amount": float64(1480800)},
		"pending": map[string]any{
			"requested": map[string]any{"count": float64(2), "points": float64(80), "krw_amount": float64(9600)},
			"approved":  map[string]any{"count": float64(3), "points": float64(120), "krw_amount": float64(14400)},
		},
		"paid":        map[string]any{"count": float64(4), "points": float64(160), "krw_amount": float64(8000), "unknown_count": float64(1), "none_count": float64(1)},
		"next_cursor": "",
	}, body)

	require.Len(t, items, 4)
	require.Equal(t, map[string]any{
		"id": payout("p4", "", 0, time.Time{}, 0).ID, "fulfilled_date": "2026-11-30",
		"user":        map[string]any{"id": rrMember, "username": "minsu", "display_name": "minsu", "org_unit_name": "개발팀"},
		"reward_name": "커피 쿠폰", "price": float64(40), "krw_status": "recorded", "krw_value": float64(100), "krw_amount": float64(4000),
	}, items[0])
	require.Equal(t, map[string]any{"id": rrLeftMember, "username": "left", "display_name": "left", "org_unit_name": nil},
		items[1].(map[string]any)["user"], "deactivated people keep their name")
	require.Equal(t, map[string]any{"id": erased, "username": "", "display_name": "", "org_unit_name": nil}, items[2].(map[string]any)["user"])
	for i, status := range map[int]string{2: "none", 3: "unknown"} {
		item := items[i].(map[string]any)
		require.Equal(t, status, item["krw_status"])
		require.Nil(t, item["krw_value"])
		require.Nil(t, item["krw_amount"])
	}
	require.Equal(t, "2026-11-01", items[3].(map[string]any)["fulfilled_date"])
}

func TestSettlementWithoutAPointValueNow(t *testing.T) {
	env := newSettlementEnv(t)
	env.usersByIDs(minsu())
	env.mem.settings[rrTeam].Points.KRWValue = nil
	env.mem.settings[rrTeam].Points.Enabled = false // FR-015: also with points off
	env.mem.settlement.payouts = []*sqlstore.Payout{payout("p1", rrMember, 40, novAt(3, 12, 0), 100)}

	rec := env.getSettlement(rrHR2, "&month=2026-11")

	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	body := decodeJSON(t, rec)
	require.Nil(t, body["krw_value"])
	require.Equal(t, map[string]any{"points": float64(12340), "krw_amount": nil}, body["outstanding"])
	require.Equal(t, map[string]any{"count": float64(2), "points": float64(80), "krw_amount": nil}, body["pending"].(map[string]any)["requested"])
	require.Equal(t, float64(4000), body["paid"].(map[string]any)["krw_amount"], "what was kept at delivery stays")
	require.Equal(t, float64(4000), body["items"].([]any)[0].(map[string]any)["krw_amount"])
}

func TestSettlementOfAnEmptyMonth(t *testing.T) {
	env := newSettlementEnv(t)

	body := decodeJSON(t, env.getSettlement(rrHR2, ""))
	require.Equal(t, body["current_month"], body["month"], "this month unless another is asked for")
	require.Nil(t, body["first_month"])
	require.Equal(t, []any{}, body["items"])
	require.Nil(t, body["paid"].(map[string]any)["krw_amount"])

	body = decodeJSON(t, env.getSettlement(rrHR2, "&month=2031-01"))
	require.Equal(t, "2031-01", body["month"])
	require.Equal(t, []any{}, body["items"])
	env.api.AssertNotCalled(t, "GetUsersByIds", mock.Anything)
}

func TestSettlementPages(t *testing.T) {
	env := newSettlementEnv(t)
	env.usersByIDs(minsu())
	for i := 0; i < 120; i++ {
		env.mem.settlement.payouts = append(env.mem.settlement.payouts,
			payout(fmt.Sprintf("p%03d", 999-i), rrMember, 1, novAt(20, 12, 0).Add(-time.Duration(i/3)*time.Minute), 100))
	}

	body := decodeJSON(t, env.getSettlement(rrHR2, "&month=2026-11"))
	require.Equal(t, float64(120), body["paid"].(map[string]any)["count"])
	seen := map[string]bool{}
	sizes := []int{}
	for {
		items := body["items"].([]any)
		sizes = append(sizes, len(items))
		for _, item := range items {
			seen[item.(map[string]any)["id"].(string)] = true
		}
		cursor := body["next_cursor"].(string)
		if cursor == "" {
			break
		}
		rec := env.do(http.MethodGet, "/settlement/payouts?team_id="+rrTeam+"&month=2026-11&cursor="+cursor, rrHR2, nil)
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		body = decodeJSON(t, rec)
		require.Len(t, body, 2, "only items and next_cursor")
	}
	require.Equal(t, []int{50, 50, 20}, sizes)
	require.Len(t, seen, 120)
}

func TestSettlementFailsWhenPeopleCannotBeRead(t *testing.T) {
	env := newSettlementEnv(t)
	env.api.On("GetUsersByIds", mock.Anything).Return(nil, model.NewAppError("GetUsersByIds", "x", nil, "", http.StatusInternalServerError))
	env.mem.settlement.payouts = []*sqlstore.Payout{payout("p1", rrMember, 40, novAt(3, 12, 0), 100)}

	requireRecognitionError(t, env.getSettlement(rrHR2, "&month=2026-11"), http.StatusInternalServerError, "rr.internal", "")
}

func (e *recognitionEnv) getSettlementCSV(userID, month string) *httptest.ResponseRecorder {
	return e.do(http.MethodGet, "/settlement/payouts.csv?team_id="+rrTeam+"&month="+month, userID, nil)
}

func TestSettlementFile(t *testing.T) {
	env := newSettlementEnv(t)
	env.mem.settings[rrTeam].Points.Enabled = false // FR-015: also with points off
	env.mem.org = memOrg{available: true,
		profiles: []sqlstore.OrgProfile{{UserID: rrMember, UnitID: "dev"}},
		units:    []sqlstore.OrgUnit{{ID: "dev", Name: "개발팀"}}}
	left := &model.User{Id: rrLeftMember, Username: "left", DeleteAt: 5, Email: "left@example.com"}
	handler := &model.User{Id: rrHR1, Username: "hrone", Email: "hrone@example.com"}
	env.usersByIDs(minsu(), left, handler)
	const erased = "erasedaaaaaaaaaaaaaaaaaaaa"
	byErased := payout("p3", rrLeftMember, 40, novAt(20, 9, 0), 100)
	byErased.FulfilledBy = erased
	env.mem.settlement.payouts = []*sqlstore.Payout{
		payout("dec", rrMember, 70, time.Date(2026, 12, 1, 0, 1, 0, 0, seoulZone), 120),
		payout("p4", rrMember, 40, novAt(30, 23, 59), 100),
		byErased,
		payout("p2", erased, 40, novAt(10, 9, 0), wonNone),
		payout("p1", rrMember, 40, novAt(1, 0, 0), wonUnknown),
	}

	rec := env.getSettlementCSV(rrHR2, "2026-11")

	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Equal(t, "text/csv; charset=utf-8", rec.Header().Get("Content-Type"))
	require.Equal(t, "nosniff", rec.Header().Get("X-Content-Type-Options"))
	require.Equal(t, "no-store", rec.Header().Get("Cache-Control"))
	require.Equal(t, `attachment; filename="rewards-payouts-dev-team-2026-11.csv"`, rec.Header().Get("Content-Disposition"))
	records := readCSV(t, rec.Body.Bytes())
	require.Equal(t, [][]string{
		{"2026-11-30", "minsu", "minsu", "minsu@example.com", "개발팀", "커피 쿠폰", "40", "100", "4000", "hrone"},
		{"2026-11-20", "left", "left", "left@example.com", "", "커피 쿠폰", "40", "100", "4000", erased},
		{"2026-11-10", "", erased, "", "", "커피 쿠폰", "40", "", "", "hrone"},
		{"2026-11-01", "minsu", "minsu", "minsu@example.com", "개발팀", "커피 쿠폰", "40", "", "", "hrone"},
	}, records[1:])
	env.api.AssertNumberOfCalls(t, "GetUsersByIds", 1)
}

func TestSettlementFileSpeaksTheReadersLanguage(t *testing.T) {
	env := newSettlementEnv(t)
	env.usersByIDs()
	env.mem.settlement.payouts = []*sqlstore.Payout{payout("p1", rrMember, 40, novAt(3, 12, 0), 100)}
	require.Equal(t, "Delivery date", readCSV(t, env.getSettlementCSV(rrSysadmin, "2026-11").Body.Bytes())[0][0])
	require.Equal(t, "지급일", readCSV(t, env.getSettlementCSV(rrHR2, "2026-11").Body.Bytes())[0][0])
}

// SC-004: the file has every line of the month, and adds up to what the screen shows.
func TestSettlementFileAgreesWithTheScreen(t *testing.T) {
	env := newSettlementEnv(t)
	env.usersByIDs(minsu())
	for i := 0; i < 130; i++ {
		env.mem.settlement.payouts = append(env.mem.settlement.payouts,
			payout(fmt.Sprintf("p%03d", 999-i), rrMember, i+1, novAt(20, 12, 0).Add(-time.Duration(i)*time.Minute), []int64{100, wonNone, wonUnknown}[i%3]))
	}

	records := readCSV(t, env.getSettlementCSV(rrHR2, "2026-11").Body.Bytes())[1:]

	paid := decodeJSON(t, env.getSettlement(rrHR2, "&month=2026-11"))["paid"].(map[string]any)
	points, won := 0, 0
	for _, r := range records {
		n, err := strconv.Atoi(r[6])
		require.NoError(t, err)
		points += n
		if r[8] != "" {
			n, err = strconv.Atoi(r[8])
			require.NoError(t, err)
			won += n
		}
	}
	require.Equal(t, paid["count"], float64(len(records)))
	require.Equal(t, paid["points"], float64(points))
	require.Equal(t, paid["krw_amount"], float64(won))
}

func TestSettlementFileOfAnEmptyMonth(t *testing.T) {
	env := newSettlementEnv(t)
	requireRecognitionError(t, env.getSettlementCSV(rrHR2, "2026-11"), http.StatusNotFound, "rr.settlement.empty", "")
}

func TestSettlementFileIsNotGivenWithoutEmails(t *testing.T) {
	env := newSettlementEnv(t)
	env.api.On("GetUsersByIds", mock.Anything).Return(nil, model.NewAppError("GetUsersByIds", "x", nil, "", http.StatusInternalServerError))
	env.mem.settlement.payouts = []*sqlstore.Payout{payout("p1", rrMember, 40, novAt(3, 12, 0), 100)}
	rec := env.getSettlementCSV(rrHR2, "2026-11")
	requireRecognitionError(t, rec, http.StatusInternalServerError, "rr.internal", "")
	require.Empty(t, rec.Header().Get("Content-Disposition"))
}
