package main

import (
	"net/http"
	"sort"
	"strings"
	"testing"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/stretchr/testify/require"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// Tests for the reward catalog API (specs/018-reward-redemption/contracts/api.md, catalog).

// memRewards keeps reward items like the SQL store: active names are unique per team ignoring
// case, and lists put active items first, then sort by price and name.
type memRewards struct {
	items map[string]*sqlstore.Reward
}

func (m *memRecognitionStore) rewardNameTaken(r *sqlstore.Reward) bool {
	for _, other := range m.rewards.items {
		if other.ID != r.ID && other.TeamID == r.TeamID && other.Active && r.Active && strings.EqualFold(other.Name, r.Name) {
			return true
		}
	}
	return false
}

func (m *memRecognitionStore) CreateReward(r *sqlstore.Reward) (*sqlstore.Reward, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	created := *r
	if created.ID == "" {
		created.ID = model.NewId()
	}
	if m.rewardNameTaken(&created) {
		return nil, sqlstore.ErrRewardNameTaken
	}
	if m.rewards.items == nil {
		m.rewards.items = map[string]*sqlstore.Reward{}
	}
	stored := created
	m.rewards.items[created.ID] = &stored
	return &created, nil
}

func (m *memRecognitionStore) GetReward(teamID, id string) (*sqlstore.Reward, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	r, ok := m.rewards.items[id]
	if !ok || r.TeamID != teamID {
		return nil, sqlstore.ErrRewardNotFound
	}
	out := *r
	return &out, nil
}

func (m *memRecognitionStore) UpdateReward(teamID, id string, patch sqlstore.RewardPatch, at int64) (*sqlstore.Reward, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	r, ok := m.rewards.items[id]
	if !ok || r.TeamID != teamID {
		return nil, sqlstore.ErrRewardNotFound
	}
	updated := *r
	if patch.Name != nil {
		updated.Name = *patch.Name
	}
	if patch.Description != nil {
		updated.Description = *patch.Description
	}
	if patch.Emoji != nil {
		updated.Emoji = nil
		if *patch.Emoji != "" {
			e := *patch.Emoji
			updated.Emoji = &e
		}
	}
	if patch.Price != nil {
		updated.Price = *patch.Price
	}
	if patch.Stock != nil {
		updated.Stock = patch.Stock.Value
	}
	if patch.Limit != nil {
		updated.LimitCount, updated.LimitPeriod = patch.Limit.Count, patch.Limit.Period
	}
	if patch.FulfillNote != nil {
		updated.FulfillNote = *patch.FulfillNote
	}
	if patch.Active != nil {
		updated.Active = *patch.Active
	}
	updated.UpdatedAt = at
	if m.rewardNameTaken(&updated) {
		return nil, sqlstore.ErrRewardNameTaken
	}
	*r = updated
	out := updated
	return &out, nil
}

func (m *memRecognitionStore) ListRewards(teamID string, includeInactive bool) ([]*sqlstore.Reward, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []*sqlstore.Reward{}
	for _, r := range m.rewards.items {
		if r.TeamID == teamID && (includeInactive || r.Active) {
			c := *r
			out = append(out, &c)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.Active != b.Active {
			return a.Active
		}
		if a.Price != b.Price {
			return a.Price < b.Price
		}
		return a.Name < b.Name
	})
	return out, nil
}

// newRewardEnv is a recognition env where HR2 is the team's reward manager.
func newRewardEnv(t *testing.T) *recognitionEnv {
	t.Helper()
	env := newRecognitionEnv(t)
	env.addCelebrationPeople()
	env.mem.rewardManagers = map[string][]string{rrTeam: {rrHR2}}
	for _, u := range []string{rrHR1, rrHR2, rrGuest, rrBotID} {
		env.api.On("HasPermissionToTeam", u, rrOtherTeamID, model.PermissionManageTeam).Return(false).Maybe()
	}
	return env
}

func (e *recognitionEnv) setRewardPoints(enabled bool, krw *int) {
	e.t.Helper()
	settings, err := e.mem.GetTeamRecognitionSettings(rrTeam)
	require.NoError(e.t, err)
	settings.Points.Enabled = enabled
	settings.Points.KRWValue = krw
	require.NoError(e.t, e.mem.SaveTeamRecognitionSettings(settings))
}

func rewardsPath(teamID, query string) string {
	path := "/rewards?team_id=" + teamID
	if query != "" {
		path += "&" + query
	}
	return path
}

func rewardItems(t *testing.T, body map[string]any) []string {
	t.Helper()
	names := []string{}
	for _, item := range body["items"].([]any) {
		names = append(names, item.(map[string]any)["name"].(string))
	}
	return names
}

func TestCreateRewardWithNameAndPrice(t *testing.T) {
	env := newRewardEnv(t)

	rec := env.do(http.MethodPost, rewardsPath(rrTeam, ""), rrHR2, map[string]any{"name": " Coffee ", "price": 50})
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	body := decodeJSON(t, rec)
	require.Len(t, body["id"], 26)
	delete(body, "id")
	// US4 AC1: unlimited stock, no limit, active, no image (the gift icon shows).
	require.Equal(t, map[string]any{
		"name": "Coffee", "description": "", "emoji": nil, "image_url": nil, "price": float64(50),
		"stock": nil, "limit_count": nil, "limit_period": nil, "fulfill_note": "", "active": true,
	}, body)
}

func TestRewardWritesNeedAManager(t *testing.T) {
	env := newRewardEnv(t)
	item := map[string]any{"name": "Coffee", "price": 50}

	for _, user := range []string{rrMember, rrHR1, rrGuest, rrOutsider, rrLeftMember} {
		requireRecognitionError(t, env.do(http.MethodPost, rewardsPath(rrTeam, ""), user, item), http.StatusForbidden, "rr.forbidden", "")
	}
	for _, user := range []string{rrAdmin, rrSysadmin, rrHR2} {
		item["name"] = "Coffee " + user
		require.Equal(t, http.StatusCreated, env.do(http.MethodPost, rewardsPath(rrTeam, ""), user, item).Code, user)
	}

	// US4 AC8: a manager of this team cannot write to another team.
	requireRecognitionError(t, env.do(http.MethodPost, rewardsPath(rrOtherTeamID, ""), rrHR2, item), http.StatusForbidden, "rr.forbidden", "")
	requireRecognitionError(t, env.do(http.MethodPost, rewardsPath("team", ""), rrHR2, item), http.StatusBadRequest, "rr.request.invalid", "")
}

func TestRewardInputErrors(t *testing.T) {
	env := newRewardEnv(t)
	require.Equal(t, http.StatusCreated, env.do(http.MethodPost, rewardsPath(rrTeam, ""), rrHR2, map[string]any{"name": "Coffee", "price": 50}).Code)

	// US4 AC4.
	requireRecognitionError(t, env.do(http.MethodPost, rewardsPath(rrTeam, ""), rrHR2, map[string]any{"name": "Tea", "price": 0}),
		http.StatusBadRequest, "rr.rewards.price_range", "price")
	requireRecognitionError(t, env.do(http.MethodPost, rewardsPath(rrTeam, ""), rrHR2, map[string]any{"name": strings.Repeat("a", 65), "price": 5}),
		http.StatusBadRequest, "rr.rewards.name_length", "name")
	requireRecognitionError(t, env.do(http.MethodPost, rewardsPath(rrTeam, ""), rrHR2, map[string]any{"name": "coffee", "price": 5}),
		http.StatusConflict, "rr.rewards.name_taken", "name")
	requireRecognitionError(t, env.do(http.MethodPost, rewardsPath(rrTeam, ""), rrHR2, map[string]any{"name": "Tea", "price": 5, "limit_count": 1}),
		http.StatusBadRequest, "rr.rewards.limit_invalid", "limit_count")
	requireRecognitionError(t, env.do(http.MethodPost, rewardsPath(rrTeam, ""), rrHR2, map[string]any{"name": "Tea", "price": "5"}),
		http.StatusBadRequest, "rr.request.invalid", "")
}

func TestListRewards(t *testing.T) {
	env := newRewardEnv(t)
	for _, item := range []map[string]any{
		{"name": "Lunch", "price": 100},
		{"name": "Coffee", "price": 50},
		{"name": "Old mug", "price": 10, "active": false},
	} {
		require.Equal(t, http.StatusCreated, env.do(http.MethodPost, rewardsPath(rrTeam, ""), rrHR2, item).Code)
	}

	// Points off: members see nothing, managers still see the catalog.
	body := decodeJSON(t, env.do(http.MethodGet, rewardsPath(rrTeam, ""), rrMember, nil))
	require.Equal(t, []string{}, rewardItems(t, body))
	require.Equal(t, []string{"Coffee", "Lunch"}, rewardItems(t, decodeJSON(t, env.do(http.MethodGet, rewardsPath(rrTeam, ""), rrHR2, nil))))

	krw := 100
	env.setRewardPoints(true, &krw)
	body = decodeJSON(t, env.do(http.MethodGet, rewardsPath(rrTeam, ""), rrMember, nil))
	require.Equal(t, []string{"Coffee", "Lunch"}, rewardItems(t, body), "active only, by price")
	require.Equal(t, float64(100), body["krw_value"], "US4 AC7")

	requireRecognitionError(t, env.do(http.MethodGet, rewardsPath(rrTeam, "include_inactive=1"), rrMember, nil), http.StatusForbidden, "rr.forbidden", "")
	body = decodeJSON(t, env.do(http.MethodGet, rewardsPath(rrTeam, "include_inactive=1"), rrHR2, nil))
	require.Equal(t, []string{"Coffee", "Lunch", "Old mug"}, rewardItems(t, body), "hidden items last")

	for _, user := range []string{rrGuest, rrOutsider, rrLeftMember} {
		requireRecognitionError(t, env.do(http.MethodGet, rewardsPath(rrTeam, ""), user, nil), http.StatusForbidden, "rr.forbidden", "")
	}

	env.setRewardPoints(true, nil)
	body = decodeJSON(t, env.do(http.MethodGet, rewardsPath(rrTeam, ""), rrMember, nil))
	require.Contains(t, body, "krw_value")
	require.Nil(t, body["krw_value"], "no KRW value set")
}

func TestUpdateReward(t *testing.T) {
	env := newRewardEnv(t)
	created := decodeJSON(t, env.do(http.MethodPost, rewardsPath(rrTeam, ""), rrHR2,
		map[string]any{"name": "Coffee", "price": 50, "stock": 10, "limit_count": 1, "limit_period": "month", "emoji": "coffee"}))
	id := created["id"].(string)
	path := "/rewards/" + id + "?team_id=" + rrTeam

	rec := env.do(http.MethodPatch, path, rrHR2, map[string]any{"price": 70})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	body := decodeJSON(t, rec)
	require.Equal(t, float64(70), body["price"])
	require.Equal(t, float64(10), body["stock"], "fields not sent stay")
	require.Equal(t, "coffee", body["emoji"])

	// Sending null clears stock and the limit; an empty emoji clears the emoji.
	body = decodeJSON(t, env.do(http.MethodPatch, path, rrHR2, map[string]any{"stock": nil, "limit_count": nil, "limit_period": nil, "emoji": ""}))
	require.Nil(t, body["stock"])
	require.Nil(t, body["limit_count"])
	require.Nil(t, body["limit_period"])
	require.Nil(t, body["emoji"])

	// The merged item is checked: a count without a period is refused.
	requireRecognitionError(t, env.do(http.MethodPatch, path, rrHR2, map[string]any{"limit_count": 2}),
		http.StatusBadRequest, "rr.rewards.limit_invalid", "limit_count")

	body = decodeJSON(t, env.do(http.MethodPatch, path, rrHR2, map[string]any{"active": false}))
	require.Equal(t, false, body["active"])

	requireRecognitionError(t, env.do(http.MethodPatch, path, rrMember, map[string]any{"price": 1}), http.StatusForbidden, "rr.forbidden", "")

	// An item of another team is not found through this team.
	other, err := env.mem.CreateReward(&sqlstore.Reward{TeamID: rrOtherTeamID, Name: "Elsewhere", Price: 5, Active: true})
	require.NoError(t, err)
	requireRecognitionError(t, env.do(http.MethodPatch, "/rewards/"+other.ID+"?team_id="+rrTeam, rrHR2, map[string]any{"price": 1}),
		http.StatusNotFound, "rr.rewards.not_found", "")
}
