package main

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// anyTeam is a team whose settings do not matter to the schedule under test.
var anyTeam = &sqlstore.TeamRecognitionSettings{TeamID: "anyteamaaaaaaaaaaaaaaaaaaa", Timezone: "Asia/Seoul"}

func TestWeeklySameDayEndsAtMidnight(t *testing.T) {
	seoul, err := time.LoadLocation("Asia/Seoul")
	require.NoError(t, err)
	monday9 := Weekly{Weekday: time.Monday, Hour: 9, SameDay: true}
	at := func(d, h, mi int) time.Time { return time.Date(2026, 12, d, h, mi, 0, 0, seoul) }

	for _, tc := range []struct {
		name string
		now  time.Time
		due  bool
	}{
		{"before the time", at(7, 8, 59), false},
		{"at the time", at(7, 9, 0), true},
		{"last minute of the day", at(7, 23, 59), true},
		{"the next day", at(8, 0, 0), false},
		{"later in the week", at(11, 15, 0), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			key, due := monday9.Due(anyTeam, tc.now)
			require.Equal(t, "2026-W50", key)
			require.Equal(t, tc.due, due)
		})
	}
}

func TestWhenEnabledFollowsTheTeam(t *testing.T) {
	seoul, err := time.LoadLocation("Asia/Seoul")
	require.NoError(t, err)
	var seen *sqlstore.TeamRecognitionSettings
	schedule := WhenEnabled{
		Schedule: Weekly{Weekday: time.Monday, Hour: 9},
		Enabled: func(team *sqlstore.TeamRecognitionSettings) bool {
			seen = team
			return team.TeamID == "onaaaaaaaaaaaaaaaaaaaaaaaa"
		},
	}
	now := time.Date(2026, 12, 7, 10, 0, 0, 0, seoul)

	on := &sqlstore.TeamRecognitionSettings{TeamID: "onaaaaaaaaaaaaaaaaaaaaaaaa"}
	key, due := schedule.Due(on, now)
	require.Equal(t, "2026-W50", key)
	require.True(t, due)
	require.Same(t, on, seen, "the schedule gets the team's settings")

	_, due = schedule.Due(&sqlstore.TeamRecognitionSettings{TeamID: "offaaaaaaaaaaaaaaaaaaaaaaa"}, now)
	require.False(t, due, "a team that turned it off is never due")
}

func TestWeeklyDue(t *testing.T) {
	seoul, err := time.LoadLocation("Asia/Seoul")
	require.NoError(t, err)
	monday9 := Weekly{Weekday: time.Monday, Hour: 9, Minute: 0}
	sunday18 := Weekly{Weekday: time.Sunday, Hour: 18, Minute: 30}

	at := func(y int, m time.Month, d, h, mi int) time.Time { return time.Date(y, m, d, h, mi, 0, 0, seoul) }

	for _, tc := range []struct {
		name     string
		schedule Weekly
		now      time.Time
		key      string
		due      bool
	}{
		// 2026-12-07 is a Monday in ISO week 50.
		{"before the time", monday9, at(2026, 12, 7, 8, 59), "2026-W50", false},
		{"at the time", monday9, at(2026, 12, 7, 9, 0), "2026-W50", true},
		{"later in the week", monday9, at(2026, 12, 11, 15, 0), "2026-W50", true},
		{"last moment of the week", monday9, at(2026, 12, 13, 23, 59), "2026-W50", true},
		{"next week starts over", monday9, at(2026, 12, 14, 8, 0), "2026-W51", false},
		{"sunday is the last day", sunday18, at(2026, 12, 13, 18, 29), "2026-W50", false},
		{"sunday after the time", sunday18, at(2026, 12, 13, 18, 30), "2026-W50", true},
		{"monday before a sunday time", sunday18, at(2026, 12, 7, 23, 0), "2026-W50", false},
		// 2026 has 53 ISO weeks; 2027-01-04 starts 2027-W01.
		{"week 53", monday9, at(2026, 12, 28, 10, 0), "2026-W53", true},
		{"new year in week 53", monday9, at(2027, 1, 1, 10, 0), "2026-W53", true},
		{"first week of the year", monday9, at(2027, 1, 4, 9, 0), "2027-W01", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			key, due := tc.schedule.Due(anyTeam, tc.now)
			require.Equal(t, tc.key, key)
			require.Equal(t, tc.due, due)
		})
	}
}

func TestWeeklyDueFollowsTheTeamTimeZone(t *testing.T) {
	seoul, err := time.LoadLocation("Asia/Seoul")
	require.NoError(t, err)
	newYork, err := time.LoadLocation("America/New_York")
	require.NoError(t, err)
	monday9 := Weekly{Weekday: time.Monday, Hour: 9}

	// Monday 09:00 in Seoul is Sunday 19:00 in New York.
	instant := time.Date(2026, 12, 7, 9, 0, 0, 0, seoul)

	key, due := monday9.Due(anyTeam, instant.In(seoul))
	require.Equal(t, "2026-W50", key)
	require.True(t, due)

	key, due = monday9.Due(anyTeam, instant.In(newYork))
	require.Equal(t, "2026-W49", key)
	require.True(t, due, "New York is still in the previous week, after its Monday")

	key, due = monday9.Due(anyTeam, time.Date(2026, 12, 7, 8, 0, 0, 0, newYork))
	require.Equal(t, "2026-W50", key)
	require.False(t, due)
}

func TestEvenWeeksRunsOnlyInEvenISOWeeks(t *testing.T) {
	seoul, err := time.LoadLocation("Asia/Seoul")
	require.NoError(t, err)
	monday10 := EvenWeeks{Schedule: Weekly{Weekday: time.Monday, Hour: 10, SameDay: true}}
	at := func(y int, m time.Month, d, h, mi int) time.Time { return time.Date(y, m, d, h, mi, 0, 0, seoul) }

	for _, tc := range []struct {
		name string
		now  time.Time
		key  string
		due  bool
	}{
		{"even week, before the time", at(2026, 12, 7, 9, 59), "2026-W50", false},
		{"even week, at the time", at(2026, 12, 7, 10, 0), "2026-W50", true},
		{"even week, last minute of the day", at(2026, 12, 7, 23, 59), "2026-W50", true},
		{"even week, the next day", at(2026, 12, 8, 0, 0), "2026-W50", false},
		{"odd week, at the time", at(2026, 12, 14, 10, 0), "2026-W51", false},
		{"week 52 is even", at(2026, 12, 21, 10, 0), "2026-W52", true},
		{"week 53 is odd", at(2026, 12, 28, 10, 0), "2026-W53", false},
		{"first week of the next year is odd", at(2027, 1, 4, 10, 0), "2027-W01", false},
		{"second week of the next year is even", at(2027, 1, 11, 10, 0), "2027-W02", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			key, due := monday10.Due(anyTeam, tc.now)
			require.Equal(t, tc.key, key)
			require.Equal(t, tc.due, due)
		})
	}
}

func TestEvenWeeksInsideWhenEnabled(t *testing.T) {
	seoul, err := time.LoadLocation("Asia/Seoul")
	require.NoError(t, err)
	enabled := true
	schedule := WhenEnabled{
		Schedule: EvenWeeks{Schedule: Weekly{Weekday: time.Monday, Hour: 10, SameDay: true}},
		Enabled:  func(*sqlstore.TeamRecognitionSettings) bool { return enabled },
	}
	now := time.Date(2026, 12, 7, 10, 0, 0, 0, seoul)

	_, due := schedule.Due(anyTeam, now)
	require.True(t, due)
	enabled = false
	_, due = schedule.Due(anyTeam, now)
	require.False(t, due, "a team that turned it off is not due")
}

func TestDailyDue(t *testing.T) {
	seoul, err := time.LoadLocation("Asia/Seoul")
	require.NoError(t, err)
	nine := Daily{Hour: 9}
	at := func(m time.Month, d, h, mi int) time.Time { return time.Date(2026, m, d, h, mi, 0, 0, seoul) }

	for _, tc := range []struct {
		name string
		now  time.Time
		key  string
		due  bool
	}{
		{"before the time", at(12, 16, 8, 59), "", false},
		{"at the time", at(12, 16, 9, 0), "2026-12-16", true},
		{"last minute of the day", at(12, 16, 23, 59), "2026-12-16", true},
		{"the next day before the time", at(12, 17, 0, 0), "", false},
		{"the next day", at(12, 17, 9, 0), "2026-12-17", true},
		{"a Saturday", at(12, 19, 9, 0), "2026-12-19", true},
		{"the first day of the year", at(1, 1, 9, 30), "2026-01-01", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			key, due := nine.Due(anyTeam, tc.now)
			require.Equal(t, tc.key, key)
			require.Equal(t, tc.due, due)
		})
	}

	half := Daily{Hour: 9, Minute: 30}
	_, due := half.Due(anyTeam, at(12, 16, 9, 29))
	require.False(t, due)
	_, due = half.Due(anyTeam, at(12, 16, 9, 30))
	require.True(t, due)
}

func TestDailyFollowsTheTeamTimeZone(t *testing.T) {
	seoul, err := time.LoadLocation("Asia/Seoul")
	require.NoError(t, err)
	newYork, err := time.LoadLocation("America/New_York")
	require.NoError(t, err)
	nine := Daily{Hour: 9}

	// 09:00 in Seoul on Dec 16 is 19:00 the day before in New York.
	instant := time.Date(2026, 12, 16, 9, 0, 0, 0, seoul)
	key, due := nine.Due(anyTeam, instant.In(seoul))
	require.True(t, due)
	require.Equal(t, "2026-12-16", key)
	key, due = nine.Due(anyTeam, instant.In(newYork))
	require.True(t, due, "19:00 in New York is past its 09:00")
	require.Equal(t, "2026-12-15", key, "the period is the team's own date")
}

func TestDailyInsideWhenEnabled(t *testing.T) {
	seoul, err := time.LoadLocation("Asia/Seoul")
	require.NoError(t, err)
	now := time.Date(2026, 12, 16, 10, 0, 0, 0, seoul)
	off := sqlstore.DefaultWeeklySettings()
	off.CelebrationsEnabled = false
	on := sqlstore.DefaultWeeklySettings()

	s := WhenEnabled{Schedule: Daily{Hour: 9}, Enabled: func(team *sqlstore.TeamRecognitionSettings) bool {
		return weeklySettings(team).CelebrationsEnabled
	}}
	_, due := s.Due(&sqlstore.TeamRecognitionSettings{Weekly: &off}, now)
	require.False(t, due, "a team with celebrations off is not due")
	_, due = s.Due(&sqlstore.TeamRecognitionSettings{Weekly: &on}, now)
	require.True(t, due)
}
