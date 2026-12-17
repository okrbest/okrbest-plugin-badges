package sqlstore

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPointsMigrationRoundTrip(t *testing.T) {
	s := newTestStore(t)

	// A recognition stored before the migration keeps working and gets no points.
	_, err := s.db.Exec(`INSERT INTO rr_recognitions (id, team_id, sender_id, message, visibility, created_at)
		VALUES ('r1', 'team1', 'sender', 'thanks a lot', 'public', 1)`)
	require.NoError(t, err)
	_, err = s.db.Exec(`INSERT INTO rr_recognition_recipients (recognition_id, user_id) VALUES ('r1', 'u1')`)
	require.NoError(t, err)

	down, err := Assets.ReadFile("migrations/000010_points.down.sql")
	require.NoError(t, err)
	up, err := Assets.ReadFile("migrations/000010_points.up.sql")
	require.NoError(t, err)

	count := func(query string) int {
		var n int
		require.NoError(t, s.db.Get(&n, query))
		return n
	}
	columns := func() int {
		return count(`SELECT count(*) FROM information_schema.columns
			WHERE table_schema = current_schema()
			  AND ((table_name = 'rr_team_settings' AND column_name IN
			        ('points_enabled', 'points_monthly_allowance', 'points_per_recipient_max', 'points_krw_value', 'points_show_on_card'))
			    OR (table_name = 'rr_recognition_recipients' AND column_name = 'points'))`)
	}
	tables := func() int {
		return count(`SELECT count(*) FROM information_schema.tables
			WHERE table_schema = current_schema() AND table_name IN ('rr_point_ledger', 'rr_point_balances')`)
	}

	require.Equal(t, 6, columns())
	require.Equal(t, 2, tables())
	require.Equal(t, 0, count(`SELECT points FROM rr_recognition_recipients WHERE recognition_id = 'r1'`))

	_, err = s.db.Exec(string(down))
	require.NoError(t, err)
	require.Equal(t, 0, columns())
	require.Equal(t, 0, tables())

	_, err = s.db.Exec(string(up))
	require.NoError(t, err)
	require.Equal(t, 6, columns())
	require.Equal(t, 2, tables())
}

func TestPointLedgerRules(t *testing.T) {
	s := newTestStore(t)
	insert := func(id, key string, delta int) error {
		_, err := s.db.Exec(`INSERT INTO rr_point_ledger (id, team_id, user_id, kind, delta, idempotency_key, created_at)
			VALUES ($1, 'team1', 'u1', 'recognition', $2, $3, 1)`, id, delta, key)
		return err
	}

	require.NoError(t, insert("l1", "recognition:r1:u1", 10))
	require.Error(t, insert("l2", "recognition:r1:u1", 10), "an idempotency key is used once")
	require.Error(t, insert("l3", "recognition:r2:u1", 0), "a ledger line always changes the balance")

	_, err := s.db.Exec(`INSERT INTO rr_point_ledger (id, team_id, user_id, kind, delta, idempotency_key, created_at)
		VALUES ('l4', 'team1', 'u1', 'gift', 5, 'gift:1', 1)`)
	require.Error(t, err, "017 knows only the recognition kinds")
}
