package main

// rewardAccess says what a person may do with a team's rewards (research R8).
type rewardAccess struct {
	member bool
	admin  bool
	// manage: a team admin, or an active member the team named as a reward manager.
	manage bool
}

func (p *Plugin) rewardAccessFor(userID, teamID string) (rewardAccess, error) {
	base := p.recognitionAccessFor(userID, teamID)
	access := rewardAccess{member: base.member, admin: base.admin, manage: base.admin}
	if access.admin {
		return access, nil
	}
	// Guests and deactivated users get nothing (contracts/api.md).
	if !access.member || !p.activeCelebrationMember(teamID, userID) {
		return rewardAccess{}, nil
	}
	ids, err := p.store.RewardManagerIDs(teamID)
	if err != nil {
		return access, err
	}
	for _, id := range ids {
		if id == userID {
			access.manage = true
			break
		}
	}
	return access, nil
}
