package main

import (
	"net/http"
	"net/http/httptest"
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

func (e *recognitionEnv) putRewardManagers(userID string, ids any) *httptest.ResponseRecorder {
	return e.do(http.MethodPut, "/settings?team_id="+rrTeam, userID, map[string]any{"timezone": "UTC", "reward_managers": ids})
}

// US5 AC1, AC2, AC5 (contracts/api.md, 설정 확장).
func TestSettingsRewardManagers(t *testing.T) {
	env := newRecognitionEnv(t)
	env.addCelebrationPeople()
	get := func(userID string) map[string]any {
		rec := env.do(http.MethodGet, "/settings?team_id="+rrTeam, userID, nil)
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		return decodeJSON(t, rec)
	}

	body := get(rrMember)
	require.Equal(t, false, body["can_manage_rewards"])
	require.NotContains(t, body, "reward_managers", "only team admins see who they are")
	body = get(rrAdmin)
	require.Equal(t, true, body["can_manage_rewards"], "a team admin manages rewards")
	require.Equal(t, []any{}, body["reward_managers"])

	rec := env.putRewardManagers(rrAdmin, []any{rrHR2, rrHR1})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	want := []any{
		map[string]any{"id": rrHR1, "username": "hrone", "display_name": "hrone", "active": true},
		map[string]any{"id": rrHR2, "username": "hrtwo", "display_name": "hrtwo", "active": true},
	}
	require.Equal(t, want, decodeJSON(t, rec)["reward_managers"])
	require.Equal(t, []string{rrHR1, rrHR2}, env.mem.rewardManagers[rrTeam])

	// US5 AC2: a named manager gets the reward tabs and nothing more.
	body = get(rrHR1)
	require.Equal(t, true, body["can_manage_rewards"])
	require.Equal(t, false, body["can_manage"])
	require.NotContains(t, body, "reward_managers")
	requireRecognitionError(t, env.putRewardManagers(rrHR1, []any{rrHR1}), http.StatusForbidden, "rr.forbidden", "")

	// US5 AC5: a save without the field, or with null, keeps them; an empty list clears them.
	require.Equal(t, http.StatusOK, env.do(http.MethodPut, "/settings?team_id="+rrTeam, rrAdmin, map[string]any{"timezone": "UTC"}).Code)
	require.Equal(t, []string{rrHR1, rrHR2}, env.mem.rewardManagers[rrTeam])
	require.Equal(t, http.StatusOK, env.putRewardManagers(rrAdmin, nil).Code)
	require.Equal(t, []string{rrHR1, rrHR2}, env.mem.rewardManagers[rrTeam])
	rec = env.putRewardManagers(rrAdmin, []any{})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Empty(t, env.mem.rewardManagers[rrTeam])
	require.Equal(t, false, get(rrHR1)["can_manage_rewards"], "US5 AC4: once taken off, no access")
}

// US5 AC3.
func TestPutSettingsRejectsUnusableRewardManagers(t *testing.T) {
	tooMany := []any{}
	for i := 0; i < 21; i++ {
		tooMany = append(tooMany, rrHR1)
	}
	for name, ids := range map[string][]any{
		"21 people":       tooMany,
		"a duplicate":     {rrHR1, rrHR1},
		"a guest":         {rrHR1, rrGuest},
		"a bot":           {rrBotID},
		"not in the team": {rrOutsider},
		"left the team":   {rrLeftMember},
		"an empty id":     {""},
	} {
		env := newRecognitionEnv(t)
		env.addCelebrationPeople()
		env.mem.rewardManagers = map[string][]string{rrTeam: {rrHR2}}
		requireRecognitionError(t, env.putRewardManagers(rrAdmin, ids), http.StatusBadRequest, "rr.settings.reward_managers_invalid", "reward_managers")
		require.Equal(t, []string{rrHR2}, env.mem.rewardManagers[rrTeam], name)
	}

	// A named manager who left stays on the list until taken off (research R8).
	env := newRecognitionEnv(t)
	env.addCelebrationPeople()
	env.mem.rewardManagers = map[string][]string{rrTeam: {rrHR1, rrLeftMember}}
	rec := env.putRewardManagers(rrAdmin, []any{rrHR1, rrLeftMember})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	managers := decodeJSON(t, rec)["reward_managers"].([]any)
	require.Len(t, managers, 2)
	for _, m := range managers {
		if m.(map[string]any)["id"] == rrLeftMember {
			require.Equal(t, false, m.(map[string]any)["active"])
		}
	}
}
