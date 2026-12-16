package sqlstore

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestWeeklySettingsDefaults(t *testing.T) {
	s := newTestStore(t)

	want := WeeklySettings{
		ThanksTimeEnabled: true, ThanksTimeWeekday: 5, ThanksTimeStartMinute: 900, ThanksTimeEndMinute: 1080,
		WeeklySummaryEnabled: true, LeaderNudgeEnabled: true,
		CelebrationsEnabled: true, AnniversaryYears: AnniversaryYearsDefault,
	}
	require.Equal(t, want, DefaultWeeklySettings())

	got, err := s.GetTeamRecognitionSettings("team1")
	require.NoError(t, err)
	require.Equal(t, &want, got.Weekly, "a team with no saved settings gets the defaults")

	// A row saved without weekly settings takes the column defaults.
	require.NoError(t, s.SaveTeamRecognitionSettings(&TeamRecognitionSettings{TeamID: "team1", Timezone: "UTC", UpdatedBy: "u1", UpdatedAt: 1}))
	got, err = s.GetTeamRecognitionSettings("team1")
	require.NoError(t, err)
	require.Equal(t, &want, got.Weekly)
}

func TestWeeklySettingsSaveAndKeep(t *testing.T) {
	s := newTestStore(t)
	custom := WeeklySettings{
		ThanksTimeEnabled: false, ThanksTimeWeekday: 4, ThanksTimeStartMinute: 960, ThanksTimeEndMinute: 1050,
		WeeklySummaryEnabled: false, LeaderNudgeEnabled: false,
		CelebrationsEnabled: true, AnniversaryYears: AnniversaryYearsDefault,
	}

	require.NoError(t, s.SaveTeamRecognitionSettings(&TeamRecognitionSettings{
		TeamID: "team1", Timezone: "UTC", UpdatedBy: "u1", UpdatedAt: 1, Weekly: &custom,
	}))
	got, err := s.GetTeamRecognitionSettings("team1")
	require.NoError(t, err)
	require.Equal(t, &custom, got.Weekly)

	// Saving without weekly settings keeps the saved ones (FR-014).
	require.NoError(t, s.SaveTeamRecognitionSettings(&TeamRecognitionSettings{TeamID: "team1", Timezone: "Asia/Seoul", UpdatedBy: "u2", UpdatedAt: 2}))
	got, err = s.GetTeamRecognitionSettings("team1")
	require.NoError(t, err)
	require.Equal(t, "Asia/Seoul", got.Timezone)
	require.Equal(t, &custom, got.Weekly)

	// The save with leader duties follows the same rule.
	require.NoError(t, s.SaveTeamRecognitionSettingsWithLeaders(&TeamRecognitionSettings{TeamID: "team1", Timezone: "UTC", UpdatedBy: "u3", UpdatedAt: 3}, nil))
	got, err = s.GetTeamRecognitionSettings("team1")
	require.NoError(t, err)
	require.Equal(t, &custom, got.Weekly)

	changed := DefaultWeeklySettings()
	changed.ThanksTimeWeekday = 1
	require.NoError(t, s.SaveTeamRecognitionSettingsWithLeaders(&TeamRecognitionSettings{TeamID: "team1", Timezone: "UTC", UpdatedBy: "u4", UpdatedAt: 4, Weekly: &changed}, nil))
	got, err = s.GetTeamRecognitionSettings("team1")
	require.NoError(t, err)
	require.Equal(t, &changed, got.Weekly)

	other, err := s.GetTeamRecognitionSettings("team2")
	require.NoError(t, err)
	require.Equal(t, DefaultWeeklySettings(), *other.Weekly, "settings are per team")
}

func TestWeeklySettingsChecks(t *testing.T) {
	s := newTestStore(t)
	require.NoError(t, s.SaveTeamRecognitionSettings(&TeamRecognitionSettings{TeamID: "team1", Timezone: "UTC", UpdatedBy: "u1", UpdatedAt: 1}))

	for name, set := range map[string]string{
		"weekday below 0":        "thanks_time_weekday = -1",
		"weekday above 6":        "thanks_time_weekday = 7",
		"start below 0":          "thanks_time_start_minute = -1",
		"end past the day":       "thanks_time_end_minute = 1440",
		"end equal to the start": "thanks_time_start_minute = 900, thanks_time_end_minute = 900",
		"end before the start":   "thanks_time_start_minute = 1000, thanks_time_end_minute = 900",
		"start past the day":     "thanks_time_start_minute = 1440, thanks_time_end_minute = 1439",
		"no enabled flag":        "thanks_time_enabled = NULL",
		"no weekly summary flag": "weekly_summary_enabled = NULL",
		"no leader nudge flag":   "leader_nudge_enabled = NULL",
	} {
		_, err := s.db.Exec("UPDATE rr_team_settings SET " + set + " WHERE team_id = 'team1'")
		require.Error(t, err, name)
	}

	_, err := s.db.Exec("UPDATE rr_team_settings SET thanks_time_weekday = 0, thanks_time_start_minute = 0, thanks_time_end_minute = 1439 WHERE team_id = 'team1'")
	require.NoError(t, err, "the whole day and Sunday are allowed")
}

func TestWeeklySettingsMigrationRoundTrip(t *testing.T) {
	s := newTestStore(t)

	down, err := Assets.ReadFile("migrations/000007_weekly_thanks.down.sql")
	require.NoError(t, err)
	up, err := Assets.ReadFile("migrations/000007_weekly_thanks.up.sql")
	require.NoError(t, err)

	columnCount := func() int {
		var n int
		require.NoError(t, s.db.Get(&n,
			`SELECT count(*) FROM information_schema.columns
			 WHERE table_schema = current_schema() AND table_name = 'rr_team_settings'
			   AND column_name IN ('thanks_time_enabled', 'thanks_time_weekday', 'thanks_time_start_minute',
			                       'thanks_time_end_minute', 'weekly_summary_enabled')`))
		return n
	}
	require.Equal(t, 5, columnCount())

	_, err = s.db.Exec(string(down))
	require.NoError(t, err)
	require.Equal(t, 0, columnCount())

	_, err = s.db.Exec(string(up))
	require.NoError(t, err)
	require.Equal(t, 5, columnCount())
}

func TestLeaderNudgeSettingSavedAlone(t *testing.T) {
	s := newTestStore(t)
	weekly := DefaultWeeklySettings()
	weekly.LeaderNudgeEnabled = false
	require.NoError(t, s.SaveTeamRecognitionSettings(&TeamRecognitionSettings{TeamID: "team1", Timezone: "UTC", UpdatedBy: "u1", UpdatedAt: 1, Weekly: &weekly}))

	got, err := s.GetTeamRecognitionSettings("team1")
	require.NoError(t, err)
	require.False(t, got.Weekly.LeaderNudgeEnabled)
	require.True(t, got.Weekly.WeeklySummaryEnabled, "turning the leader nudge off leaves the other weekly settings alone")

	weekly.LeaderNudgeEnabled = true
	require.NoError(t, s.SaveTeamRecognitionSettingsWithLeaders(&TeamRecognitionSettings{TeamID: "team1", Timezone: "UTC", UpdatedBy: "u2", UpdatedAt: 2, Weekly: &weekly}, nil))
	got, err = s.GetTeamRecognitionSettings("team1")
	require.NoError(t, err)
	require.True(t, got.Weekly.LeaderNudgeEnabled, "the save with leader duties writes the leader nudge too")
}

func TestLeaderNudgeMigrationRoundTrip(t *testing.T) {
	s := newTestStore(t)

	down, err := Assets.ReadFile("migrations/000008_leader_nudge.down.sql")
	require.NoError(t, err)
	up, err := Assets.ReadFile("migrations/000008_leader_nudge.up.sql")
	require.NoError(t, err)

	hasColumn := func() bool {
		var n int
		require.NoError(t, s.db.Get(&n,
			`SELECT count(*) FROM information_schema.columns
			 WHERE table_schema = current_schema() AND table_name = 'rr_team_settings'
			   AND column_name = 'leader_nudge_enabled'`))
		return n == 1
	}
	require.True(t, hasColumn())

	_, err = s.db.Exec(string(down))
	require.NoError(t, err)
	require.False(t, hasColumn())

	_, err = s.db.Exec(string(up))
	require.NoError(t, err)
	require.True(t, hasColumn())
}
