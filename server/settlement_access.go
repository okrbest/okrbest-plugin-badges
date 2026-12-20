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

// withSettlementManagers adds whether userID may read the settlement (contracts/api.md).
func (p *Plugin) withSettlementManagers(body recognitionSettingsResponse, userID string) (recognitionSettingsResponse, error) {
	var err error
	body.CanViewSettlement, err = p.settlementAccess(userID, body.TeamID)
	return body, err
}
