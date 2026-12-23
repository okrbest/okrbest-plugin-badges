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
