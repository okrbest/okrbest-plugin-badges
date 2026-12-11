package sqlstore

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNotificationMigrationCreatesTables(t *testing.T) {
	s := newTestStore(t)

	insertLog := func(status string) error {
		_, err := s.db.Exec(
			`INSERT INTO rr_notification_log (team_id, user_id, kind, period_key, status, created_at, updated_at)
			 VALUES ('t1', 'u1', 'k1', $1, $2, 1, 1)`, "p-"+status, status)
		return err
	}
	for _, status := range []string{"pending", "sent", "skipped_off", "skipped_cap"} {
		require.NoError(t, insertLog(status), status)
	}
	require.Error(t, insertLog("lost"), "status is one of the listed values")
	require.Error(t, insertLog("sent"), "a period is recorded once per team, user and kind")

	insertRun := func() error {
		_, err := s.db.Exec(
			`INSERT INTO rr_notification_runs (kind, team_id, period_key, finished_at) VALUES ('k1', 't1', 'p1', 1)`)
		return err
	}
	require.NoError(t, insertRun())
	require.Error(t, insertRun(), "a run is finished once per kind, team and period")

	for _, index := range []string{
		"idx_rr_notification_log_user_created",
		"idx_rr_notification_log_created",
		"idx_rr_notification_runs_finished",
	} {
		var exists bool
		require.NoError(t, s.db.Get(&exists, "SELECT to_regclass($1) IS NOT NULL", index))
		require.True(t, exists, index)
	}
}

func TestNotificationMigrationRoundTrip(t *testing.T) {
	s := newTestStore(t)

	down, err := Assets.ReadFile("migrations/000006_notifications.down.sql")
	require.NoError(t, err)
	up, err := Assets.ReadFile("migrations/000006_notifications.up.sql")
	require.NoError(t, err)

	_, err = s.db.Exec(string(down))
	require.NoError(t, err)
	for _, table := range []string{"rr_notification_log", "rr_notification_runs"} {
		var exists bool
		require.NoError(t, s.db.Get(&exists, "SELECT to_regclass($1) IS NOT NULL", table))
		require.False(t, exists, table)
	}

	_, err = s.db.Exec(string(up))
	require.NoError(t, err)
	var exists bool
	require.NoError(t, s.db.Get(&exists, "SELECT to_regclass('rr_notification_log') IS NOT NULL"))
	require.True(t, exists)
}
