package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/mattermost/mattermost/server/public/plugin/plugintest"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// GET /culture/summary, read by the dashboard plugin (specs/028-culture-signals/contracts/api.md).

// memCulture is the culture part of the fake store: the stats a test sets for each range, keyed
// by its start.
type memCulture struct {
	stats  map[int64]*sqlstore.CultureStats
	ranges [][2]int64
	// counted are the ranges that were only counted.
	counted [][2]int64
}

func (m *memRecognitionStore) CultureRecognitions(_ string, from, to int64) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.culture.ranges = append(m.culture.ranges, [2]int64{from, to})
	m.culture.counted = append(m.culture.counted, [2]int64{from, to})
	if s, ok := m.culture.stats[from]; ok {
		return s.Recognitions, nil
	}
	return 0, nil
}

func (m *memRecognitionStore) CultureStats(_ string, from, to int64) (*sqlstore.CultureStats, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.culture.ranges = append(m.culture.ranges, [2]int64{from, to})
	if s, ok := m.culture.stats[from]; ok {
		out := *s
		return &out, nil
	}
	return &sqlstore.CultureStats{TopValues: []sqlstore.CultureValue{}}, nil
}

func (e *analyticsEnv) culture(userID, query string) *httptest.ResponseRecorder {
	return e.do(http.MethodGet, "/culture/summary?team_id="+rrTeam+query, userID, nil)
}

func TestCultureSummaryForTheWeek(t *testing.T) {
	env := newAnalyticsEnv(t)
	env.mem.culture.stats = map[int64]*sqlstore.CultureStats{
		env.day(12, 17): {Recognitions: 5, Givers: 3, Receivers: 4, Participants: 6, TopValues: []sqlstore.CultureValue{{ID: "v1", Name: "협업", Count: 3}}},
		env.day(12, 10): {Recognitions: 2, Givers: 9, TopValues: []sqlstore.CultureValue{}},
	}

	rec := env.culture(rrMember, "")
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Equal(t, map[string]any{
		"period": "week", "from": "2026-12-17", "to": "2026-12-23", "previous_from": "2026-12-10", "previous_to": "2026-12-16",
		"recognitions": float64(5), "givers": float64(3), "receivers": float64(4), "participants": float64(6),
		"top_values":            []any{map[string]any{"id": "v1", "name": "협업", "count": float64(3)}},
		"previous_recognitions": float64(2),
		"trend":                 map[string]any{"direction": "up", "delta": float64(3)},
	}, decodeJSON(t, rec), "any member of the team; nothing of the range before but its count")
	require.Equal(t, [][2]int64{{env.day(12, 17), env.day(12, 24)}, {env.day(12, 10), env.day(12, 17)}}, env.mem.culture.ranges)

	require.Equal(t, "week", decodeJSON(t, env.culture(rrAdmin, "&period=week"))["period"])
}

func TestCultureSummaryForTheMonthAndTrends(t *testing.T) {
	env := newAnalyticsEnv(t)
	env.mem.culture.stats = map[int64]*sqlstore.CultureStats{
		env.day(11, 24): {Recognitions: 4, TopValues: []sqlstore.CultureValue{}},
		env.day(10, 25): {Recognitions: 10, TopValues: []sqlstore.CultureValue{}},
	}

	body := decodeJSON(t, env.culture(rrMember, "&period=month"))
	require.Equal(t, "month", body["period"])
	require.Equal(t, "2026-11-24", body["from"])
	require.Equal(t, "2026-10-25", body["previous_from"])
	require.Equal(t, map[string]any{"direction": "down", "delta": float64(6)}, body["trend"])
	require.Equal(t, []any{}, body["top_values"])

	env.mem.culture.stats = nil
	body = decodeJSON(t, env.culture(rrMember, ""))
	require.Equal(t, float64(0), body["recognitions"])
	require.Equal(t, map[string]any{"direction": "flat", "delta": float64(0)}, body["trend"])
}

func TestCultureSummaryOnlyForMembersAndKnownPeriods(t *testing.T) {
	env := newAnalyticsEnv(t)

	for _, bad := range []string{"&period=year", "&period=", "&period=7"} {
		requireRecognitionError(t, env.culture(rrMember, bad), http.StatusBadRequest, "rr.request.invalid", "")
	}
	rec := env.do(http.MethodGet, "/culture/summary?team_id=nope", rrMember, nil)
	requireRecognitionError(t, rec, http.StatusBadRequest, "rr.request.invalid", "")
	rec = env.do(http.MethodGet, "/culture/summary?team_id="+rrOtherTeamID, rrMember, nil)
	requireRecognitionError(t, rec, http.StatusForbidden, "rr.forbidden", "")
	require.Empty(t, env.mem.culture.ranges)
}

// watchCultureEvents lets the plugin tell teams that their public recognitions changed, and
// lists the teams told. It fails the test when the event carries anything but the team.
func watchCultureEvents(api *plugintest.API) *[]string {
	teams := &[]string{}
	api.On("PublishWebSocketEvent", cultureChangedEvent, mock.Anything, mock.Anything).Run(func(a mock.Arguments) {
		data, broadcast := a.Get(1).(map[string]any), a.Get(2).(*model.WebsocketBroadcast)
		if len(data) != 1 || data["team_id"] != broadcast.TeamId || broadcast.ChannelId != "" || broadcast.UserId != "" {
			panic("a culture event carries the team and goes to the team, nothing else")
		}
		*teams = append(*teams, broadcast.TeamId)
	}).Return().Maybe()
	return teams
}

// The dashboard hears when the team's public recognitions change (028 contracts/api.md).
func TestPublicRecognitionTellsTheTeamsDashboards(t *testing.T) {
	env, f, req := publicSendEnv(t)
	require.Nil(t, env.p.sendRecognition(req))
	require.Equal(t, []string{rrTeam}, *f.culture, "once, to the team")
}

func TestPrivateThanksTellNoDashboard(t *testing.T) {
	env, f, req := publicSendEnv(t)
	req.private = true
	env.channelAccess(chPublic, rrMember, true, false)
	require.Nil(t, env.p.sendRecognition(req))
	require.Empty(t, *f.culture, "a thank-you message leaves no trace for the team")
}

func TestFailedSendTellsNoDashboard(t *testing.T) {
	env, f, req := publicSendEnv(t)
	env.api.ExpectedCalls = removeCalls(env.api.ExpectedCalls, "CreatePost")
	env.api.On("CreatePost", mock.Anything).Return(nil, model.NewAppError("CreatePost", "x", nil, "", http.StatusInternalServerError))
	require.NotNil(t, env.p.sendRecognition(req))
	require.Empty(t, *f.culture)
}

func TestCancelingAPublicRecognitionTellsTheTeamsDashboards(t *testing.T) {
	env := newCardEnv(t)
	acts := env.watchActions()
	r := env.freshRecognition()
	env.readAccess(chPublic, rrMember, true)
	env.recordPosts(t, r)

	rec := env.do(http.MethodDelete, "/recognitions/"+r.ID, rrMember, nil)
	require.Equal(t, http.StatusNoContent, rec.Code, rec.Body.String())
	require.Equal(t, []string{rrTeam}, *acts.culture)
}

// A guest sits in a channel or two; the team's numbers are not theirs to read (028 review).
func TestCultureSummaryIsNotForGuestsBotsOrPeopleWhoLeft(t *testing.T) {
	env := newFeedbackEnv(t)
	for _, who := range []string{sdGuest, sdBot, sdInactive} {
		rec := env.do(http.MethodGet, "/culture/summary?team_id="+rrTeam, who, nil)
		requireRecognitionError(t, rec, http.StatusForbidden, "rr.forbidden", "")
	}
	rec := env.do(http.MethodGet, "/culture/summary?team_id="+rrTeam, sdJunho, nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
}

func TestCardDeletedLaterTellsTheTeamsDashboards(t *testing.T) {
	env := newCardEnv(t)
	acts := env.watchActions()
	r := publicRecognition()
	r.CreatedAt = model.GetMillis() - recognitionEditWindow
	env.storeRecognition(r)
	env.recordPosts(t, r)

	env.p.MessageHasBeenDeleted(nil, cardPost("x"))
	require.NotNil(t, r.PostMissingAt)
	require.Equal(t, []string{rrTeam}, *acts.culture, "the count drops, so the team hears")
}

func TestCardDeletedEarlyTellsTheTeamsDashboardsOnce(t *testing.T) {
	env := newCardEnv(t)
	acts := env.watchActions()
	r := env.freshRecognition()
	env.recordPosts(t, r)

	env.p.MessageHasBeenDeleted(nil, cardPost("x"))
	require.Empty(t, env.store.recognitions)
	require.Equal(t, []string{rrTeam}, *acts.culture)
}

func TestCancelingAThankYouMessageTellsNoDashboard(t *testing.T) {
	env := newCardEnv(t)
	acts := env.watchActions()
	r := privateRecognition()
	r.CreatedAt = model.GetMillis() - 60_000
	env.storeRecognition(r)

	require.Equal(t, http.StatusNoContent, env.do(http.MethodDelete, "/recognitions/"+r.ID, rrMember, nil).Code)
	require.NotEmpty(t, acts.scopes, "those involved hear")
	require.Empty(t, *acts.culture, "the team does not")
}

func TestSendThatCouldNotBeLinkedTellsNoDashboard(t *testing.T) {
	env, f, req := publicSendEnv(t)
	f.store.failSetPost = fmt.Errorf("db down")
	require.NotNil(t, env.p.sendRecognition(req))
	require.Empty(t, f.store.recognitions, "undone")
	require.Empty(t, *f.culture)
}

// The range before the one shown is only counted (specs/029-performance).
func TestCultureSummaryOnlyCountsTheRangeBefore(t *testing.T) {
	env := newAnalyticsEnv(t)
	env.mem.culture.stats = map[int64]*sqlstore.CultureStats{
		env.day(12, 17): {Recognitions: 5, TopValues: []sqlstore.CultureValue{}},
		env.day(12, 10): {Recognitions: 2, TopValues: []sqlstore.CultureValue{}},
	}

	body := decodeJSON(t, env.culture(rrMember, ""))

	require.Equal(t, float64(2), body["previous_recognitions"])
	require.Equal(t, [][2]int64{{env.day(12, 10), env.day(12, 17)}}, env.mem.culture.counted)
}
