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
	if access.manage || !access.member {
		return access, nil
	}
	ids, err := p.store.RewardManagerIDs(teamID)
	if err != nil {
		return access, err
	}
	for _, id := range ids {
		if id == userID {
			// The same rule as naming one: a guest or deactivated person has no access.
			access.manage = p.activeCelebrationMember(teamID, userID)
			break
		}
	}
	return access, nil
}
