package main

import (
	"fmt"
	"time"
)

// NotificationSchedule tells when a scheduled notification runs in a team.
// See specs/013-notification-foundation/contracts/notification.md.
type NotificationSchedule interface {
	// Due takes the current time in the team's time zone and returns the period it falls in and
	// whether the period's run time has passed. It must be a pure function of localNow.
	Due(localNow time.Time) (periodKey string, due bool)
}

// Weekly runs once per ISO week, at Weekday Hour:Minute in the team's time zone.
// Its period keys look like "2026-W50".
type Weekly struct {
	Weekday time.Weekday
	Hour    int
	Minute  int
}

// isoDayIndex counts days from Monday (0) to Sunday (6).
func isoDayIndex(d time.Weekday) int {
	return (int(d) + 6) % 7
}

// Due implements NotificationSchedule.
func (w Weekly) Due(localNow time.Time) (string, bool) {
	year, week := localNow.ISOWeek()
	y, m, d := localNow.Date()
	runDay := d - isoDayIndex(localNow.Weekday()) + isoDayIndex(w.Weekday)
	runAt := time.Date(y, m, runDay, w.Hour, w.Minute, 0, 0, localNow.Location())
	return fmt.Sprintf("%04d-W%02d", year, week), !localNow.Before(runAt)
}
