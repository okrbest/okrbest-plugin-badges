package main

import (
	"net/http"
	"testing"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/stretchr/testify/require"
)

func (m *memRecognitionStore) SettlementManagerIDs(teamID string) ([]string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]string{}, m.settlementManagers[teamID]...), nil
}

func TestSettlementAccess(t *testing.T) {
	env := newRecognitionEnv(t)
	env.addCelebrationPeople()
	const deactivated = "deactivatedaaaaaaaaaaaaaaa"
	env.addUser(deactivated, "gone", "ko", model.SystemUserRoleId).DeleteAt = 1
	env.api.On("GetTeamMember", rrTeam, deactivated).Return(&model.TeamMember{TeamId: rrTeam, UserId: deactivated}, nil).Maybe()
	env.api.On("HasPermissionToTeam", deactivated, rrTeam, model.PermissionManageTeam).Return(false).Maybe()
	env.api.On("HasPermissionToTeam", rrHR2, rrOtherTeamID, model.PermissionManageTeam).Return(false).Maybe()

	// HR1 is only a reward manager. HR2 is a settlement manager here, and one of another team
	// they are not in.
	env.mem.rewardManagers = map[string][]string{rrTeam: {rrHR1}}
	env.mem.settlementManagers = map[string][]string{
		rrTeam:        {rrHR2, rrGuest, rrBotID, deactivated, rrLeftMember, rrOutsider},
		rrOtherTeamID: {rrHR2},
	}
	for _, c := range []struct {
		name, user, team string
		want             bool
	}{
		{"team admin", rrAdmin, rrTeam, true},
		{"system admin", rrSysadmin, rrTeam, true},
		{"settlement manager", rrHR2, rrTeam, true},
		{"reward manager", rrHR1, rrTeam, false},
		{"member", rrMember, rrTeam, false},
		{"named guest", rrGuest, rrTeam, false},
		{"named bot", rrBotID, rrTeam, false},
		{"named, deactivated", deactivated, rrTeam, false},
		{"named, left the team", rrLeftMember, rrTeam, false},
		{"named, never in the team", rrOutsider, rrTeam, false},
		{"named in a team they are not in", rrHR2, rrOtherTeamID, false},
	} {
		got, err := env.p.settlementAccess(c.user, c.team)
		require.NoError(t, err)
		require.Equal(t, c.want, got, c.name)
	}

	// Someone who is both keeps both roles.
	env.mem.rewardManagers[rrTeam] = []string{rrHR2}
	got, err := env.p.settlementAccess(rrHR2, rrTeam)
	require.NoError(t, err)
	require.True(t, got)
	rewards, err := env.p.rewardAccessFor(rrHR2, rrTeam)
	require.NoError(t, err)
	require.True(t, rewards.manage)
}

func TestSettingsSayWhoSeesTheSettlement(t *testing.T) {
	env := newRecognitionEnv(t)
	env.addCelebrationPeople()
	env.mem.rewardManagers = map[string][]string{rrTeam: {rrHR1}}
	env.mem.settlementManagers = map[string][]string{rrTeam: {rrHR2}}
	for user, want := range map[string]bool{rrAdmin: true, rrSysadmin: true, rrHR2: true, rrHR1: false, rrMember: false} {
		rec := env.do(http.MethodGet, "/settings?team_id="+rrTeam, user, nil)
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		require.Equal(t, want, decodeJSON(t, rec)["can_view_settlement"], user)
	}
	rec := env.do(http.MethodPut, "/settings?team_id="+rrTeam, rrAdmin, map[string]any{"timezone": "UTC"})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Equal(t, true, decodeJSON(t, rec)["can_view_settlement"])
}
