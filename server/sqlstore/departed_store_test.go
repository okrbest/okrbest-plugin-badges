package sqlstore

import (
	"encoding/json"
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

// departedStore has u1, whose account is off, with 70 points received an hour ago in team t1.
func departedStore(t *testing.T) *SQLStore {
	t.Helper()
	s := newTestStore(t)
	createCoreMemberTables(t, s)
	addCoreUser(t, s, "u1", "u1", 5000)
	addTeamMember(t, s, "t1", "u1", nil, 1, 0)
	givePoints(t, s, "t1", "u1", 70, minutesAgo(60))
	return s
}

func settlement(outcome string, points int) DepartedSettlementRequest {
	return DepartedSettlementRequest{TeamID: "t1", UserID: "u1", ActorID: "admin", Outcome: outcome, Points: points, RecentWindow: recentWindow}
}

type departedRow struct {
	ID       string `db:"id"`
	TeamID   string `db:"team_id"`
	UserID   string `db:"user_id"`
	Outcome  string `db:"outcome"`
	Points   int    `db:"points"`
	KRWValue *int   `db:"krw_value"`
	ActorID  string `db:"actor_id"`
	At       int64  `db:"created_at"`
}

func departedRows(t *testing.T, s *SQLStore) []departedRow {
	t.Helper()
	rows := []departedRow{}
	require.NoError(t, s.db.Select(&rows, `SELECT * FROM rr_departed_settlements ORDER BY created_at, id`))
	return rows
}

func requireSettledBooks(t *testing.T, s *SQLStore) {
	t.Helper()
	off, err := s.PointMismatches("t1")
	require.NoError(t, err)
	require.Empty(t, off)
}

func TestSettleDeparted(t *testing.T) {
	won := 100
	for _, c := range []struct {
		name, outcome, note string
		won                 *int
		detail              string
	}{
		{"paid with a won value", DepartedPaid, "12월 급여", &won, `{"outcome": "paid", "points": 70, "won_per_point": 100, "note": "12월 급여"}`},
		{"closed without paying", DepartedNotPaid, "", &won, `{"outcome": "none", "points": 70, "won_per_point": 100}`},
		{"no won value", DepartedPaid, "", nil, `{"outcome": "paid", "points": 70}`},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := departedStore(t)
			setWon(t, s, "t1", c.won)
			req := settlement(c.outcome, 70)
			req.Note = c.note
			before := time.Now().UnixMilli()
			require.NoError(t, s.SettleDeparted(req))

			rows := departedRows(t, s)
			require.Len(t, rows, 1)
			r := rows[0]
			require.Equal(t, []any{"t1", "u1", c.outcome, 70, "admin"}, []any{r.TeamID, r.UserID, r.Outcome, r.Points, r.ActorID})
			if c.won == nil {
				require.Nil(t, r.KRWValue)
			} else {
				require.Equal(t, won, *r.KRWValue)
			}
			require.InDelta(t, before, r.At, 60_000)

			require.Equal(t, 0, balanceOf(t, s, "t1", "u1"))
			entries, err := s.ListPointEntries("t1", "u1", nil, 1)
			require.NoError(t, err)
			require.Equal(t, PointKindDepartedSettlement, entries[0].Kind)
			require.Equal(t, -70, entries[0].Delta)
			require.Equal(t, "admin", *entries[0].ActorID)
			require.Empty(t, entries[0].Memo, "the note stays in the audit log")

			lines, err := s.ListAuditLines("t1", AuditFilter{Category: AuditCategoryDeparture}, nil, 50)
			require.NoError(t, err)
			require.Len(t, lines, 1)
			l := lines[0]
			require.Equal(t, []string{"admin", "u1", AuditActionDepartedSettled, "departed_settlement", r.ID},
				[]string{l.ActorID, l.SubjectID, l.Action, l.EntityType, l.EntityID})
			require.JSONEq(t, c.detail, string(l.Detail.(json.RawMessage)))

			list, err := s.ListDeparted("t1", nil, 50)
			require.NoError(t, err)
			require.Empty(t, list, "a settled person leaves the list")
			requireSettledBooks(t, s)
		})
	}
}

func TestSettleDepartedRefusals(t *testing.T) {
	for _, c := range []struct {
		name   string
		points int
		setup  func(s *SQLStore)
		want   error
	}{
		{"came back", 70, func(s *SQLStore) {
			_, err := s.db.Exec(`UPDATE users SET deleteat = 0`)
			require.NoError(t, err)
		}, ErrDepartedReturned},
		{"another balance", 69, func(*SQLStore) {}, ErrDepartedChanged},
		{"nothing left", 0, func(s *SQLStore) { require.NoError(t, s.SettleDeparted(settlement(DepartedPaid, 70))) }, ErrDepartedChanged},
		{"points too new", 80, func(s *SQLStore) { givePoints(t, s, "t1", "u1", 10, minutesAgo(5)) }, ErrDepartedRecent},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := departedStore(t)
			c.setup(s)
			rows, balance := len(departedRows(t, s)), balanceOf(t, s, "t1", "u1")
			require.ErrorIs(t, s.SettleDeparted(settlement(DepartedPaid, c.points)), c.want)
			require.Len(t, departedRows(t, s), rows)
			require.Equal(t, balance, balanceOf(t, s, "t1", "u1"))
			lines, err := s.ListAuditLines("t1", AuditFilter{}, nil, 50)
			require.NoError(t, err)
			require.Len(t, lines, rows)
			requireSettledBooks(t, s)
		})
	}
}

// SC-002: two admins settling at once settle once.
func TestSettleDepartedAtOnce(t *testing.T) {
	s := departedStore(t)
	results := make(chan error, 8)
	for range 8 {
		go func() { results <- s.SettleDeparted(settlement(DepartedPaid, 70)) }()
	}
	done := 0
	for range 8 {
		if err := <-results; err == nil {
			done++
		} else {
			require.ErrorIs(t, err, ErrDepartedChanged)
		}
	}
	require.Equal(t, 1, done)
	require.Len(t, departedRows(t, s), 1)
	require.Equal(t, 0, balanceOf(t, s, "t1", "u1"))
	requireSettledBooks(t, s)
}

func TestSettleDepartedAgainAfterARefund(t *testing.T) {
	s := departedStore(t)
	d := requested(t, s, stockReward(t, s, "t1", "Coffee", 30, nil), "k1")
	require.NoError(t, s.SettleDeparted(settlement(DepartedPaid, 40)), "an open request does not block")
	reason := "left"
	_, err := change(s, d, "hr", RedemptionRejected, &reason)
	require.NoError(t, err)
	list, err := s.ListDeparted("t1", nil, 50)
	require.NoError(t, err)
	require.Equal(t, []*DepartedBalance{{UserID: "u1", Balance: 30, LeftAt: 5000}}, list, "the refund shows up")
	require.NoError(t, s.SettleDeparted(settlement(DepartedNotPaid, 30)))
	require.Len(t, departedRows(t, s), 2)
	require.Equal(t, 0, balanceOf(t, s, "t1", "u1"))
	requireSettledBooks(t, s)
}

func TestSettleDepartedIsAllOrNothing(t *testing.T) {
	s := departedStore(t)
	failAuditWrites(t, s)
	require.Error(t, s.SettleDeparted(settlement(DepartedPaid, 70)))
	require.Empty(t, departedRows(t, s))
	require.Equal(t, 70, balanceOf(t, s, "t1", "u1"))
	requireSettledBooks(t, s)
}

func addDepartedRow(t *testing.T, s *SQLStore, id, team, outcome string, points int, won any, at int64) {
	t.Helper()
	_, err := s.db.Exec(`INSERT INTO rr_departed_settlements (id, team_id, user_id, outcome, points, krw_value, actor_id, created_at)
		VALUES ($1, $2, 'gone', $3, $4, $5, 'admin', $6)`, id, team, outcome, points, won, at)
	require.NoError(t, err)
}

// SC-004: what was paid to people who left is in the month's sum, list and first month alike.
func TestSettlementIncludesDepartedPayments(t *testing.T) {
	s := newTestStore(t)
	addPayoutRows(t, s,
		payoutRow{id: "r1", team: "t1", user: "u1", status: RedemptionFulfilled, price: 40, at: 200, recorded: true, won: 100},
		payoutRow{id: "r2", team: "t1", user: "u1", status: RedemptionFulfilled, price: 10, at: 400, recorded: false})
	addDepartedRow(t, s, "d0", "t1", DepartedPaid, 7, 50, 50)     // an earlier month
	addDepartedRow(t, s, "d1", "t1", DepartedPaid, 80, 100, 300)  // this month
	addDepartedRow(t, s, "d2", "t1", DepartedPaid, 5, nil, 400)   // no won value then
	addDepartedRow(t, s, "d3", "t1", DepartedNotPaid, 9, 100, 10) // never paid
	addDepartedRow(t, s, "d4", "t1", DepartedNotPaid, 9, 100, 300)
	addDepartedRow(t, s, "d5", "t2", DepartedPaid, 9, 100, 300)

	got, err := s.GetSettlement("t1", 100, 500, 50)
	require.NoError(t, err)
	require.Equal(t, int64(50), *got.FirstFulfilledAt)
	krw := int64(40*100 + 80*100)
	require.Equal(t, SettlementPaid{SettlementCount: SettlementCount{Count: 4, Points: 135}, KRWAmount: &krw, UnknownCount: 1, NoneCount: 1}, got.Paid)
	require.Equal(t, []string{"r2", "d2", "d1", "r1"}, payoutIDs(got.Payouts))
	worth, won := int64(8000), int64(100)
	require.Equal(t, &Payout{ID: "d1", UserID: "gone", Price: 80, FulfilledBy: "admin", FulfilledAt: 300, KRWRecorded: true,
		KRWValue: &won, KRWAmount: &worth, Departed: true}, got.Payouts[2])
	require.False(t, got.Payouts[3].Departed)

	all, err := s.ListPayouts("t1", 100, 500, nil, 0)
	require.NoError(t, err)
	require.Equal(t, got.Payouts, all)
	var paged []*Payout
	var before *PayoutCursor
	for {
		page, err := s.ListPayouts("t1", 100, 500, before, 1)
		require.NoError(t, err)
		if len(page) == 0 {
			break
		}
		paged = append(paged, page...)
		before = &PayoutCursor{FulfilledAt: page[0].FulfilledAt, ID: page[0].ID}
	}
	require.Equal(t, all, paged)
}

func TestDepartedPaymentKeepsItsWonValue(t *testing.T) {
	s := departedStore(t)
	won, later := 100, 999
	setWon(t, s, "t1", &won)
	require.NoError(t, s.SettleDeparted(settlement(DepartedPaid, 70)))
	setWon(t, s, "t1", &later)
	got, err := s.GetSettlement("t1", 0, time.Now().UnixMilli()+60_000, 50)
	require.NoError(t, err)
	require.Equal(t, int64(7000), *got.Paid.KRWAmount)
	require.Equal(t, int64(0), got.Outstanding)
}

func TestDepartedOutstanding(t *testing.T) {
	s := newTestStore(t)
	createCoreMemberTables(t, s)
	addCoreUser(t, s, "here", "here", 0)
	addTeamMember(t, s, "t1", "here", nil, 1, 0)
	setBalances(t, s, "t2", map[string]int{"off": 500})
	sum, err := s.DepartedOutstanding("t1")
	require.NoError(t, err)
	require.Equal(t, int64(0), sum)
	setBalances(t, s, "t1", map[string]int{"here": 10, "off": 2_000_000_000, "left": 2_000_000_000, "minus": -5})
	sum, err = s.DepartedOutstanding("t1")
	require.NoError(t, err)
	require.Equal(t, int64(4_000_000_000), sum, "the same people as the list")
}
