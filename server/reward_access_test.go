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

// teamMembers makes GetTeamMembers list members, page by page of redemptionAdminPage.
func (e *recognitionEnv) teamMembers(members []*model.TeamMember) {
	for page := 0; page*redemptionAdminPage <= len(members); page++ {
		end := min((page+1)*redemptionAdminPage, len(members))
		e.api.On("GetTeamMembers", rrTeam, page, redemptionAdminPage).Return(members[page*redemptionAdminPage:end], nil).Maybe()
	}
}

func TestRedemptionHandlers(t *testing.T) {
	env := newRecognitionEnv(t)
	env.addCelebrationPeople()
	const (
		goneAdmin  = "goneadminaaaaaaaaaaaaaaaaa"
		leftAdmin  = "leftadminaaaaaaaaaaaaaaaaa"
		lateAdmin  = "lateadminaaaaaaaaaaaaaaaaa"
		guestAdmin = rrGuest
	)
	env.addUser(goneAdmin, "goneadmin", "ko", model.SystemUserRoleId).DeleteAt = 1
	env.addUser(leftAdmin, "leftadmin", "ko", model.SystemUserRoleId)
	env.addUser(lateAdmin, "lateadmin", "ko", model.SystemUserRoleId)

	// Team admins: a deactivated one, one who left, a guest, and rrAdmin. HR1 is not one.
	members := []*model.TeamMember{
		{TeamId: rrTeam, UserId: goneAdmin, SchemeAdmin: true},
		{TeamId: rrTeam, UserId: leftAdmin, SchemeAdmin: true, DeleteAt: 1},
		{TeamId: rrTeam, UserId: guestAdmin, SchemeAdmin: true},
		{TeamId: rrTeam, UserId: rrHR1},
		{TeamId: rrTeam, UserId: rrAdmin, SchemeAdmin: true},
	}
	env.teamMembers(members)

	// US1 AC8: an active named manager who is not the requester handles it.
	env.mem.rewardManagers = map[string][]string{rrTeam: {rrGuest, rrHR2, rrLeftMember}}
	got, err := env.p.redemptionHandlers(rrTeam, rrMember)
	require.NoError(t, err)
	require.Equal(t, []string{rrHR2}, got)

	// The only named manager asks: the active team admins handle it, never the system admin.
	got, err = env.p.redemptionHandlers(rrTeam, rrHR2)
	require.NoError(t, err)
	require.Equal(t, []string{rrAdmin}, got)

	// US2 AC9: no one but the requester could handle it.
	env.mem.rewardManagers = map[string][]string{}
	got, err = env.p.redemptionHandlers(rrTeam, rrAdmin)
	require.NoError(t, err)
	require.Empty(t, got)

	// Team admins on a later page count too.
	env.api.ExpectedCalls = removeCalls(env.api.ExpectedCalls, "GetTeamMembers")
	many := make([]*model.TeamMember, 0, redemptionAdminPage+1)
	for i := 0; i < redemptionAdminPage; i++ {
		many = append(many, &model.TeamMember{TeamId: rrTeam, UserId: rrHR1})
	}
	many = append(many, &model.TeamMember{TeamId: rrTeam, UserId: lateAdmin, SchemeAdmin: true})
	env.teamMembers(many)
	got, err = env.p.redemptionHandlers(rrTeam, rrMember)
	require.NoError(t, err)
	require.Equal(t, []string{lateAdmin}, got)
}
