package main

import "slices"

// settlementAccess says whether userID may read the team's settlement: a team or system admin, or
// an active member, not a bot or a guest, the team named as a settlement manager
// (specs/020-krw-settlement/research.md R4). Being a reward manager does not count.
func (p *Plugin) settlementAccess(userID, teamID string) (bool, error) {
	if p.recognitionAccessFor(userID, teamID).admin {
		return true, nil
	}
	if !p.activeCelebrationMember(teamID, userID) {
		return false, nil
	}
	ids, err := p.store.SettlementManagerIDs(teamID)
	if err != nil {
		return false, err
	}
	return slices.Contains(ids, userID), nil
}

// rrErrSettlementManagersInvalid: the people named cannot all be settlement managers.
const rrErrSettlementManagersInvalid = "rr.settings.settlement_managers_invalid"

// maxSettlementManagers is the most settlement managers a team may name (data-model.md
// SettlementManager).
const maxSettlementManagers = 20

// validSettlementManagers checks the ids a settings request names by the rule of reward managers.
func (p *Plugin) validSettlementManagers(teamID string, ids []string) (bool, error) {
	if len(ids) > maxSettlementManagers {
		return false, nil
	}
	saved, err := p.store.SettlementManagerIDs(teamID)
	if err != nil {
		return false, err
	}
	return p.validNamedPeople(teamID, ids, saved), nil
}

// withSettlementManagers adds whether userID may read the settlement and, for a team admin, who
// the named settlement managers are (contracts/api.md).
func (p *Plugin) withSettlementManagers(body recognitionSettingsResponse, userID string, admin bool) (recognitionSettingsResponse, error) {
	if !admin {
		var err error
		body.CanViewSettlement, err = p.settlementAccess(userID, body.TeamID)
		return body, err
	}
	ids, err := p.store.SettlementManagerIDs(body.TeamID)
	if err != nil {
		return body, err
	}
	body.CanViewSettlement = true
	body.SettlementManagers = p.managerBodies(body.TeamID, ids)
	return body, nil
}
