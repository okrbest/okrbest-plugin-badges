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

func TestSettlementManagerIDs(t *testing.T) {
	s := newTestStore(t)
	ids, err := s.SettlementManagerIDs("t1")
	require.NoError(t, err)
	require.Equal(t, []string{}, ids)

	_, err = s.db.Exec(`INSERT INTO rr_settlement_managers (team_id, user_id) VALUES ('t1', 'u2'), ('t1', 'u1'), ('t2', 'u9')`)
	require.NoError(t, err)
	ids, err = s.SettlementManagerIDs("t1")
	require.NoError(t, err)
	require.Equal(t, []string{"u1", "u2"}, ids)
}

// payoutRow is a request put straight into the table. Won is the value kept at delivery: nil
// with recorded means none was set then.
type payoutRow struct {
	id, team, user, status string
	price                  int
	at                     int64
	recorded               bool
	won                    any
}

func addPayoutRows(t *testing.T, s *SQLStore, rows ...payoutRow) {
	t.Helper()
	for _, r := range rows {
		var at, by any
		if r.status == RedemptionFulfilled {
			at, by = r.at, "hr"
		}
		_, err := s.db.Exec(`INSERT INTO rr_redemptions (id, team_id, user_id, reward_id, reward_name, price, status,
				request_key, requested_at, fulfilled_by, fulfilled_at, fulfilled_krw_value, krw_recorded)
			VALUES ($1, $2, $3, 'w1', 'Coffee', $4, $5, $1, 1, $6, $7, $8, $9)`,
			r.id, r.team, r.user, r.price, r.status, by, at, r.won, r.recorded)
		require.NoError(t, err)
	}
}

func payoutIDs(items []*Payout) []string {
	ids := []string{}
	for _, p := range items {
		ids = append(ids, p.ID)
	}
	return ids
}

func won(v int64) *int64 { return &v }

func TestSettlementCountsWhatIsOwedAndPaid(t *testing.T) {
	s := newTestStore(t)
	value := 120
	points := DefaultPointSettings()
	points.KRWValue = &value
	require.NoError(t, s.SaveTeamRecognitionSettings(&TeamRecognitionSettings{TeamID: "t1", Timezone: "UTC", UpdatedBy: "a", UpdatedAt: 1, Points: &points}))
	// The store does not know who left the team, so everyone's balance counts (FR-008).
	_, err := s.db.Exec(`INSERT INTO rr_point_balances (team_id, user_id, balance, updated_at)
		VALUES ('t1', 'u1', 40, 1), ('t1', 'left', 60, 1), ('t2', 'u1', 1000, 1)`)
	require.NoError(t, err)
	addPayoutRows(t, s,
		payoutRow{id: "q1", team: "t1", user: "u1", status: RedemptionRequested, price: 30},
		payoutRow{id: "q2", team: "t1", user: "u2", status: RedemptionRequested, price: 50},
		payoutRow{id: "a1", team: "t1", user: "u1", status: RedemptionApproved, price: 40},
		payoutRow{id: "x1", team: "t1", user: "u1", status: RedemptionRejected, price: 7},
		payoutRow{id: "x2", team: "t1", user: "u1", status: RedemptionCancelled, price: 7},
		payoutRow{id: "q9", team: "t2", user: "u1", status: RedemptionRequested, price: 9},

		payoutRow{id: "old", team: "t1", user: "u1", status: RedemptionFulfilled, price: 11, at: 500},
		payoutRow{id: "f1", team: "t1", user: "u1", status: RedemptionFulfilled, price: 40, at: 1000, recorded: true, won: 100},
		payoutRow{id: "f2", team: "t1", user: "u2", status: RedemptionFulfilled, price: 30, at: 1500, recorded: true, won: 200},
		payoutRow{id: "f3", team: "t1", user: "left", status: RedemptionFulfilled, price: 20, at: 1600, recorded: true},
		payoutRow{id: "f4", team: "t1", user: "u1", status: RedemptionFulfilled, price: 10, at: 1999},
		payoutRow{id: "next", team: "t1", user: "u1", status: RedemptionFulfilled, price: 13, at: 2000, recorded: true, won: 100},
		payoutRow{id: "other", team: "t2", user: "u1", status: RedemptionFulfilled, price: 17, at: 1500, recorded: true, won: 100},
	)

	got, err := s.GetSettlement("t1", 1000, 2000, 50)
	require.NoError(t, err)
	require.Equal(t, &value, got.KRWValue)
	require.EqualValues(t, 100, got.Outstanding)
	require.Equal(t, SettlementCount{Count: 2, Points: 80}, got.Requested)
	require.Equal(t, SettlementCount{Count: 1, Points: 40}, got.Approved)
	require.EqualValues(t, 500, *got.FirstFulfilledAt)
	require.Equal(t, SettlementPaid{
		SettlementCount: SettlementCount{Count: 4, Points: 100}, KRWAmount: won(40*100 + 30*200), UnknownCount: 1, NoneCount: 1,
	}, got.Paid, "from start on and before end")
	require.Equal(t, []string{"f4", "f3", "f2", "f1"}, payoutIDs(got.Payouts), "newest first")
	require.Equal(t, &Payout{ID: "f2", UserID: "u2", RewardName: "Coffee", Price: 30, FulfilledBy: "hr", FulfilledAt: 1500,
		KRWRecorded: true, KRWValue: won(200), KRWAmount: won(6000)}, got.Payouts[2])
	require.Nil(t, got.Payouts[1].KRWAmount)
	require.True(t, got.Payouts[1].KRWRecorded)
	require.Nil(t, got.Payouts[0].KRWAmount)
	require.False(t, got.Payouts[0].KRWRecorded)

	// A month with deliveries but no recorded value has no won sum, which is not 0.
	got, err = s.GetSettlement("t1", 500, 1000, 50)
	require.NoError(t, err)
	require.Equal(t, SettlementPaid{SettlementCount: SettlementCount{Count: 1, Points: 11}, UnknownCount: 1}, got.Paid)

	got, err = s.GetSettlement("t3", 0, 5000, 50)
	require.NoError(t, err)
	require.Equal(t, &Settlement{Payouts: []*Payout{}}, got, "a team with nothing")
}

func TestSettlementPagesAddUpToTheTotals(t *testing.T) {
	s := newTestStore(t)
	rows := []payoutRow{}
	for i := 0; i < 11; i++ {
		// Several deliveries share a time, so pages must also go by ID.
		rows = append(rows, payoutRow{id: "p" + string(rune('a'+i)), team: "t1", user: "u1", status: RedemptionFulfilled,
			price: i + 1, at: int64(1000 + i/4), recorded: i%3 != 0, won: map[bool]any{true: 10 + i, false: nil}[i%3 == 1]})
	}
	addPayoutRows(t, s, rows...)

	first, err := s.GetSettlement("t1", 1000, 2000, 3)
	require.NoError(t, err)
	all := first.Payouts
	require.Len(t, all, 3)
	for {
		last := all[len(all)-1]
		page, err := s.ListPayouts("t1", 1000, 2000, &PayoutCursor{FulfilledAt: last.FulfilledAt, ID: last.ID}, 3)
		require.NoError(t, err)
		if len(page) == 0 {
			break
		}
		all = append(all, page...)
	}
	require.Equal(t, []string{"pk", "pj", "pi", "ph", "pg", "pf", "pe", "pd", "pc", "pb", "pa"}, payoutIDs(all), "each once")
	sum := SettlementPaid{KRWAmount: new(int64)}
	for _, p := range all {
		sum.Count++
		sum.Points += int64(p.Price)
		switch {
		case p.KRWAmount != nil:
			*sum.KRWAmount += *p.KRWAmount
		case p.KRWRecorded:
			sum.NoneCount++
		default:
			sum.UnknownCount++
		}
	}
	require.Equal(t, first.Paid, sum)

	whole, err := s.ListPayouts("t1", 1000, 2000, nil, 0)
	require.NoError(t, err)
	require.Equal(t, payoutIDs(all), payoutIDs(whole), "no limit lists the month")
	none, err := s.ListPayouts("t1", 3000, 4000, nil, 0)
	require.NoError(t, err)
	require.Empty(t, none)
}

func TestSettlementAmountsBeyondInt32(t *testing.T) {
	s := newTestStore(t)
	const price = 1_000_000
	addPayoutRows(t, s,
		payoutRow{id: "b1", team: "t1", user: "u1", status: RedemptionFulfilled, price: price, at: 10, recorded: true, won: 1_000_000},
		payoutRow{id: "b2", team: "t1", user: "u1", status: RedemptionFulfilled, price: price, at: 11, recorded: true, won: 999_999},
	)
	_, err := s.db.Exec(`INSERT INTO rr_point_balances (team_id, user_id, balance, updated_at)
		VALUES ('t1', 'u1', 2000000000, 1), ('t1', 'u2', 2000000001, 1)`)
	require.NoError(t, err)

	got, err := s.GetSettlement("t1", 0, 100, 50)
	require.NoError(t, err)
	require.EqualValues(t, 4_000_000_001, got.Outstanding)
	require.EqualValues(t, 1_999_999_000_000, *got.Paid.KRWAmount)
	require.EqualValues(t, 1_000_000_000_000, *got.Payouts[1].KRWAmount)
}
