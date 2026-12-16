package sqlstore

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCelebrationSettingsDefaults(t *testing.T) {
	s := newTestStore(t)

	d := DefaultWeeklySettings()
	require.True(t, d.CelebrationsEnabled)
	require.Equal(t, AnniversaryYearsDefault, d.AnniversaryYears)

	got, err := s.GetTeamRecognitionSettings("team1")
	require.NoError(t, err)
	require.True(t, got.Weekly.CelebrationsEnabled, "a team with no saved settings has celebrations on")
	require.Equal(t, AnniversaryYearsDefault, got.Weekly.AnniversaryYears)

	// A row saved without weekly settings takes the column defaults.
	require.NoError(t, s.SaveTeamRecognitionSettings(&TeamRecognitionSettings{TeamID: "team1", Timezone: "UTC", UpdatedBy: "u1", UpdatedAt: 1}))
	got, err = s.GetTeamRecognitionSettings("team1")
	require.NoError(t, err)
	require.True(t, got.Weekly.CelebrationsEnabled)
	require.Equal(t, AnniversaryYearsDefault, got.Weekly.AnniversaryYears)
}

func TestCelebrationSettingsSaveAndKeep(t *testing.T) {
	s := newTestStore(t)
	weekly := DefaultWeeklySettings()
	weekly.CelebrationsEnabled = false
	weekly.AnniversaryYears = AnniversaryYearsEvery
	require.NoError(t, s.SaveTeamRecognitionSettings(&TeamRecognitionSettings{TeamID: "team1", Timezone: "UTC", UpdatedBy: "u1", UpdatedAt: 1, Weekly: &weekly}))

	got, err := s.GetTeamRecognitionSettings("team1")
	require.NoError(t, err)
	require.False(t, got.Weekly.CelebrationsEnabled)
	require.Equal(t, AnniversaryYearsEvery, got.Weekly.AnniversaryYears)
	require.True(t, got.Weekly.LeaderNudgeEnabled, "the other weekly settings stay as saved")

	// A save without weekly settings keeps the celebration settings, on both save paths.
	require.NoError(t, s.SaveTeamRecognitionSettings(&TeamRecognitionSettings{TeamID: "team1", Timezone: "UTC", UpdatedBy: "u2", UpdatedAt: 2}))
	require.NoError(t, s.SaveTeamRecognitionSettingsWithLeaders(&TeamRecognitionSettings{TeamID: "team1", Timezone: "UTC", UpdatedBy: "u3", UpdatedAt: 3}, nil))
	got, err = s.GetTeamRecognitionSettings("team1")
	require.NoError(t, err)
	require.False(t, got.Weekly.CelebrationsEnabled)
	require.Equal(t, AnniversaryYearsEvery, got.Weekly.AnniversaryYears)

	weekly.CelebrationsEnabled = true
	require.NoError(t, s.SaveTeamRecognitionSettingsWithLeaders(&TeamRecognitionSettings{TeamID: "team1", Timezone: "UTC", UpdatedBy: "u4", UpdatedAt: 4, Weekly: &weekly}, nil))
	got, err = s.GetTeamRecognitionSettings("team1")
	require.NoError(t, err)
	require.True(t, got.Weekly.CelebrationsEnabled, "the save with leader duties writes the celebration settings too")
}

func TestCelebrationSettingsChecks(t *testing.T) {
	s := newTestStore(t)
	require.NoError(t, s.SaveTeamRecognitionSettings(&TeamRecognitionSettings{TeamID: "team1", Timezone: "UTC", UpdatedBy: "u1", UpdatedAt: 1}))

	for name, set := range map[string]string{
		"unknown anniversary years": "anniversary_years = 'monthly'",
		"no anniversary years":      "anniversary_years = NULL",
		"no celebrations flag":      "celebrations_enabled = NULL",
	} {
		_, err := s.db.Exec("UPDATE rr_team_settings SET " + set + " WHERE team_id = 'team1'")
		require.Error(t, err, name)
	}
}

func TestCelebrationsMigrationRoundTrip(t *testing.T) {
	s := newTestStore(t)

	down, err := Assets.ReadFile("migrations/000009_celebrations.down.sql")
	require.NoError(t, err)
	up, err := Assets.ReadFile("migrations/000009_celebrations.up.sql")
	require.NoError(t, err)

	count := func() (tables, columns int) {
		require.NoError(t, s.db.Get(&tables,
			`SELECT count(*) FROM information_schema.tables
			 WHERE table_schema = current_schema()
			   AND table_name IN ('rr_celebration_profiles', 'rr_celebration_managers', 'rr_celebration_posts')`))
		require.NoError(t, s.db.Get(&columns,
			`SELECT count(*) FROM information_schema.columns
			 WHERE table_schema = current_schema() AND table_name = 'rr_team_settings'
			   AND column_name IN ('celebrations_enabled', 'anniversary_years')`))
		return tables, columns
	}
	tables, columns := count()
	require.Equal(t, 3, tables)
	require.Equal(t, 2, columns)

	_, err = s.db.Exec(string(down))
	require.NoError(t, err)
	tables, columns = count()
	require.Zero(t, tables)
	require.Zero(t, columns)

	_, err = s.db.Exec(string(up))
	require.NoError(t, err)
	tables, columns = count()
	require.Equal(t, 3, tables)
	require.Equal(t, 2, columns)
}
