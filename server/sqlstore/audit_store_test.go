package sqlstore

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAuditMigrationRoundTrip(t *testing.T) {
	s := newTestStore(t)

	// A 017 ledger line and a 018 redemption line written before the migration stay as they were.
	_, err := s.db.Exec(`INSERT INTO rr_point_ledger (id, team_id, user_id, kind, delta, idempotency_key, created_at)
		VALUES ('l1', 'team1', 'u1', 'recognition', 10, 'recognition:r1:u1', 1),
		       ('l2', 'team1', 'u1', 'redemption', -5, 'redemption:d1:u1', 2)`)
	require.NoError(t, err)

	down, err := Assets.ReadFile("migrations/000012_audit.down.sql")
	require.NoError(t, err)
	up, err := Assets.ReadFile("migrations/000012_audit.up.sql")
	require.NoError(t, err)

	count := func(query string) int {
		var n int
		require.NoError(t, s.db.Get(&n, query))
		return n
	}
	auditTable := func() int {
		return count(`SELECT count(*) FROM information_schema.tables
			WHERE table_schema = current_schema() AND table_name = 'rr_audit_log'`)
	}
	ledgerKind := func(id, kind string) error {
		_, err := s.db.Exec(`INSERT INTO rr_point_ledger (id, team_id, user_id, kind, delta, idempotency_key, created_at)
			VALUES ($1, 'team1', 'u1', $2, 5, $1, 1)`, id, kind)
		return err
	}

	require.Equal(t, 1, auditTable())
	require.NoError(t, ledgerKind("l3", "adjustment"))
	require.Error(t, ledgerKind("l4", "gift"), "only the five kinds are allowed")

	_, err = s.db.Exec(string(down))
	require.NoError(t, err)
	require.Equal(t, 0, auditTable())
	require.Equal(t, 2, count(`SELECT count(*) FROM rr_point_ledger WHERE id IN ('l1', 'l2')`), "017 and 018 lines survive down")
	require.Equal(t, 0, count(`SELECT count(*) FROM rr_point_ledger WHERE kind = 'adjustment'`))
	require.Error(t, ledgerKind("l5", "adjustment"), "down restores the 018 kinds")
	require.NoError(t, ledgerKind("l6", "redemption_refund"))

	_, err = s.db.Exec(string(up))
	require.NoError(t, err)
	require.Equal(t, 1, auditTable())
	require.Equal(t, 2, count(`SELECT count(*) FROM rr_point_ledger WHERE id IN ('l1', 'l2')`))
	require.NoError(t, ledgerKind("l7", "adjustment"))
}

func TestAuditTableRules(t *testing.T) {
	s := newTestStore(t)
	line := func(id, category, action string, requestKey any) error {
		_, err := s.db.Exec(`INSERT INTO rr_audit_log (id, team_id, actor_id, subject_id, category, action,
				entity_type, entity_id, detail, request_key, created_at)
			VALUES ($1, 'team1', 'a1', NULL, $2, $3, 'adjustment', $1, '{}', $4, 1)`, id, category, action, requestKey)
		return err
	}

	require.NoError(t, line("x1", "adjustment", "points_adjusted", "key-1"))
	require.Error(t, line("x2", "adjustment", "points_adjusted", "key-1"), "a request key is used once per team and actor")
	require.NoError(t, line("x3", "adjustment", "points_adjusted", nil))
	require.NoError(t, line("x4", "adjustment", "points_adjusted", nil), "lines without a request key never collide")
	require.Error(t, line("x5", "badges", "points_adjusted", nil), "unknown category")
	require.Error(t, line("x6", "settings", "settings_deleted", nil), "unknown action")

	for i, action := range []string{
		"points_settings_changed", "reward_manager_added", "reward_manager_removed",
	} {
		require.NoError(t, line("s"+string(rune('a'+i)), "settings", action, nil), action)
	}
	for i, action := range []string{
		"reward_created", "reward_updated", "reward_hidden", "reward_shown", "reward_image_set", "reward_image_removed",
	} {
		require.NoError(t, line("w"+string(rune('a'+i)), "reward", action, nil), action)
	}
	for i, action := range []string{
		"redemption_requested", "redemption_approved", "redemption_rejected", "redemption_fulfilled", "redemption_cancelled",
	} {
		require.NoError(t, line("d"+string(rune('a'+i)), "redemption", action, nil), action)
	}
	require.NoError(t, line("r1", "recognition", "recognition_hidden", nil))

	var detail string
	require.NoError(t, s.db.Get(&detail, `SELECT detail::text FROM rr_audit_log WHERE id = 'x1'`))
	require.Equal(t, "{}", detail)
}
