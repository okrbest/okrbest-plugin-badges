package main

// RewardStore holds the reward items, redemptions and reward managers of 018
// (specs/018-reward-redemption/data-model.md). Point changes of a redemption happen in the same
// transaction as the redemption.
type RewardStore interface {
	// RewardManagerIDs lists the team's reward managers, who may have left (research R8).
	RewardManagerIDs(teamID string) ([]string, error)
}

func (s *sqlStoreAdapter) RewardManagerIDs(teamID string) ([]string, error) {
	return s.sql.RewardManagerIDs(teamID)
}
