package main

import (
	"time"
)

// settlementMonthLayout is how a month is written in requests, answers and file names.
const settlementMonthLayout = "2006-01"

// settlementMonth is a calendar month. Which deliveries fall in it depends on the team's time
// zone (specs/020-krw-settlement/research.md R6).
type settlementMonth struct {
	year  int
	month time.Month
}

// parseSettlementMonth reads YYYY-MM, and nothing else.
func parseSettlementMonth(s string) (settlementMonth, bool) {
	t, err := time.Parse(settlementMonthLayout, s)
	if err != nil || t.Year() == 0 || t.Format(settlementMonthLayout) != s {
		return settlementMonth{}, false
	}
	return settlementMonth{year: t.Year(), month: t.Month()}, true
}

// settlementMonthAt is the month the time at (Unix milliseconds) falls in.
func settlementMonthAt(at int64, loc *time.Location) settlementMonth {
	t := time.UnixMilli(at).In(loc)
	return settlementMonth{year: t.Year(), month: t.Month()}
}

func (m settlementMonth) String() string {
	return time.Date(m.year, m.month, 1, 0, 0, 0, 0, time.UTC).Format(settlementMonthLayout)
}

// bounds are the first moment of the month and of the next one, in Unix milliseconds.
func (m settlementMonth) bounds(loc *time.Location) (start, end int64) {
	return time.Date(m.year, m.month, 1, 0, 0, 0, 0, loc).UnixMilli(),
		time.Date(m.year, m.month+1, 1, 0, 0, 0, 0, loc).UnixMilli()
}

// settlementDate is the day the time at falls on, as YYYY-MM-DD.
func settlementDate(at int64, loc *time.Location) string {
	return time.UnixMilli(at).In(loc).Format(time.DateOnly)
}
