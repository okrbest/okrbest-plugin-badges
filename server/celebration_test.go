package main

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

func day(y int, m time.Month, d int) civilDate { return civilDate{Year: y, Month: m, Day: d} }

func TestCelebrationDates(t *testing.T) {
	for _, tc := range []struct {
		key  string
		want []civilDate
	}{
		{"2026-12-14", []civilDate{day(2026, 12, 14)}},                                       // Monday
		{"2026-12-17", []civilDate{day(2026, 12, 17)}},                                       // Thursday
		{"2026-12-18", []civilDate{day(2026, 12, 18), day(2026, 12, 19), day(2026, 12, 20)}}, // Friday
		{"2026-12-19", nil}, // Saturday
		{"2026-12-20", nil}, // Sunday
		{"2027-12-31", []civilDate{day(2027, 12, 31), day(2028, 1, 1), day(2028, 1, 2)}}, // Friday at the year's end
	} {
		got, err := celebrationDates(tc.key)
		require.NoError(t, err, tc.key)
		require.Equal(t, tc.want, got, tc.key)
	}
	_, err := celebrationDates("2026-W50")
	require.Error(t, err)
}

func TestAnniversaryYearCounts(t *testing.T) {
	var marked []int
	for n := 0; n <= 30; n++ {
		if anniversaryYearCounts(sqlstore.AnniversaryYearsDefault, n) {
			marked = append(marked, n)
		}
	}
	require.Equal(t, []int{1, 3, 5, 10, 15, 20, 25, 30}, marked)
	require.True(t, anniversaryYearCounts(sqlstore.AnniversaryYearsEvery, 2))
	require.True(t, anniversaryYearCounts(sqlstore.AnniversaryYearsEvery, 12))
	require.False(t, anniversaryYearCounts(sqlstore.AnniversaryYearsEvery, 0))
	require.False(t, anniversaryYearCounts(sqlstore.AnniversaryYearsDefault, -1))
	require.False(t, anniversaryYearCounts("other", 3), "an unknown rule marks nothing")
}

// person builds a celebration person. birthday is "MM-DD" or "", hire is "YYYY-MM-DD" or "".
func person(t *testing.T, user, birthday, hire string, birthdayOn, anniversaryOn bool) celebrationPerson {
	t.Helper()
	p := celebrationPerson{UserID: user + "id", Username: user, BirthdayOn: birthdayOn, AnniversaryOn: anniversaryOn}
	if birthday != "" {
		b, err := time.Parse("01-02", birthday)
		require.NoError(t, err)
		p.BirthMonth, p.BirthDay = b.Month(), b.Day()
	}
	if hire != "" {
		h, err := time.Parse("2006-01-02", hire)
		require.NoError(t, err)
		p.Hire = &civilDate{Year: h.Year(), Month: h.Month(), Day: h.Day()}
	}
	return p
}

func TestCelebrationsFor(t *testing.T) {
	thu := []civilDate{day(2026, 12, 17)}
	fri := []civilDate{day(2026, 12, 18), day(2026, 12, 19), day(2026, 12, 20)}

	type card struct {
		user, kind string
		years      int
		date       civilDate
		early      bool
		skipped    string
	}
	run := func(dates []civilDate, years string, skipped bool, people ...celebrationPerson) []card {
		var got []card
		for _, c := range celebrationsFor(dates, people, years, skipped) {
			got = append(got, card{c.Username, c.Kind, c.Years, c.Date, c.PostedEarly, c.Skipped})
		}
		return got
	}

	t.Run("birthday only when the person turned it on", func(t *testing.T) {
		require.Equal(t, []card{{"minji", "birthday", 0, day(2026, 12, 17), false, ""}},
			run(thu, "default", false,
				person(t, "minji", "12-17", "", true, true),
				person(t, "junho", "12-17", "", false, true)))
	})

	t.Run("anniversary unless the person turned it off", func(t *testing.T) {
		require.Equal(t, []card{{"minji", "anniversary", 3, day(2026, 12, 17), false, ""}},
			run(thu, "default", false,
				person(t, "minji", "", "2023-12-17", false, true),
				person(t, "junho", "", "2023-12-17", false, false)))
	})

	t.Run("default years", func(t *testing.T) {
		var got []int
		for _, hireYear := range []string{"2025", "2024", "2023", "2021", "2016", "2014", "2011", "2006"} {
			for _, c := range celebrationsFor(thu, []celebrationPerson{person(t, "p", "", hireYear+"-12-17", false, true)}, "default", false) {
				got = append(got, c.Years)
			}
		}
		require.Equal(t, []int{1, 3, 5, 10, 15, 20}, got, "2 and 12 years are not marked by default")
	})

	t.Run("every year", func(t *testing.T) {
		require.Equal(t, []card{{"p", "anniversary", 2, day(2026, 12, 17), false, ""}},
			run(thu, "every", false, person(t, "p", "", "2024-12-17", false, true)))
	})

	t.Run("no card in the hiring year or for a future hire date", func(t *testing.T) {
		require.Empty(t, run(thu, "every", false,
			person(t, "new", "", "2026-12-17", false, true),
			person(t, "future", "", "2027-12-17", false, true)))
	})

	t.Run("February 29 is February 28 in common years", func(t *testing.T) {
		feb28 := []civilDate{day(2027, 2, 26), day(2027, 2, 27), day(2027, 2, 28)}
		require.Equal(t, []card{
			{"leap", "birthday", 0, day(2027, 2, 28), true, ""},
			{"leap", "anniversary", 3, day(2027, 2, 28), true, ""},
		}, run(feb28, "default", false, person(t, "leap", "02-29", "2024-02-29", true, true)))

		leapYear := []civilDate{day(2028, 2, 28)}
		require.Empty(t, run(leapYear, "default", false, person(t, "leap", "02-29", "2024-02-29", true, true)),
			"in a leap year the day is February 29, not 28")
		require.Len(t, run([]civilDate{day(2028, 2, 29)}, "every", false, person(t, "leap", "02-29", "2024-02-29", true, true)), 2)
	})

	t.Run("Friday posts the weekend early", func(t *testing.T) {
		require.Equal(t, []card{
			{"fri", "birthday", 0, day(2026, 12, 18), false, ""},
			{"sat", "birthday", 0, day(2026, 12, 19), true, ""},
			{"sun", "anniversary", 1, day(2026, 12, 20), true, ""},
		}, run(fri, "default", false,
			person(t, "sun", "", "2025-12-20", false, true),
			person(t, "sat", "12-19", "", true, true),
			person(t, "fri", "12-18", "", true, true)))
	})

	t.Run("years count from the celebrated day across the new year", func(t *testing.T) {
		newYear := []civilDate{day(2027, 12, 31), day(2028, 1, 1), day(2028, 1, 2)}
		require.Equal(t, []card{{"jan", "anniversary", 3, day(2028, 1, 1), true, ""}},
			run(newYear, "default", false, person(t, "jan", "", "2025-01-01", false, true)))
	})

	t.Run("birthday and anniversary on the same day make two cards; same-day people each get one", func(t *testing.T) {
		require.Equal(t, []card{
			{"a", "birthday", 0, day(2026, 12, 17), false, ""},
			{"b", "birthday", 0, day(2026, 12, 17), false, ""},
			{"c", "birthday", 0, day(2026, 12, 17), false, ""},
			{"a", "anniversary", 1, day(2026, 12, 17), false, ""},
		}, run(thu, "default", false,
			person(t, "c", "12-17", "", true, true),
			person(t, "a", "12-17", "2025-12-17", true, true),
			person(t, "b", "12-17", "", true, true)))
	})

	t.Run("skipped cards are marked only when asked for", func(t *testing.T) {
		people := []celebrationPerson{
			person(t, "off", "12-17", "2025-12-17", false, false),
			person(t, "on", "12-17", "", true, true),
		}
		require.Equal(t, []card{{"on", "birthday", 0, day(2026, 12, 17), false, ""}}, run(thu, "default", false, people...))
		require.Equal(t, []card{
			{"off", "birthday", 0, day(2026, 12, 17), false, "birthday_off"},
			{"on", "birthday", 0, day(2026, 12, 17), false, ""},
			{"off", "anniversary", 1, day(2026, 12, 17), false, "anniversary_off"},
		}, run(thu, "default", true, people...))
	})

	t.Run("no dates, no cards", func(t *testing.T) {
		require.Empty(t, run(nil, "default", false, person(t, "a", "12-19", "", true, true)))
	})
}

func TestCelebrationPeopleOf(t *testing.T) {
	m, d, hire, bad := 3, 14, "2023-05-02", "not-a-date"
	got := celebrationPeopleOf(
		[]sqlstore.CelebrationPerson{
			{UserID: "a", Username: "minji", BirthdayOn: true, AnniversaryOn: true},
			{UserID: "b", Username: "junho", AnniversaryOn: false},
			{UserID: "c", Username: "sora"},
		},
		[]sqlstore.CelebrationProfile{
			{UserID: "a", BirthMonth: &m, BirthDay: &d, HireDate: &hire},
			{UserID: "c", HireDate: &bad},
			{UserID: "left", BirthMonth: &m, BirthDay: &d},
		})
	require.Equal(t, []celebrationPerson{
		{UserID: "a", Username: "minji", BirthMonth: time.March, BirthDay: 14, Hire: &civilDate{2023, time.May, 2}, BirthdayOn: true, AnniversaryOn: true},
		{UserID: "b", Username: "junho"},
		{UserID: "c", Username: "sora"},
	}, got, "members only, with their dates; an unreadable date counts as missing")
}
