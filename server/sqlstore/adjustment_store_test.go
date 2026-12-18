package sqlstore

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

const adjustKey = "adjust-key-0123456789abcdef"

func adjust(s *SQLStore, teamID, userID, actorID string, delta int, reason, key string) (*Adjustment, bool, error) {
	return s.AdjustPoints(AdjustmentRequest{
		TeamID: teamID, UserID: userID, ActorID: actorID, Delta: delta, Reason: reason,
		RequestKey: key, RecentWindow: recentWindow,
	})
}

type ledgerLine struct {
	ID             string  `db:"id"`
	Kind           string  `db:"kind"`
	Delta          int     `db:"delta"`
	RefType        string  `db:"ref_type"`
	RefID          string  `db:"ref_id"`
	ActorID        *string `db:"actor_id"`
	Memo           *string `db:"memo"`
	IdempotencyKey string  `db:"idempotency_key"`
}

func adjustmentLines(t *testing.T, s *SQLStore, teamID, userID string) []ledgerLine {
	t.Helper()
	var lines []ledgerLine
	require.NoError(t, s.db.Select(&lines, `SELECT id, kind, delta, ref_type, ref_id, actor_id, memo, idempotency_key
		FROM rr_point_ledger WHERE team_id = $1 AND user_id = $2 AND kind = 'adjustment' ORDER BY created_at, id`, teamID, userID))
	return lines
}

func adjustmentAudit(t *testing.T, s *SQLStore, teamID string) []*AuditLine {
	t.Helper()
	all, err := s.ListAuditLines(teamID, AuditFilter{Category: AuditCategoryAdjustment}, nil, 50)
	require.NoError(t, err)
	return all
}

func TestAdjustPointsUpAndDown(t *testing.T) {
	s := newTestStore(t)
	givePoints(t, s, "t1", "u1", 60, minutesAgo(60))

	up, created, err := adjust(s, "t1", "u1", "admin", 10, "행사 상품 누락", adjustKey)
	require.NoError(t, err)
	require.True(t, created)
	require.Equal(t, "u1", up.UserID)
	require.Equal(t, "admin", up.ActorID)
	require.Equal(t, 10, up.Delta)
	require.Equal(t, "행사 상품 누락", up.Reason)
	require.Equal(t, 70, up.BalanceAfter)
	require.NotZero(t, up.CreatedAt)
	require.Equal(t, 70, balanceOf(t, s, "t1", "u1"))

	down, created, err := adjust(s, "t1", "u1", "admin", -30, "중복 지급 회수", adjustKey+"-2")
	require.NoError(t, err)
	require.True(t, created)
	require.Equal(t, 40, down.BalanceAfter)
	require.Equal(t, 40, balanceOf(t, s, "t1", "u1"))

	lines := adjustmentLines(t, s, "t1", "u1")
	require.Len(t, lines, 2)
	for i, want := range []*Adjustment{up, down} {
		l := lines[i]
		require.Equal(t, want.LineID, l.ID, "the adjustment names its ledger line")
		require.Equal(t, PointKindAdjustment, l.Kind)
		require.Equal(t, want.Delta, l.Delta)
		require.Equal(t, "adjustment", l.RefType)
		require.Equal(t, want.ID, l.RefID, "the line points at the adjustment's audit line")
		require.NotNil(t, l.ActorID)
		require.Equal(t, "admin", *l.ActorID)
		require.NotNil(t, l.Memo)
		require.Equal(t, want.Reason, *l.Memo)
		require.Equal(t, "adjustment:"+want.ID+":u1", l.IdempotencyKey)
	}

	audit := adjustmentAudit(t, s, "t1")
	require.Len(t, audit, 2)
	first := audit[1]
	require.Equal(t, up.ID, first.ID)
	require.Equal(t, "admin", first.ActorID)
	require.Equal(t, "u1", first.SubjectID)
	require.Equal(t, AuditActionPointsAdjusted, first.Action)
	require.Equal(t, "adjustment", first.EntityType)
	require.Equal(t, up.ID, first.EntityID)
	require.Equal(t, adjustKey, first.RequestKey)
	var detail map[string]any
	require.NoError(t, json.Unmarshal(first.Detail.(json.RawMessage), &detail))
	require.Equal(t, map[string]any{"delta": float64(10), "reason": "행사 상품 누락", "balance_after": float64(70)}, detail)

	entries, err := s.ListPointEntries("t1", "u1", nil, 10)
	require.NoError(t, err)
	require.Equal(t, PointKindAdjustment, entries[0].Kind)
	require.Equal(t, "중복 지급 회수", entries[0].Memo)
	requireNoMismatch(t, s, "t1")
}

func TestAdjustPointsForSomeoneWithoutABalance(t *testing.T) {
	s := newTestStore(t)
	a, created, err := adjust(s, "t1", "new", "admin", 25, "입사 환영", adjustKey)
	require.NoError(t, err)
	require.True(t, created)
	require.Equal(t, 25, a.BalanceAfter)
	require.Equal(t, 25, balanceOf(t, s, "t1", "new"))
	requireNoMismatch(t, s, "t1")
	requireLedgerMatchesBalances(t, s)
}

func TestAdjustPointsDownToRedeemableOnly(t *testing.T) {
	s := newTestStore(t)
	givePoints(t, s, "t1", "u1", 30, minutesAgo(60))
	givePoints(t, s, "t1", "u1", 30, minutesAgo(5))

	// 60P balance, 30P of it from five minutes ago: only 30P can be taken.
	_, _, err := adjust(s, "t1", "u1", "admin", -31, "회수", adjustKey)
	require.ErrorIs(t, err, ErrAdjustmentExceedsRedeemable)
	require.Equal(t, 60, balanceOf(t, s, "t1", "u1"))
	require.Empty(t, adjustmentLines(t, s, "t1", "u1"))
	require.Empty(t, adjustmentAudit(t, s, "t1"), "a refused adjustment leaves no audit line")

	a, _, err := adjust(s, "t1", "u1", "admin", -30, "회수", adjustKey)
	require.NoError(t, err, "the same key works after a refusal")
	require.Equal(t, 30, a.BalanceAfter)

	_, _, err = adjust(s, "t1", "nobody", "admin", -1, "회수", adjustKey+"-2")
	require.ErrorIs(t, err, ErrAdjustmentExceedsRedeemable)
	requireLedgerMatchesBalances(t, s)
}

func TestAdjustPointsTheSameKeyTwice(t *testing.T) {
	s := newTestStore(t)
	first, created, err := adjust(s, "t1", "u1", "admin", 10, "누락", adjustKey)
	require.NoError(t, err)
	require.True(t, created)

	again, created, err := adjust(s, "t1", "u1", "admin", 10, "누락", adjustKey)
	require.NoError(t, err)
	require.False(t, created)
	require.Equal(t, first, again, "the first result comes back")
	require.Equal(t, 10, balanceOf(t, s, "t1", "u1"))
	require.Len(t, adjustmentLines(t, s, "t1", "u1"), 1)
	require.Len(t, adjustmentAudit(t, s, "t1"), 1)

	// The key belongs to the admin in the team: another admin or team starts afresh.
	_, created, err = adjust(s, "t1", "u1", "admin2", 10, "누락", adjustKey)
	require.NoError(t, err)
	require.True(t, created)
	_, created, err = adjust(s, "t2", "u1", "admin", 10, "누락", adjustKey)
	require.NoError(t, err)
	require.True(t, created)
	require.Equal(t, 20, balanceOf(t, s, "t1", "u1"))
}

func TestAdjustPointsLeavesAllowanceAndRewardLimitsAlone(t *testing.T) {
	s := newTestStore(t)
	givePoints(t, s, "t1", "u1", 30, minutesAgo(60))
	before, err := s.PointsSummary("t1", "admin", 0)
	require.NoError(t, err)

	_, _, err = adjust(s, "t1", "u1", "admin", 50, "누락", adjustKey)
	require.NoError(t, err)
	_, _, err = adjust(s, "t1", "u1", "admin", -20, "회수", adjustKey+"-2")
	require.NoError(t, err)

	// FR-008: what the admin gave this month and what the person redeemed do not move.
	after, err := s.PointsSummary("t1", "admin", 0)
	require.NoError(t, err)
	require.Equal(t, before.Used, after.Used)
	got, err := s.PointsSummary("t1", "u1", 0)
	require.NoError(t, err)
	require.Equal(t, 0, got.Used)
	counts, err := s.MyRedemptionPeriodCounts("t1", "u1", map[string]int64{"month": 0})
	require.NoError(t, err)
	require.Empty(t, counts)
	open, err := s.OpenRedemptionCount("t1", "u1")
	require.NoError(t, err)
	require.Zero(t, open)
}

// Concurrent adjustments against the real database (SC-004, FR-020).

func TestRaceLoweringAndRedemption(t *testing.T) {
	s := newTestStore(t)
	for i := 0; i < 8; i++ {
		team := fmt.Sprintf("race-redeem%d", i)
		givePoints(t, s, team, "u1", 60, minutesAgo(60))
		tumbler := stockReward(t, s, team, "Tumbler", 40, nil)

		errs := runTogether(t, []func() error{
			func() error { _, _, e := ask(s, team, "u1", tumbler, "k"); return e },
			func() error { _, _, e := adjust(s, team, "u1", "admin", -40, "회수", adjustKey); return e },
		})
		var notEnough *NotEnoughPointsError
		if errs[0] != nil {
			require.ErrorAs(t, errs[0], &notEnough)
		}
		if errs[1] != nil {
			require.ErrorIs(t, errs[1], ErrAdjustmentExceedsRedeemable)
		}
		require.False(t, errs[0] == nil && errs[1] == nil, "60P cannot pay 40P twice")
		require.GreaterOrEqual(t, balanceOf(t, s, team, "u1"), 0)
		requireNoMismatch(t, s, team)
	}
	requireLedgerMatchesBalances(t, s)
}

func TestRaceLoweringAtTheFifteenMinuteEdge(t *testing.T) {
	s := newTestStore(t)
	for i := 0; i < 12; i++ {
		team := fmt.Sprintf("race-edge%d", i)
		givePoints(t, s, team, "u1", 30, minutesAgo(60))
		at := time.Now().UnixMilli() - recentWindow + int64((i%6)-3)*40
		fresh := pointedRecognition(team, "sender-fresh", 30, at)
		fresh.PointsLimit.MonthStart = 0
		require.NoError(t, s.CreateRecognition(fresh, []string{"u1"}, nil))

		// Taking all 60P is only possible once the fresh points count; the cancel only before.
		errs := runTogether(t, []func() error{
			func() error { _, _, e := adjust(s, team, "u1", "admin", -60, "회수", adjustKey); return e },
			func() error { return s.CancelRecognition(fresh.ID, recentWindow) },
		})
		if errs[0] != nil {
			require.ErrorIs(t, errs[0], ErrAdjustmentExceedsRedeemable)
		}
		if errs[1] != nil {
			require.ErrorIs(t, errs[1], ErrEditWindowClosed)
		}
		require.False(t, errs[0] == nil && errs[1] == nil, "the lowering and the refund cannot both happen")
		require.GreaterOrEqual(t, balanceOf(t, s, team, "u1"), 0)
		requireNoMismatch(t, s, team)
	}
	requireLedgerMatchesBalances(t, s)
}

func TestRaceTheSameKeyTwice(t *testing.T) {
	s := newTestStore(t)
	for i := 0; i < 8; i++ {
		team := fmt.Sprintf("race-key%d", i)
		results := make([]bool, 2)
		jobs := []func() error{}
		for j := range results {
			jobs = append(jobs, func() error {
				_, created, e := adjust(s, team, "u1", "admin", 10, "누락", adjustKey)
				results[j] = created
				return e
			})
		}
		for _, e := range runTogether(t, jobs) {
			require.NoError(t, e)
		}
		require.True(t, results[0] != results[1], "exactly one of the two makes the adjustment")
		require.Equal(t, 10, balanceOf(t, s, team, "u1"))
		require.Len(t, adjustmentAudit(t, s, team), 1)
		requireNoMismatch(t, s, team)
	}
	requireLedgerMatchesBalances(t, s)
}
