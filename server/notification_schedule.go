package main

import (
	"fmt"
	"time"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// NotificationSchedule tells when a scheduled job runs in a team.
// See specs/014-weekly-thanks/contracts/schedule.md.
type NotificationSchedule interface {
	// Due takes the team's settings and the current time in the team's time zone, and returns the
	// period it falls in and whether the job should run now. It must be a pure function of its
	// arguments. team is never nil.
	Due(team *sqlstore.TeamRecognitionSettings, localNow time.Time) (periodKey string, due bool)
}

// Weekly runs once per ISO week, from Weekday Hour:Minute in the team's time zone. With SameDay it
// is due only until the end of that day; otherwise until the end of the week.
// Its period keys look like "2026-W50".
type Weekly struct {
	Weekday time.Weekday
	Hour    int
	Minute  int
	SameDay bool
}

// isoDayIndex counts days from Monday (0) to Sunday (6).
func isoDayIndex(d time.Weekday) int {
	return (int(d) + 6) % 7
}

// isoWeekKey names the ISO week of t.
func isoWeekKey(t time.Time) string {
	year, week := t.ISOWeek()
	return fmt.Sprintf("%04d-W%02d", year, week)
}

// Due implements NotificationSchedule.
func (w Weekly) Due(_ *sqlstore.TeamRecognitionSettings, localNow time.Time) (string, bool) {
	y, m, d := localNow.Date()
	runDay := d - isoDayIndex(localNow.Weekday()) + isoDayIndex(w.Weekday)
	runAt := time.Date(y, m, runDay, w.Hour, w.Minute, 0, 0, localNow.Location())
	due := !localNow.Before(runAt)
	if w.SameDay {
		due = due && localNow.Before(time.Date(y, m, runDay+1, 0, 0, 0, 0, localNow.Location()))
	}
	return isoWeekKey(localNow), due
}

// WhenEnabled is never due in a team where Enabled is false. Nothing is finished meanwhile, so a
// team that turns it on later in the period still runs.
type WhenEnabled struct {
	Schedule NotificationSchedule
	Enabled  func(team *sqlstore.TeamRecognitionSettings) bool
}

// Due implements NotificationSchedule.
func (w WhenEnabled) Due(team *sqlstore.TeamRecognitionSettings, localNow time.Time) (string, bool) {
	key, due := w.Schedule.Due(team, localNow)
	return key, due && w.Enabled(team)
}

// EvenWeeks is due only when its inner schedule is due in an even ISO week, so a weekly schedule
// runs every other week. Its period keys are the inner schedule's (specs/015-leader-nudge/contracts/schedule.md).
type EvenWeeks struct {
	Schedule NotificationSchedule
}

// Due implements NotificationSchedule.
func (e EvenWeeks) Due(team *sqlstore.TeamRecognitionSettings, localNow time.Time) (string, bool) {
	key, due := e.Schedule.Due(team, localNow)
	_, week := localNow.ISOWeek()
	return key, due && week%2 == 0
}

// Daily runs once a day, from Hour:Minute in the team's time zone until the end of that day. Its
// period keys are the team's dates, like "2026-12-16" (specs/016-celebrations/contracts/schedule.md).
type Daily struct {
	Hour   int
	Minute int
}

// Due implements NotificationSchedule.
func (d Daily) Due(_ *sqlstore.TeamRecognitionSettings, localNow time.Time) (string, bool) {
	if localNow.Hour()*60+localNow.Minute() < d.Hour*60+d.Minute {
		return "", false
	}
	return localNow.Format("2006-01-02"), true
}
