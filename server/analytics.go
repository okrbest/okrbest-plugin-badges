package main

import (
	"net/url"
	"strconv"
	"time"
)

// Admin analytics (specs/026-admin-analytics): team admins see how recognition is going as
// counts. Nothing here names a person, and nothing is written.

const (
	analyticsDefaultDays = 30
	analyticsMaxDays     = 366
	analyticsDateLayout  = "2006-01-02"
)

// analyticsRange is the days a request covers in the team's time zone: [From, To), and the same
// number of days before it (research R6).
type analyticsRange struct {
	From, To     time.Time
	PreviousFrom time.Time
	Days         int
}

func (r analyticsRange) fromDate() string         { return r.From.Format(analyticsDateLayout) }
func (r analyticsRange) toDate() string           { return r.To.AddDate(0, 0, -1).Format(analyticsDateLayout) }
func (r analyticsRange) previousFromDate() string { return r.PreviousFrom.Format(analyticsDateLayout) }
func (r analyticsRange) previousToDate() string {
	return r.From.AddDate(0, 0, -1).Format(analyticsDateLayout)
}

// analyticsRangeOf reads the range a query asks for: days (7, 30 or 90, ending today) or from and
// to as dates, both counted, at most 366 days and not after today. It reports whether the query is valid.
func analyticsRangeOf(q url.Values, now time.Time, loc *time.Location) (analyticsRange, bool) {
	y, m, d := now.In(loc).Date()
	today := time.Date(y, m, d, 0, 0, 0, 0, loc)
	if q.Has("from") || q.Has("to") {
		if q.Has("days") {
			return analyticsRange{}, false
		}
		from, okFrom := analyticsDate(q.Get("from"), loc)
		to, okTo := analyticsDate(q.Get("to"), loc)
		if !okFrom || !okTo || to.Before(from) || to.After(today) {
			return analyticsRange{}, false
		}
		days := calendarDays(from, to) + 1
		if days > analyticsMaxDays {
			return analyticsRange{}, false
		}
		return analyticsRangeEnding(to, days), true
	}
	days := analyticsDefaultDays
	if q.Has("days") {
		switch q.Get("days") {
		case "7", "30", "90":
			days, _ = strconv.Atoi(q.Get("days"))
		default:
			return analyticsRange{}, false
		}
	}
	return analyticsRangeEnding(today, days), true
}

// analyticsRangeEnding is the range of days whose last day is last. Days are moved by the
// calendar, so a day of 23 or 25 hours is still one day.
func analyticsRangeEnding(last time.Time, days int) analyticsRange {
	from := last.AddDate(0, 0, -(days - 1))
	return analyticsRange{From: from, To: last.AddDate(0, 0, 1), PreviousFrom: from.AddDate(0, 0, -days), Days: days}
}

// analyticsDate reads YYYY-MM-DD as the start of that day in loc.
func analyticsDate(s string, loc *time.Location) (time.Time, bool) {
	t, err := time.ParseInLocation(analyticsDateLayout, s, loc)
	if err != nil || t.Format(analyticsDateLayout) != s {
		return time.Time{}, false
	}
	return t, true
}

// calendarDays counts the days from one local midnight to a later one.
func calendarDays(from, to time.Time) int {
	fy, fm, fd := from.Date()
	ty, tm, td := to.Date()
	a := time.Date(fy, fm, fd, 0, 0, 0, 0, time.UTC)
	b := time.Date(ty, tm, td, 0, 0, 0, 0, time.UTC)
	return int(b.Sub(a) / (24 * time.Hour))
}
