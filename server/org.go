package main

import (
	"os"
	"strconv"

	"github.com/pkg/errors"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// orgUnitTypeDivision is the unit type whose scope covers the units below it.
const orgUnitTypeDivision = "division"

// orgFeatureFlagEnv is the host feature flag the plugin process inherits. The plugin's server
// model has no EnableOrgRoleManagement field, so only the environment is readable (research R2).
const orgFeatureFlagEnv = "MM_FEATUREFLAGS_ENABLEORGROLEMANAGEMENT"

// orgFlagOff reports whether the host turned org role management off through the environment.
func orgFlagOff() bool {
	on, err := strconv.ParseBool(os.Getenv(orgFeatureFlagEnv))
	return err == nil && !on
}

// readOrgSnapshot reads the team's org data for the users in at most four reads (research R5).
// It returns nil and no error when there is no org data.
func (p *Plugin) readOrgSnapshot(teamID string, userIDs []string) (*orgSnapshot, error) {
	if orgFlagOff() {
		return nil, nil
	}
	profiles, err := p.store.OrgProfiles(teamID, userIDs)
	if errors.Is(err, sqlstore.ErrOrgUnavailable) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	units, err := p.store.OrgUnits(teamID)
	if err != nil {
		return nil, orgUnavailableIsNil(err)
	}
	positions, err := p.store.OrgPositions(teamID)
	if err != nil {
		return nil, orgUnavailableIsNil(err)
	}
	leaderDutyIDs, err := p.store.LeaderDutyIDs(teamID)
	if err != nil {
		return nil, err
	}
	return newOrgSnapshot(profiles, units, positions, leaderDutyIDs), nil
}

// viewerOrg reads the member's profile and the team's units in two reads. It returns nil and no
// error when there is no org data.
func (p *Plugin) viewerOrg(teamID, userID string) (*orgSnapshot, error) {
	if orgFlagOff() {
		return nil, nil
	}
	profiles, err := p.store.OrgProfiles(teamID, []string{userID})
	if err != nil {
		return nil, orgUnavailableIsNil(err)
	}
	units, err := p.store.OrgUnits(teamID)
	if err != nil {
		return nil, orgUnavailableIsNil(err)
	}
	return newOrgSnapshot(profiles, units, nil, nil), nil
}

// viewerUnitScope returns the units the member's department tab covers, or none (research R4).
func (p *Plugin) viewerUnitScope(teamID, userID string) ([]string, error) {
	org, err := p.viewerOrg(teamID, userID)
	if err != nil || org == nil {
		return nil, err
	}
	return org.scope(userID), nil
}

// recipientOrgRecords classifies every recipient against the sender. A failed org read is logged
// and leaves every recipient unknown: the recognition is still sent (spec FR-012).
func (p *Plugin) recipientOrgRecords(teamID, senderID string, recipientIDs []string) map[string]sqlstore.RecipientOrg {
	org, err := p.readOrgSnapshot(teamID, append([]string{senderID}, recipientIDs...))
	if err != nil {
		p.mm.Log.Error("Failed to read org data for a recognition", "team_id", teamID, "error", err.Error())
		org = nil
	}
	records := make(map[string]sqlstore.RecipientOrg, len(recipientIDs))
	for _, id := range recipientIDs {
		records[id] = org.classify(senderID, id)
	}
	return records
}

// orgUnitNames returns the name of each person's active unit, for those who have one. A failed
// org read is logged and leaves every name out: the list still shows.
func (p *Plugin) orgUnitNames(teamID string, userIDs []string) map[string]string {
	names := map[string]string{}
	if orgFlagOff() || len(userIDs) == 0 {
		return names
	}
	profiles, err := p.store.OrgProfiles(teamID, userIDs)
	var units []sqlstore.OrgUnit
	if err == nil {
		units, err = p.store.OrgUnits(teamID)
	}
	if err = orgUnavailableIsNil(err); err != nil {
		p.mm.Log.Warn("Failed to read org data for the requests tab", "team_id", teamID, "error", err.Error())
		return names
	}
	org := newOrgSnapshot(profiles, units, nil, nil)
	for _, id := range userIDs {
		if unitID := org.unitOf(id); unitID != "" {
			names[id] = org.units[unitID].Name
		}
	}
	return names
}

// orgUnavailableIsNil drops ErrOrgUnavailable, which leaves no org data, and keeps other errors.
func orgUnavailableIsNil(err error) error {
	if errors.Is(err, sqlstore.ErrOrgUnavailable) {
		return nil
	}
	return err
}

// orgSnapshot is the team's org data read for one request: the profiles of the members involved,
// the active units, the ranks of active positions and the leader duties (research R4, R5).
// A nil snapshot means no org data.
type orgSnapshot struct {
	profiles      map[string]sqlstore.OrgProfile
	units         map[string]sqlstore.OrgUnit
	children      map[string][]string
	ranks         map[string]int
	distinctRanks int
	leaderDuties  map[string]bool
}

func newOrgSnapshot(profiles []sqlstore.OrgProfile, units []sqlstore.OrgUnit, positions []sqlstore.OrgPosition, leaderDutyIDs []string) *orgSnapshot {
	org := &orgSnapshot{
		profiles:     make(map[string]sqlstore.OrgProfile, len(profiles)),
		units:        make(map[string]sqlstore.OrgUnit, len(units)),
		children:     map[string][]string{},
		ranks:        map[string]int{},
		leaderDuties: make(map[string]bool, len(leaderDutyIDs)),
	}
	for _, p := range profiles {
		org.profiles[p.UserID] = p
	}
	for _, u := range units {
		org.units[u.ID] = u
		if u.ParentID != "" {
			org.children[u.ParentID] = append(org.children[u.ParentID], u.ID)
		}
	}
	seenRanks := map[int]bool{}
	for _, p := range positions {
		if p.Kind != sqlstore.OrgKindPosition {
			continue
		}
		org.ranks[p.ID] = p.Rank
		seenRanks[p.Rank] = true
	}
	org.distinctRanks = len(seenRanks)
	for _, id := range leaderDutyIDs {
		org.leaderDuties[id] = true
	}
	return org
}

// unitOf returns the member's active unit, or "".
func (o *orgSnapshot) unitOf(userID string) string {
	if o == nil {
		return ""
	}
	unitID := o.profiles[userID].UnitID
	if _, ok := o.units[unitID]; !ok {
		return ""
	}
	return unitID
}

// scope returns the units the member's view covers: a division and every unit below it, or the
// member's own unit. It is empty when the member has no active unit.
func (o *orgSnapshot) scope(userID string) []string {
	unitID := o.unitOf(userID)
	if unitID == "" {
		return []string{}
	}
	if o.units[unitID].Type != orgUnitTypeDivision {
		return []string{unitID}
	}
	visited := map[string]bool{unitID: true}
	result := []string{unitID}
	for queue := []string{unitID}; len(queue) > 0; queue = queue[1:] {
		for _, child := range o.children[queue[0]] {
			if !visited[child] {
				visited[child] = true
				result = append(result, child)
				queue = append(queue, child)
			}
		}
	}
	return result
}

// isUnder reports whether the member's active unit is the given one or below it, whatever the
// units' types (specs/023-award-programs research R11).
func (o *orgSnapshot) isUnder(userID, unitID string) bool {
	seen := map[string]bool{}
	for at := o.unitOf(userID); at != "" && !seen[at]; at = o.units[at].ParentID {
		if at == unitID {
			return true
		}
		seen[at] = true
	}
	return false
}

// leads reports whether the leader's scope covers the member's unit.
func (o *orgSnapshot) leads(leaderID, memberID string) bool {
	if !o.leaderDuties[o.profiles[leaderID].DutyID] {
		return false
	}
	memberUnit := o.unitOf(memberID)
	if memberUnit == "" {
		return false
	}
	for _, unitID := range o.scope(leaderID) {
		if unitID == memberUnit {
			return true
		}
	}
	return false
}

// classify returns the recipient's record for a recognition from the sender (spec FR-009, FR-010).
func (o *orgSnapshot) classify(senderID, recipientID string) sqlstore.RecipientOrg {
	rec := sqlstore.RecipientOrg{Relation: sqlstore.RelationUnknown}
	if o == nil {
		return rec
	}
	senderUnit, recipientUnit := o.unitOf(senderID), o.unitOf(recipientID)
	if senderUnit != "" {
		rec.SenderUnitID = &senderUnit
	}
	if recipientUnit != "" {
		rec.RecipientUnitID = &recipientUnit
	}
	if senderUnit != "" && recipientUnit != "" {
		same := senderUnit == recipientUnit
		rec.SameUnit = &same
	}
	rec.Relation = o.relation(senderID, recipientID)
	return rec
}

func (o *orgSnapshot) relation(senderID, recipientID string) string {
	senderLeads, recipientLeads := o.leads(senderID, recipientID), o.leads(recipientID, senderID)
	switch {
	case senderLeads && !recipientLeads:
		return sqlstore.RelationDown
	case recipientLeads && !senderLeads:
		return sqlstore.RelationUp
	}
	if o.distinctRanks < 2 {
		return sqlstore.RelationUnknown
	}
	senderRank, senderOK := o.ranks[o.profiles[senderID].PositionID]
	recipientRank, recipientOK := o.ranks[o.profiles[recipientID].PositionID]
	switch {
	case !senderOK || !recipientOK:
		return sqlstore.RelationUnknown
	case recipientRank < senderRank:
		return sqlstore.RelationUp
	case recipientRank > senderRank:
		return sqlstore.RelationDown
	default:
		return sqlstore.RelationPeer
	}
}
