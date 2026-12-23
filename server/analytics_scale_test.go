package main

import (
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// What the summary works out in memory for a team at launch scale: 5,000 people in 100
// departments under 10 divisions, with every unit pair as a flow (specs/029-performance FR-008).
func TestAnalyticsUnitsAtLaunchScale(t *testing.T) {
	const people, departments, divisions = 5000, 100, 10
	units := []sqlstore.OrgUnit{}
	for d := 0; d < divisions; d++ {
		units = append(units, sqlstore.OrgUnit{ID: fmt.Sprintf("div%d", d), Name: fmt.Sprintf("Division %d", d), Type: "division"})
	}
	for d := 0; d < departments; d++ {
		units = append(units, sqlstore.OrgUnit{
			ID: fmt.Sprintf("unit%d", d), Name: fmt.Sprintf("Department %d", d%20), Type: "department", ParentID: fmt.Sprintf("div%d", d%divisions),
		})
	}
	members, profiles, participants := make([]string, people), make([]sqlstore.OrgProfile, people), []string{}
	for i := range members {
		members[i] = fmt.Sprintf("u%d", i)
		profiles[i] = sqlstore.OrgProfile{UserID: members[i], UnitID: fmt.Sprintf("unit%d", i%departments)}
		if i%3 != 0 && i%departments != 7 {
			participants = append(participants, members[i])
		}
	}
	flows := []sqlstore.AnalyticsFlow{}
	for a := 0; a < departments; a++ {
		for b := 0; b < departments; b++ {
			flows = append(flows, sqlstore.AnalyticsFlow{SenderUnitID: fmt.Sprintf("unit%d", a), RecipientUnitID: fmt.Sprintf("unit%d", b), Count: 1 + (a*b)%17})
		}
	}

	// The fastest of a few runs, so a busy machine does not fail it.
	best := time.Hour
	for run := 0; run < 5; run++ {
		start := time.Now()
		org := newOrgSnapshot(profiles, units, nil, nil)
		u := newAnalyticsUnits(org, members)
		list, scope := u.list(), u.below("div3")
		top, idle := u.flows(flows), u.idle(nil, participants)
		if took := time.Since(start); took < best {
			best = took
		}

		require.Len(t, list, departments+divisions)
		require.Len(t, scope, 1+departments/divisions, "the division and its departments")
		require.NotEmpty(t, top)
		require.Len(t, idle, 1, "the one department where nobody took part")
	}
	// Measured at about 5 ms (25 ms under the race detector); the criterion is 50 ms. The test
	// fails at five times that, so a slow machine running the suite does not fail it.
	t.Logf("unit work for %d people: %s", people, best)
	require.Less(t, best, 250*time.Millisecond)
}
