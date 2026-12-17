package sqlstore

import (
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
	created, err := s.CreateReward(r)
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
	_, err = s.UpdateReward("t1", cheap.ID, RewardPatch{Price: &newPrice}, 5)
	require.NoError(t, err)
	_, _, err = ask(s, "t1", "u1", cheap, "k3")
	var changed *PriceChangedError
	require.ErrorAs(t, err, &changed)
	require.Equal(t, 20, changed.Price)

	// A hidden item, or one of another team, is not found.
	off := false
	_, err = s.UpdateReward("t1", cheap.ID, RewardPatch{Active: &off}, 6)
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
	monthly, err := s.CreateReward(r)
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
	_, err = s.UpdateReward("t1", coffee.ID, RewardPatch{Price: &price}, 5)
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
	monthly, err := s.CreateReward(m)
	require.NoError(t, err)
	y := newReward("t1", "Yearly", 10)
	y.LimitCount, y.LimitPeriod = &one, &year
	yearly, err := s.CreateReward(y)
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
