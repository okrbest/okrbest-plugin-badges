package main

import "github.com/larkox/mattermost-plugin-badges/server/sqlstore"

// RewardStore holds the reward items, redemptions and reward managers of 018
// (specs/018-reward-redemption/data-model.md). Point changes of a redemption happen in the same
// transaction as the redemption.
type RewardStore interface {
	// RewardManagerIDs lists the team's reward managers, who may have left (research R8).
	RewardManagerIDs(teamID string) ([]string, error)

	CreateReward(r *sqlstore.Reward) (*sqlstore.Reward, error)
	GetReward(teamID, id string) (*sqlstore.Reward, error)
	UpdateReward(teamID, id string, patch sqlstore.RewardPatch, at int64) (*sqlstore.Reward, error)
	// ListRewards returns the team's items, active first, then by price and name.
	ListRewards(teamID string, includeInactive bool) ([]*sqlstore.Reward, error)
}

func (s *sqlStoreAdapter) RewardManagerIDs(teamID string) ([]string, error) {
	return s.sql.RewardManagerIDs(teamID)
}

func (s *sqlStoreAdapter) CreateReward(r *sqlstore.Reward) (*sqlstore.Reward, error) {
	return s.sql.CreateReward(r)
}

func (s *sqlStoreAdapter) GetReward(teamID, id string) (*sqlstore.Reward, error) {
	return s.sql.GetReward(teamID, id)
}

func (s *sqlStoreAdapter) UpdateReward(teamID, id string, patch sqlstore.RewardPatch, at int64) (*sqlstore.Reward, error) {
	return s.sql.UpdateReward(teamID, id, patch, at)
}

func (s *sqlStoreAdapter) ListRewards(teamID string, includeInactive bool) ([]*sqlstore.Reward, error) {
	return s.sql.ListRewards(teamID, includeInactive)
}
