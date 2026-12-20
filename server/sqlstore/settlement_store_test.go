package sqlstore

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// auditActions012 are the actions 000012 allows; 000013 must keep them all.
var auditActions012 = []string{
	"points_adjusted",
	"points_settings_changed", "reward_manager_added", "reward_manager_removed",
	"reward_created", "reward_updated", "reward_hidden", "reward_shown", "reward_image_set", "reward_image_removed",
	"redemption_requested", "redemption_approved", "redemption_rejected", "redemption_fulfilled", "redemption_cancelled", //nolint:misspell // value in migration 000012
	"recognition_hidden",
}

func TestSettlementMigrationRoundTrip(t *testing.T) {
	s := newTestStore(t)
	down, err := Assets.ReadFile("migrations/000013_settlement.down.sql")
	require.NoError(t, err)
	up, err := Assets.ReadFile("migrations/000013_settlement.up.sql")
	require.NoError(t, err)

	count := func(query string) int {
		var n int
		require.NoError(t, s.db.Get(&n, query))
		return n
	}
	objects := func() []int {
		return []int{
			count(`SELECT count(*) FROM information_schema.tables
				WHERE table_schema = current_schema() AND table_name = 'rr_settlement_managers'`),
			count(`SELECT count(*) FROM information_schema.columns WHERE table_schema = current_schema()
				AND table_name = 'rr_redemptions' AND column_name IN ('fulfilled_krw_value', 'krw_recorded')`),
			count(`SELECT count(*) FROM pg_indexes
				WHERE schemaname = current_schema() AND indexname = 'idx_rr_redemptions_team_fulfilled'`),
			count(`SELECT count(*) FROM information_schema.table_constraints WHERE table_schema = current_schema()
				AND constraint_name IN ('rr_redemptions_krw_check', 'rr_audit_log_action_check')`),
		}
	}
	audit := func(id, action string) error {
		_, err := s.db.Exec(`INSERT INTO rr_audit_log (id, team_id, category, action, entity_type, entity_id, created_at)
			VALUES ($1, 'team1', 'settings', $2, 'x', 'x', 1)`, id, action)
		return err
	}
	require.Equal(t, []int{1, 2, 1, 2}, objects())

	_, err = s.db.Exec(string(down))
	require.NoError(t, err)
	require.Equal(t, []int{0, 0, 0, 1}, objects())
	require.Error(t, audit("a0", "settlement_manager_added"), "down restores the actions of 000012")

	// A delivery from before 020, and an audit line.
	_, err = s.db.Exec(`INSERT INTO rr_redemptions (id, team_id, user_id, reward_id, reward_name, price, status,
			request_key, requested_at, fulfilled_by, fulfilled_at)
		VALUES ('d1', 'team1', 'u1', 'w1', 'Coffee', 40, 'fulfilled', 'k1', 1, 'm1', 2)`)
	require.NoError(t, err)
	require.NoError(t, audit("a1", "reward_manager_added"))

	_, err = s.db.Exec(string(up))
	require.NoError(t, err)
	require.Equal(t, []int{1, 2, 1, 2}, objects())
	require.Equal(t, 1, count(`SELECT count(*) FROM rr_redemptions
		WHERE id = 'd1' AND NOT krw_recorded AND fulfilled_krw_value IS NULL`), "an old delivery stays not recorded")

	require.NoError(t, audit("a2", "settlement_manager_added"))
	require.NoError(t, audit("a3", "settlement_manager_removed"))
	require.Error(t, audit("a4", "settlement_manager_renamed"), "unknown action")
	for i, action := range auditActions012 {
		require.NoError(t, audit("o"+string(rune('a'+i)), action), action)
	}

	_, err = s.db.Exec(string(down))
	require.NoError(t, err, "down works with lines of the new actions")
	require.Equal(t, len(auditActions012)+1, count(`SELECT count(*) FROM rr_audit_log`))
	_, err = s.db.Exec(string(up))
	require.NoError(t, err)
}

func TestSettlementTableRules(t *testing.T) {
	s := newTestStore(t)

	manager := func(team, user string) error {
		_, err := s.db.Exec(`INSERT INTO rr_settlement_managers (team_id, user_id) VALUES ($1, $2)`, team, user)
		return err
	}
	require.NoError(t, manager("team1", "u1"))
	require.Error(t, manager("team1", "u1"), "named once per team")
	require.NoError(t, manager("team2", "u1"))

	row := func(id string, value any, recorded bool) error {
		_, err := s.db.Exec(`INSERT INTO rr_redemptions (id, team_id, user_id, reward_id, reward_name, price, status,
				request_key, requested_at, fulfilled_krw_value, krw_recorded)
			VALUES ($1, 'team1', 'u1', 'w1', 'Coffee', 40, 'fulfilled', $1, 1, $2, $3)`, id, value, recorded)
		return err
	}
	require.NoError(t, row("r1", nil, false))
	require.NoError(t, row("r2", nil, true))
	require.NoError(t, row("r3", 1, true))
	require.NoError(t, row("r4", 1000000, true))
	require.Error(t, row("r5", 100, false), "a value is always recorded")
	require.Error(t, row("r6", 0, true))
	require.Error(t, row("r7", 1000001, true))
}
