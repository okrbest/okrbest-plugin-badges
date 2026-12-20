package sqlstore

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

// Tests for settling the points of people who left (specs/022-departed-points).

func TestDepartedMigrationRoundTrip(t *testing.T) {
	s := newTestStore(t)
	down, err := Assets.ReadFile("migrations/000015_departed_settlements.down.sql")
	require.NoError(t, err)
	up, err := Assets.ReadFile("migrations/000015_departed_settlements.up.sql")
	require.NoError(t, err)
	table := func() (n int) {
		require.NoError(t, s.db.Get(&n, `SELECT count(*) FROM information_schema.tables
			WHERE table_schema = current_schema() AND table_name = 'rr_departed_settlements'`))
		return n
	}
	audit := func(id, category, action string) error {
		_, err := s.db.Exec(`INSERT INTO rr_audit_log (id, team_id, category, action, entity_type, entity_id, created_at)
			VALUES ($1, 'team1', $2, $3, 'x', 'x', 1)`, id, category, action)
		return err
	}
	line := func(id, kind string) error {
		_, err := s.db.Exec(`INSERT INTO rr_point_ledger (id, team_id, user_id, kind, delta, idempotency_key, created_at)
			VALUES ($1, 'team1', 'someone', $2, 1, $1, 1)`, id, kind)
		return err
	}
	settle := func() {
		tx, err := s.db.Beginx()
		require.NoError(t, err)
		require.NoError(t, addPointLine(tx, "t1", "u1", PointKindDepartedSettlement, -70, pointRefDepartedSettlement, "s1", "admin", "", 5))
		require.NoError(t, tx.Commit())
	}
	require.Equal(t, 1, table())
	require.True(t, IsAuditCategory(AuditCategoryDeparture))
	require.NoError(t, audit("n1", AuditCategoryDeparture, AuditActionDepartedSettled))
	require.Error(t, audit("n2", "departures", AuditActionDepartedSettled), "unknown category")
	require.Error(t, audit("n3", AuditCategoryDeparture, "departed_unsettled"), "unknown action")
	require.Error(t, line("k0", "departed"), "unknown kind")
	givePoints(t, s, "t1", "u1", 100, minutesAgo(60))
	settle()
	require.Equal(t, 30, balanceOf(t, s, "t1", "u1"))

	_, err = s.db.Exec(string(down))
	require.NoError(t, err, "down works with settlements")
	require.Equal(t, 0, table())
	require.Equal(t, 100, balanceOf(t, s, "t1", "u1"), "the balance goes back with the ledger line")
	off, err := s.PointMismatches("t1")
	require.NoError(t, err)
	require.Empty(t, off)
	require.Error(t, audit("n4", AuditCategoryDeparture, "points_adjusted"))
	require.Error(t, audit("n5", "settings", AuditActionDepartedSettled))
	require.Error(t, line("k1", PointKindDepartedSettlement))

	actions := append([]string{"settlement_manager_added", "settlement_manager_removed", "mutual_reviewed"}, auditActions012...)
	kinds := []string{PointKindRecognition, PointKindRecognitionCancel, PointKindRedemption, PointKindRedemptionRefund, PointKindAdjustment}
	categories := []string{"adjustment", "settings", "reward", "redemption", "recognition", "review"}
	older := func(prefix string) {
		for i, action := range actions {
			require.NoError(t, audit(fmt.Sprintf("%sa%d", prefix, i), "settings", action), action)
		}
		for i, category := range categories {
			require.NoError(t, audit(fmt.Sprintf("%sc%d", prefix, i), category, "points_adjusted"), category)
		}
		for i, kind := range kinds {
			require.NoError(t, line(fmt.Sprintf("%sk%d", prefix, i), kind), kind)
		}
	}
	older("d")
	_, err = s.db.Exec(string(up))
	require.NoError(t, err)
	require.Equal(t, 1, table())
	older("u")
	settle()
	require.Equal(t, 30, balanceOf(t, s, "t1", "u1"))
}

func TestDepartedTableRules(t *testing.T) {
	s := newTestStore(t)
	n := 0
	add := func(outcome string, points int, won any, actor string) error {
		n++
		_, err := s.db.Exec(`INSERT INTO rr_departed_settlements (id, team_id, user_id, outcome, points, krw_value, actor_id, created_at)
			VALUES ($1, 't1', 'u1', $2, $3, $4, $5, 1)`, fmt.Sprintf("s%d", n), outcome, points, won, actor)
		return err
	}
	require.NoError(t, add("paid", 1, 1, "admin"))
	require.NoError(t, add("paid", 1, 1000000, "admin"))
	require.NoError(t, add("none", 1, nil, "admin"))
	require.Error(t, add("kept", 1, nil, "admin"), "unknown outcome")
	require.Error(t, add("paid", 0, nil, "admin"))
	require.Error(t, add("paid", 1, 0, "admin"))
	require.Error(t, add("paid", 1, 1000001, "admin"))
	require.Error(t, add("paid", 1, nil, "u1"), "no one settles their own points")
}
