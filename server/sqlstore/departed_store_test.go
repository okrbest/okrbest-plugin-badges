package sqlstore

import (
	"fmt"
	"testing"
	"time"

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

func setBalances(t *testing.T, s *SQLStore, teamID string, balances map[string]int) {
	t.Helper()
	for id, n := range balances {
		_, err := s.db.Exec(`INSERT INTO rr_point_balances (team_id, user_id, balance, updated_at) VALUES ($1, $2, $3, 1)`, teamID, id, n)
		require.NoError(t, err)
	}
}

func departedIDs(items []*DepartedBalance) []string {
	ids := []string{}
	for _, d := range items {
		ids = append(ids, d.UserID)
	}
	return ids
}

func TestListDepartedFindsWhoLeft(t *testing.T) {
	s := newTestStore(t)
	createCoreMemberTables(t, s)
	for _, stmt := range []string{
		`ALTER TABLE teammembers ALTER COLUMN deleteat DROP NOT NULL`,
		`ALTER TABLE users ALTER COLUMN deleteat DROP NOT NULL`,
	} {
		_, err := s.db.Exec(stmt)
		require.NoError(t, err)
	}
	addCoreUser(t, s, "here", "here", 0)
	addTeamMember(t, s, "t1", "here", nil, 1, 0)
	addCoreUser(t, s, "off", "off", 5000)
	addTeamMember(t, s, "t1", "off", nil, 1, 0)
	addCoreUser(t, s, "left", "left", 0)
	addTeamMember(t, s, "t1", "left", nil, 1, 7000)
	addCoreUser(t, s, "both", "both", 6000)
	addTeamMember(t, s, "t1", "both", nil, 1, 9000)
	addCoreUser(t, s, "norow", "norow", 0)
	addTeamMember(t, s, "t2", "norow", nil, 1, 0)
	addCoreUser(t, s, "spent", "spent", 5000)
	addTeamMember(t, s, "t1", "spent", nil, 1, 0)
	addCoreUser(t, s, "nulls", "nulls", 0)
	addTeamMember(t, s, "t1", "nulls", nil, 1, 0)
	_, err := s.db.Exec(`UPDATE teammembers SET deleteat = NULL WHERE userid = 'nulls'`)
	require.NoError(t, err)
	_, err = s.db.Exec(`UPDATE users SET deleteat = NULL WHERE id = 'nulls'`)
	require.NoError(t, err)
	setBalances(t, s, "t1", map[string]int{"here": 10, "off": 20, "left": 30, "both": 40, "norow": 50, "spent": 0, "nulls": 60, "unknown": 70})
	setBalances(t, s, "t2", map[string]int{"off": 500, "norow": 5})

	got, err := s.ListDeparted("t1", nil, 50)
	require.NoError(t, err)
	require.Equal(t, []*DepartedBalance{
		{UserID: "left", Balance: 30, LeftAt: 7000},
		{UserID: "both", Balance: 40, LeftAt: 6000},
		{UserID: "off", Balance: 20, LeftAt: 5000},
		{UserID: "unknown", Balance: 70},
		{UserID: "norow", Balance: 50},
	}, got, "the latest to leave first, an unknown time last")

	for id, want := range map[string]bool{"here": false, "nulls": false, "off": true, "left": true, "both": true,
		"norow": true, "unknown": true, "spent": true} {
		departed, err := s.IsDeparted("t1", id)
		require.NoError(t, err)
		require.Equal(t, want, departed, id)
	}

	_, err = s.db.Exec(`UPDATE users SET deleteat = 0 WHERE id = 'off'`)
	require.NoError(t, err)
	got, err = s.ListDeparted("t1", nil, 50)
	require.NoError(t, err)
	require.NotContains(t, departedIDs(got), "off", "someone who came back is not on the list")
}

func TestListDepartedCountsOpenRequests(t *testing.T) {
	s := newTestStore(t)
	createCoreMemberTables(t, s)
	addCoreUser(t, s, "u1", "u1", 5000)
	setBalances(t, s, "t1", map[string]int{"u1": 10})
	for i, status := range []string{RedemptionRequested, RedemptionApproved, RedemptionFulfilled, RedemptionRejected, RedemptionCancelled} {
		addPayoutRows(t, s, payoutRow{id: fmt.Sprintf("r%d", i), team: "t1", user: "u1", status: status, price: 5, at: 1})
	}
	addPayoutRows(t, s,
		payoutRow{id: "other-team", team: "t2", user: "u1", status: RedemptionRequested, price: 5},
		payoutRow{id: "other-person", team: "t1", user: "u2", status: RedemptionRequested, price: 5})
	got, err := s.ListDeparted("t1", nil, 50)
	require.NoError(t, err)
	require.Len(t, got, 1)
	require.Equal(t, 2, got[0].OpenRequests)
}

func TestListDepartedPages(t *testing.T) {
	s := newTestStore(t)
	createCoreMemberTables(t, s)
	balances := map[string]int{"a": 1, "b": 1, "c": 1, "d": 1, "e": 1}
	for id, at := range map[string]int64{"a": 100, "b": 200, "c": 200, "d": 200} { // e has no row
		addCoreUser(t, s, id, id, at)
	}
	setBalances(t, s, "t1", balances)
	var all []string
	var after *DepartedCursor
	for {
		page, err := s.ListDeparted("t1", after, 2)
		require.NoError(t, err)
		if len(page) == 0 {
			break
		}
		all = append(all, departedIDs(page)...)
		last := page[len(page)-1]
		after = &DepartedCursor{LeftAt: last.LeftAt, UserID: last.UserID}
	}
	require.Equal(t, []string{"d", "c", "b", "a", "e"}, all)
}

// SC-006: 1,000 people with points, 200 of them gone, and the list comes back within 2 seconds.
func TestListDepartedIsQuick(t *testing.T) {
	s := newTestStore(t)
	createCoreMemberTables(t, s)
	for _, stmt := range []string{
		`INSERT INTO users (id, username, deleteat) SELECT 'u' || i, 'u' || i, CASE WHEN i <= 200 THEN i ELSE 0 END FROM generate_series(1, 1000) i`,
		`INSERT INTO teammembers (teamid, userid) SELECT 't1', 'u' || i FROM generate_series(1, 1000) i`,
		`INSERT INTO rr_point_balances (team_id, user_id, balance, updated_at) SELECT 't1', 'u' || i, 10, 1 FROM generate_series(1, 1000) i`,
		`INSERT INTO rr_redemptions (id, team_id, user_id, reward_id, reward_name, price, status, request_key, requested_at)
			SELECT 'r' || i, 't1', 'u' || (i % 1000 + 1), 'w1', 'Coffee', 1, 'requested', 'k' || i, 1 FROM generate_series(1, 5000) i`,
	} {
		_, err := s.db.Exec(stmt)
		require.NoError(t, err)
	}
	start := time.Now()
	got, err := s.ListDeparted("t1", nil, 50)
	took := time.Since(start)
	require.NoError(t, err)
	require.Len(t, got, 50)
	require.Equal(t, "u200", got[0].UserID)
	require.Equal(t, 5, got[0].OpenRequests)
	require.Less(t, took, 2*time.Second)
	t.Logf("listed in %s", took)
}
