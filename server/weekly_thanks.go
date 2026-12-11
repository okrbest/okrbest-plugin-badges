package main

import (
	"time"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// The weekly thanks time posts a start, a progress and a close message in the team's recognition
// channel on the day the team chose (specs/014-weekly-thanks/data-model.md ThanksTimeStage).

type thanksTimeStage int

const (
	thanksTimeStart thanksTimeStage = iota
	thanksTimeProgress
	thanksTimeClose
)

// thanksTimeProgressAfter is how long after the start the progress post goes out, in minutes.
const thanksTimeProgressAfter = 120

const minutesPerDay = 24 * 60

// weeklySettings returns the team's weekly settings, or the defaults when they were not read.
func weeklySettings(team *sqlstore.TeamRecognitionSettings) sqlstore.WeeklySettings {
	if team == nil || team.Weekly == nil {
		return sqlstore.DefaultWeeklySettings()
	}
	return *team.Weekly
}

// thanksTimeSchedule is due during its stage's window on the thanks time day, in teams that have
// the thanks time on and a recognition channel set. Its periods are ISO weeks.
type thanksTimeSchedule struct {
	Stage thanksTimeStage
}

// Due implements NotificationSchedule.
func (s thanksTimeSchedule) Due(team *sqlstore.TeamRecognitionSettings, localNow time.Time) (string, bool) {
	key := isoWeekKey(localNow)
	w := weeklySettings(team)
	if !w.ThanksTimeEnabled || team.RecognitionChannelID == nil || *team.RecognitionChannelID == "" ||
		localNow.Weekday() != time.Weekday(w.ThanksTimeWeekday) {
		return key, false
	}
	m := localNow.Hour()*60 + localNow.Minute()
	start, end := w.ThanksTimeStartMinute, w.ThanksTimeEndMinute
	switch s.Stage {
	case thanksTimeStart:
		return key, start <= m && m < end
	case thanksTimeProgress:
		at := start + thanksTimeProgressAfter
		return key, at < end && at <= m && m < end
	case thanksTimeClose:
		return key, end <= m && m < minutesPerDay
	}
	return key, false
}
