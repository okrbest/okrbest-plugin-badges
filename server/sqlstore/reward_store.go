package sqlstore

import "github.com/pkg/errors"

// RewardManagerIDs lists the team's reward managers in user ID order. People who left stay on the
// list until an admin takes them off (specs/018-reward-redemption/research.md R8).
func (s *SQLStore) RewardManagerIDs(teamID string) ([]string, error) {
	ids := []string{}
	if err := s.db.Select(&ids, `SELECT user_id FROM rr_reward_managers WHERE team_id = $1 ORDER BY user_id`, teamID); err != nil {
		return nil, errors.Wrap(err, "failed to get reward managers")
	}
	return ids, nil
}
