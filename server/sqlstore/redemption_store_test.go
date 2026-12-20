package sqlstore

import (
	"encoding/json"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/lib/pq"
	"github.com/stretchr/testify/require"
)

const recentWindow = int64(15 * 60 * 1000)

// givePoints gives userID points through real recognitions made at createdAt, at most 30 from
// each sender as the 017 limits allow.
func givePoints(t *testing.T, s *SQLStore, teamID, userID string, points int, createdAt int64) {
	t.Helper()
	for i := 0; points > 0; i++ {
		n := min(points, 30)
		sender := fmt.Sprintf("sender-%s-%d-%d", userID, createdAt, i)
		r := pointedRecognition(teamID, sender, n, createdAt)
		r.PointsLimit.MonthStart = 0
		require.NoError(t, s.CreateRecognition(r, []string{userID}, nil))
		points -= n
	}
}

func minutesAgo(m int) int64 {
	return time.Now().Add(-time.Duration(m) * time.Minute).UnixMilli()
}

func stockReward(t *testing.T, s *SQLStore, teamID, name string, price int, stock *int) *Reward {
	t.Helper()
	r := newReward(teamID, name, price)
	r.Stock = stock
	created, err := s.CreateReward(r, "hr")
	require.NoError(t, err)
	return created
}

func ask(s *SQLStore, teamID, userID string, r *Reward, key string) (*Redemption, bool, error) {
	return s.RequestRedemption(RedemptionRequest{
		TeamID: teamID, UserID: userID, RewardID: r.ID, ExpectedPrice: r.Price, RequestKey: key,
		PeriodStarts: map[string]int64{"month": 0, "quarter": 0, "year": 0}, RecentWindow: recentWindow,
	})
}

func stockOf(t *testing.T, s *SQLStore, teamID, id string) *int {
	t.Helper()
	r, err := s.GetReward(teamID, id)
	require.NoError(t, err)
	return r.Stock
}

func TestRequestRedemptionTakesPointsAndStock(t *testing.T) {
	s := newTestStore(t)
	givePoints(t, s, "t1", "u1", 120, minutesAgo(60))
	ten := 10
	coffee := stockReward(t, s, "t1", "Coffee", 50, &ten)

	// US1 AC1.
	got, created, err := ask(s, "t1", "u1", coffee, "k1")
	require.NoError(t, err)
	require.True(t, created)
	require.Len(t, got.ID, 26)
	require.Equal(t, RedemptionRequested, got.Status)
	require.Equal(t, "Coffee", got.RewardName)
	require.Equal(t, 50, got.Price)
	require.InDelta(t, time.Now().UnixMilli(), got.RequestedAt, 5000, "stamped with the database clock")
	require.Equal(t, 70, balanceOf(t, s, "t1", "u1"))
	require.Equal(t, 9, *stockOf(t, s, "t1", coffee.ID))

	lines := pointLines(t, s, PointKindRedemption)
	require.Len(t, lines, 1)
	require.Equal(t, -50, lines[0].Delta)
	requireLedgerMatchesBalances(t, s)

	// Unlimited stock stays unlimited.
	lunch := stockReward(t, s, "t1", "Lunch", 10, nil)
	_, _, err = ask(s, "t1", "u1", lunch, "k2")
	require.NoError(t, err)
	require.Nil(t, stockOf(t, s, "t1", lunch.ID))
	require.Equal(t, 60, balanceOf(t, s, "t1", "u1"))
}

func TestRequestRedemptionTheSameKeyTwice(t *testing.T) {
	s := newTestStore(t)
	givePoints(t, s, "t1", "u1", 120, minutesAgo(60))
	coffee := stockReward(t, s, "t1", "Coffee", 50, nil)

	// US1 AC6.
	first, created, err := ask(s, "t1", "u1", coffee, "same")
	require.NoError(t, err)
	require.True(t, created)
	again, created, err := ask(s, "t1", "u1", coffee, "same")
	require.NoError(t, err)
	require.False(t, created)
	require.Equal(t, first, again)
	require.Equal(t, 70, balanceOf(t, s, "t1", "u1"), "points are taken once")

	// The same key from two requests at once still makes one.
	errs := runTogether(t, []func() error{
		func() error { _, _, e := ask(s, "t1", "u1", coffee, "burst"); return e },
		func() error { _, _, e := ask(s, "t1", "u1", coffee, "burst"); return e },
	})
	require.NoError(t, errs[0])
	require.NoError(t, errs[1])
	require.Equal(t, 20, balanceOf(t, s, "t1", "u1"))
	require.Len(t, pointLines(t, s, PointKindRedemption), 2)
}

func TestRequestRedemptionRefusals(t *testing.T) {
	s := newTestStore(t)
	givePoints(t, s, "t1", "u1", 30, minutesAgo(60))
	zero := 0
	soldOut := stockReward(t, s, "t1", "Sold out", 10, &zero)
	pricey := stockReward(t, s, "t1", "Pricey", 50, nil)

	// US1 AC3: not enough points, and nothing changes.
	_, _, err := ask(s, "t1", "u1", pricey, "k1")
	var short *NotEnoughPointsError
	require.ErrorAs(t, err, &short)
	require.Equal(t, 30, short.Redeemable)

	// US1 AC4.
	_, _, err = ask(s, "t1", "u1", soldOut, "k2")
	require.ErrorIs(t, err, ErrRewardSoldOut)

	// US1 AC7: the price changed since the screen was opened.
	cheap := stockReward(t, s, "t1", "Cheap", 10, nil)
	newPrice := 20
	_, err = s.UpdateReward("t1", cheap.ID, RewardPatch{Price: &newPrice}, 5, "hr")
	require.NoError(t, err)
	_, _, err = ask(s, "t1", "u1", cheap, "k3")
	var changed *PriceChangedError
	require.ErrorAs(t, err, &changed)
	require.Equal(t, 20, changed.Price)

	// A hidden item, or one of another team, is not found.
	off := false
	_, err = s.UpdateReward("t1", cheap.ID, RewardPatch{Active: &off}, 6, "hr")
	require.NoError(t, err)
	cheap.Price = 20
	_, _, err = ask(s, "t1", "u1", cheap, "k4")
	require.ErrorIs(t, err, ErrRewardNotFound)
	_, _, err = ask(s, "t2", "u1", pricey, "k5")
	require.ErrorIs(t, err, ErrRewardNotFound)

	require.Equal(t, 30, balanceOf(t, s, "t1", "u1"))
	require.Empty(t, pointLines(t, s, PointKindRedemption))
	var n int
	require.NoError(t, s.db.Get(&n, `SELECT count(*) FROM rr_redemptions`))
	require.Zero(t, n)
}

func TestRecentPointsWaitFifteenMinutes(t *testing.T) {
	s := newTestStore(t)
	givePoints(t, s, "t1", "u1", 30, minutesAgo(60))
	givePoints(t, s, "t1", "u1", 30, minutesAgo(5))
	coffee := stockReward(t, s, "t1", "Coffee", 50, nil)

	// US1 AC2: 60P in the balance, 30P of it from five minutes ago.
	points, err := s.RedeemablePoints("t1", "u1", recentWindow)
	require.NoError(t, err)
	require.Equal(t, RedeemablePoints{Balance: 60, PendingRecent: 30, Redeemable: 30}, *points)

	_, _, err = ask(s, "t1", "u1", coffee, "k1")
	var short *NotEnoughPointsError
	require.ErrorAs(t, err, &short)
	require.Equal(t, 30, short.Redeemable)

	none, err := s.RedeemablePoints("t1", "nobody", recentWindow)
	require.NoError(t, err)
	require.Equal(t, RedeemablePoints{}, *none)
}

func TestRequestRedemptionPerPersonLimit(t *testing.T) {
	s := newTestStore(t)
	givePoints(t, s, "t1", "u1", 120, minutesAgo(60))
	givePoints(t, s, "t1", "u2", 30, minutesAgo(60))
	one, month := 1, "month"
	r := newReward("t1", "Monthly", 10)
	r.LimitCount, r.LimitPeriod = &one, &month
	monthly, err := s.CreateReward(r, "hr")
	require.NoError(t, err)

	thisMonth := minutesAgo(60 * 24)
	request := func(userID, key string, start int64) error {
		_, _, e := s.RequestRedemption(RedemptionRequest{
			TeamID: "t1", UserID: userID, RewardID: monthly.ID, ExpectedPrice: 10, RequestKey: key,
			PeriodStarts: map[string]int64{"month": start}, RecentWindow: recentWindow,
		})
		return e
	}

	require.NoError(t, request("u1", "k1", thisMonth))
	// US1 AC5.
	require.ErrorIs(t, request("u1", "k2", thisMonth), ErrRewardLimitReached)
	require.NoError(t, request("u2", "k3", thisMonth), "the limit is per person")

	// Rejected and canceled requests do not count.
	_, err = s.db.Exec(`UPDATE rr_redemptions SET status = 'rejected' WHERE user_id = 'u1'`)
	require.NoError(t, err)
	require.NoError(t, request("u1", "k4", thisMonth))
	_, err = s.db.Exec(`UPDATE rr_redemptions SET status = 'cancelled' WHERE request_key = 'k4'`)
	require.NoError(t, err)
	require.NoError(t, request("u1", "k5", thisMonth))

	// A new period starts counting again.
	require.NoError(t, request("u1", "k6", time.Now().Add(time.Hour).UnixMilli()))
}

func TestPriceChangeKeepsTheRequestedPrice(t *testing.T) {
	s := newTestStore(t)
	givePoints(t, s, "t1", "u1", 60, minutesAgo(60))
	coffee := stockReward(t, s, "t1", "Coffee", 50, nil)
	got, _, err := ask(s, "t1", "u1", coffee, "k1")
	require.NoError(t, err)

	// US4 AC6.
	price := 90
	_, err = s.UpdateReward("t1", coffee.ID, RewardPatch{Price: &price}, 5, "hr")
	require.NoError(t, err)
	stored, err := s.GetRedemption("t1", got.ID)
	require.NoError(t, err)
	require.Equal(t, 50, stored.Price)

	_, err = s.GetRedemption("t2", got.ID)
	require.ErrorIs(t, err, ErrRedemptionNotFound)
}

func TestConcurrentRequestsShareStockAndPoints(t *testing.T) {
	s := newTestStore(t)
	givePoints(t, s, "t1", "u1", 60, minutesAgo(60))
	givePoints(t, s, "t1", "u2", 60, minutesAgo(60))
	one := 1
	last := stockReward(t, s, "t1", "Last one", 10, &one)
	big := stockReward(t, s, "t1", "Big", 40, nil)

	// Two people, one item left.
	errs := runTogether(t, []func() error{
		func() error { _, _, e := ask(s, "t1", "u1", last, "a"); return e },
		func() error { _, _, e := ask(s, "t1", "u2", last, "b"); return e },
	})
	soldOut := 0
	for _, e := range errs {
		if errors.Is(e, ErrRewardSoldOut) {
			soldOut++
		} else {
			require.NoError(t, e)
		}
	}
	require.Equal(t, 1, soldOut)
	require.Equal(t, 0, *stockOf(t, s, "t1", last.ID))

	// One person, two items that together cost more than they have.
	other := stockReward(t, s, "t1", "Big too", 40, nil)
	balance := balanceOf(t, s, "t1", "u1")
	errs = runTogether(t, []func() error{
		func() error { _, _, e := ask(s, "t1", "u1", big, "c"); return e },
		func() error { _, _, e := ask(s, "t1", "u1", other, "d"); return e },
	})
	short := 0
	for _, e := range errs {
		var notEnough *NotEnoughPointsError
		if errors.As(e, &notEnough) {
			short++
		} else {
			require.NoError(t, e)
		}
	}
	if balance >= 40 {
		require.Equal(t, 1, short)
		require.Equal(t, balance-40, balanceOf(t, s, "t1", "u1"))
	}
	require.GreaterOrEqual(t, balanceOf(t, s, "t1", "u1"), 0)
	requireLedgerMatchesBalances(t, s)
}

func TestListMyRedemptions(t *testing.T) {
	s := newTestStore(t)
	givePoints(t, s, "t1", "u1", 120, minutesAgo(60))
	givePoints(t, s, "t1", "u2", 30, minutesAgo(60))
	coffee := stockReward(t, s, "t1", "Coffee", 10, nil)
	var ids []string
	for _, key := range []string{"k1", "k2", "k3"} {
		got, _, err := ask(s, "t1", "u1", coffee, key)
		require.NoError(t, err)
		ids = append(ids, got.ID)
	}
	_, _, err := ask(s, "t1", "u2", coffee, "other")
	require.NoError(t, err)
	// Same time for two of them: the ID breaks the tie.
	_, err = s.db.Exec(`UPDATE rr_redemptions SET requested_at = 1000 WHERE id = ANY($1)`, pq.Array(ids[:2]))
	require.NoError(t, err)

	page, err := s.ListMyRedemptions("t1", "u1", nil, 2)
	require.NoError(t, err)
	require.Len(t, page, 2)
	require.Equal(t, ids[2], page[0].ID, "newest first")
	last := page[1]
	rest, err := s.ListMyRedemptions("t1", "u1", &RecognitionCursor{CreatedAt: last.RequestedAt, ID: last.ID}, 2)
	require.NoError(t, err)
	require.Len(t, rest, 1)
	require.ElementsMatch(t, ids[:2], []string{last.ID, rest[0].ID})

	none, err := s.ListMyRedemptions("t2", "u1", nil, 20)
	require.NoError(t, err)
	require.Empty(t, none)
}

func TestMyRedemptionPeriodCounts(t *testing.T) {
	s := newTestStore(t)
	givePoints(t, s, "t1", "u1", 120, minutesAgo(60))
	one, three, month, year := 1, 3, "month", "year"
	m := newReward("t1", "Monthly", 10)
	m.LimitCount, m.LimitPeriod = &three, &month
	monthly, err := s.CreateReward(m, "hr")
	require.NoError(t, err)
	y := newReward("t1", "Yearly", 10)
	y.LimitCount, y.LimitPeriod = &one, &year
	yearly, err := s.CreateReward(y, "hr")
	require.NoError(t, err)
	free := stockReward(t, s, "t1", "Free", 10, nil)

	starts := map[string]int64{"month": 0, "quarter": 0, "year": 0}
	request := func(r *Reward, key string) {
		_, _, e := s.RequestRedemption(RedemptionRequest{TeamID: "t1", UserID: "u1", RewardID: r.ID,
			ExpectedPrice: r.Price, RequestKey: key, PeriodStarts: starts, RecentWindow: recentWindow})
		require.NoError(t, e)
	}
	request(monthly, "m1")
	request(monthly, "m2")
	request(yearly, "y1")
	request(free, "f1")
	_, err = s.db.Exec(`UPDATE rr_redemptions SET status = 'rejected' WHERE request_key = 'm2'`)
	require.NoError(t, err)

	counts, err := s.MyRedemptionPeriodCounts("t1", "u1", starts)
	require.NoError(t, err)
	require.Equal(t, map[string]int{monthly.ID: 1, yearly.ID: 1}, counts, "rejected ones and items without a limit do not count")

	// Each item counts from the start of its own period.
	later := map[string]int64{"month": time.Now().Add(time.Hour).UnixMilli(), "quarter": 0, "year": 0}
	counts, err = s.MyRedemptionPeriodCounts("t1", "u1", later)
	require.NoError(t, err)
	require.Equal(t, map[string]int{yearly.ID: 1}, counts)
}

func TestPointEntriesNameTheRedeemedItem(t *testing.T) {
	s := newTestStore(t)
	givePoints(t, s, "t1", "u1", 60, minutesAgo(60))
	coffee := stockReward(t, s, "t1", "Coffee", 50, nil)
	_, _, err := ask(s, "t1", "u1", coffee, "k1")
	require.NoError(t, err)

	entries, err := s.ListPointEntries("t1", "u1", nil, 10)
	require.NoError(t, err)
	require.Len(t, entries, 3)
	require.Equal(t, PointKindRedemption, entries[0].Kind)
	require.Equal(t, strPtr("Coffee"), entries[0].RewardName)
	require.Nil(t, entries[0].RecognitionID, "an exchange line is not about a recognition")
	for _, e := range entries[1:] {
		require.Equal(t, PointKindRecognition, e.Kind)
		require.NotNil(t, e.RecognitionID)
		require.Nil(t, e.RewardName)
	}
}

func TestOpenRedemptionCount(t *testing.T) {
	s := newTestStore(t)
	givePoints(t, s, "t1", "u1", 60, minutesAgo(60))
	coffee := stockReward(t, s, "t1", "Coffee", 10, nil)
	for _, key := range []string{"k1", "k2", "k3", "k4"} {
		_, _, err := ask(s, "t1", "u1", coffee, key)
		require.NoError(t, err)
	}
	_, err := s.db.Exec(`UPDATE rr_redemptions SET status = CASE request_key
		WHEN 'k2' THEN 'approved' WHEN 'k3' THEN 'fulfilled' WHEN 'k4' THEN 'rejected' ELSE status END`)
	require.NoError(t, err)

	n, err := s.OpenRedemptionCount("t1", "u1")
	require.NoError(t, err)
	require.Equal(t, 2, n, "requested and approved")
	n, err = s.OpenRedemptionCount("t2", "u1")
	require.NoError(t, err)
	require.Zero(t, n)
}

// requested makes u1 ask for an item; u1 had 100P an hour ago.
func requested(t *testing.T, s *SQLStore, r *Reward, key string) *Redemption {
	t.Helper()
	got, _, err := ask(s, "t1", "u1", r, key)
	require.NoError(t, err)
	return got
}

func change(s *SQLStore, d *Redemption, actor, to string, note *string) (*Redemption, error) {
	return s.ChangeRedemption(RedemptionChange{TeamID: d.TeamID, ID: d.ID, ActorID: actor, To: to, Note: note})
}

func TestApproveThenFulfill(t *testing.T) {
	s := newTestStore(t)
	givePoints(t, s, "t1", "u1", 100, minutesAgo(60))
	five := 5
	coffee := stockReward(t, s, "t1", "Coffee", 50, &five)
	d := requested(t, s, coffee, "k1")

	// US2 AC1: approved, with who and when; points and stock stay.
	got, err := change(s, d, "hr", RedemptionApproved, strPtr("tomorrow"))
	require.NoError(t, err)
	require.Equal(t, RedemptionApproved, got.Status)
	require.Equal(t, strPtr("hr"), got.DecidedBy)
	require.NotNil(t, got.DecidedAt)
	require.Equal(t, strPtr("tomorrow"), got.DecisionNote)
	require.Equal(t, 50, balanceOf(t, s, "t1", "u1"))
	require.Equal(t, 4, *stockOf(t, s, "t1", coffee.ID))

	// US2 AC2.
	got, err = change(s, d, "hr2", RedemptionFulfilled, nil)
	require.NoError(t, err)
	require.Equal(t, RedemptionFulfilled, got.Status)
	require.Equal(t, strPtr("hr2"), got.FulfilledBy)
	require.NotNil(t, got.FulfilledAt)
	require.Nil(t, got.FulfillMemo)
	require.Equal(t, strPtr("hr"), got.DecidedBy, "the approval stays")
	require.Equal(t, 50, balanceOf(t, s, "t1", "u1"))
	require.Empty(t, pointLines(t, s, PointKindRedemptionRefund))

	// US2 AC5: what is over stays over.
	for _, to := range []string{RedemptionApproved, RedemptionFulfilled, RedemptionRejected} {
		_, err = change(s, d, "hr", to, strPtr("x"))
		require.ErrorIs(t, err, ErrRedemptionDecided, to)
	}
	_, err = change(s, d, "u1", RedemptionCancelled, nil)
	require.ErrorIs(t, err, ErrRedemptionDecided)
}

func TestRejectGivesPointsAndStockBack(t *testing.T) {
	s := newTestStore(t)
	givePoints(t, s, "t1", "u1", 100, minutesAgo(60))
	five := 5
	coffee := stockReward(t, s, "t1", "Coffee", 30, &five)
	lunch := stockReward(t, s, "t1", "Lunch", 20, nil)
	waiting := requested(t, s, coffee, "k1")
	approved := requested(t, s, coffee, "k2")
	unlimited := requested(t, s, lunch, "k3")
	_, err := change(s, approved, "hr", RedemptionApproved, nil)
	require.NoError(t, err)
	require.Equal(t, 20, balanceOf(t, s, "t1", "u1"))

	// US2 AC4: a waiting one, and an approved one with the decision overwritten.
	got, err := change(s, waiting, "hr", RedemptionRejected, strPtr("out of beans"))
	require.NoError(t, err)
	require.Equal(t, RedemptionRejected, got.Status)
	require.Equal(t, strPtr("out of beans"), got.DecisionNote)
	got, err = change(s, approved, "hr2", RedemptionRejected, strPtr("gone"))
	require.NoError(t, err)
	require.Equal(t, strPtr("hr2"), got.DecidedBy)
	require.Equal(t, strPtr("gone"), got.DecisionNote)
	_, err = change(s, unlimited, "hr", RedemptionRejected, strPtr("no"))
	require.NoError(t, err)

	require.Equal(t, 100, balanceOf(t, s, "t1", "u1"))
	require.Equal(t, 5, *stockOf(t, s, "t1", coffee.ID))
	require.Nil(t, stockOf(t, s, "t1", lunch.ID), "unlimited stays unlimited")
	refunds := pointLines(t, s, PointKindRedemptionRefund)
	require.Len(t, refunds, 3)
	requireLedgerMatchesBalances(t, s)

	_, err = change(s, waiting, "hr", RedemptionRejected, strPtr("again"))
	require.ErrorIs(t, err, ErrRedemptionDecided)
	require.Len(t, pointLines(t, s, PointKindRedemptionRefund), 3, "refunded once")
}

// FR-020: hiding the item does not stop its requests from being handled or refunded.
func TestHiddenItemRequestsAreStillHandled(t *testing.T) {
	s := newTestStore(t)
	givePoints(t, s, "t1", "u1", 100, minutesAgo(60))
	five := 5
	coffee := stockReward(t, s, "t1", "Coffee", 30, &five)
	toCancel := requested(t, s, coffee, "k1")
	toReject := requested(t, s, coffee, "k2")
	toFulfill := requested(t, s, coffee, "k3")
	hidden := false
	_, err := s.UpdateReward("t1", coffee.ID, RewardPatch{Active: &hidden}, 1, "hr")
	require.NoError(t, err)

	_, err = change(s, toCancel, "u1", RedemptionCancelled, nil)
	require.NoError(t, err)
	_, err = change(s, toReject, "hr", RedemptionRejected, strPtr("gone"))
	require.NoError(t, err)
	_, err = change(s, toFulfill, "hr", RedemptionApproved, nil)
	require.NoError(t, err)
	got, err := change(s, toFulfill, "hr", RedemptionFulfilled, nil)
	require.NoError(t, err)
	require.Equal(t, RedemptionFulfilled, got.Status)

	require.Equal(t, 70, balanceOf(t, s, "t1", "u1"))
	require.Equal(t, 4, *stockOf(t, s, "t1", coffee.ID))
	requireLedgerMatchesBalances(t, s)
}

func TestCancelByTheRequesterOnly(t *testing.T) {
	s := newTestStore(t)
	givePoints(t, s, "t1", "u1", 100, minutesAgo(60))
	one := 1
	coffee := stockReward(t, s, "t1", "Coffee", 50, &one)
	d := requested(t, s, coffee, "k1")

	_, err := change(s, d, "hr", RedemptionCancelled, nil)
	require.ErrorIs(t, err, ErrRedemptionNotRequester)

	// US3 AC1.
	got, err := change(s, d, "u1", RedemptionCancelled, nil)
	require.NoError(t, err)
	require.Equal(t, RedemptionCancelled, got.Status)
	require.NotNil(t, got.CancelledAt)
	require.Nil(t, got.DecidedBy)
	require.Equal(t, 100, balanceOf(t, s, "t1", "u1"))
	require.Equal(t, 1, *stockOf(t, s, "t1", coffee.ID))

	// US3 AC2: once approved it cannot be canceled.
	again := requested(t, s, coffee, "k2")
	_, err = change(s, again, "hr", RedemptionApproved, nil)
	require.NoError(t, err)
	_, err = change(s, again, "u1", RedemptionCancelled, nil)
	require.ErrorIs(t, err, ErrRedemptionDecided)
	requireLedgerMatchesBalances(t, s)
}

func TestNoOneHandlesTheirOwnRequest(t *testing.T) {
	s := newTestStore(t)
	givePoints(t, s, "t1", "u1", 100, minutesAgo(60))
	coffee := stockReward(t, s, "t1", "Coffee", 50, nil)
	d := requested(t, s, coffee, "k1")

	// US2 AC8.
	for _, to := range []string{RedemptionApproved, RedemptionRejected, RedemptionFulfilled} {
		_, err := change(s, d, "u1", to, strPtr("x"))
		require.ErrorIs(t, err, ErrRedemptionOwnRequest, to)
	}
	_, err := s.ChangeRedemption(RedemptionChange{TeamID: "t2", ID: d.ID, ActorID: "hr", To: RedemptionApproved})
	require.ErrorIs(t, err, ErrRedemptionNotFound)
	_, err = s.ChangeRedemption(RedemptionChange{TeamID: "t1", ID: d.ID, ActorID: "hr", To: RedemptionRequested})
	require.Error(t, err)
	stored, err := s.GetRedemption("t1", d.ID)
	require.NoError(t, err)
	require.Equal(t, RedemptionRequested, stored.Status)
}

func TestListRedemptions(t *testing.T) {
	s := newTestStore(t)
	givePoints(t, s, "t1", "u1", 200, minutesAgo(60))
	givePoints(t, s, "t2", "u1", 60, minutesAgo(60))
	coffee := stockReward(t, s, "t1", "Coffee", 10, nil)
	lunch := stockReward(t, s, "t1", "Lunch", 10, nil)
	var ds []*Redemption
	for i := 0; i < 7; i++ {
		ds = append(ds, requested(t, s, coffee, fmt.Sprintf("k%d", i)))
	}
	other := requested(t, s, lunch, "lunch")
	elsewhere := stockReward(t, s, "t2", "Coffee", 10, nil)
	_, _, err := ask(s, "t2", "u1", elsewhere, "t2")
	require.NoError(t, err)
	// Times in order of the slice, a second apart.
	for i, d := range append(ds, other) {
		_, err = s.db.Exec(`UPDATE rr_redemptions SET requested_at = $1 WHERE id = $2`, 1000*(i+1), d.ID)
		require.NoError(t, err)
	}
	for _, d := range ds[2:4] {
		_, err = change(s, d, "hr", RedemptionApproved, nil)
		require.NoError(t, err)
	}
	for _, d := range ds[4:6] {
		_, err = change(s, d, "hr", RedemptionApproved, nil)
		require.NoError(t, err)
		_, err = change(s, d, "hr", RedemptionFulfilled, nil)
		require.NoError(t, err)
	}
	_, err = change(s, ds[6], "hr", RedemptionRejected, strPtr("no"))
	require.NoError(t, err)

	ids := func(items []*RedemptionListItem) []string {
		out := []string{}
		for _, it := range items {
			out = append(out, it.ID)
		}
		return out
	}

	open, err := s.ListRedemptions("t1", RedemptionViewOpen, nil, 20)
	require.NoError(t, err)
	require.Equal(t, []string{ds[0].ID, ds[1].ID, other.ID}, ids(open), "waiting, oldest first")
	require.Equal(t, 2, open[0].FulfilledCount, "u1 got Coffee twice")
	require.Equal(t, 0, open[2].FulfilledCount, "and Lunch never")

	page, err := s.ListRedemptions("t1", RedemptionViewOpen, nil, 2)
	require.NoError(t, err)
	last := page[1]
	rest, err := s.ListRedemptions("t1", RedemptionViewOpen, &RecognitionCursor{CreatedAt: last.RequestedAt, ID: last.ID}, 2)
	require.NoError(t, err)
	require.Equal(t, []string{other.ID}, ids(rest))

	approved, err := s.ListRedemptions("t1", RedemptionViewApproved, nil, 20)
	require.NoError(t, err)
	require.Equal(t, []string{ds[2].ID, ds[3].ID}, ids(approved))

	closed, err := s.ListRedemptions("t1", RedemptionViewClosed, nil, 20)
	require.NoError(t, err)
	require.Equal(t, []string{ds[6].ID, ds[5].ID, ds[4].ID}, ids(closed), "over, newest first")
	page, err = s.ListRedemptions("t1", RedemptionViewClosed, nil, 1)
	require.NoError(t, err)
	rest, err = s.ListRedemptions("t1", RedemptionViewClosed, &RecognitionCursor{CreatedAt: page[0].RequestedAt, ID: page[0].ID}, 5)
	require.NoError(t, err)
	require.Equal(t, []string{ds[5].ID, ds[4].ID}, ids(rest))

	_, err = s.ListRedemptions("t1", "everything", nil, 20)
	require.Error(t, err)
}

// Concurrency (US6 AC1~AC5, SC-001, SC-002). Each case runs its jobs at once against the real
// database; runTogether fails the test on a stuck lock.

// outcomes counts the jobs that succeeded and those refused with want.
func outcomes(t *testing.T, errs []error, want error) (ok, refused int) {
	t.Helper()
	for _, e := range errs {
		var notEnough *NotEnoughPointsError
		switch {
		case e == nil:
			ok++
		case errors.Is(e, want), errors.As(e, &notEnough) && want == nil:
			refused++
		default:
			require.NoError(t, e)
		}
	}
	return ok, refused
}

func requireNoMismatch(t *testing.T, s *SQLStore, teamID string) {
	t.Helper()
	off, err := s.PointMismatches(teamID)
	require.NoError(t, err)
	require.Empty(t, off)
}

func TestRaceThreeRequestsForMoreThanThePoints(t *testing.T) {
	s := newTestStore(t)
	givePoints(t, s, "t1", "u1", 100, minutesAgo(60))
	tumbler := stockReward(t, s, "t1", "Tumbler", 40, nil)

	jobs := []func() error{}
	for i := 0; i < 3; i++ {
		key := fmt.Sprintf("k%d", i)
		jobs = append(jobs, func() error { _, _, e := ask(s, "t1", "u1", tumbler, key); return e })
	}
	ok, short := outcomes(t, runTogether(t, jobs), nil)
	require.Equal(t, 2, ok)
	require.Equal(t, 1, short)
	require.Equal(t, 20, balanceOf(t, s, "t1", "u1"))
	requireNoMismatch(t, s, "t1")
}

func TestRaceFivePeopleForTheLastOne(t *testing.T) {
	s := newTestStore(t)
	one := 1
	last := stockReward(t, s, "t1", "Last one", 10, &one)
	jobs := []func() error{}
	for i := 0; i < 5; i++ {
		user := fmt.Sprintf("u%d", i)
		givePoints(t, s, "t1", user, 30, minutesAgo(60))
		jobs = append(jobs, func() error { _, _, e := ask(s, "t1", user, last, "k"); return e })
	}
	ok, soldOut := outcomes(t, runTogether(t, jobs), ErrRewardSoldOut)
	require.Equal(t, 1, ok)
	require.Equal(t, 4, soldOut)
	require.Equal(t, 0, *stockOf(t, s, "t1", last.ID))
	requireNoMismatch(t, s, "t1")
}

func TestRaceTwoHandlersRejectTogether(t *testing.T) {
	s := newTestStore(t)
	givePoints(t, s, "t1", "u1", 100, minutesAgo(60))
	three := 3
	coffee := stockReward(t, s, "t1", "Coffee", 50, &three)
	d := requested(t, s, coffee, "k1")

	ok, decided := outcomes(t, runTogether(t, []func() error{
		func() error { _, e := change(s, d, "m1", RedemptionRejected, strPtr("no")); return e },
		func() error { _, e := change(s, d, "m2", RedemptionRejected, strPtr("no")); return e },
	}), ErrRedemptionDecided)
	require.Equal(t, 1, ok)
	require.Equal(t, 1, decided)
	require.Len(t, pointLines(t, s, PointKindRedemptionRefund), 1, "one refund")
	require.Equal(t, 100, balanceOf(t, s, "t1", "u1"))
	require.Equal(t, 3, *stockOf(t, s, "t1", coffee.ID))
	requireNoMismatch(t, s, "t1")
}

func TestRaceCancelAndApprove(t *testing.T) {
	for i := 0; i < 5; i++ {
		s := newTestStore(t)
		givePoints(t, s, "t1", "u1", 100, minutesAgo(60))
		coffee := stockReward(t, s, "t1", "Coffee", 50, nil)
		d := requested(t, s, coffee, "k1")

		ok, decided := outcomes(t, runTogether(t, []func() error{
			func() error { _, e := change(s, d, "u1", RedemptionCancelled, nil); return e },
			func() error { _, e := change(s, d, "m1", RedemptionApproved, nil); return e },
		}), ErrRedemptionDecided)
		require.Equal(t, 1, ok, "only one of them")
		require.Equal(t, 1, decided)
		got, err := s.GetRedemption("t1", d.ID)
		require.NoError(t, err)
		if got.Status == RedemptionCancelled {
			require.Equal(t, 100, balanceOf(t, s, "t1", "u1"))
		} else {
			require.Equal(t, RedemptionApproved, got.Status)
			require.Equal(t, 50, balanceOf(t, s, "t1", "u1"))
		}
		requireNoMismatch(t, s, "t1")
	}
}

// A request and a refund of the same person and item cross their locks: the request takes the
// item then the balance, the rejection the request, the item, then the balance.
func TestRaceRequestWhileRejecting(t *testing.T) {
	s := newTestStore(t)
	givePoints(t, s, "t1", "u1", 100, minutesAgo(60))
	five := 5
	coffee := stockReward(t, s, "t1", "Coffee", 50, &five)
	first := requested(t, s, coffee, "k1")

	errs := runTogether(t, []func() error{
		func() error { _, _, e := ask(s, "t1", "u1", coffee, "k2"); return e },
		func() error { _, e := change(s, first, "m1", RedemptionRejected, strPtr("no")); return e },
	})
	for _, e := range errs {
		require.NoError(t, e)
	}
	require.Equal(t, 50, balanceOf(t, s, "t1", "u1"))
	require.Equal(t, 4, *stockOf(t, s, "t1", coffee.ID))
	requireNoMismatch(t, s, "t1")
}

// US6 AC3, AC4, SC-001: around the 15-minute edge a request that needs the new points and the
// cancel of the recognition that gave them never both succeed, so no balance goes below 0.
func TestRaceAtTheFifteenMinuteEdge(t *testing.T) {
	s := newTestStore(t)
	for i := 0; i < 12; i++ {
		team := fmt.Sprintf("edge%d", i)
		givePoints(t, s, team, "u1", 30, minutesAgo(60))
		// 30P received just around 15 minutes ago, give or take a little.
		at := time.Now().UnixMilli() - recentWindow + int64((i%6)-3)*40
		fresh := pointedRecognition(team, "sender-fresh", 30, at)
		fresh.PointsLimit.MonthStart = 0
		require.NoError(t, s.CreateRecognition(fresh, []string{"u1"}, nil))
		// Costs all 60P: only possible once the fresh points count.
		all := stockReward(t, s, team, "All of it", 60, nil)

		errs := runTogether(t, []func() error{
			func() error { _, _, e := ask(s, team, "u1", all, "k"); return e },
			func() error { return s.CancelRecognition(fresh.ID, recentWindow) },
		})
		for _, e := range errs {
			var notEnough *NotEnoughPointsError
			if e != nil && !errors.As(e, &notEnough) && !errors.Is(e, ErrEditWindowClosed) {
				require.NoError(t, e)
			}
		}
		require.False(t, errs[0] == nil && errs[1] == nil, "the request and the refund cannot both happen")
		require.GreaterOrEqual(t, balanceOf(t, s, team, "u1"), 0)
		requireNoMismatch(t, s, team)
	}
	requireLedgerMatchesBalances(t, s)
}

func TestRedemptionByKey(t *testing.T) {
	s := newTestStore(t)
	givePoints(t, s, "t1", "u1", 100, minutesAgo(60))
	coffee := stockReward(t, s, "t1", "Coffee", 30, nil)
	d := requested(t, s, coffee, "k1")

	got, err := s.RedemptionByKey("t1", "u1", "k1")
	require.NoError(t, err)
	require.Equal(t, d.ID, got.ID)
	for _, miss := range [][3]string{{"t1", "u1", "k2"}, {"t1", "u2", "k1"}, {"t2", "u1", "k1"}} {
		got, err = s.RedemptionByKey(miss[0], miss[1], miss[2])
		require.NoError(t, err)
		require.Nil(t, got, miss)
	}
}

// A refund at the stock ceiling keeps the stock there instead of failing the whole refund.
func TestRefundAtTheStockCeiling(t *testing.T) {
	s := newTestStore(t)
	givePoints(t, s, "t1", "u1", 100, minutesAgo(60))
	five := 5
	coffee := stockReward(t, s, "t1", "Coffee", 30, &five)
	d := requested(t, s, coffee, "k1")
	ceiling := 1_000_000
	_, err := s.UpdateReward("t1", coffee.ID, RewardPatch{Stock: &OptionalInt{Value: &ceiling}}, 1, "hr")
	require.NoError(t, err)

	_, err = change(s, d, "hr", RedemptionRejected, strPtr("no"))
	require.NoError(t, err)
	require.Equal(t, ceiling, *stockOf(t, s, "t1", coffee.ID))
	require.Equal(t, 100, balanceOf(t, s, "t1", "u1"))
}

// redemptionAudit returns the team's redemption audit lines, oldest first, with their detail
// decoded.
func redemptionAudit(t *testing.T, s *SQLStore, teamID string) ([]*AuditLine, []map[string]any) {
	t.Helper()
	lines, err := s.ListAuditLines(teamID, AuditFilter{Category: AuditCategoryRedemption}, nil, 50)
	require.NoError(t, err)
	for i, j := 0, len(lines)-1; i < j; i, j = i+1, j-1 {
		lines[i], lines[j] = lines[j], lines[i]
	}
	details := make([]map[string]any, len(lines))
	for i, l := range lines {
		require.NoError(t, json.Unmarshal(l.Detail.(json.RawMessage), &details[i]))
	}
	return lines, details
}

func TestRedemptionStepsAreAudited(t *testing.T) {
	s := newTestStore(t)
	givePoints(t, s, "t1", "u1", 200, minutesAgo(60))
	coffee := stockReward(t, s, "t1", "Coffee", 50, nil)

	d := requested(t, s, coffee, "k1")
	_, created, err := ask(s, "t1", "u1", coffee, "k1")
	require.NoError(t, err)
	require.False(t, created, "the same key again")
	_, err = change(s, d, "hr", RedemptionApproved, strPtr("tomorrow"))
	require.NoError(t, err)
	_, err = change(s, d, "hr2", RedemptionFulfilled, nil)
	require.NoError(t, err)
	_, err = change(s, d, "hr", RedemptionRejected, strPtr("late"))
	require.ErrorIs(t, err, ErrRedemptionDecided)

	lines, details := redemptionAudit(t, s, "t1")
	require.Len(t, lines, 3, "a repeated key and a refused change write nothing")
	type step struct{ action, actor, subject string }
	got := []step{}
	for _, l := range lines {
		got = append(got, step{l.Action, l.ActorID, l.SubjectID})
		require.Equal(t, "redemption", l.EntityType)
		require.Equal(t, d.ID, l.EntityID)
		require.NotZero(t, l.CreatedAt)
	}
	require.Equal(t, []step{
		{AuditActionRedemptionRequested, "u1", "u1"},
		{AuditActionRedemptionApproved, "hr", "u1"},
		{AuditActionRedemptionFulfilled, "hr2", "u1"},
	}, got)
	require.Equal(t, map[string]any{"reward_name": "Coffee", "price": float64(50)}, details[0])
	require.Equal(t, map[string]any{"reward_name": "Coffee", "price": float64(50), "note": "tomorrow"}, details[1])
	require.Equal(t, map[string]any{"reward_name": "Coffee", "price": float64(50)}, details[2], "no note, no note key")

	// Approved, then declined: both lines stay. A cancel is the requester's.
	d2 := requested(t, s, coffee, "k2")
	_, err = change(s, d2, "hr", RedemptionApproved, nil)
	require.NoError(t, err)
	_, err = change(s, d2, "hr2", RedemptionRejected, strPtr("out of stock"))
	require.NoError(t, err)
	d3 := requested(t, s, coffee, "k3")
	_, err = change(s, d3, "u1", RedemptionCancelled, nil)
	require.NoError(t, err)

	lines, details = redemptionAudit(t, s, "t1")
	require.Len(t, lines, 8)
	require.Equal(t, AuditActionRedemptionApproved, lines[4].Action)
	require.Equal(t, d2.ID, lines[4].EntityID)
	require.Equal(t, AuditActionRedemptionRejected, lines[5].Action)
	require.Equal(t, "hr2", lines[5].ActorID)
	require.Equal(t, map[string]any{"reward_name": "Coffee", "price": float64(50), "reason": "out of stock"}, details[5])
	require.Equal(t, AuditActionRedemptionCancelled, lines[7].Action)
	require.Equal(t, "u1", lines[7].ActorID)
	require.Equal(t, map[string]any{"reward_name": "Coffee", "price": float64(50)}, details[7])
}

// farFuture ends a range that takes in every delivery.
const farFuture = int64(1) << 60

// keptWon is what a request row keeps about a point's worth at delivery (020 data-model.md).
type keptWon struct {
	Recorded bool `db:"krw_recorded"`
	Value    *int `db:"fulfilled_krw_value"`
}

func keptWonOf(t *testing.T, s *SQLStore, id string) keptWon {
	t.Helper()
	var k keptWon
	require.NoError(t, s.db.Get(&k, `SELECT krw_recorded, fulfilled_krw_value FROM rr_redemptions WHERE id = $1`, id))
	return k
}

// setWon saves the team's won value of a point; nil clears it.
func setWon(t *testing.T, s *SQLStore, teamID string, value *int) {
	t.Helper()
	points := DefaultPointSettings()
	points.Enabled, points.KRWValue = true, value
	require.NoError(t, s.SaveTeamRecognitionSettings(&TeamRecognitionSettings{TeamID: teamID, Timezone: "UTC", UpdatedBy: "a1", UpdatedAt: 1, Points: &points}))
}

func deliver(t *testing.T, s *SQLStore, d *Redemption) {
	t.Helper()
	_, err := change(s, d, "hr", RedemptionApproved, nil)
	require.NoError(t, err)
	require.Equal(t, keptWon{}, keptWonOf(t, s, d.ID), "an approval keeps no won value")
	_, err = change(s, d, "hr", RedemptionFulfilled, strPtr("at the desk"))
	require.NoError(t, err)
}

func TestDeliveryKeepsThePointValue(t *testing.T) {
	s := newTestStore(t)
	givePoints(t, s, "t1", "u1", 500, minutesAgo(60))
	coffee := stockReward(t, s, "t1", "Coffee", 40, nil)

	// No settings row at all: nothing was set then, which is recorded as such.
	noRow := requested(t, s, coffee, "k0")
	deliver(t, s, noRow)
	require.Equal(t, keptWon{Recorded: true}, keptWonOf(t, s, noRow.ID))

	hundred, other := 100, 250
	setWon(t, s, "t2", &other)
	setWon(t, s, "t1", nil)
	unset := requested(t, s, coffee, "k1")
	deliver(t, s, unset)
	require.Equal(t, keptWon{Recorded: true}, keptWonOf(t, s, unset.ID))

	setWon(t, s, "t1", &hundred)
	valued := requested(t, s, coffee, "k2")
	deliver(t, s, valued)
	require.Equal(t, keptWon{Recorded: true, Value: &hundred}, keptWonOf(t, s, valued.ID), "this team's value")

	rejected := requested(t, s, coffee, "k3")
	_, err := change(s, rejected, "hr", RedemptionRejected, strPtr("no"))
	require.NoError(t, err)
	canceled := requested(t, s, coffee, "k4")
	_, err = change(s, canceled, "u1", RedemptionCancelled, nil)
	require.NoError(t, err)
	require.Equal(t, keptWon{}, keptWonOf(t, s, rejected.ID))
	require.Equal(t, keptWon{}, keptWonOf(t, s, canceled.ID))

	// SC-002: later changes of the setting move neither the lines nor the month.
	before, err := s.GetSettlement("t1", 0, farFuture, 50)
	require.NoError(t, err)
	require.Equal(t, SettlementPaid{SettlementCount: SettlementCount{Count: 3, Points: 120}, KRWAmount: won(4000), NoneCount: 2}, before.Paid)
	for _, v := range []*int{&other, nil, &hundred} {
		setWon(t, s, "t1", v)
		after, getErr := s.GetSettlement("t1", 0, farFuture, 50)
		require.NoError(t, getErr)
		require.Equal(t, before.Paid, after.Paid)
		require.Equal(t, before.Payouts, after.Payouts)
	}

	// The audit line has the value only when there was one.
	lines, details := redemptionAudit(t, s, "t1")
	delivered := map[string]map[string]any{}
	for i, l := range lines {
		if l.Action == AuditActionRedemptionFulfilled {
			delivered[l.EntityID] = details[i]
			continue
		}
		require.NotContains(t, details[i], "won_per_point", l.Action)
	}
	require.Equal(t, map[string]any{"reward_name": "Coffee", "price": float64(40), "note": "at the desk", "won_per_point": float64(100)}, delivered[valued.ID])
	require.NotContains(t, delivered[unset.ID], "won_per_point")
	require.NotContains(t, delivered[noRow.ID], "won_per_point")
}

func TestDeliveryIsUndoneWhenItCannotBeAudited(t *testing.T) {
	s := newTestStore(t)
	givePoints(t, s, "t1", "u1", 500, minutesAgo(60))
	hundred := 100
	setWon(t, s, "t1", &hundred)
	d := requested(t, s, stockReward(t, s, "t1", "Coffee", 40, nil), "k1")
	_, err := change(s, d, "hr", RedemptionApproved, nil)
	require.NoError(t, err)
	failAuditWrites(t, s)

	_, err = change(s, d, "hr", RedemptionFulfilled, nil)

	require.Error(t, err)
	got, err := s.GetRedemption("t1", d.ID)
	require.NoError(t, err)
	require.Equal(t, RedemptionApproved, got.Status)
	require.Nil(t, got.FulfilledAt)
	require.Equal(t, keptWon{}, keptWonOf(t, s, d.ID))
}
