package main

import (
	"testing"

	"github.com/mattermost/mattermost/server/public/model"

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
	// A deactivated user who is still on the team, also named before deactivation.
	const deactivated = "deactivatedaaaaaaaaaaaaaaa"
	env.addUser(deactivated, "gone", "ko", model.SystemUserRoleId).DeleteAt = 1
	env.api.On("GetTeamMember", rrTeam, deactivated).Return(&model.TeamMember{TeamId: rrTeam, UserId: deactivated}, nil).Maybe()
	env.api.On("HasPermissionToTeam", deactivated, rrTeam, model.PermissionManageTeam).Return(false).Maybe()
	env.mem.rewardManagers = map[string][]string{rrTeam: {rrGuest, rrHR2, rrLeftMember, rrOutsider, deactivated}}

	for _, c := range []struct {
		user                  string
		member, admin, manage bool
	}{
		{rrAdmin, true, true, true},
		{rrSysadmin, true, true, true},
		{rrHR2, true, false, true},
		{rrHR1, true, false, false},
		{rrMember, true, false, false},
		// contracts/api.md: guests and deactivated users get 403 everywhere.
		{rrGuest, false, false, false},
		{deactivated, false, false, false},
		{rrLeftMember, false, false, false},
		{rrOutsider, false, false, false},
	} {
		access, err := env.p.rewardAccessFor(c.user, rrTeam)
		require.NoError(t, err)
		require.Equal(t, rewardAccess{member: c.member, admin: c.admin, manage: c.manage}, access, c.user)
	}
}
