package main

import "time"

// pointsMonthStart is midnight on the first of now's month in the team's time zone, in Unix
// milliseconds. The monthly allowance counts points sent from then on (research R2).
func pointsMonthStart(now time.Time, loc *time.Location) int64 {
	local := now.In(loc)
	return time.Date(local.Year(), local.Month(), 1, 0, 0, 0, 0, loc).UnixMilli()
}

// pointsRemaining is what is left of the monthly allowance. It never goes below zero, also
// when the team lowers the allowance below what was already sent (FR-009).
func pointsRemaining(allowance, used int) int {
	if used >= allowance {
		return 0
	}
	return allowance - used
}
