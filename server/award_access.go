package main

import "github.com/larkox/mattermost-plugin-badges/server/sqlstore"

// Who takes part in award cycles (specs/023-award-programs/research.md R11, R12).

// awardMember is what decides a person's part in a team's awards, read once per request.
type awardMember struct {
	id string
	// active: a member of the team now, not a guest or a bot, and not deactivated. A system
	// admin who is not in the team is not one.
	active bool
	org    *orgSnapshot
}

// readAwardMember reads the person's membership, and their unit when one is asked for.
func (p *Plugin) readAwardMember(teamID, userID string, withOrg bool) (awardMember, error) {
	m := awardMember{id: userID, active: p.activeCelebrationMember(teamID, userID)}
	if !m.active || !withOrg {
		return m, nil
	}
	var err error
	m.org, err = p.viewerOrg(teamID, userID)
	return m, err
}

// takesPart reports whether the person may nominate and be nominated in the cycle. With a unit set
// but no org data to place them by, no one does.
func (m awardMember) takesPart(c *sqlstore.AwardCycle) bool {
	return m.active && (c.ScopeUnitID == nil || m.org.isUnder(m.id, *c.ScopeUnitID))
}

// onCommittee reports whether the person decides the program's cycles now.
func (m awardMember) onCommittee(program *sqlstore.AwardProgram) bool {
	if !m.active {
		return false
	}
	for _, id := range program.CommitteeIDs {
		if id == m.id {
			return true
		}
	}
	return false
}
