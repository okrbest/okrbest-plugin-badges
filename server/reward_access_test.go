package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func (m *memRecognitionStore) RewardManagerIDs(teamID string) ([]string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]string{}, m.rewardManagers[teamID]...), nil
}

func TestRewardAccess(t *testing.T) {
	env := newRecognitionEnv(t)
	env.addCelebrationPeople()
	// A guest here was named before becoming a guest. HR1 is an HR manager, not a reward manager.
	env.mem.rewardManagers = map[string][]string{rrTeam: {rrGuest, rrHR2, rrLeftMember, rrOutsider}}

	for _, c := range []struct {
		user                  string
		member, admin, manage bool
	}{
		{rrAdmin, true, true, true},
		{rrSysadmin, true, true, true},
		{rrHR2, true, false, true},
		{rrHR1, true, false, false},
		{rrMember, true, false, false},
		{rrGuest, true, false, false},
		{rrLeftMember, false, false, false},
		{rrOutsider, false, false, false},
	} {
		access, err := env.p.rewardAccessFor(c.user, rrTeam)
		require.NoError(t, err)
		require.Equal(t, rewardAccess{member: c.member, admin: c.admin, manage: c.manage}, access, c.user)
	}
}
