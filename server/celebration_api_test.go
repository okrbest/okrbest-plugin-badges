package main

import (
	"fmt"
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

// A card already posted, or being posted, this year is not one the coming runs will post
// (FR-006): neither today's card nor one whose date was changed after it went up.
func TestCelebrationTabLeavesOutCardsAlreadyPosted(t *testing.T) {
	env := newCelebrationTabEnv(t)
	env.addPerson(rrTeam, "junho", "", "2023-12-17", true, true) // Thursday, 3 years
	env.addPerson(rrTeam, "yuna", "", "2021-12-18", true, true)  // Friday, 5 years
	env.addPerson(rrTeam, "minji", "12-19", "", true, true)      // Saturday, posted on Friday
	claim := func(user, kind string, year int) {
		ok, err := env.cel.ClaimCelebrationPost(sqlstore.CelebrationPostKey{TeamID: rrTeam, UserID: user + "id", Kind: kind, Year: year}, "2026-12-17", 1000)
		require.NoError(t, err)
		require.True(t, ok)
	}
	claim("junho", "anniversary", 2026)
	claim("minji", "birthday", 2026)
	claim("yuna", "anniversary", 2025) // last year's card leaves this year's alone
	env.cel.posts[sqlstore.CelebrationPostKey{TeamID: "otherteamaaaaaaaaaaaaaaaaa", UserID: "yunaid", Kind: "anniversary", Year: 2026}] = memCelebrationPost{status: "posted"}

	body := decodeJSON(t, env.tab(rrAdmin))
	require.Equal(t, []any{
		map[string]any{"user_id": "yunaid", "kind": "anniversary", "years": float64(5), "date": "2026-12-18", "post_date": "2026-12-18"},
	}, body["upcoming"])

	// The week from December 28 reaches into next year, whose cards are keyed by that year.
	env.setClock(env.seoulAt(12, 28, 10, 0))
	env.addPerson(rrTeam, "hana", "1-2", "", true, true) // Saturday 2027-01-02, posted on Friday
	env.addPerson(rrTeam, "sora", "1-1", "", true, true) // Friday 2027-01-01
	claim("hana", "birthday", 2027)
	body = decodeJSON(t, env.tab(rrAdmin))
	require.Equal(t, []any{
		map[string]any{"user_id": "soraid", "kind": "birthday", "years": float64(0), "date": "2027-01-01", "post_date": "2027-01-01"},
	}, body["upcoming"])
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

// addImportPeople lets an import name minji, junho and sora by username, hana by email, and
// outsider, who is not in the team.
func (e *celebrationEnv) addImportPeople() {
	e.cel.mu.Lock()
	defer e.cel.mu.Unlock()
	e.cel.csvUsers = []sqlstore.CelebrationCSVUser{
		{UserID: "minjiid", Username: "minji", Email: "minji@example.com", Member: true},
		{UserID: "junhoid", Username: "junho", Email: "junho@example.com", Member: true},
		{UserID: "soraid", Username: "sora", Email: "sora@example.com", Member: true},
		{UserID: "hanaid", Username: "hana", Email: "hana@example.com", Member: true},
		{UserID: "outsiderid", Username: "outsider", Email: "outsider@example.com"},
	}
}

func (e *celebrationEnv) importCSV(userID, csv string, apply bool) *httptest.ResponseRecorder {
	return e.do(http.MethodPost, "/celebrations/import?team_id="+rrTeam, userID, map[string]any{"csv": csv, "apply": apply})
}

const importFile = "username,birthday,hire_date\n" +
	"minji,03-14,2023-05-02\n" + // added
	"junho,,2021-07-01\n" + // added
	"hana@example.com,2-29,\n" + // added
	"sora,08-15,\n" + // changed: the empty hire date keeps 2019-01-07
	"nobody,01-01,\n" + // user_not_found
	"outsider,01-01,\n" // not_member

func TestImportPreviewSavesNothing(t *testing.T) {
	env := newCelebrationTabEnv(t)
	env.addImportPeople()
	env.addPerson(rrTeam, "sora", "07-07", "2019-01-07", true, true)

	rec := env.importCSV(rrHR1, importFile, false)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Equal(t, map[string]any{
		"added": float64(3), "changed": float64(1), "unchanged": float64(0),
		"errors": []any{
			map[string]any{"line": float64(6), "value": "nobody", "reason": "user_not_found"},
			map[string]any{"line": float64(7), "value": "outsider", "reason": "not_member"},
		},
		"applied": false,
	}, decodeJSON(t, rec))
	profiles, err := env.cel.CelebrationProfiles(rrTeam)
	require.NoError(t, err)
	require.Len(t, profiles, 1, "only sora, as before")
	require.Zero(t, env.cel.saveBatches)
}

func TestImportApplySavesTheGoodLinesTogether(t *testing.T) {
	env := newCelebrationTabEnv(t)
	env.addImportPeople()
	env.addPerson(rrTeam, "sora", "07-07", "2019-01-07", true, true)

	rec := env.importCSV(rrAdmin, importFile, true)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	body := decodeJSON(t, rec)
	require.Equal(t, true, body["applied"])
	require.Equal(t, float64(3), body["added"])
	require.Len(t, body["errors"], 2)
	require.Equal(t, 1, env.cel.saveBatches, "one transaction")

	sora, err := env.cel.CelebrationProfile(rrTeam, "soraid")
	require.NoError(t, err)
	require.Equal(t, 8, *sora.BirthMonth)
	require.Equal(t, "2019-01-07", *sora.HireDate, "an empty cell keeps the saved hire date (US2-6)")
	require.Equal(t, rrAdmin, sora.UpdatedBy)
	require.NotZero(t, sora.UpdatedAt)
	hana, err := env.cel.CelebrationProfile(rrTeam, "hanaid")
	require.NoError(t, err)
	require.Equal(t, rrTeam, hana.TeamID)
	require.Nil(t, hana.HireDate)
	profiles, err := env.cel.CelebrationProfiles(rrTeam)
	require.NoError(t, err)
	require.Len(t, profiles, 4, "the four good lines")

	env.cel.failBatch = true
	env.allowLogs()
	rec = env.importCSV(rrAdmin, "username,birthday\nminji,12-25\n", true)
	requireRecognitionError(t, rec, http.StatusInternalServerError, "rr.internal", "")
	minji, err := env.cel.CelebrationProfile(rrTeam, "minjiid")
	require.NoError(t, err)
	require.Equal(t, 3, *minji.BirthMonth, "a failed save changes nothing")
}

func TestImportRejectsBadFiles(t *testing.T) {
	env := newCelebrationTabEnv(t)
	env.addImportPeople()

	requireRecognitionError(t, env.importCSV(rrAdmin, "name,birthday\nminji,03-14\n", false), http.StatusBadRequest, "rr.celebrations.csv_header", "csv")
	requireRecognitionError(t, env.importCSV(rrAdmin, "username,birthday\n"+strings.Repeat("minji,03-14\n", 5001), false),
		http.StatusBadRequest, "rr.celebrations.csv_too_large", "csv")

	big := map[string]any{"csv": "username,birthday\n" + strings.Repeat("x", 2<<20), "apply": false}
	requireRecognitionError(t, env.do(http.MethodPost, "/celebrations/import?team_id="+rrTeam, rrAdmin, big),
		http.StatusBadRequest, "rr.celebrations.csv_too_large", "csv")

	for name, body := range map[string]any{
		"no csv":     map[string]any{"apply": true},
		"not a text": map[string]any{"csv": 5},
	} {
		require.Equal(t, http.StatusBadRequest, env.do(http.MethodPost, "/celebrations/import?team_id="+rrTeam, rrAdmin, body).Code, name)
	}
	rec := env.do(http.MethodPost, "/celebrations/import?team_id="+rrTeam, rrAdmin, map[string]any{"csv": "username,birthday\nminji,03-14\n"})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Equal(t, false, decodeJSON(t, rec)["applied"], "apply defaults to a preview")
}

func TestImportNeedsAnAdminOrManager(t *testing.T) {
	env := newCelebrationTabEnv(t)
	env.addImportPeople()
	for _, u := range []string{rrMember, rrLeftMember, rrHR2} {
		requireRecognitionError(t, env.importCSV(u, importFile, true), http.StatusForbidden, "rr.forbidden", "")
	}
	profiles, err := env.cel.CelebrationProfiles(rrTeam)
	require.NoError(t, err)
	require.Empty(t, profiles)
}

func (e *celebrationEnv) mine(userID, teamID string) *httptest.ResponseRecorder {
	return e.do(http.MethodGet, "/celebrations/me?team_id="+teamID, userID, nil)
}

func TestCelebrationMeReturnsOnlyTheOwnDates(t *testing.T) {
	env := newCelebrationTabEnv(t)
	month, day, hire := 3, 14, "2023-05-02"
	require.NoError(t, env.cel.SaveCelebrationProfile(sqlstore.CelebrationProfile{TeamID: rrTeam, UserID: rrMember, BirthMonth: &month, BirthDay: &day, HireDate: &hire, UpdatedBy: rrHR1, UpdatedAt: 3}))
	other := "2010-01-01"
	require.NoError(t, env.cel.SaveCelebrationProfile(sqlstore.CelebrationProfile{TeamID: rrTeam, UserID: rrHR2, HireDate: &other, UpdatedBy: rrHR1, UpdatedAt: 3}))

	rec := env.mine(rrMember, rrTeam)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Equal(t, map[string]any{"birthday": map[string]any{"month": float64(3), "day": float64(14)}, "hire_date": "2023-05-02"}, decodeJSON(t, rec),
		"only the two dates, without who changed them")
	require.Equal(t, map[string]any{"birthday": nil, "hire_date": "2010-01-01"}, decodeJSON(t, env.mine(rrHR2, rrTeam)))
}

func TestCelebrationMeIsEmptyWithoutDates(t *testing.T) {
	env := newCelebrationTabEnv(t)
	require.Equal(t, map[string]any{"birthday": nil, "hire_date": nil}, decodeJSON(t, env.mine(rrAdmin, rrTeam)))
}

func TestCelebrationMeKeepsTeamsApart(t *testing.T) {
	env := newCelebrationTabEnv(t)
	hire := "2020-02-02"
	require.NoError(t, env.cel.SaveCelebrationProfile(sqlstore.CelebrationProfile{TeamID: rrOtherTeamID, UserID: rrMember, HireDate: &hire, UpdatedBy: "hr", UpdatedAt: 1}))
	require.Equal(t, map[string]any{"birthday": nil, "hire_date": nil}, decodeJSON(t, env.mine(rrMember, rrTeam)))
}

func TestCelebrationMeNeedsATeamMember(t *testing.T) {
	env := newCelebrationTabEnv(t)
	for _, u := range []string{rrOutsider, rrLeftMember} {
		requireRecognitionError(t, env.mine(u, rrTeam), http.StatusForbidden, "rr.forbidden", "")
	}
	requireRecognitionError(t, env.do(http.MethodGet, "/celebrations/me", rrMember, nil), http.StatusBadRequest, "rr.request.invalid", "")
}

// requireNoDates checks a response body names none of the given dates or date fields (SC-004).
func requireNoDates(t *testing.T, what, body string, dates ...string) {
	t.Helper()
	for _, part := range append([]string{`"birthday"`, `"hire_date"`, `"month"`, `"day"`, "birth_", "hire"}, dates...) {
		require.NotContains(t, body, part, "%s: %s", what, body)
	}
}

// Birthdays and hire dates leave the server only through the celebrations tab and a member's own
// dates (016 FR-016, SC-004).
func TestCelebrationDatesStayInTheirAPIs(t *testing.T) {
	env := newCheerEnv(t)
	env.allowLogs()
	hr2Month, hr2Day, hr2Hire := 3, 14, "2019-05-02"
	require.NoError(t, env.cel.SaveCelebrationProfile(sqlstore.CelebrationProfile{TeamID: rrTeam, UserID: rrHR2, BirthMonth: &hr2Month, BirthDay: &hr2Day, HireDate: &hr2Hire, UpdatedBy: rrHR1, UpdatedAt: 3}))
	myMonth, myDay, myHire := 7, 21, "2018-11-30"
	require.NoError(t, env.cel.SaveCelebrationProfile(sqlstore.CelebrationProfile{TeamID: rrTeam, UserID: rrMember, BirthMonth: &myMonth, BirthDay: &myDay, HireDate: &myHire, UpdatedBy: rrHR1, UpdatedAt: 3}))
	dates := []string{"2019", "2018", "05-02", "11-30", "03-14", "07-21"}

	for _, u := range []string{rrMember, rrAdmin, rrHR1, rrHR2} {
		rec := env.do(http.MethodGet, "/settings?team_id="+rrTeam, u, nil)
		require.Equal(t, http.StatusOK, rec.Code)
		requireNoDates(t, "settings for "+u, rec.Body.String(), dates...)
	}
	rec := env.putSettings(map[string]any{"celebrations": map[string]any{"enabled": true, "anniversary_years": "every"}, "celebration_manager_ids": []any{rrHR1}})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	requireNoDates(t, "settings saved", rec.Body.String(), dates...)

	rec = env.cheer(rrMember, cheerCard, "축하해요")
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	requireNoDates(t, "cheer", rec.Body.String(), dates...)
	for _, reply := range env.replies() {
		requireNoDates(t, "cheer reply", reply.Message+fmt.Sprint(reply.GetProps()), dates...)
	}

	// The own dates cannot be asked for someone else.
	rec = env.do(http.MethodGet, "/celebrations/me?team_id="+rrTeam+"&user_id="+rrHR2, rrMember, nil)
	require.Equal(t, map[string]any{"birthday": map[string]any{"month": float64(7), "day": float64(21)}, "hire_date": "2018-11-30"}, decodeJSON(t, rec))
	require.NotContains(t, rec.Body.String(), "2019")

	// A member, a manager who left and someone outside the team get no dates from the tab's requests.
	saveBody := map[string]any{"birthday": map[string]any{"month": 1, "day": 1}, "hire_date": nil}
	for _, u := range []string{rrMember, rrLeftMember, rrOutsider, rrGuest} {
		for name, rec := range map[string]*httptest.ResponseRecorder{
			"tab":    env.tab(u),
			"save":   env.saveOne(u, rrHR2, saveBody),
			"import": env.importCSV(u, "username,birthday\nhrtwo,01-01\n", false),
		} {
			require.Equal(t, http.StatusForbidden, rec.Code, "%s by %s", name, u)
			requireNoDates(t, name+" by "+u, rec.Body.String(), dates...)
		}
	}
	saved, err := env.cel.CelebrationProfile(rrTeam, rrHR2)
	require.NoError(t, err)
	require.Equal(t, 3, *saved.BirthMonth, "nothing was saved")

	for _, line := range append(env.loggedErrors(), env.loggedWarnings()...) {
		for _, d := range dates {
			require.NotContains(t, line, d)
		}
	}
}
