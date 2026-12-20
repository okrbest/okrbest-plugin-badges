package main

import (
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"testing"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// Tests for the redemption API (specs/018-reward-redemption/contracts/api.md, 교환 신청). The SQL
// store's own rules are tested against a real database in sqlstore; this memory store only keeps
// requests, so that the API's checks and answers can be seen.

type memRedemptions struct {
	items []*sqlstore.Redemption
	// redeemable is what each person can spend; pending is what they got in the last 15 minutes.
	redeemable map[string]int
	pending    map[string]int
	// fail, when set, is what the next request gets.
	fail error
	last sqlstore.RedemptionRequest
}

func (m *memRecognitionStore) RedemptionByKey(teamID, userID, key string) (*sqlstore.Redemption, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, r := range m.redemptions.items {
		if r.TeamID == teamID && r.UserID == userID && r.RequestKey == key {
			out := *r
			return &out, nil
		}
	}
	return nil, nil
}

func (m *memRecognitionStore) RequestRedemption(req sqlstore.RedemptionRequest) (*sqlstore.Redemption, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.redemptions.last = req
	if err := m.redemptions.fail; err != nil {
		m.redemptions.fail = nil
		return nil, false, err
	}
	for _, r := range m.redemptions.items {
		if r.TeamID == req.TeamID && r.UserID == req.UserID && r.RequestKey == req.RequestKey {
			out := *r
			return &out, false, nil
		}
	}
	reward, ok := m.rewards.items[req.RewardID]
	if !ok || reward.TeamID != req.TeamID || !reward.Active {
		return nil, false, sqlstore.ErrRewardNotFound
	}
	if reward.Price != req.ExpectedPrice {
		return nil, false, &sqlstore.PriceChangedError{Price: reward.Price}
	}
	r := &sqlstore.Redemption{
		ID: model.NewId(), TeamID: req.TeamID, UserID: req.UserID, RewardID: reward.ID, RewardName: reward.Name,
		Price: reward.Price, Status: sqlstore.RedemptionRequested, RequestKey: req.RequestKey,
		RequestedAt: model.GetMillis() + int64(len(m.redemptions.items)),
	}
	m.redemptions.items = append(m.redemptions.items, r)
	out := *r
	return &out, true, nil
}

func (m *memRecognitionStore) RedeemablePoints(teamID, userID string, _ int64) (*sqlstore.RedeemablePoints, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	n, pending := m.redemptions.redeemable[userID], m.redemptions.pending[userID]
	return &sqlstore.RedeemablePoints{Balance: n + pending, PendingRecent: pending, Redeemable: n}, nil
}

func (m *memRecognitionStore) OpenRedemptionCount(teamID, userID string) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	n := 0
	for _, r := range m.redemptions.items {
		if r.TeamID == teamID && r.UserID == userID &&
			(r.Status == sqlstore.RedemptionRequested || r.Status == sqlstore.RedemptionApproved) {
			n++
		}
	}
	return n, nil
}

func (m *memRecognitionStore) GetRedemption(teamID, id string) (*sqlstore.Redemption, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, r := range m.redemptions.items {
		if r.ID == id && r.TeamID == teamID {
			out := *r
			return &out, nil
		}
	}
	return nil, sqlstore.ErrRedemptionNotFound
}

func (m *memRecognitionStore) ListMyRedemptions(teamID, userID string, before *sqlstore.RecognitionCursor, limit int) ([]*sqlstore.Redemption, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []*sqlstore.Redemption{}
	for _, r := range m.redemptions.items {
		if r.TeamID != teamID || r.UserID != userID {
			continue
		}
		if before != nil && (r.RequestedAt > before.CreatedAt || (r.RequestedAt == before.CreatedAt && r.ID >= before.ID)) {
			continue
		}
		c := *r
		out = append(out, &c)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].RequestedAt != out[j].RequestedAt {
			return out[i].RequestedAt > out[j].RequestedAt
		}
		return out[i].ID > out[j].ID
	})
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func (m *memRecognitionStore) MyRedemptionPeriodCounts(teamID, userID string, _ map[string]int64) (map[string]int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	counts := map[string]int{}
	for _, r := range m.redemptions.items {
		reward := m.rewards.items[r.RewardID]
		if r.TeamID == teamID && r.UserID == userID && reward != nil && reward.LimitPeriod != nil &&
			r.Status != sqlstore.RedemptionRejected && r.Status != sqlstore.RedemptionCancelled {
			counts[r.RewardID]++
		}
	}
	return counts, nil
}

// recordDMs answers DM channel lookups with "dm-<user ID>" and records the posts.
func (e *recognitionEnv) recordDMs() {
	e.api.On("GetTeam", rrTeam).Return(&model.Team{Id: rrTeam, Name: "dev"}, nil).Maybe()
	e.api.On("GetDirectChannel", "bot", mock.Anything).Return(func(_, other string) *model.Channel {
		return &model.Channel{Id: "dm-" + other}
	}, nil).Maybe()
	e.dms = e.capturePosts()
}

// dmsTo returns the messages sent to userID.
func (e *recognitionEnv) dmsTo(userID string) []string {
	e.mu.Lock()
	defer e.mu.Unlock()
	out := []string{}
	for _, post := range *e.dms {
		if post.ChannelId == "dm-"+userID {
			out = append(out, post.Message)
		}
	}
	return out
}

func redemptionsPath(teamID, query string) string {
	path := "/redemptions?team_id=" + teamID
	if query != "" {
		path += "&" + query
	}
	return path
}

func (e *recognitionEnv) redeem(userID, rewardID string, price int, key string) *httptest.ResponseRecorder {
	return e.do(http.MethodPost, redemptionsPath(rrTeam, ""), userID,
		map[string]any{"reward_id": rewardID, "expected_price": price, "request_key": key})
}

// rewardWithPoints is a reward env with points on, one 50P item and rrMember able to spend 120P.
func rewardWithPoints(t *testing.T) (*recognitionEnv, string) {
	env := newRewardEnv(t)
	env.setRewardPoints(true, nil)
	env.mem.redemptions.redeemable = map[string]int{rrMember: 120}
	env.recordDMs()
	return env, env.newReward("Coffee")
}

func TestRequestRedemptionAPI(t *testing.T) {
	env, coffee := rewardWithPoints(t)

	rec := env.redeem(rrMember, coffee, 50, "key-1")
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	body := decodeJSON(t, rec)
	got := body["redemption"].(map[string]any)
	require.Equal(t, coffee, got["reward_id"])
	require.Equal(t, "Coffee", got["reward_name"])
	require.EqualValues(t, 50, got["price"])
	require.Equal(t, "requested", got["status"])
	require.NotZero(t, got["requested_at"])
	require.Equal(t, true, got["mine"])
	require.EqualValues(t, 120, body["redeemable"])

	req := env.mem.redemptions.last
	require.Equal(t, sqlstore.RedemptionRequest{
		TeamID: rrTeam, UserID: rrMember, RewardID: coffee, ExpectedPrice: 50, RequestKey: "key-1",
		PeriodStarts: req.PeriodStarts, RecentWindow: recognitionEditWindow,
	}, req)
	require.Len(t, req.PeriodStarts, 3)
	for _, period := range []string{"month", "quarter", "year"} {
		require.Positive(t, req.PeriodStarts[period], period)
	}

	// US1 AC6: the same key answers 200 with the same request.
	rec = env.redeem(rrMember, coffee, 50, "key-1")
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Equal(t, got["id"], decodeJSON(t, rec)["redemption"].(map[string]any)["id"])
	require.Len(t, env.mem.redemptions.items, 1)
}

func TestRequestRedemptionAPIRefusals(t *testing.T) {
	env, coffee := rewardWithPoints(t)
	errorOf := func(rec *httptest.ResponseRecorder) (int, string, any) {
		body := decodeJSON(t, rec)
		return rec.Code, body["id"].(string), body["existing_value"]
	}

	for _, key := range []string{"", strings.Repeat("a", 65), "has space", "slash/no"} {
		code, id, _ := errorOf(env.redeem(rrMember, coffee, 50, key))
		require.Equal(t, http.StatusBadRequest, code, key)
		require.Equal(t, rrErrRequestInvalid, id, key)
	}
	code, id, _ := errorOf(env.redeem(rrMember, "not-an-id", 50, "k"))
	require.Equal(t, http.StatusBadRequest, code)
	require.Equal(t, rrErrRequestInvalid, id)
	for _, u := range []string{rrGuest, rrOutsider, rrLeftMember} {
		code, _, _ = errorOf(env.redeem(u, coffee, 50, "k"))
		require.Equal(t, http.StatusForbidden, code, u)
	}

	for _, c := range []struct {
		fail     error
		status   int
		id       string
		existing any
	}{
		{sqlstore.ErrRewardSoldOut, http.StatusConflict, rrErrRedemptionSoldOut, nil},
		{sqlstore.ErrRewardLimitReached, http.StatusConflict, rrErrRedemptionLimitReached, nil},
		{&sqlstore.NotEnoughPointsError{Redeemable: 30}, http.StatusConflict, rrErrRedemptionNotEnoughPoints, float64(30)},
		{&sqlstore.PriceChangedError{Price: 70}, http.StatusConflict, rrErrRedemptionPriceChanged, float64(70)},
		{sqlstore.ErrRewardNotFound, http.StatusNotFound, rrErrRewardNotFound, nil},
	} {
		env.mem.redemptions.fail = c.fail
		code, id, existing := errorOf(env.redeem(rrMember, coffee, 50, "k"))
		require.Equal(t, c.status, code, c.id)
		require.Equal(t, c.id, id)
		require.Equal(t, c.existing, existing, c.id)
	}

	// US1 AC8: no one but the requester could handle it.
	env.mem.rewardManagers = map[string][]string{}
	env.teamMembers([]*model.TeamMember{{TeamId: rrTeam, UserId: rrAdmin, SchemeAdmin: true}})
	code, id, _ = errorOf(env.redeem(rrAdmin, coffee, 50, "k"))
	require.Equal(t, http.StatusConflict, code)
	require.Equal(t, rrErrRedemptionNoHandler, id)

	// Points off: nothing can be requested.
	env.setRewardPoints(false, nil)
	code, id, _ = errorOf(env.redeem(rrMember, coffee, 50, "k"))
	require.Equal(t, http.StatusConflict, code)
	require.Equal(t, rrErrRedemptionPointsDisabled, id)
	require.Empty(t, env.mem.redemptions.items)
}

func TestListMyRedemptionsAPI(t *testing.T) {
	env, coffee := rewardWithPoints(t)
	env.mem.redemptions.redeemable[rrHR1] = 120
	for i := 0; i < 21; i++ {
		require.Equal(t, http.StatusCreated, env.redeem(rrMember, coffee, 50, "k"+strings.Repeat("x", i)).Code)
	}
	require.Equal(t, http.StatusCreated, env.redeem(rrHR1, coffee, 50, "other").Code)

	body := decodeJSON(t, env.do(http.MethodGet, redemptionsPath(rrTeam, "mine=1"), rrMember, nil))
	items := body["items"].([]any)
	require.Len(t, items, 20)
	first := items[0].(map[string]any)
	require.Equal(t, "Coffee", first["reward_name"])
	require.Equal(t, true, first["mine"])
	require.NotContains(t, first, "user")
	require.NotContains(t, first, "fulfilled_count")
	cursor := body["next_cursor"].(string)
	require.NotEmpty(t, cursor)

	// The rest, still with points off: people keep seeing their own requests.
	env.setRewardPoints(false, nil)
	body = decodeJSON(t, env.do(http.MethodGet, redemptionsPath(rrTeam, "mine=1&cursor="+cursor), rrMember, nil))
	require.Len(t, body["items"].([]any), 1)
	require.Equal(t, "", body["next_cursor"])

	require.Equal(t, http.StatusBadRequest, env.do(http.MethodGet, redemptionsPath(rrTeam, "mine=1&cursor=bad"), rrMember, nil).Code)
	require.Equal(t, http.StatusForbidden, env.do(http.MethodGet, redemptionsPath(rrTeam, "mine=1"), rrGuest, nil).Code)
}

func TestListRewardsMyPeriodCount(t *testing.T) {
	env, coffee := rewardWithPoints(t)
	rec := env.do(http.MethodPost, rewardsPath(rrTeam, ""), rrHR2,
		map[string]any{"name": "Monthly", "price": 10, "limit_count": 2, "limit_period": "month"})
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	monthly := decodeJSON(t, rec)["id"].(string)
	require.Equal(t, http.StatusCreated, env.redeem(rrMember, monthly, 10, "m1").Code)
	require.Equal(t, http.StatusCreated, env.redeem(rrMember, coffee, 50, "c1").Code)

	counts := map[string]any{}
	for _, item := range decodeJSON(t, env.do(http.MethodGet, rewardsPath(rrTeam, ""), rrMember, nil))["items"].([]any) {
		it := item.(map[string]any)
		counts[it["name"].(string)] = it["my_period_count"]
	}
	require.Equal(t, map[string]any{"Monthly": float64(1), "Coffee": float64(0)}, counts)
}

// A retry of a stored request gets that request back even when points went off or the last
// handler left in between: the points are already taken (FR-013, review 018).
func TestRequestRedemptionRetryAfterPointsOff(t *testing.T) {
	env, coffee := rewardWithPoints(t)
	rec := env.redeem(rrMember, coffee, 50, "retry-1")
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	id := decodeJSON(t, rec)["redemption"].(map[string]any)["id"]

	env.setRewardPoints(false, nil)
	rec = env.redeem(rrMember, coffee, 50, "retry-1")
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Equal(t, id, decodeJSON(t, rec)["redemption"].(map[string]any)["id"])
	require.Len(t, env.mem.redemptions.items, 1)

	env.setRewardPoints(true, nil)
	env.mem.rewardManagers = map[string][]string{}
	env.teamMembers([]*model.TeamMember{{TeamId: rrTeam, UserId: rrMember}})
	rec = env.redeem(rrMember, coffee, 50, "retry-1")
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Equal(t, id, decodeJSON(t, rec)["redemption"].(map[string]any)["id"])

	// A new key still meets the checks.
	requireRecognitionError(t, env.redeem(rrMember, coffee, 50, "retry-2"), http.StatusConflict, rrErrRedemptionNoHandler, "")
}

// A system admin outside the team may manage the catalog, but the points they left behind wait
// for another admin to settle them (specs/022-departed-points FR-005).
func TestRequestRedemptionAPIRefusesSomeoneWhoLeft(t *testing.T) {
	env, coffee := rewardWithPoints(t)
	env.mem.redemptions.redeemable[rrSysadmin] = 120

	requireRecognitionError(t, env.redeem(rrSysadmin, coffee, 50, "left-1"), http.StatusForbidden, rrErrForbidden, "")
	require.Empty(t, env.mem.redemptions.items)
	require.Empty(t, *env.dms)

	// A retry of a request they made before leaving still gets it back.
	env.mem.redemptions.items = append(env.mem.redemptions.items, &sqlstore.Redemption{
		ID: model.NewId(), TeamID: rrTeam, UserID: rrSysadmin, RewardID: coffee, Price: 50,
		Status: sqlstore.RedemptionRequested, RequestKey: "before",
	})
	require.Equal(t, http.StatusOK, env.redeem(rrSysadmin, coffee, 50, "before").Code)
}
