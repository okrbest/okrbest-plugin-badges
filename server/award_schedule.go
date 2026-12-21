package main

import (
	"time"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// The dates of an award program's cycles (specs/023-award-programs/research.md R1).

// maxAwardPeriodDays is the longest nomination period.
const maxAwardPeriodDays = 90

// awardPeriod is a nomination period, both days included, in the team's time zone.
type awardPeriod struct {
	Start civilDate
	End   civilDate
}

// addMonths moves a date n months on. A day the month does not have is its last day.
func (d civilDate) addMonths(n int) civilDate {
	first := time.Date(d.Year, d.Month+time.Month(n), 1, 0, 0, 0, 0, time.UTC)
	last := first.AddDate(0, 1, -1).Day()
	return civilDate{Year: first.Year(), Month: first.Month(), Day: min(d.Day, last)}
}

// awardMonths is how many months apart cycles are, 0 for a program that runs once.
func awardMonths(cadence string) int {
	switch cadence {
	case sqlstore.AwardMonthly:
		return 1
	case sqlstore.AwardQuarterly:
		return 3
	}
	return 0
}

// awardPeriodAt is the nth period (from 0) of a program. Each is counted from the base period, so
// a program of the 31st comes back to the 31st after a short month.
func awardPeriodAt(cadence string, base awardPeriod, n int) awardPeriod {
	months := awardMonths(cadence) * n
	return awardPeriod{Start: base.Start.addMonths(months), End: base.End.addMonths(months)}
}

// nextAwardPeriod is the first period not opened yet that has not ended by today, and its number.
// ok is false when there is none left.
func nextAwardPeriod(cadence string, base awardPeriod, opened int, today civilDate) (p awardPeriod, n int, ok bool) {
	if awardMonths(cadence) == 0 {
		return base, 0, opened == 0 && !base.End.before(today)
	}
	for n = opened; ; n++ {
		if p = awardPeriodAt(cadence, base, n); !p.End.before(today) {
			return p, n, true
		}
	}
}

// validAwardPeriod says whether the base period works for the cadence: at most 90 days, and each
// period over before the next one starts. Four years cover every length of February.
func validAwardPeriod(cadence string, base awardPeriod) bool {
	if base.End.before(base.Start) || !base.End.before(base.Start.addDays(maxAwardPeriodDays)) {
		return false
	}
	months := awardMonths(cadence)
	for n := 0; months > 0 && n*months < 48; n++ {
		if !awardPeriodAt(cadence, base, n).End.before(awardPeriodAt(cadence, base, n+1).Start) {
			return false
		}
	}
	return true
}

// awardNominateUntil is when nominations end: the start of the day after the last day.
func awardNominateUntil(end civilDate, loc *time.Location) int64 {
	next := end.addDays(1)
	return time.Date(next.Year, next.Month, next.Day, 0, 0, 0, 0, loc).UnixMilli()
}

// The dates of a vote (specs/024-award-voting/research.md R1·R13).

// awardVoteLastDay is the last day of a vote of days days after nominations that end on end.
func awardVoteLastDay(end civilDate, days int) civilDate {
	return end.addDays(days)
}

// awardVoteUntil is when a vote ends: the start of the day after its last day.
func awardVoteUntil(end civilDate, days int, loc *time.Location) int64 {
	return awardNominateUntil(awardVoteLastDay(end, days), loc)
}

// validAwardVotePeriod says whether the base period works for the cadence with a vote of days
// days after each nomination period: every vote over before the next period starts.
func validAwardVotePeriod(cadence string, base awardPeriod, days int) bool {
	if !validAwardPeriod(cadence, base) {
		return false
	}
	months := awardMonths(cadence)
	for n := 0; months > 0 && n*months < 48; n++ {
		if !awardVoteLastDay(awardPeriodAt(cadence, base, n).End, days).before(awardPeriodAt(cadence, base, n+1).Start) {
			return false
		}
	}
	return true
}
