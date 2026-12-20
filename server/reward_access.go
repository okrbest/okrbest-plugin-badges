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

// redemptionAdminPage is how many team members one GetTeamMembers call reads.
const redemptionAdminPage = 200

// redemptionHandlers lists who can handle a request of requesterID, and gets its notice: the
// active named reward managers, or else the active team admins, never the requester and never a
// system admin by that role alone. Empty means no one can (research R9).
func (p *Plugin) redemptionHandlers(teamID, requesterID string) ([]string, error) {
	ids, err := p.store.RewardManagerIDs(teamID)
	if err != nil {
		return nil, err
	}
	handlers := []string{}
	for _, id := range ids {
		if id != requesterID && p.activeCelebrationMember(teamID, id) {
			handlers = append(handlers, id)
		}
	}
	if len(handlers) > 0 {
		return handlers, nil
	}
	for page := 0; ; page++ {
		members, appErr := p.API.GetTeamMembers(teamID, page, redemptionAdminPage)
		if appErr != nil {
			return nil, appErr
		}
		for _, m := range members {
			if m.SchemeAdmin && m.DeleteAt == 0 && m.UserId != requesterID && p.activeUser(m.UserId) {
				handlers = append(handlers, m.UserId)
			}
		}
		if len(members) < redemptionAdminPage {
			return handlers, nil
		}
	}
}

// activeUser: an active person, not a bot or a guest.
func (p *Plugin) activeUser(userID string) bool {
	u, appErr := p.API.GetUser(userID)
	return appErr == nil && u != nil && u.DeleteAt == 0 && !u.IsBot && !u.IsGuest()
}

// maxRewardManagers is the most reward managers a team may name (data-model.md RewardManager).
const maxRewardManagers = 20

// validRewardManagers checks the ids a settings request names, by the same rule as HR managers:
// none twice, at most maxRewardManagers, and each an allowed member or already named (research R8).
func (p *Plugin) validRewardManagers(teamID string, ids []string) (bool, error) {
	if len(ids) > maxRewardManagers {
		return false, nil
	}
	saved, err := p.store.RewardManagerIDs(teamID)
	if err != nil {
		return false, err
	}
	return p.validNamedPeople(teamID, ids, saved), nil
}

// rewardManagerBody is a named reward or settlement manager as a team admin sees them.
type rewardManagerBody struct {
	ID          string `json:"id"`
	Username    string `json:"username"`
	DisplayName string `json:"display_name"`
	Active      bool   `json:"active"`
}

// withRewardManagers adds whether userID handles rewards and, for a team admin, who the named
// reward managers are.
func (p *Plugin) withRewardManagers(body recognitionSettingsResponse, userID string, admin bool) (recognitionSettingsResponse, error) {
	if !admin {
		access, err := p.rewardAccessFor(userID, body.TeamID)
		body.CanManageRewards = access.manage
		return body, err
	}
	ids, err := p.store.RewardManagerIDs(body.TeamID)
	if err != nil {
		return body, err
	}
	body.CanManageRewards = true
	body.RewardManagers = p.managerBodies(body.TeamID, ids)
	return body, nil
}

// managerBodies names the people an admin gave a role in the team.
func (p *Plugin) managerBodies(teamID string, ids []string) *[]rewardManagerBody {
	managers := make([]rewardManagerBody, 0, len(ids))
	for _, id := range ids {
		m := rewardManagerBody{ID: id, Active: p.activeCelebrationMember(teamID, id)}
		if u, appErr := p.API.GetUser(id); appErr == nil && u != nil {
			m.Username, m.DisplayName = u.Username, p.displayName(u)
		}
		managers = append(managers, m)
	}
	return &managers
}
