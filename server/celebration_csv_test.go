package main

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// csvPeople is the directory the tests look people up in: lowercase usernames and emails.
var csvPeople = map[string]csvUser{
	"minji":             {UserID: "minjiid", Member: true},
	"junho":             {UserID: "junhoid", Member: true},
	"sora":              {UserID: "soraid", Member: true},
	"outsider":          {UserID: "outsiderid", Member: false},
	"sora@example.com":  {UserID: "soraid", Member: true},
	"hana@example.com":  {UserID: "hanaid", Member: true},
	"guest@example.com": {UserID: "guestid", Member: false},
}

// fakeLookup answers from csvPeople and records how many times it was asked.
func fakeLookup(calls *int) csvLookup {
	return func(usernames, emails []string) (map[string]csvUser, map[string]csvUser, error) {
		*calls++
		byName, byEmail := map[string]csvUser{}, map[string]csvUser{}
		for _, n := range usernames {
			if u, ok := csvPeople[n]; ok && !strings.Contains(n, "@") {
				byName[n] = u
			}
		}
		for _, e := range emails {
			if u, ok := csvPeople[e]; ok && strings.Contains(e, "@") {
				byEmail[e] = u
			}
		}
		return byName, byEmail, nil
	}
}

func plan(t *testing.T, text string, existing ...sqlstore.CelebrationProfile) *celebrationImportPlan {
	t.Helper()
	calls := 0
	got, err := planCelebrationImport(text, fakeLookup(&calls), existing)
	require.NoError(t, err)
	require.LessOrEqual(t, calls, 1, "people are looked up in one batch")
	return got
}

func change(user string, month, day int, hire string) sqlstore.CelebrationProfile {
	p := sqlstore.CelebrationProfile{UserID: user}
	if month != 0 {
		p.BirthMonth, p.BirthDay = &month, &day
	}
	if hire != "" {
		p.HireDate = &hire
	}
	return p
}

func TestCSVReadsEnglishAndKoreanHeaders(t *testing.T) {
	want := []sqlstore.CelebrationProfile{change("minjiid", 3, 14, "2023-05-02")}
	for name, text := range map[string]string{
		"english":            "username,birthday,hire_date\nminji,03-14,2023-05-02\n",
		"korean":             "사용자명,생일,입사일\nminji,03-14,2023-05-02\n",
		"bom":                "\ufeffusername,birthday,hire_date\nminji,03-14,2023-05-02\n",
		"order, case, space": " Hire_Date , USERNAME,Birthday \n2023-05-02,minji,03-14\n",
		"crlf":               "username,birthday,hire_date\r\nminji,03-14,2023-05-02\r\n",
		"no final newline":   "username,birthday,hire_date\nminji,03-14,2023-05-02",
		"quoted":             "\"username\",\"birthday\",\"hire_date\"\n\"minji\",\"03-14\",\"2023-05-02\"\n",
	} {
		got := plan(t, text)
		require.Equal(t, want, got.Changes, name)
		require.Equal(t, 1, got.Added, name)
		require.Empty(t, got.Errors, name)
	}
}

func TestCSVHeaderErrors(t *testing.T) {
	for name, text := range map[string]string{
		"empty":                 "",
		"no username column":    "birthday,hire_date\n03-14,2023-05-02\n",
		"only usernames":        "username\nminji\n",
		"no date column known":  "username,birthdate\nminji,03-14\n",
		"a column twice":        "username,birthday,생일\nminji,03-14,03-15\n",
		"broken quotes in head": "\"username,birthday\nminji,03-14\n",
	} {
		_, err := planCelebrationImport(text, fakeLookup(new(int)), nil)
		require.ErrorIs(t, err, errCSVHeader, name)
	}
	got := plan(t, "username,hire_date\nminji,2023-05-02\n")
	require.Equal(t, []sqlstore.CelebrationProfile{change("minjiid", 0, 0, "2023-05-02")}, got.Changes, "one date column is enough")
}

// Unknown and unnamed columns, as HR files and Excel add them, are left out (T027 review).
func TestCSVIgnoresOtherColumns(t *testing.T) {
	want := []sqlstore.CelebrationProfile{change("minjiid", 3, 14, "2023-05-02")}
	for name, text := range map[string]string{
		"unknown columns":      "이름,username,부서,birthday,hire_date\n김민지,minji,개발,03-14,2023-05-02\n",
		"a trailing empty one": "username,birthday,hire_date,\nminji,03-14,2023-05-02,\n",
		"two unnamed ones":     "username,,birthday,hire_date,\nminji,x,03-14,2023-05-02,y\n",
	} {
		got := plan(t, text)
		require.Equal(t, want, got.Changes, name)
		require.Empty(t, got.Errors, name)
	}
}

// Hire dates take one-digit months and days, as Excel often saves them (T027 review).
func TestCSVReadsOneDigitHireDates(t *testing.T) {
	got := plan(t, "username,hire_date\nminji,2023-5-2\njunho,2020-12-1\nsora,2019-1-31\n")
	require.Empty(t, got.Errors)
	require.Equal(t, []sqlstore.CelebrationProfile{
		change("minjiid", 0, 0, "2023-05-02"),
		change("junhoid", 0, 0, "2020-12-01"),
		change("soraid", 0, 0, "2019-01-31"),
	}, got.Changes)

	got = plan(t, "username,hire_date\nminji,2023-2-30\njunho,23-5-2\nsora,2023-005-02\n")
	require.Equal(t, []celebrationImportError{
		{Line: 2, Value: "2023-2-30", Reason: csvBadHireDate},
		{Line: 3, Value: "23-5-2", Reason: csvBadHireDate},
		{Line: 4, Value: "2023-005-02", Reason: csvBadHireDate},
	}, got.Errors)
}

func TestCSVFindsPeopleByUsernameOrEmail(t *testing.T) {
	got := plan(t, "username,birthday\n@minji,1-5\nSora@Example.com,12-31\n hana@example.com ,2-29\n")
	require.Empty(t, got.Errors)
	require.Equal(t, []sqlstore.CelebrationProfile{
		change("minjiid", 1, 5, ""),
		change("soraid", 12, 31, ""),
		change("hanaid", 2, 29, ""),
	}, got.Changes, "one-digit months and days, emails in any case, February 29")
}

func TestCSVReportsBadLines(t *testing.T) {
	text := strings.Join([]string{
		"username,birthday,hire_date",
		"nobody,03-14,",                // 2 user_not_found
		"outsider,03-14,",              // 3 not_member
		"guest@example.com,03-14,",     // 4 not_member
		"minji,1990-03-14,",            // 5 bad_birthday: a year
		"junho,02-30,",                 // 6 bad_birthday
		"sora,,1899-12-31",             // 7 bad_hire_date: before 1900
		"hana@example.com,,2023-02-30", // 8 bad_hire_date
		"@minji,04-01,",                // 9 duplicate of line 5
		"sora@example.com,04-02,",      // 10 duplicate of line 7
		"\"@junho\",,",                 // 11 duplicate before empty
		",03-14,",                      // 12 user_not_found: no name
		"\"minji, jr\",03-14,",         // 13 user_not_found: a comma inside quotes
	}, "\n")
	got := plan(t, text)
	require.Equal(t, []celebrationImportError{
		{Line: 2, Value: "nobody", Reason: csvUserNotFound},
		{Line: 3, Value: "outsider", Reason: csvNotMember},
		{Line: 4, Value: "guest@example.com", Reason: csvNotMember},
		{Line: 5, Value: "1990-03-14", Reason: csvBadBirthday},
		{Line: 6, Value: "02-30", Reason: csvBadBirthday},
		{Line: 7, Value: "1899-12-31", Reason: csvBadHireDate},
		{Line: 8, Value: "2023-02-30", Reason: csvBadHireDate},
		{Line: 9, Value: "@minji", Reason: csvDuplicate},
		{Line: 10, Value: "sora@example.com", Reason: csvDuplicate},
		{Line: 11, Value: "@junho", Reason: csvDuplicate},
		{Line: 12, Value: "", Reason: csvUserNotFound},
		{Line: 13, Value: "minji, jr", Reason: csvUserNotFound},
	}, got.Errors)
	require.Empty(t, got.Changes)
	require.Zero(t, got.Added+got.Changed+got.Unchanged)

	got = plan(t, "username,birthday,hire_date\nminji,,\n")
	require.Equal(t, []celebrationImportError{{Line: 2, Value: "minji", Reason: csvEmpty}}, got.Errors)
}

func TestCSVCountsAddedChangedAndUnchanged(t *testing.T) {
	existing := []sqlstore.CelebrationProfile{
		change("junhoid", 5, 1, "2020-01-01"),
		change("soraid", 7, 7, "2019-01-07"),
		change("hanaid", 0, 0, "2018-03-02"),
	}
	got := plan(t, "username,birthday,hire_date\n"+
		"minji,03-14,\n"+ // added
		"junho,05-02,\n"+ // changed: birthday; the empty hire date keeps 2020-01-01
		"sora,7-7,2019-01-07\n"+ // unchanged
		"hana@example.com,,2018-03-02\n", // unchanged; the empty birthday stays empty
		existing...)
	require.Equal(t, 1, got.Added)
	require.Equal(t, 1, got.Changed)
	require.Equal(t, 2, got.Unchanged)
	require.Equal(t, []sqlstore.CelebrationProfile{
		change("minjiid", 3, 14, ""),
		change("junhoid", 5, 2, "2020-01-01"),
	}, got.Changes, "only what changes is saved, merged with what is kept")
}

func TestCSVSizeLimit(t *testing.T) {
	var b strings.Builder
	b.WriteString("username,birthday\n")
	for i := 0; i < 5000; i++ {
		fmt.Fprintf(&b, "user%d,01-01\n", i)
	}
	got := plan(t, b.String())
	require.Len(t, got.Errors, 5000, "5,000 lines are read")
	require.Equal(t, 5001, got.Errors[4999].Line)

	b.WriteString("one,01-01\n")
	_, err := planCelebrationImport(b.String(), fakeLookup(new(int)), nil)
	require.ErrorIs(t, err, errCSVTooLarge)
}

func TestCSVLookupFailureIsAnError(t *testing.T) {
	failing := func([]string, []string) (map[string]csvUser, map[string]csvUser, error) {
		return nil, nil, errors.New("database down")
	}
	_, err := planCelebrationImport("username,birthday\nminji,03-14\n", failing, nil)
	require.Error(t, err)
	require.NotErrorIs(t, err, errCSVHeader)
	require.NotContains(t, err.Error(), "03-14", "errors do not carry dates (SC-004)")
}
