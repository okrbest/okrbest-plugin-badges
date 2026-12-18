package main

import "github.com/larkox/mattermost-plugin-badges/server/sqlstore"

// RewardStore holds the reward items, redemptions and reward managers of 018
// (specs/018-reward-redemption/data-model.md). Point changes of a redemption happen in the same
// transaction as the redemption.
type RewardStore interface {
	// RewardManagerIDs lists the team's reward managers, who may have left (research R8).
	RewardManagerIDs(teamID string) ([]string, error)

	CreateReward(r *sqlstore.Reward, actorID string) (*sqlstore.Reward, error)
	GetReward(teamID, id string) (*sqlstore.Reward, error)
	UpdateReward(teamID, id string, patch sqlstore.RewardPatch, at int64, actorID string) (*sqlstore.Reward, error)
	// ListRewards returns the team's items, active first, then by price and name.
	ListRewards(teamID string, includeInactive bool) ([]*sqlstore.Reward, error)

	PutRewardImage(teamID, id, contentType string, data []byte, at int64, actorID string) error
	DeleteRewardImage(teamID, id string, at int64, actorID string) error
	GetRewardImage(teamID, id string) (*sqlstore.RewardImage, error)

	// RequestRedemption takes the price and one of the stock; false means the same key was used.
	RequestRedemption(req sqlstore.RedemptionRequest) (*sqlstore.Redemption, bool, error)
	RedemptionByKey(teamID, userID, key string) (*sqlstore.Redemption, error)
	RedeemablePoints(teamID, userID string, recentWindow int64) (*sqlstore.RedeemablePoints, error)
	GetRedemption(teamID, id string) (*sqlstore.Redemption, error)
	// ListMyRedemptions lists the person's requests, newest first.
	ListMyRedemptions(teamID, userID string, before *sqlstore.RecognitionCursor, limit int) ([]*sqlstore.Redemption, error)
	// MyRedemptionPeriodCounts counts the person's requests toward each limited item this period.
	MyRedemptionPeriodCounts(teamID, userID string, periodStarts map[string]int64) (map[string]int, error)
	// OpenRedemptionCount counts the person's requested and approved requests.
	OpenRedemptionCount(teamID, userID string) (int, error)
	// ChangeRedemption approves, fulfills, rejects or cancels a request; rejecting and canceling
	// give the price and the stock back.
	ChangeRedemption(c sqlstore.RedemptionChange) (*sqlstore.Redemption, error)
	// ListRedemptions lists the team's requests of a view for the requests tab.
	ListRedemptions(teamID, view string, after *sqlstore.RecognitionCursor, limit int) ([]*sqlstore.RedemptionListItem, error)
}

func (s *sqlStoreAdapter) RewardManagerIDs(teamID string) ([]string, error) {
	return s.sql.RewardManagerIDs(teamID)
}

func (s *sqlStoreAdapter) CreateReward(r *sqlstore.Reward, actorID string) (*sqlstore.Reward, error) {
	return s.sql.CreateReward(r, actorID)
}

func (s *sqlStoreAdapter) GetReward(teamID, id string) (*sqlstore.Reward, error) {
	return s.sql.GetReward(teamID, id)
}

func (s *sqlStoreAdapter) UpdateReward(teamID, id string, patch sqlstore.RewardPatch, at int64, actorID string) (*sqlstore.Reward, error) {
	return s.sql.UpdateReward(teamID, id, patch, at, actorID)
}

func (s *sqlStoreAdapter) ListRewards(teamID string, includeInactive bool) ([]*sqlstore.Reward, error) {
	return s.sql.ListRewards(teamID, includeInactive)
}

func (s *sqlStoreAdapter) PutRewardImage(teamID, id, contentType string, data []byte, at int64, actorID string) error {
	return s.sql.PutRewardImage(teamID, id, contentType, data, at, actorID)
}

func (s *sqlStoreAdapter) DeleteRewardImage(teamID, id string, at int64, actorID string) error {
	return s.sql.DeleteRewardImage(teamID, id, at, actorID)
}

func (s *sqlStoreAdapter) GetRewardImage(teamID, id string) (*sqlstore.RewardImage, error) {
	return s.sql.GetRewardImage(teamID, id)
}

func (s *sqlStoreAdapter) RedemptionByKey(teamID, userID, key string) (*sqlstore.Redemption, error) {
	return s.sql.RedemptionByKey(teamID, userID, key)
}

func (s *sqlStoreAdapter) RequestRedemption(req sqlstore.RedemptionRequest) (*sqlstore.Redemption, bool, error) {
	return s.sql.RequestRedemption(req)
}

func (s *sqlStoreAdapter) RedeemablePoints(teamID, userID string, recentWindow int64) (*sqlstore.RedeemablePoints, error) {
	return s.sql.RedeemablePoints(teamID, userID, recentWindow)
}

func (s *sqlStoreAdapter) GetRedemption(teamID, id string) (*sqlstore.Redemption, error) {
	return s.sql.GetRedemption(teamID, id)
}

func (s *sqlStoreAdapter) ListMyRedemptions(teamID, userID string, before *sqlstore.RecognitionCursor, limit int) ([]*sqlstore.Redemption, error) {
	return s.sql.ListMyRedemptions(teamID, userID, before, limit)
}

func (s *sqlStoreAdapter) MyRedemptionPeriodCounts(teamID, userID string, periodStarts map[string]int64) (map[string]int, error) {
	return s.sql.MyRedemptionPeriodCounts(teamID, userID, periodStarts)
}

func (s *sqlStoreAdapter) OpenRedemptionCount(teamID, userID string) (int, error) {
	return s.sql.OpenRedemptionCount(teamID, userID)
}

func (s *sqlStoreAdapter) ChangeRedemption(c sqlstore.RedemptionChange) (*sqlstore.Redemption, error) {
	return s.sql.ChangeRedemption(c)
}

func (s *sqlStoreAdapter) ListRedemptions(teamID, view string, after *sqlstore.RecognitionCursor, limit int) ([]*sqlstore.RedemptionListItem, error) {
	return s.sql.ListRedemptions(teamID, view, after, limit)
}
