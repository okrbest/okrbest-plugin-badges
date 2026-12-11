package main

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

const thanksTeamID = "thanksteamaaaaaaaaaaaaaaaa"

// thanksTeam is a team with a recognition channel and the given weekly settings.
func thanksTeam(w sqlstore.WeeklySettings) *sqlstore.TeamRecognitionSettings {
	channelID := "thankschannelaaaaaaaaaaaaa"
	return &sqlstore.TeamRecognitionSettings{
		TeamID: thanksTeamID, RecognitionChannelID: &channelID, Timezone: "Asia/Seoul", Weekly: &w,
	}
}

func TestThanksTimeStageWindows(t *testing.T) {
	seoul, err := time.LoadLocation("Asia/Seoul")
	require.NoError(t, err)
	// 2026-12-11 is a Friday; the default thanks time is Friday 15:00 to 18:00.
	at := func(d, h, mi int) time.Time { return time.Date(2026, 12, d, h, mi, 0, 0, seoul) }
	team := thanksTeam(sqlstore.DefaultWeeklySettings())

	for _, tc := range []struct {
		name                   string
		now                    time.Time
		start, progress, close bool
	}{
		{"a minute before the start", at(11, 14, 59), false, false, false},
		{"at the start", at(11, 15, 0), true, false, false},
		{"just before two hours", at(11, 16, 59), true, false, false},
		{"two hours in", at(11, 17, 0), true, true, false},
		{"a minute before the end", at(11, 17, 59), true, true, false},
		{"at the end", at(11, 18, 0), false, false, true},
		{"last minute of the day", at(11, 23, 59), false, false, true},
		{"the next day", at(12, 0, 0), false, false, false},
		{"another weekday", at(10, 15, 30), false, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for stage, want := range map[thanksTimeStage]bool{
				thanksTimeStart: tc.start, thanksTimeProgress: tc.progress, thanksTimeClose: tc.close,
			} {
				key, due := thanksTimeSchedule{Stage: stage}.Due(team, tc.now)
				require.Equal(t, "2026-W50", key)
				require.Equal(t, want, due, "stage %d", stage)
			}
		})
	}
}

func TestThanksTimeSkipsProgressForShortSessions(t *testing.T) {
	seoul, err := time.LoadLocation("Asia/Seoul")
	require.NoError(t, err)
	progress := thanksTimeSchedule{Stage: thanksTimeProgress}

	for _, length := range []int{60, 120} {
		w := sqlstore.DefaultWeeklySettings()
		w.ThanksTimeEndMinute = w.ThanksTimeStartMinute + length
		team := thanksTeam(w)
		for m := w.ThanksTimeStartMinute; m < 1440; m++ {
			_, due := progress.Due(team, time.Date(2026, 12, 11, m/60, m%60, 0, 0, seoul))
			require.False(t, due, "a %d-minute session has no progress post (minute %d)", length, m)
		}
	}

	w := sqlstore.DefaultWeeklySettings()
	w.ThanksTimeEndMinute = w.ThanksTimeStartMinute + 121
	_, due := progress.Due(thanksTeam(w), time.Date(2026, 12, 11, 17, 0, 0, 0, seoul))
	require.True(t, due, "121 minutes leaves one minute for it")
}

func TestThanksTimeNeedsTheTeamReady(t *testing.T) {
	seoul, err := time.LoadLocation("Asia/Seoul")
	require.NoError(t, err)
	friday1730 := time.Date(2026, 12, 11, 17, 30, 0, 0, seoul)
	friday1830 := time.Date(2026, 12, 11, 18, 30, 0, 0, seoul)

	off := sqlstore.DefaultWeeklySettings()
	off.ThanksTimeEnabled = false
	noChannel := thanksTeam(sqlstore.DefaultWeeklySettings())
	noChannel.RecognitionChannelID = nil
	empty := ""
	emptyChannel := thanksTeam(sqlstore.DefaultWeeklySettings())
	emptyChannel.RecognitionChannelID = &empty
	unsaved := thanksTeam(sqlstore.DefaultWeeklySettings())
	unsaved.Weekly = nil

	for name, team := range map[string]*sqlstore.TeamRecognitionSettings{
		"turned off": thanksTeam(off), "no channel": noChannel, "empty channel": emptyChannel,
	} {
		for _, stage := range []thanksTimeStage{thanksTimeStart, thanksTimeProgress, thanksTimeClose} {
			_, due := thanksTimeSchedule{Stage: stage}.Due(team, friday1730)
			require.False(t, due, "%s, stage %d", name, stage)
			_, due = thanksTimeSchedule{Stage: stage}.Due(team, friday1830)
			require.False(t, due, "%s, stage %d", name, stage)
		}
	}

	_, due := thanksTimeSchedule{Stage: thanksTimeClose}.Due(unsaved, friday1830)
	require.True(t, due, "settings without weekly values use the defaults")
}
