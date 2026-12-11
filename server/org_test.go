package main

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// Tests for the org snapshot, unit scope and relation rules (specs/012-org-adapter/research.md R4).

// testOrg is a team with a division "div" holding the teams "dev" and "ops", and a team "sales"
// outside it. Ranks: 1 senior, 2 middle, 3 junior. Duty "lead" counts as leader; "mentor" does not.
func testOrg(profiles ...sqlstore.OrgProfile) *orgSnapshot {
	return newOrgSnapshot(
		profiles,
		[]sqlstore.OrgUnit{
			{ID: "div", Name: "본부", Type: "division"},
			{ID: "dev", Name: "개발팀", Type: "team", ParentID: "div"},
			{ID: "ops", Name: "운영팀", Type: "team", ParentID: "div"},
			{ID: "sales", Name: "영업팀", Type: "team"},
		},
		[]sqlstore.OrgPosition{
			{ID: "senior", Name: "부장", Rank: 1, Kind: sqlstore.OrgKindPosition},
			{ID: "middle", Name: "과장", Rank: 2, Kind: sqlstore.OrgKindPosition},
			{ID: "junior", Name: "사원", Rank: 3, Kind: sqlstore.OrgKindPosition},
			{ID: "lead", Name: "팀장", Kind: sqlstore.OrgKindDuty},
			{ID: "mentor", Name: "멘토", Kind: sqlstore.OrgKindDuty},
		},
		[]string{"lead"},
	)
}

func member(id, unit, position, duty string) sqlstore.OrgProfile {
	return sqlstore.OrgProfile{UserID: id, UnitID: unit, PositionID: position, DutyID: duty}
}

func TestClassifyRelation(t *testing.T) {
	org := testOrg(
		member("devLead", "dev", "junior", "lead"),
		member("devJunior", "dev", "junior", ""),
		member("devSenior", "dev", "senior", ""),
		member("devMiddle", "dev", "middle", "mentor"),
		member("devLead2", "dev", "middle", "lead"),
		member("divLead", "div", "middle", "lead"),
		member("opsJunior", "ops", "junior", ""),
		member("opsMiddle", "ops", "middle", ""),
		member("salesJunior", "sales", "junior", ""),
		member("noUnit", "", "junior", "lead"),
		member("noPosition", "sales", "", ""),
	)

	for _, tc := range []struct {
		name, sender, recipient, want string
	}{
		{"leader to member", "devLead", "devJunior", sqlstore.RelationDown},
		{"member to leader", "devJunior", "devLead", sqlstore.RelationUp},
		{"leader rule beats rank", "devLead", "devSenior", sqlstore.RelationDown},
		{"division leader to a member below", "divLead", "opsJunior", sqlstore.RelationDown},
		{"member below to division leader", "devSenior", "divLead", sqlstore.RelationUp},
		{"division leader to a team leader below", "divLead", "devLead", sqlstore.RelationDown},
		{"team leader to another team of the division uses rank", "devLead", "opsMiddle", sqlstore.RelationUp},
		{"team leader to the division leader", "devLead", "divLead", sqlstore.RelationUp},
		{"leaders of the same team use rank", "devLead", "devLead2", sqlstore.RelationUp},
		{"a duty that is not a leader duty uses rank", "devMiddle", "devJunior", sqlstore.RelationDown},
		{"rank up", "salesJunior", "devSenior", sqlstore.RelationUp},
		{"rank down", "devSenior", "opsJunior", sqlstore.RelationDown},
		{"same rank", "devJunior", "salesJunior", sqlstore.RelationPeer},
		{"a leader without a unit leads no one", "noUnit", "devJunior", sqlstore.RelationPeer},
		{"no position", "noPosition", "devJunior", sqlstore.RelationUnknown},
		{"no profile", "stranger", "devJunior", sqlstore.RelationUnknown},
	} {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, org.classify(tc.sender, tc.recipient).Relation)
		})
	}
}

func TestClassifyWithOneRankIsUnknown(t *testing.T) {
	org := newOrgSnapshot(
		[]sqlstore.OrgProfile{member("a", "dev", "p1", ""), member("b", "dev", "p2", "")},
		[]sqlstore.OrgUnit{{ID: "dev", Type: "team"}},
		[]sqlstore.OrgPosition{
			{ID: "p1", Rank: 0, Kind: sqlstore.OrgKindPosition},
			{ID: "p2", Rank: 0, Kind: sqlstore.OrgKindPosition},
			{ID: "d", Rank: 5, Kind: sqlstore.OrgKindDuty},
		},
		nil,
	)
	require.Equal(t, sqlstore.RelationUnknown, org.classify("a", "b").Relation,
		"a team whose positions all share one rank has no rank order")
}

func TestClassifyWithoutOrgData(t *testing.T) {
	var org *orgSnapshot
	rec := org.classify("a", "b")
	require.Equal(t, sqlstore.RecipientOrg{Relation: sqlstore.RelationUnknown}, rec)
	require.Empty(t, org.scope("a"))

	empty := newOrgSnapshot(nil, nil, nil, nil)
	require.Equal(t, sqlstore.RecipientOrg{Relation: sqlstore.RelationUnknown}, empty.classify("a", "b"))
}

func TestClassifyRecordsUnits(t *testing.T) {
	org := testOrg(
		member("a", "dev", "junior", ""),
		member("b", "dev", "junior", ""),
		member("c", "ops", "junior", ""),
		member("d", "", "junior", ""),
	)
	yes, no := true, false
	dev, ops := "dev", "ops"

	require.Equal(t, sqlstore.RecipientOrg{Relation: sqlstore.RelationPeer, SameUnit: &yes, SenderUnitID: &dev, RecipientUnitID: &dev},
		org.classify("a", "b"))
	require.Equal(t, sqlstore.RecipientOrg{Relation: sqlstore.RelationPeer, SameUnit: &no, SenderUnitID: &dev, RecipientUnitID: &ops},
		org.classify("a", "c"))
	require.Equal(t, sqlstore.RecipientOrg{Relation: sqlstore.RelationPeer, SenderUnitID: &dev},
		org.classify("a", "d"), "same unit is unknown when one side has no unit")
}

func TestUnitScope(t *testing.T) {
	org := testOrg(
		member("divMember", "div", "", ""),
		member("devMember", "dev", "", ""),
		member("none", "", "", ""),
	)
	require.ElementsMatch(t, []string{"div", "dev", "ops"}, org.scope("divMember"), "a division covers its units")
	require.Equal(t, []string{"dev"}, org.scope("devMember"))
	require.Empty(t, org.scope("none"))
	require.Empty(t, org.scope("stranger"))

	nested := newOrgSnapshot(
		[]sqlstore.OrgProfile{member("m", "top", "", "")},
		[]sqlstore.OrgUnit{
			{ID: "top", Type: "division"},
			{ID: "sub", Type: "division", ParentID: "top"},
			{ID: "leaf", Type: "team", ParentID: "sub"},
		},
		nil, nil,
	)
	require.ElementsMatch(t, []string{"top", "sub", "leaf"}, nested.scope("m"), "the scope reaches every level")

	cyclic := newOrgSnapshot(
		[]sqlstore.OrgProfile{member("m", "a", "", "")},
		[]sqlstore.OrgUnit{
			{ID: "a", Type: "division", ParentID: "b"},
			{ID: "b", Type: "division", ParentID: "a"},
		},
		nil, nil,
	)
	require.ElementsMatch(t, []string{"a", "b"}, cyclic.scope("m"), "a cycle ends")
}
