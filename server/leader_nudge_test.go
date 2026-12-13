package main

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// nudgeOrg is 개발본부 (a division) over 개발1팀 and 개발2팀, and 영업팀 on its own. Leaders hold the
// duty "lead": the division head, two co-leaders in 개발1팀, one in 개발2팀 and one in 영업팀.
func nudgeOrg() *orgSnapshot {
	units := []sqlstore.OrgUnit{
		{ID: "div1", Name: "개발본부", Type: orgUnitTypeDivision},
		{ID: "dev1", Name: "개발1팀", Type: "team", ParentID: "div1"},
		{ID: "dev2", Name: "개발2팀", Type: "team", ParentID: "div1"},
		{ID: "sales", Name: "영업팀", Type: "team"},
	}
	profiles := []sqlstore.OrgProfile{
		{UserID: "divhead", UnitID: "div1", DutyID: "lead"},
		{UserID: "lead1", UnitID: "dev1", DutyID: "lead"},
		{UserID: "colead1", UnitID: "dev1", DutyID: "lead"},
		{UserID: "lead2", UnitID: "dev2", DutyID: "lead"},
		{UserID: "lead3", UnitID: "sales", DutyID: "lead"},
		{UserID: "minji", UnitID: "dev1"},
		{UserID: "sora", UnitID: "dev1"},
		{UserID: "junho", UnitID: "dev2"},
		{UserID: "sales1", UnitID: "sales"},
		{UserID: "gone", UnitID: "closed"}, // a unit that is no longer active
		{UserID: "nolead", UnitID: "dev2", DutyID: "member"},
	}
	return newOrgSnapshot(profiles, units, nil, []string{"lead"})
}

func nudgeMembers(ids ...string) []sqlstore.NudgeMember {
	members := make([]sqlstore.NudgeMember, 0, len(ids))
	for i, id := range ids {
		members = append(members, sqlstore.NudgeMember{UserID: id, Username: id, JoinedAt: int64(1000 + i)})
	}
	return members
}

func TestLeaderNudgeLists(t *testing.T) {
	members := nudgeMembers("divhead", "lead1", "colead1", "lead2", "lead3", "minji", "sora", "junho", "sales1", "nounit", "gone", "nolead")
	joined := map[string]int64{}
	for _, m := range members {
		joined[m.UserID] = m.JoinedAt
	}
	entry := func(id, unit string) nudgeEntry {
		return nudgeEntry{UserID: id, Username: id, UnitName: unit, JoinedAt: joined[id]}
	}
	// sora received a public recognition and sales1 a private thanks message; a recognition whose
	// card was deleted is not in this set, so the store leaves such a person out of it (FR-002).
	received := map[string]bool{"sora": true, "sales1": true}

	got := leaderNudgeLists(members, nudgeOrg(), received)

	require.Equal(t, map[string][]nudgeEntry{
		"divhead": {
			entry("colead1", "개발1팀"), entry("lead1", "개발1팀"), entry("minji", "개발1팀"),
			entry("junho", "개발2팀"), entry("lead2", "개발2팀"), entry("nolead", "개발2팀"),
		},
		"lead1":   {entry("colead1", "개발1팀"), entry("minji", "개발1팀")},
		"colead1": {entry("lead1", "개발1팀"), entry("minji", "개발1팀")},
		"lead2":   {entry("junho", "개발2팀"), entry("nolead", "개발2팀")},
		"lead3":   {},
	}, got, "a division covers every unit below it, co-leaders and lower leaders are listed, "+
		"the leader is not, people with no active unit are in no one's list, and the list is sorted by unit then username")
}

func TestLeaderNudgeListsWithoutLeaders(t *testing.T) {
	members := nudgeMembers("lead1", "minji")
	require.Empty(t, leaderNudgeLists(members, nil, nil), "no org data means no leaders")

	noDuties := newOrgSnapshot([]sqlstore.OrgProfile{{UserID: "lead1", UnitID: "dev1", DutyID: "lead"}, {UserID: "minji", UnitID: "dev1"}},
		[]sqlstore.OrgUnit{{ID: "dev1", Name: "개발1팀", Type: "team"}}, nil, nil)
	require.Empty(t, leaderNudgeLists(members, noDuties, nil), "no leader duty chosen means no leaders")

	noUnit := newOrgSnapshot([]sqlstore.OrgProfile{{UserID: "lead1", DutyID: "lead"}, {UserID: "minji", UnitID: "dev1"}},
		[]sqlstore.OrgUnit{{ID: "dev1", Name: "개발1팀", Type: "team"}}, nil, []string{"lead"})
	require.Empty(t, leaderNudgeLists(members, noUnit, nil), "a leader with no unit leads no one")
}
