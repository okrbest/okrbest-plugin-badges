package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// newCelebrationTabEnv is a Wednesday, 2026-12-16 10:00 in Seoul, with rrHR1 named an HR manager
// and rrLeftMember a manager who left (specs/016-celebrations/contracts/api.md §2).
func newCelebrationTabEnv(t *testing.T) *celebrationEnv {
	t.Helper()
	env := newCelebrationEnv(t)
	env.addCelebrationPeople()
	env.mem.managers = map[string][]string{rrTeam: {rrHR1, rrLeftMember}}
	env.setWeekly(func(*sqlstore.WeeklySettings) {})
	env.setClock(env.seoulAt(12, 16, 10, 0))
	return env
}

func (e *celebrationEnv) tab(userID string) *httptest.ResponseRecorder {
	return e.do(http.MethodGet, "/celebrations?team_id="+rrTeam, userID, nil)
}

func (e *celebrationEnv) saveOne(userID, target string, body any) *httptest.ResponseRecorder {
	return e.do(http.MethodPut, "/celebrations/"+target+"?team_id="+rrTeam, userID, body)
}

func TestCelebrationTabNeedsAnAdminOrManager(t *testing.T) {
	env := newCelebrationTabEnv(t)
	for _, u := range []string{rrAdmin, rrSysadmin, rrHR1} {
		require.Equal(t, http.StatusOK, env.tab(u).Code, u)
	}
	for _, u := range []string{rrMember, rrHR2, rrLeftMember, rrOutsider, rrGuest} {
		requireRecognitionError(t, env.tab(u), http.StatusForbidden, "rr.forbidden", "")
	}
	requireRecognitionError(t, env.do(http.MethodGet, "/celebrations", rrAdmin, nil), http.StatusBadRequest, "rr.request.invalid", "")
}

func TestCelebrationTabListsMembersAndLeft(t *testing.T) {
	env := newCelebrationTabEnv(t)
	env.addPerson(rrTeam, "minji", "03-14", "2023-05-02", true, true)
	env.addPerson(rrTeam, "dahye", "", "", false, true)
	env.addPerson(rrOtherTeamID, "other", "01-01", "", true, true)
	gone := "2019-01-07"
	require.NoError(t, env.cel.SaveCelebrationProfile(sqlstore.CelebrationProfile{TeamID: rrTeam, UserID: "goneid", HireDate: &gone, UpdatedBy: "hr", UpdatedAt: 7}))

	body := decodeJSON(t, env.tab(rrHR1))
	require.ElementsMatch(t, []any{
		map[string]any{"user_id": "minjiid", "birthday": map[string]any{"month": float64(3), "day": float64(14)}, "hire_date": "2023-05-02", "updated_by": "hr", "updated_at": float64(1)},
		map[string]any{"user_id": "dahyeid", "birthday": nil, "hire_date": nil},
	}, body["members"], "everyone in the team, with or without dates")
	require.Equal(t, []any{
		map[string]any{"user_id": "goneid", "birthday": nil, "hire_date": "2019-01-07", "updated_by": "hr", "updated_at": float64(7)},
	}, body["left"])
	require.NotContains(t, body, "paused")
}

func TestCelebrationTabShowsTheNextSevenDays(t *testing.T) {
	env := newCelebrationTabEnv(t)
	env.addPerson(rrTeam, "minji", "12-19", "", true, true)            // Saturday: posted on Friday
	env.addPerson(rrTeam, "junho", "", "2023-12-17", true, true)       // Thursday, 3 years
	env.addPerson(rrTeam, "sora", "12-16", "2025-12-22", false, false) // today, birthday off; 1 year, off
	env.addPerson(rrTeam, "dahye", "12-23", "2024-12-21", true, true)  // after the week; 2 years
	env.addPerson(rrTeam, "hana", "12-15", "", true, true)             // yesterday
	env.addPerson(rrTeam, "yuna", "", "2021-12-18", true, true)        // 5 years, Friday

	body := decodeJSON(t, env.tab(rrAdmin))
	require.Equal(t, []any{
		map[string]any{"user_id": "soraid", "kind": "birthday", "years": float64(0), "date": "2026-12-16", "post_date": "2026-12-16", "skipped": "birthday_off"},
		map[string]any{"user_id": "junhoid", "kind": "anniversary", "years": float64(3), "date": "2026-12-17", "post_date": "2026-12-17"},
		map[string]any{"user_id": "yunaid", "kind": "anniversary", "years": float64(5), "date": "2026-12-18", "post_date": "2026-12-18"},
		map[string]any{"user_id": "minjiid", "kind": "birthday", "years": float64(0), "date": "2026-12-19", "post_date": "2026-12-18"},
		map[string]any{"user_id": "soraid", "kind": "anniversary", "years": float64(1), "date": "2026-12-22", "post_date": "2026-12-22", "skipped": "anniversary_off"},
	}, body["upcoming"])

	env.setWeekly(func(w *sqlstore.WeeklySettings) { w.AnniversaryYears = sqlstore.AnniversaryYearsEvery })
	upcoming := decodeJSON(t, env.tab(rrAdmin))["upcoming"].([]any)
	require.Len(t, upcoming, 6)
	require.Equal(t, map[string]any{"user_id": "dahyeid", "kind": "anniversary", "years": float64(2), "date": "2026-12-21", "post_date": "2026-12-21"},
		upcoming[4], "a second year counts only with every year")
}

func TestCelebrationTabSaysWhyNothingWillBePosted(t *testing.T) {
	env := newCelebrationTabEnv(t)
	env.addPerson(rrTeam, "minji", "12-17", "", true, true)

	env.setWeekly(func(w *sqlstore.WeeklySettings) { w.CelebrationsEnabled = false })
	body := decodeJSON(t, env.tab(rrAdmin))
	require.Equal(t, "disabled", body["paused"])
	require.Len(t, body["upcoming"], 1, "the list still shows who would be celebrated")

	for _, channel := range []string{"", chPrivate, chArchived, chOther, chMissing} {
		env.setThanksTeam(channel, sqlstore.DefaultWeeklySettings())
		require.Equal(t, "no_channel", decodeJSON(t, env.tab(rrAdmin))["paused"], channel)
	}
	env.mem.mu.Lock()
	env.mem.settings[rrTeam] = sqlstore.TeamRecognitionSettings{TeamID: rrTeam, Timezone: "Asia/Seoul"}
	env.mem.mu.Unlock()
	require.Equal(t, "no_channel", decodeJSON(t, env.tab(rrAdmin))["paused"], "never set")
}

func TestSaveOnePersonsDates(t *testing.T) {
	env := newCelebrationTabEnv(t)

	rec := env.saveOne(rrHR1, rrHR2, map[string]any{"birthday": map[string]any{"month": 2, "day": 29}, "hire_date": "2023-05-02"})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	body := decodeJSON(t, rec)
	require.Equal(t, rrHR2, body["user_id"])
	require.Equal(t, map[string]any{"month": float64(2), "day": float64(29)}, body["birthday"])
	require.Equal(t, "2023-05-02", body["hire_date"])
	require.Equal(t, rrHR1, body["updated_by"])
	require.NotZero(t, body["updated_at"])

	rec = env.saveOne(rrAdmin, rrHR2, map[string]any{"birthday": nil, "hire_date": "2020-01-01"})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	saved, err := env.cel.CelebrationProfile(rrTeam, rrHR2)
	require.NoError(t, err)
	require.Nil(t, saved.BirthMonth, "null clears the birthday")
	require.Equal(t, "2020-01-01", *saved.HireDate)

	rec = env.saveOne(rrAdmin, rrHR2, map[string]any{"birthday": nil, "hire_date": nil})
	require.Equal(t, http.StatusNoContent, rec.Code, rec.Body.String())
	saved, err = env.cel.CelebrationProfile(rrTeam, rrHR2)
	require.NoError(t, err)
	require.Nil(t, saved, "both null removes the row")
}

func TestSaveOnePersonChecksTheDates(t *testing.T) {
	env := newCelebrationTabEnv(t)
	for _, c := range []struct {
		name  string
		body  map[string]any
		field string
	}{
		{"February 30", map[string]any{"birthday": map[string]any{"month": 2, "day": 30}, "hire_date": nil}, "birthday"},
		{"month 13", map[string]any{"birthday": map[string]any{"month": 13, "day": 1}, "hire_date": nil}, "birthday"},
		{"day 0", map[string]any{"birthday": map[string]any{"month": 1, "day": 0}, "hire_date": nil}, "birthday"},
		{"April 31", map[string]any{"birthday": map[string]any{"month": 4, "day": 31}, "hire_date": nil}, "birthday"},
		{"no day", map[string]any{"birthday": map[string]any{"month": 4}, "hire_date": nil}, "birthday"},
		{"1899", map[string]any{"birthday": nil, "hire_date": "1899-12-31"}, "hire_date"},
		{"not a date", map[string]any{"birthday": nil, "hire_date": "2023-02-30"}, "hire_date"},
		{"one digit", map[string]any{"birthday": nil, "hire_date": "2023-5-2"}, "hire_date"},
		{"a time", map[string]any{"birthday": nil, "hire_date": "2023-05-02T00:00:00Z"}, "hire_date"},
	} {
		rec := env.saveOne(rrAdmin, rrHR2, c.body)
		body := requireRecognitionError(t, rec, http.StatusBadRequest, "rr.request.invalid", c.field)
		require.NotContains(t, body["message"], "1899", c.name)
		require.NotContains(t, rec.Body.String(), "2023-", "an error does not repeat the date (SC-004): "+c.name)
	}
	for name, body := range map[string]any{
		"no birthday key":  map[string]any{"hire_date": nil},
		"no hire_date key": map[string]any{"birthday": nil},
		"not an object":    []any{},
	} {
		require.Equal(t, http.StatusBadRequest, env.saveOne(rrAdmin, rrHR2, body).Code, name)
	}
	saved, err := env.cel.CelebrationProfile(rrTeam, rrHR2)
	require.NoError(t, err)
	require.Nil(t, saved, "nothing was saved")
	require.Equal(t, http.StatusOK, env.saveOne(rrAdmin, rrHR2, map[string]any{"birthday": nil, "hire_date": "1900-01-01"}).Code, "1900-01-01 is allowed")
}

func TestSaveOnePersonNeedsATeamMemberOrSomeoneWhoLeft(t *testing.T) {
	env := newCelebrationTabEnv(t)
	dates := map[string]any{"birthday": map[string]any{"month": 3, "day": 14}, "hire_date": nil}

	for _, target := range []string{rrOutsider, rrGuest, rrBotID} {
		requireRecognitionError(t, env.saveOne(rrAdmin, target, dates), http.StatusBadRequest, "rr.request.invalid", "user_id")
	}
	gone := "2019-01-07"
	require.NoError(t, env.cel.SaveCelebrationProfile(sqlstore.CelebrationProfile{TeamID: rrTeam, UserID: rrLeftMember, HireDate: &gone, UpdatedBy: "hr", UpdatedAt: 7}))
	rec := env.saveOne(rrAdmin, rrLeftMember, map[string]any{"birthday": nil, "hire_date": nil})
	require.Equal(t, http.StatusNoContent, rec.Code, "someone who left can be removed: %s", rec.Body.String())

	for _, u := range []string{rrMember, rrLeftMember, rrHR2} {
		requireRecognitionError(t, env.saveOne(u, rrHR1, dates), http.StatusForbidden, "rr.forbidden", "")
	}
	requireRecognitionError(t, env.do(http.MethodPut, "/celebrations/"+rrHR2, rrAdmin, dates), http.StatusBadRequest, "rr.request.invalid", "")
}

func TestCelebrationAPILogsNoDates(t *testing.T) {
	env := newCelebrationTabEnv(t)
	env.allowLogs()
	env.addPerson(rrTeam, "minji", "12-17", "2023-12-17", true, true)
	env.tab(rrAdmin)
	env.saveOne(rrAdmin, rrHR2, map[string]any{"birthday": map[string]any{"month": 2, "day": 30}, "hire_date": "2023-02-30"})
	for _, line := range append(env.loggedErrors(), env.loggedWarnings()...) {
		require.False(t, strings.Contains(line, "2023-") || strings.Contains(line, "12-17"), line)
	}
}
