package sqlstore

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestRewardsMigrationRoundTrip(t *testing.T) {
	s := newTestStore(t)

	// A 017 ledger line written before the migration stays as it was.
	_, err := s.db.Exec(`INSERT INTO rr_point_ledger (id, team_id, user_id, kind, delta, idempotency_key, created_at)
		VALUES ('l1', 'team1', 'u1', 'recognition', 10, 'recognition:r1:u1', 1)`)
	require.NoError(t, err)

	down, err := Assets.ReadFile("migrations/000011_rewards.down.sql")
	require.NoError(t, err)
	up, err := Assets.ReadFile("migrations/000011_rewards.up.sql")
	require.NoError(t, err)

	count := func(query string) int {
		var n int
		require.NoError(t, s.db.Get(&n, query))
		return n
	}
	tables := func() int {
		return count(`SELECT count(*) FROM information_schema.tables
			WHERE table_schema = current_schema()
			  AND table_name IN ('rr_reward_managers', 'rr_rewards', 'rr_reward_images', 'rr_redemptions')`)
	}
	ledgerKind := func(id, kind string) error {
		_, err := s.db.Exec(`INSERT INTO rr_point_ledger (id, team_id, user_id, kind, delta, idempotency_key, created_at)
			VALUES ($1, 'team1', 'u1', $2, -5, $1, 1)`, id, kind)
		return err
	}

	require.Equal(t, 4, tables())
	require.NoError(t, ledgerKind("l2", "redemption"))
	require.NoError(t, ledgerKind("l3", "redemption_refund"))
	require.Error(t, ledgerKind("l4", "gift"), "only the four kinds are allowed")

	_, err = s.db.Exec(string(down))
	require.NoError(t, err)
	require.Equal(t, 0, tables())
	require.Equal(t, 1, count(`SELECT count(*) FROM rr_point_ledger WHERE id = 'l1'`), "017 lines survive down")
	require.Equal(t, 0, count(`SELECT count(*) FROM rr_point_ledger WHERE kind LIKE 'redemption%'`))
	require.Error(t, ledgerKind("l5", "redemption"), "down restores the 017 kinds")

	_, err = s.db.Exec(string(up))
	require.NoError(t, err)
	require.Equal(t, 4, tables())
	require.Equal(t, 1, count(`SELECT count(*) FROM rr_point_ledger WHERE id = 'l1'`))
	require.NoError(t, ledgerKind("l6", "redemption"))
}

func TestRewardTableRules(t *testing.T) {
	s := newTestStore(t)
	reward := func(id, name string, active bool, price int, stock, limitCount any, limitPeriod any) error {
		_, err := s.db.Exec(`INSERT INTO rr_rewards (id, team_id, name, description, price, stock, limit_count, limit_period,
				fulfill_note, active, created_at, updated_at)
			VALUES ($1, 'team1', $2, '', $3, $4, $5, $6, '', $7, 1, 1)`, id, name, price, stock, limitCount, limitPeriod, active)
		return err
	}

	require.NoError(t, reward("w1", "Coffee", true, 10, nil, nil, nil))
	require.Error(t, reward("w2", "coffee", true, 10, nil, nil, nil), "active names are unique ignoring case")
	require.NoError(t, reward("w3", "COFFEE", false, 10, nil, nil, nil), "a hidden item may share the name")
	require.Error(t, reward("w4", "Zero", true, 0, nil, nil, nil), "price is at least 1")
	require.Error(t, reward("w5", "Neg", true, 10, -1, nil, nil), "stock never goes below 0")
	require.Error(t, reward("w6", "Half", true, 10, nil, 2, nil), "limit count and period come together")
	require.Error(t, reward("w7", "Week", true, 10, nil, 2, "week"), "only month, quarter and year")
	require.NoError(t, reward("w8", "Lunch", true, 10, 3, 2, "quarter"))

	redemption := func(id, status, key string) error {
		_, err := s.db.Exec(`INSERT INTO rr_redemptions (id, team_id, user_id, reward_id, reward_name, price, status,
				request_key, requested_at)
			VALUES ($1, 'team1', 'u1', 'w1', 'Coffee', 10, $2, $3, 1)`, id, status, key)
		return err
	}
	require.NoError(t, redemption("d1", "requested", "k1"))
	require.Error(t, redemption("d2", "requested", "k1"), "a request key is used once per person")
	require.Error(t, redemption("d3", "pending", "k3"), "unknown status")
}

func TestRedemptionLedgerLineIsKeyedByRedemption(t *testing.T) {
	s := newTestStore(t)
	tx, err := s.db.Beginx()
	require.NoError(t, err)
	defer func() { _ = tx.Rollback() }()

	require.NoError(t, lockPointBalances(tx, "team1", []string{"u1"}, 1))
	require.NoError(t, addPointLine(tx, "team1", "u1", PointKindRedemption, -5, pointRefRedemption, "d1", "u1", 1))
	require.NoError(t, addPointLine(tx, "team1", "u1", PointKindRedemption, -5, pointRefRedemption, "d1", "u1", 2),
		"the same redemption is taken once")
	require.NoError(t, addPointLine(tx, "team1", "u1", PointKindRedemptionRefund, 5, pointRefRedemption, "d1", "boss", 3))

	type line struct {
		Kind    string `db:"kind"`
		Delta   int    `db:"delta"`
		RefType string `db:"ref_type"`
		RefID   string `db:"ref_id"`
		ActorID string `db:"actor_id"`
		Key     string `db:"idempotency_key"`
	}
	var lines []line
	require.NoError(t, tx.Select(&lines,
		`SELECT kind, delta, ref_type, ref_id, actor_id, idempotency_key FROM rr_point_ledger ORDER BY created_at`))
	require.Equal(t, []line{
		{"redemption", -5, "redemption", "d1", "u1", "redemption:d1:u1"},
		{"redemption_refund", 5, "redemption", "d1", "boss", "redemption_refund:d1:u1"},
	}, lines)

	var balance int
	require.NoError(t, tx.Get(&balance, `SELECT balance FROM rr_point_balances WHERE team_id = 'team1' AND user_id = 'u1'`))
	require.Equal(t, 0, balance)
}

func TestDBNowMillisMovesWithinATransaction(t *testing.T) {
	s := newTestStore(t)
	tx, err := s.db.Beginx()
	require.NoError(t, err)
	defer func() { _ = tx.Rollback() }()

	before := time.Now().UnixMilli()
	first, err := dbNowMillis(tx)
	require.NoError(t, err)
	time.Sleep(20 * time.Millisecond)
	second, err := dbNowMillis(tx)
	require.NoError(t, err)

	require.InDelta(t, before, first, 5000, "the database clock is the wall clock")
	require.Greater(t, second, first, "the clock is read now, not at the start of the transaction")
}

func TestRewardManagerIDs(t *testing.T) {
	s := newTestStore(t)

	ids, err := s.RewardManagerIDs("t1")
	require.NoError(t, err)
	require.NotNil(t, ids, "an empty list, not null")
	require.Empty(t, ids)

	_, err = s.db.Exec(`INSERT INTO rr_reward_managers (team_id, user_id) VALUES ('t1', 'u2'), ('t1', 'u1'), ('t2', 'u9')`)
	require.NoError(t, err)
	ids, err = s.RewardManagerIDs("t1")
	require.NoError(t, err)
	require.Equal(t, []string{"u1", "u2"}, ids, "sorted, this team only")
}
