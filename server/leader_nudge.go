package main

import (
	"sort"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// The leader nudge tells each leader, every other Monday, which members in their scope received
// no recognition in the last 30 days (specs/015-leader-nudge).

// nudgeEntry is one person in a leader's list.
type nudgeEntry struct {
	UserID   string
	Username string
	UnitName string
	JoinedAt int64
}

// leaderNudgeLists returns, for each leader among the members, the members in the leader's scope
// who are not in received, sorted by unit name then username (research R6). A leader is a member
// whose duty is a leader duty and who has an active unit. The leader is left out of their own
// list; co-leaders and lower leaders are not. With no org data there are no leaders.
func leaderNudgeLists(members []sqlstore.NudgeMember, org *orgSnapshot, received map[string]bool) map[string][]nudgeEntry {
	lists := map[string][]nudgeEntry{}
	if org == nil {
		return lists
	}
	for _, leader := range members {
		if !org.leaderDuties[org.profiles[leader.UserID].DutyID] {
			continue
		}
		scope := org.scope(leader.UserID)
		if len(scope) == 0 {
			continue
		}
		inScope := make(map[string]bool, len(scope))
		for _, unitID := range scope {
			inScope[unitID] = true
		}
		list := []nudgeEntry{}
		for _, m := range members {
			if m.UserID == leader.UserID || received[m.UserID] {
				continue
			}
			unitID := org.unitOf(m.UserID)
			if !inScope[unitID] {
				continue
			}
			list = append(list, nudgeEntry{UserID: m.UserID, Username: m.Username, UnitName: org.units[unitID].Name, JoinedAt: m.JoinedAt})
		}
		sort.Slice(list, func(i, j int) bool {
			if list[i].UnitName != list[j].UnitName {
				return list[i].UnitName < list[j].UnitName
			}
			if list[i].Username != list[j].Username {
				return list[i].Username < list[j].Username
			}
			return list[i].UserID < list[j].UserID
		})
		lists[leader.UserID] = list
	}
	return lists
}
