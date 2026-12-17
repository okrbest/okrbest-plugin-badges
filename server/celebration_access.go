package main

import (
	"net/http"
)

// maxCelebrationManagers is the most HR managers a team may name (data-model.md CelebrationManager).
const maxCelebrationManagers = 20

// celebrationAccess says what a person may do with a team's celebrations (research R6).
type celebrationAccess struct {
	member bool
	admin  bool
	// manage: a team admin, or an active member the team named as an HR manager.
	manage bool
}

func (p *Plugin) celebrationAccessFor(userID, teamID string) (celebrationAccess, error) {
	base := p.recognitionAccessFor(userID, teamID)
	access := celebrationAccess{member: base.member, admin: base.admin, manage: base.admin}
	if access.manage || !access.member {
		return access, nil
	}
	ids, err := p.store.CelebrationManagerIDs(teamID)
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

// activeCelebrationMember reports whether the person is an active member of the team who can be
// celebrated or named an HR manager: not a guest or a bot, and not deactivated.
func (p *Plugin) activeCelebrationMember(teamID, userID string) bool {
	if userID == "" {
		return false
	}
	tm, appErr := p.API.GetTeamMember(teamID, userID)
	if appErr != nil || tm == nil || tm.DeleteAt != 0 {
		return false
	}
	return p.activeUser(userID)
}

// validCelebrationManagers checks the ids a settings request names: none twice, at most
// maxCelebrationManagers, and each an allowed member or already named. A named manager who
// left stays on the list, without access, until an admin takes them off (research R6).
func (p *Plugin) validCelebrationManagers(teamID string, ids []string) (bool, error) {
	if len(ids) > maxCelebrationManagers {
		return false, nil
	}
	saved, err := p.store.CelebrationManagerIDs(teamID)
	if err != nil {
		return false, err
	}
	return p.validNamedPeople(teamID, ids, saved), nil
}

// validNamedPeople reports whether ids names no one twice and each person is already in saved
// or an active member who may be named. Callers check the count.
func (p *Plugin) validNamedPeople(teamID string, ids, saved []string) bool {
	named := make(map[string]bool, len(saved))
	for _, id := range saved {
		named[id] = true
	}
	seen := make(map[string]bool, len(ids))
	for _, id := range ids {
		if seen[id] || (!named[id] && !p.activeCelebrationMember(teamID, id)) {
			return false
		}
		seen[id] = true
	}
	return true
}

type celebrationManagerBody struct {
	UserID string `json:"user_id"`
	Active bool   `json:"active"`
}

// withCelebrationManagers adds the HR managers to a settings body, and whether userID may
// manage the team's celebrations.
func (p *Plugin) withCelebrationManagers(body recognitionSettingsResponse, userID string, admin bool) (recognitionSettingsResponse, error) {
	ids, err := p.store.CelebrationManagerIDs(body.TeamID)
	if err != nil {
		return body, err
	}
	body.CelebrationManagers = make([]celebrationManagerBody, 0, len(ids))
	body.CanManageCelebrations = admin
	for _, id := range ids {
		active := p.activeCelebrationMember(body.TeamID, id)
		body.CelebrationManagers = append(body.CelebrationManagers, celebrationManagerBody{UserID: id, Active: active})
		if active && id == userID {
			body.CanManageCelebrations = true
		}
	}
	return body, nil
}

var errCelebrationManagersInvalid = recognitionError{id: rrErrRequestInvalid, status: http.StatusBadRequest, field: "celebration_manager_ids"}
