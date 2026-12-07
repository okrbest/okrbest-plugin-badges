package sqlstore

import (
	"testing"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/stretchr/testify/require"
)

func insertRawValue(s *SQLStore, teamID, name string, order int) error {
	_, err := s.db.Exec(
		`INSERT INTO rr_values (id, team_id, name, sort_order, created_by, created_at, updated_by, updated_at)
		 VALUES ($1, $2, $3, $4, 'u', 1, 'u', 1)`,
		model.NewId(), teamID, name, order,
	)
	return err
}

func TestRecognitionMigrationCreatesTables(t *testing.T) {
	s := newTestStore(t)

	for _, table := range []string{"rr_team_settings", "rr_values"} {
		var n int
		require.NoError(t, s.db.Get(&n, "SELECT COUNT(*) FROM "+table), table)
	}

	teamID := model.NewId()
	require.NoError(t, insertRawValue(s, teamID, "Ownership", 0))
	require.Error(t, insertRawValue(s, teamID, " ownership ", 1), "names differing only in case and outer spaces must collide")
	require.NoError(t, insertRawValue(s, model.NewId(), "Ownership", 0), "another team may use the same name")
}

func TestRecognitionMigrationDownAndUp(t *testing.T) {
	s := newTestStore(t)

	down, err := Assets.ReadFile("migrations/000002_recognition_foundation.down.sql")
	require.NoError(t, err)
	up, err := Assets.ReadFile("migrations/000002_recognition_foundation.up.sql")
	require.NoError(t, err)

	_, err = s.db.Exec(string(down))
	require.NoError(t, err)
	var exists bool
	require.NoError(t, s.db.Get(&exists, "SELECT to_regclass('rr_values') IS NOT NULL"))
	require.False(t, exists)

	_, err = s.db.Exec(string(up))
	require.NoError(t, err)
	require.NoError(t, s.db.Get(&exists, "SELECT to_regclass('rr_values') IS NOT NULL"))
	require.True(t, exists)
}

func TestTeamSettingsDefaultsWhenUnset(t *testing.T) {
	s := newTestStore(t)

	got, err := s.GetTeamRecognitionSettings("team1")
	require.NoError(t, err)
	require.Equal(t, &TeamRecognitionSettings{TeamID: "team1", Timezone: DefaultRecognitionTimezone}, got)
	require.Equal(t, "Asia/Seoul", DefaultRecognitionTimezone)
}

func TestTeamSettingsSaveAndUpdate(t *testing.T) {
	s := newTestStore(t)
	channelID := model.NewId()

	require.NoError(t, s.SaveTeamRecognitionSettings(&TeamRecognitionSettings{
		TeamID: "team1", RecognitionChannelID: &channelID, Timezone: "Europe/Berlin", UpdatedBy: "u1", UpdatedAt: 100,
	}))
	got, err := s.GetTeamRecognitionSettings("team1")
	require.NoError(t, err)
	require.Equal(t, &TeamRecognitionSettings{
		TeamID: "team1", RecognitionChannelID: &channelID, Timezone: "Europe/Berlin", UpdatedBy: "u1", UpdatedAt: 100,
	}, got)

	// Saving again replaces both fields; a nil channel clears it.
	require.NoError(t, s.SaveTeamRecognitionSettings(&TeamRecognitionSettings{
		TeamID: "team1", Timezone: "UTC", UpdatedBy: "u2", UpdatedAt: 200,
	}))
	got, err = s.GetTeamRecognitionSettings("team1")
	require.NoError(t, err)
	require.Equal(t, &TeamRecognitionSettings{TeamID: "team1", Timezone: "UTC", UpdatedBy: "u2", UpdatedAt: 200}, got)

	other, err := s.GetTeamRecognitionSettings("team2")
	require.NoError(t, err)
	require.Equal(t, DefaultRecognitionTimezone, other.Timezone, "settings are per team")
}
