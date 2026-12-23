package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// GET /analytics/summary (specs/026-admin-analytics/contracts/api.md).

type analyticsEnv struct {
	*recognitionEnv
	seoul *time.Location
}

// newAnalyticsEnv is a team in Seoul time on 2026-12-23 with the members given.
func newAnalyticsEnv(t *testing.T, members ...string) *analyticsEnv {
	t.Helper()
	env := &analyticsEnv{recognitionEnv: newRecognitionEnv(t), seoul: mustLocation(t, "Asia/Seoul")}
	env.saveChannel(chPublic)
	previous := notificationNow
	notificationNow = func() time.Time { return time.Date(2026, 12, 23, 15, 0, 0, 0, env.seoul) }
	t.Cleanup(func() { notificationNow = previous })
	env.mem.analytics.counts = map[int64]*sqlstore.AnalyticsCounts{}
	for _, id := range members {
		env.mem.analytics.members = append(env.mem.analytics.members, sqlstore.NudgeMember{UserID: id, Username: id})
	}
	return env
}

func (e *analyticsEnv) day(month time.Month, day int) int64 {
	return time.Date(2026, month, day, 0, 0, 0, 0, e.seoul).UnixMilli()
}

func (e *analyticsEnv) summary(userID, query string) *httptest.ResponseRecorder {
	return e.do(http.MethodGet, "/analytics/summary?team_id="+rrTeam+query, userID, nil)
}

func (e *analyticsEnv) ok(t *testing.T, query string) (map[string]any, string) {
	t.Helper()
	rec := e.summary(rrAdmin, query)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	return decodeJSON(t, rec), rec.Body.String()
}

var analyticsSix = []string{"uaaa", "ubbb", "uccc", "uddd", "ueee", "ufff"}

func TestAnalyticsSummaryCountsThisAndThePreviousRange(t *testing.T) {
	env := newAnalyticsEnv(t, analyticsSix...)
	env.mem.analytics.counts[env.day(11, 24)] = &sqlstore.AnalyticsCounts{
		Recognitions: 12, ParticipantIDs: []string{"uaaa", "ubbb", "uccc", "uddd"}, RecipientIDs: []string{"ubbb", "uccc"},
	}
	env.mem.analytics.counts[env.day(10, 25)] = &sqlstore.AnalyticsCounts{
		Recognitions: 5, ParticipantIDs: []string{"uaaa"}, RecipientIDs: []string{},
	}

	body, raw := env.ok(t, "")
	require.Equal(t, map[string]any{
		"from": "2026-11-24", "to": "2026-12-23", "days": float64(30), "previous_from": "2026-10-25", "previous_to": "2026-11-23",
	}, body["range"])
	require.Equal(t, float64(6), body["members"])
	require.Equal(t, false, body["too_few"])
	current := body["current"].(map[string]any)
	require.Equal(t, float64(12), current["recognitions"])
	require.Equal(t, float64(4), current["participants"])
	require.Equal(t, float64(2), current["recipients"])
	previous := body["previous"].(map[string]any)
	require.Equal(t, float64(5), previous["recognitions"])
	require.Equal(t, float64(1), previous["participants"])
	require.Equal(t, float64(0), previous["recipients"])
	for _, id := range analyticsSix {
		require.NotContains(t, raw, id, "no person in the answer")
	}

	queries := env.mem.analytics.queries
	require.Len(t, queries, 2)
	require.Equal(t, rrTeam, queries[0].TeamID)
	require.Equal(t, env.day(11, 24), queries[0].From)
	require.Equal(t, env.day(12, 24), queries[0].To)
	require.Equal(t, analyticsSix, queries[0].Members)
	require.False(t, queries[0].Scoped)
	require.Equal(t, env.day(10, 25), queries[1].From)
	require.Equal(t, env.day(11, 24), queries[1].To)
	require.Equal(t, analyticsSix, queries[1].Members, "the same members for both ranges")
}

func TestAnalyticsSummaryTakesDaysAndDates(t *testing.T) {
	env := newAnalyticsEnv(t, analyticsSix...)

	body, _ := env.ok(t, "&days=7")
	require.Equal(t, "2026-12-17", body["range"].(map[string]any)["from"])
	body, _ = env.ok(t, "&from=2026-12-01&to=2026-12-10")
	r := body["range"].(map[string]any)
	require.Equal(t, float64(10), r["days"])
	require.Equal(t, "2026-11-21", r["previous_from"])
	require.Equal(t, "2026-11-30", r["previous_to"])

	for _, bad := range []string{"&days=5", "&from=2026-12-10&to=2026-12-01", "&from=2026-12-01", "&from=2026-12-01&to=2026-12-24", "&from=2026-12-01&to=2026-12-10&days=7"} {
		requireRecognitionError(t, env.summary(rrAdmin, bad), http.StatusBadRequest, "rr.analytics.range_invalid", "")
	}
}

func TestAnalyticsSummaryOnlyForTeamAdmins(t *testing.T) {
	env := newAnalyticsEnv(t, analyticsSix...)

	requireRecognitionError(t, env.summary(rrMember, ""), http.StatusForbidden, "rr.forbidden", "")
	rec := env.do(http.MethodGet, "/analytics/summary?team_id=nope", rrAdmin, nil)
	requireRecognitionError(t, rec, http.StatusBadRequest, "rr.request.invalid", "")
	rec = env.do(http.MethodGet, "/analytics/summary?team_id="+rrOtherTeamID, rrAdmin, nil)
	requireRecognitionError(t, rec, http.StatusForbidden, "rr.forbidden", "")
	require.Empty(t, env.mem.analytics.queries, "nothing is counted for a refused request")
}

func TestAnalyticsSummaryHidesNumbersOfFewMembers(t *testing.T) {
	env := newAnalyticsEnv(t, "uaaa", "ubbb")
	env.mem.analytics.counts[env.day(11, 24)] = &sqlstore.AnalyticsCounts{Recognitions: 3, ParticipantIDs: []string{"uaaa"}, RecipientIDs: []string{"ubbb"}}

	body, _ := env.ok(t, "")
	require.Equal(t, true, body["too_few"])
	require.Equal(t, float64(2), body["members"])
	for _, key := range []string{"current", "previous", "values", "no_value", "flows", "idle_units", "weeks"} {
		require.NotContains(t, body, key)
	}
	require.Empty(t, env.mem.analytics.queries)
}

func TestAnalyticsSummaryListsValues(t *testing.T) {
	env := newAnalyticsEnv(t, analyticsSix...)
	env.mem.analytics.counts[env.day(11, 24)] = &sqlstore.AnalyticsCounts{
		Recognitions: 12, ParticipantIDs: []string{}, RecipientIDs: []string{},
		Values:  []sqlstore.AnalyticsValue{{ID: "v1", Name: "협업", Count: 7}, {ID: "v2", Name: "도전", Count: 2}},
		NoValue: 3,
	}

	body, _ := env.ok(t, "")
	require.Equal(t, []any{
		map[string]any{"id": "v1", "name": "협업", "count": float64(7)},
		map[string]any{"id": "v2", "name": "도전", "count": float64(2)},
	}, body["values"])
	require.Equal(t, float64(3), body["no_value"])

	env.mem.analytics.counts = map[int64]*sqlstore.AnalyticsCounts{}
	body, _ = env.ok(t, "")
	require.Equal(t, []any{}, body["values"], "an empty list, not a missing one")
	require.Equal(t, float64(0), body["no_value"])
}

// withOrg puts the members in units: dev (4: uaaa~uddd) under hq, design (1: ueee), and ufff in
// hq itself. sales has three other members nobody heard from.
func (e *analyticsEnv) withOrg() {
	e.mem.org.available = true
	e.mem.org.units = []sqlstore.OrgUnit{
		{ID: "hq", Name: "본부", Type: "division"},
		{ID: "dev", Name: "개발팀", Type: "team", ParentID: "hq"},
		{ID: "design", Name: "디자인팀", Type: "team", ParentID: "hq"},
		{ID: "sales", Name: "영업팀", Type: "team"},
	}
	unit := map[string]string{"uaaa": "dev", "ubbb": "dev", "uccc": "dev", "uddd": "dev", "ueee": "design", "ufff": "hq", "uggg": "sales", "uhhh": "sales", "uiii": "sales"}
	for _, id := range []string{"uggg", "uhhh", "uiii"} {
		e.mem.analytics.members = append(e.mem.analytics.members, sqlstore.NudgeMember{UserID: id, Username: id})
	}
	for id, u := range unit {
		e.mem.org.profiles = append(e.mem.org.profiles, sqlstore.OrgProfile{UserID: id, UnitID: u})
	}
}

func TestAnalyticsSummaryShowsRelationsFlowsAndIdleUnits(t *testing.T) {
	env := newAnalyticsEnv(t, analyticsSix...)
	env.withOrg()
	env.addUnit("admin", "총무팀", "", "ujjj") // a third person in small units: together they may be shown
	env.mem.analytics.counts[env.day(11, 24)] = &sqlstore.AnalyticsCounts{
		Recognitions: 20, ParticipantIDs: []string{"uaaa", "ueee"}, RecipientIDs: []string{"ueee"},
		Relations: sqlstore.AnalyticsRelations{Up: 2, Down: 2, Peer: 6, Unknown: 5},
		SameUnit:  6, CrossUnit: 2, UnknownUnit: 2,
		Flows: []sqlstore.AnalyticsFlow{
			{SenderUnitID: "dev", RecipientUnitID: "design", Count: 12},
			{SenderUnitID: "dev", RecipientUnitID: "dev", Count: 8},
			{SenderUnitID: "dev", RecipientUnitID: "hq", Count: 3},
			{SenderUnitID: "closed", RecipientUnitID: "dev", Count: 2},
			{SenderUnitID: "sales", RecipientUnitID: "old", Count: 1},
		},
	}
	env.mem.analytics.counts[env.day(10, 25)] = &sqlstore.AnalyticsCounts{
		ParticipantIDs: []string{}, RecipientIDs: []string{}, Relations: sqlstore.AnalyticsRelations{Peer: 1}, SameUnit: 1,
	}

	body, raw := env.ok(t, "")
	require.Equal(t, true, body["org_available"])
	current := body["current"].(map[string]any)
	require.Equal(t, map[string]any{"up": float64(2), "down": float64(2), "peer": float64(6), "unknown": float64(5)}, current["relations"])
	require.Equal(t, map[string]any{"same": float64(6), "cross": float64(2), "unknown": float64(2)}, current["units"])
	previous := body["previous"].(map[string]any)
	require.Equal(t, map[string]any{"up": float64(0), "down": float64(0), "peer": float64(1), "unknown": float64(0)}, previous["relations"])

	small := map[string]any{"kind": "small", "name": ""}
	gone := map[string]any{"kind": "gone", "name": ""}
	dev := map[string]any{"kind": "unit", "name": "개발팀"}
	require.Equal(t, []any{
		map[string]any{"from": dev, "to": small, "count": float64(15)},
		map[string]any{"from": dev, "to": dev, "count": float64(8)},
		map[string]any{"from": gone, "to": dev, "count": float64(2)},
		map[string]any{"from": map[string]any{"kind": "unit", "name": "영업팀"}, "to": gone, "count": float64(1)},
	}, body["flows"], "units of one or two members are put together, and so are units that no longer exist")
	require.Equal(t, []any{map[string]any{"name": "영업팀", "members": float64(3)}}, body["idle_units"],
		"three or more members and no one took part; small units are not named")
	require.NotContains(t, raw, "디자인팀\",\"members", "a small unit is not listed as idle")

	units := body["units"].([]any)
	require.Len(t, units, 5)
	require.Equal(t, map[string]any{"id": "dev", "name": "개발팀", "parent_id": "hq"}, units[0], "by name")
	require.Nil(t, body["unit"])
}

func TestAnalyticsSummaryKeepsTheTenLargestFlows(t *testing.T) {
	env := newAnalyticsEnv(t, analyticsSix...)
	env.withOrg()
	flows := []sqlstore.AnalyticsFlow{}
	for i := 0; i < 12; i++ {
		env.mem.org.units = append(env.mem.org.units, sqlstore.OrgUnit{ID: "x" + string(rune('a'+i)), Name: "부서" + string(rune('A'+i)), Type: "team"})
		for j := 0; j < 3; j++ {
			id := "m" + string(rune('a'+i)) + string(rune('a'+j))
			env.mem.analytics.members = append(env.mem.analytics.members, sqlstore.NudgeMember{UserID: id, Username: id})
			env.mem.org.profiles = append(env.mem.org.profiles, sqlstore.OrgProfile{UserID: id, UnitID: "x" + string(rune('a'+i))})
		}
		flows = append(flows, sqlstore.AnalyticsFlow{SenderUnitID: "dev", RecipientUnitID: "x" + string(rune('a'+i)), Count: 20 - i})
	}
	env.mem.analytics.counts[env.day(11, 24)] = &sqlstore.AnalyticsCounts{ParticipantIDs: []string{}, RecipientIDs: []string{}, Flows: flows}

	body, _ := env.ok(t, "")
	got := body["flows"].([]any)
	require.Len(t, got, 10)
	require.Equal(t, float64(20), got[0].(map[string]any)["count"])
	require.Equal(t, float64(11), got[9].(map[string]any)["count"])
}

func TestAnalyticsSummaryWithoutOrgData(t *testing.T) {
	env := newAnalyticsEnv(t, analyticsSix...)
	env.mem.analytics.counts[env.day(11, 24)] = &sqlstore.AnalyticsCounts{
		Recognitions: 4, ParticipantIDs: []string{"uaaa"}, RecipientIDs: []string{}, Relations: sqlstore.AnalyticsRelations{Unknown: 4}, UnknownUnit: 4,
	}

	body, _ := env.ok(t, "")
	require.Equal(t, false, body["org_available"])
	require.Equal(t, []any{}, body["units"])
	require.Nil(t, body["unit"])
	current := body["current"].(map[string]any)
	require.Equal(t, float64(4), current["recognitions"])
	require.NotContains(t, current, "relations")
	require.NotContains(t, current, "units")
	require.NotContains(t, body, "flows")
	require.NotContains(t, body, "idle_units")
	requireRecognitionError(t, env.summary(rrAdmin, "&org_unit_id=dev"), http.StatusBadRequest, "rr.analytics.unit_invalid", "")
}

func TestAnalyticsSummaryNarrowsToAUnitAndBelow(t *testing.T) {
	env := newAnalyticsEnv(t, analyticsSix...)
	env.withOrg()
	env.mem.analytics.counts[env.day(11, 24)] = &sqlstore.AnalyticsCounts{Recognitions: 9, ParticipantIDs: []string{"uaaa", "ufff"}, RecipientIDs: []string{"ufff"}}

	body, _ := env.ok(t, "&org_unit_id=hq")
	require.Equal(t, map[string]any{"id": "hq", "name": "본부"}, body["unit"])
	require.Equal(t, float64(6), body["members"], "the unit, the units below it and no one else")
	require.Equal(t, float64(2), body["current"].(map[string]any)["participants"])
	require.Equal(t, []any{}, body["idle_units"], "only units in the scope are looked at: sales is outside")
	q := env.mem.analytics.queries[0]
	require.True(t, q.Scoped)
	require.ElementsMatch(t, analyticsSix, q.Members)
	require.True(t, env.mem.analytics.queries[1].Scoped)

	body, _ = env.ok(t, "&org_unit_id=dev")
	require.Equal(t, float64(4), body["members"])
	body, _ = env.ok(t, "&org_unit_id=design")
	require.Equal(t, true, body["too_few"], "one member")
	require.Equal(t, map[string]any{"id": "design", "name": "디자인팀"}, body["unit"])
	require.NotContains(t, body, "current")

	for _, bad := range []string{"&org_unit_id=nope", "&org_unit_id="} {
		requireRecognitionError(t, env.summary(rrAdmin, bad), http.StatusBadRequest, "rr.analytics.unit_invalid", "")
	}
}

func TestAnalyticsSummaryCountsWeeksFromMonday(t *testing.T) {
	env := newAnalyticsEnv(t, analyticsSix...)
	// 2026-12-10 (Thursday) to 2026-12-23 (Wednesday): the weeks start on the 10th, 14th and 21st.
	env.mem.analytics.counts[env.day(12, 10)] = &sqlstore.AnalyticsCounts{ParticipantIDs: []string{}, RecipientIDs: []string{}, Weeks: []int{4, 0, 7}}

	body, _ := env.ok(t, "&from=2026-12-10&to=2026-12-23")
	require.Equal(t, []any{
		map[string]any{"start": "2026-12-10", "count": float64(4)},
		map[string]any{"start": "2026-12-14", "count": float64(0)},
		map[string]any{"start": "2026-12-21", "count": float64(7)},
	}, body["weeks"])
	require.Equal(t, []int64{env.day(12, 10), env.day(12, 14), env.day(12, 21)}, env.mem.analytics.queries[0].WeekStarts)
	require.Empty(t, env.mem.analytics.queries[1].WeekStarts, "weeks are not counted for the range before")

	body, _ = env.ok(t, "&from=2026-12-21&to=2026-12-21")
	require.Len(t, body["weeks"], 1, "a range that starts on a Monday")
}

// addUnit adds a unit with the members given.
func (e *analyticsEnv) addUnit(id, name, parentID string, members ...string) {
	e.mem.org.units = append(e.mem.org.units, sqlstore.OrgUnit{ID: id, Name: name, Type: "team", ParentID: parentID})
	for _, userID := range members {
		e.mem.analytics.members = append(e.mem.analytics.members, sqlstore.NudgeMember{UserID: userID, Username: userID})
		e.mem.org.profiles = append(e.mem.org.profiles, sqlstore.OrgProfile{UserID: userID, UnitID: id})
	}
}

// One or two people in all the small units together are still one or two people (FR-017, FR-019).
func TestAnalyticsSummaryLeavesOutSmallUnitsThatAreTooFewTogether(t *testing.T) {
	env := newAnalyticsEnv(t, analyticsSix...)
	env.withOrg() // design and hq have one member each
	env.mem.analytics.counts[env.day(11, 24)] = &sqlstore.AnalyticsCounts{
		ParticipantIDs: []string{}, RecipientIDs: []string{},
		Flows: []sqlstore.AnalyticsFlow{
			{SenderUnitID: "design", RecipientUnitID: "dev", Count: 7},
			{SenderUnitID: "dev", RecipientUnitID: "hq", Count: 5},
			{SenderUnitID: "dev", RecipientUnitID: "dev", Count: 4},
		},
	}

	body, raw := env.ok(t, "")
	require.Equal(t, []any{
		map[string]any{"from": map[string]any{"kind": "unit", "name": "개발팀"}, "to": map[string]any{"kind": "unit", "name": "개발팀"}, "count": float64(4)},
	}, body["flows"])
	require.NotContains(t, raw, `"small"`)
}

// Units of different parents can share a name; they stay apart and say whose they are.
func TestAnalyticsSummaryKeepsUnitsOfTheSameNameApart(t *testing.T) {
	env := newAnalyticsEnv(t)
	env.mem.org.available = true
	env.addUnit("salesdiv", "영업본부", "")
	env.addUnit("devdiv", "개발본부", "")
	env.addUnit("s1", "1팀", "salesdiv", "usa", "usb", "usc")
	env.addUnit("d1", "1팀", "devdiv", "uda", "udb", "udc")
	env.addUnit("d2", "2팀", "devdiv", "udd", "ude", "udf")
	env.mem.analytics.counts[env.day(11, 24)] = &sqlstore.AnalyticsCounts{
		ParticipantIDs: []string{"udd"}, RecipientIDs: []string{},
		Flows: []sqlstore.AnalyticsFlow{
			{SenderUnitID: "s1", RecipientUnitID: "d1", Count: 6},
			{SenderUnitID: "d1", RecipientUnitID: "d1", Count: 3},
			{SenderUnitID: "d2", RecipientUnitID: "s1", Count: 2},
		},
	}

	body, _ := env.ok(t, "")
	sales1 := map[string]any{"kind": "unit", "name": "영업본부 / 1팀"}
	dev1 := map[string]any{"kind": "unit", "name": "개발본부 / 1팀"}
	require.Equal(t, []any{
		map[string]any{"from": sales1, "to": dev1, "count": float64(6)},
		map[string]any{"from": dev1, "to": dev1, "count": float64(3)},
		map[string]any{"from": map[string]any{"kind": "unit", "name": "2팀"}, "to": sales1, "count": float64(2)},
	}, body["flows"])
	require.Equal(t, []any{
		map[string]any{"name": "개발본부 / 1팀", "members": float64(3)},
		map[string]any{"name": "영업본부 / 1팀", "members": float64(3)},
	}, body["idle_units"])
}

// Leaders see the analytics of their own scope and nothing else (specs/027-leader-analytics).

// makeLeader puts rrMember in a unit with a duty the team counts as a leader's.
func (e *analyticsEnv) makeLeader(unitID string) {
	e.mem.org.positions = append(e.mem.org.positions, sqlstore.OrgPosition{ID: "lead", Name: "팀장", Kind: sqlstore.OrgKindDuty})
	e.mem.org.leaderDuties = map[string][]string{rrTeam: {"lead"}}
	e.mem.analytics.members = append(e.mem.analytics.members, sqlstore.NudgeMember{UserID: rrMember, Username: "member"})
	e.mem.org.profiles = append(e.mem.org.profiles, sqlstore.OrgProfile{UserID: rrMember, UnitID: unitID, DutyID: "lead"})
}

func (e *analyticsEnv) leaderOK(t *testing.T, query string) map[string]any {
	t.Helper()
	rec := e.summary(rrMember, query)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	return decodeJSON(t, rec)
}

func TestAnalyticsSummarySaysWhoIsLooking(t *testing.T) {
	env := newAnalyticsEnv(t, analyticsSix...)
	body, _ := env.ok(t, "")
	require.Equal(t, "admin", body["viewer"])
}

func TestLeaderSeesTheNumbersOfTheirUnit(t *testing.T) {
	env := newAnalyticsEnv(t, analyticsSix...)
	env.withOrg()
	env.makeLeader("dev")
	env.mem.analytics.counts[env.day(11, 24)] = &sqlstore.AnalyticsCounts{Recognitions: 9, ParticipantIDs: []string{"uaaa", rrMember}, RecipientIDs: []string{"uaaa"}}

	body := env.leaderOK(t, "")
	require.Equal(t, "leader", body["viewer"])
	require.Equal(t, map[string]any{"id": "dev", "name": "개발팀"}, body["unit"])
	require.Equal(t, []any{}, body["units"], "a leader is given no other unit to choose")
	require.Equal(t, float64(5), body["members"], "the unit's members, the leader among them")
	require.Equal(t, float64(2), body["current"].(map[string]any)["participants"])
	q := env.mem.analytics.queries[0]
	require.True(t, q.Scoped)
	require.ElementsMatch(t, []string{"uaaa", "ubbb", "uccc", "uddd", rrMember}, q.Members)
}

func TestLeaderOfADivisionSeesTheUnitsBelowIt(t *testing.T) {
	env := newAnalyticsEnv(t, analyticsSix...)
	env.withOrg()
	env.makeLeader("hq")

	body := env.leaderOK(t, "&days=7")
	require.Equal(t, map[string]any{"id": "hq", "name": "본부"}, body["unit"])
	require.Equal(t, float64(7), body["members"], "hq, dev and design; not sales")
	require.ElementsMatch(t, append([]string{rrMember}, analyticsSix...), env.mem.analytics.queries[0].Members)
}

func TestLeaderCannotChooseAnotherScope(t *testing.T) {
	env := newAnalyticsEnv(t, analyticsSix...)
	env.withOrg()
	env.makeLeader("hq")

	for _, unit := range []string{"sales", "dev", "hq", "nope", ""} {
		requireRecognitionError(t, env.summary(rrMember, "&org_unit_id="+unit), http.StatusForbidden, "rr.forbidden", "")
	}
	require.Empty(t, env.mem.analytics.queries)
}

func TestOnlyLeadersAndAdminsSeeAnalytics(t *testing.T) {
	refused := func(t *testing.T, env *analyticsEnv) {
		t.Helper()
		requireRecognitionError(t, env.summary(rrMember, ""), http.StatusForbidden, "rr.forbidden", "")
		require.Empty(t, env.mem.analytics.queries)
	}
	t.Run("a member without a leader duty", func(t *testing.T) {
		env := newAnalyticsEnv(t, analyticsSix...)
		env.withOrg()
		env.makeLeader("dev")
		env.mem.org.profiles[len(env.mem.org.profiles)-1].DutyID = ""
		refused(t, env)
	})
	t.Run("a duty the team no longer counts as a leader's", func(t *testing.T) {
		env := newAnalyticsEnv(t, analyticsSix...)
		env.withOrg()
		env.makeLeader("dev")
		env.mem.org.leaderDuties = map[string][]string{rrTeam: {"other"}}
		refused(t, env)
	})
	t.Run("a leader without a unit", func(t *testing.T) {
		env := newAnalyticsEnv(t, analyticsSix...)
		env.withOrg()
		env.makeLeader("")
		refused(t, env)
	})
	t.Run("no org data", func(t *testing.T) {
		env := newAnalyticsEnv(t, analyticsSix...)
		env.makeLeader("dev")
		refused(t, env)
	})
	t.Run("a leader who is not among the active members", func(t *testing.T) {
		env := newAnalyticsEnv(t, analyticsSix...)
		env.withOrg()
		env.makeLeader("dev")
		env.mem.analytics.members = env.mem.analytics.members[:len(env.mem.analytics.members)-1]
		refused(t, env)
	})
}

func TestLeaderOfAFewGetsNoNumbers(t *testing.T) {
	env := newAnalyticsEnv(t, analyticsSix...)
	env.withOrg()
	env.makeLeader("design") // ueee and the leader
	body := env.leaderOK(t, "")
	require.Equal(t, true, body["too_few"])
	require.Equal(t, "leader", body["viewer"])
	require.Equal(t, float64(2), body["members"])
	require.NotContains(t, body, "current")
}

func TestSettingsSayWhoCanViewAnalytics(t *testing.T) {
	env := newAnalyticsEnv(t, analyticsSix...)
	env.withOrg()
	can := func(userID string) any {
		rec := env.do(http.MethodGet, "/settings?team_id="+rrTeam, userID, nil)
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		return decodeJSON(t, rec)["can_view_analytics"]
	}

	require.Equal(t, true, can(rrAdmin))
	require.Equal(t, false, can(rrMember), "a member without a leader duty")
	env.makeLeader("dev")
	require.Equal(t, true, can(rrMember), "a leader")
	env.mem.org.available = false
	require.Equal(t, false, can(rrMember), "no org data, no leaders")
	require.Equal(t, true, can(rrAdmin))
}

// A leader knows their own part, so their numbers need three people besides them (user decision
// of 2026-12-23).
func TestLeaderNeedsThreeMembersBesidesThemselves(t *testing.T) {
	env := newAnalyticsEnv(t)
	env.mem.org.available = true
	env.addUnit("small", "셋팀", "", "usa", "usb")
	env.makeLeader("small")

	body := env.leaderOK(t, "")
	require.Equal(t, true, body["too_few"], "two others and the leader")
	require.Equal(t, float64(3), body["members"])
	require.NotContains(t, body, "current")
	requireRecognitionError(t, env.export(rrMember, ""), http.StatusConflict, "rr.analytics.too_few", "")
	require.Empty(t, env.mem.analytics.queries)

	env.addUnit("extra", "임시", "")
	env.mem.analytics.members = append(env.mem.analytics.members, sqlstore.NudgeMember{UserID: "usc", Username: "usc"})
	env.mem.org.profiles = append(env.mem.org.profiles, sqlstore.OrgProfile{UserID: "usc", UnitID: "small"})
	body = env.leaderOK(t, "")
	require.Equal(t, false, body["too_few"], "three others")
	require.Equal(t, float64(4), body["members"])

	body, _ = env.ok(t, "&org_unit_id=small")
	require.Equal(t, false, body["too_few"])
	env.mem.org.profiles = env.mem.org.profiles[:len(env.mem.org.profiles)-1]
	env.mem.analytics.members = env.mem.analytics.members[:len(env.mem.analytics.members)-1]
	body, _ = env.ok(t, "&org_unit_id=small")
	require.Equal(t, false, body["too_few"], "an admin still sees a unit of three")
}

// A unit that is not a division covers only itself, even with units below it.
func TestLeaderOfAUnitDoesNotSeeTheUnitsBelowIt(t *testing.T) {
	env := newAnalyticsEnv(t)
	env.mem.org.available = true
	env.addUnit("dept", "개발부", "", "uda", "udb", "udc")
	env.addUnit("part", "개발1파트", "dept", "upa", "upb", "upc")
	env.makeLeader("dept")

	body := env.leaderOK(t, "")
	require.Equal(t, float64(4), body["members"], "the department's own members; the part below is not in a department leader's scope")
	require.ElementsMatch(t, []string{"uda", "udb", "udc", rrMember}, env.mem.analytics.queries[0].Members)
}

// The range before the one on screen is compared by its totals only (specs/029-performance).
func TestAnalyticsSummaryAsksOnlyTotalsOfThePreviousRange(t *testing.T) {
	env := newAnalyticsEnv(t, analyticsSix...)

	env.ok(t, "")

	require.Len(t, env.mem.analytics.queries, 2)
	require.False(t, env.mem.analytics.queries[0].TotalsOnly, "the range on screen")
	require.True(t, env.mem.analytics.queries[1].TotalsOnly, "the range before it")
}
