package main

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

func awardDate(t *testing.T, s string) civilDate {
	t.Helper()
	d, err := parseCivilDate(s)
	require.NoError(t, err)
	return d
}

func awardPeriods(t *testing.T, cadence, start, end string, n int) []string {
	t.Helper()
	out := []string{}
	for i := 0; i < n; i++ {
		p := awardPeriodAt(cadence, awardPeriod{awardDate(t, start), awardDate(t, end)}, i)
		out = append(out, p.Start.String()+" "+p.End.String())
	}
	return out
}

func TestAwardPeriods(t *testing.T) {
	require.Equal(t, []string{"2026-12-01 2026-12-10", "2027-01-01 2027-01-10", "2027-02-01 2027-02-10"},
		awardPeriods(t, sqlstore.AwardMonthly, "2026-12-01", "2026-12-10", 3))
	require.Equal(t, []string{"2026-11-30 2026-12-04", "2027-02-28 2027-03-04", "2027-05-30 2027-06-04"},
		awardPeriods(t, sqlstore.AwardQuarterly, "2026-11-30", "2026-12-04", 3), "a missing day is the month's last")
	require.Equal(t, []string{"2028-01-31 2028-02-05", "2028-02-29 2028-03-05", "2028-03-31 2028-04-05"},
		awardPeriods(t, sqlstore.AwardMonthly, "2028-01-31", "2028-02-05", 3), "the 31st comes back after February")
}

func TestNextAwardPeriod(t *testing.T) {
	base := awardPeriod{awardDate(t, "2027-01-01"), awardDate(t, "2027-01-10")}
	next := func(cadence string, opened int, today string) (string, int) {
		p, n, ok := nextAwardPeriod(cadence, base, opened, awardDate(t, today))
		if !ok {
			return "", n
		}
		return p.Start.String(), n
	}
	for name, tc := range map[string]struct {
		cadence string
		opened  int
		today   string
		start   string
		n       int
	}{
		"not started":             {sqlstore.AwardMonthly, 0, "2026-12-20", "2027-01-01", 0},
		"on the last day":         {sqlstore.AwardMonthly, 0, "2027-01-10", "2027-01-01", 0},
		"missed":                  {sqlstore.AwardMonthly, 0, "2027-01-11", "2027-02-01", 1},
		"after the first":         {sqlstore.AwardMonthly, 1, "2027-01-03", "2027-02-01", 1},
		"off for months":          {sqlstore.AwardMonthly, 1, "2027-06-05", "2027-06-01", 5},
		"quarter":                 {sqlstore.AwardQuarterly, 1, "2027-01-03", "2027-04-01", 1},
		"once":                    {sqlstore.AwardOnce, 0, "2027-01-03", "2027-01-01", 0},
		"once, opened":            {sqlstore.AwardOnce, 1, "2027-01-03", "", 0},
		"once, missed altogether": {sqlstore.AwardOnce, 0, "2027-01-11", "", 0},
	} {
		t.Run(name, func(t *testing.T) {
			start, n := next(tc.cadence, tc.opened, tc.today)
			require.Equal(t, tc.start, start)
			if tc.start != "" {
				require.Equal(t, tc.n, n)
			}
		})
	}
}

func TestValidAwardPeriod(t *testing.T) {
	for name, tc := range map[string]struct {
		cadence, start, end string
		want                bool
	}{
		"one day":                          {sqlstore.AwardMonthly, "2027-01-01", "2027-01-01", true},
		"the whole month":                  {sqlstore.AwardMonthly, "2027-01-01", "2027-01-31", true},
		"February is short":                {sqlstore.AwardMonthly, "2027-01-01", "2027-01-28", true},
		"backwards":                        {sqlstore.AwardMonthly, "2027-01-02", "2027-01-01", false},
		"over the next start":              {sqlstore.AwardMonthly, "2027-01-01", "2027-02-01", false},
		"overlap only in a later February": {sqlstore.AwardMonthly, "2027-03-31", "2027-04-29", false},
		"quarter":                          {sqlstore.AwardQuarterly, "2027-01-01", "2027-03-20", true},
		"90 days":                          {sqlstore.AwardOnce, "2027-01-01", "2027-03-31", true},
		"91 days":                          {sqlstore.AwardOnce, "2027-01-01", "2027-04-01", false},
	} {
		t.Run(name, func(t *testing.T) {
			require.Equal(t, tc.want, validAwardPeriod(tc.cadence, awardPeriod{awardDate(t, tc.start), awardDate(t, tc.end)}))
		})
	}
}

func TestAwardNominateUntil(t *testing.T) {
	seoul, err := time.LoadLocation("Asia/Seoul")
	require.NoError(t, err)
	require.Equal(t, time.Date(2027, 1, 11, 0, 0, 0, 0, seoul).UnixMilli(), awardNominateUntil(awardDate(t, "2027-01-10"), seoul))
}

// Every day of a year, opening what is due, gives each period once and none twice (SC-004).
func TestAwardYear(t *testing.T) {
	for _, tc := range []struct {
		cadence, start, end string
		want                []string
	}{
		{sqlstore.AwardMonthly, "2027-01-31", "2027-02-03", []string{
			"2027-01-31", "2027-02-28", "2027-03-31", "2027-04-30", "2027-05-31", "2027-06-30",
			"2027-07-31", "2027-08-31", "2027-09-30", "2027-10-31", "2027-11-30", "2027-12-31",
		}},
		{sqlstore.AwardQuarterly, "2027-01-15", "2027-01-25", []string{"2027-01-15", "2027-04-15", "2027-07-15", "2027-10-15"}},
	} {
		opened, got := 0, []string{}
		base := awardPeriod{awardDate(t, tc.start), awardDate(t, tc.end)}
		for day := awardDate(t, "2027-01-01"); day.Year == 2027; day = day.addDays(1) {
			if p, n, ok := nextAwardPeriod(tc.cadence, base, opened, day); ok && !day.before(p.Start) {
				require.Equal(t, day, p.Start, "opened on its first day")
				got, opened = append(got, p.Start.String()), n+1
			}
		}
		require.Equal(t, tc.want, got)
	}
}
