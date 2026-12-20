package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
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

func (e *recognitionEnv) putSettlementManagers(userID string, ids any) *httptest.ResponseRecorder {
	return e.do(http.MethodPut, "/settings?team_id="+rrTeam, userID, map[string]any{"timezone": "UTC", "settlement_managers": ids})
}

func TestSettingsSettlementManagers(t *testing.T) {
	env := newRecognitionEnv(t)
	env.addCelebrationPeople()
	get := func(userID string) map[string]any {
		rec := env.do(http.MethodGet, "/settings?team_id="+rrTeam, userID, nil)
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		return decodeJSON(t, rec)
	}
	require.Equal(t, []any{}, get(rrAdmin)["settlement_managers"])

	rec := env.putSettlementManagers(rrAdmin, []any{rrHR2, rrHR1})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	want := []any{
		map[string]any{"id": rrHR1, "username": "hrone", "display_name": "hrone", "active": true},
		map[string]any{"id": rrHR2, "username": "hrtwo", "display_name": "hrtwo", "active": true},
	}
	require.Equal(t, want, decodeJSON(t, rec)["settlement_managers"])
	require.Equal(t, want, get(rrAdmin)["settlement_managers"])
	require.Equal(t, true, get(rrHR1)["can_view_settlement"])
	for _, user := range []string{rrHR1, rrMember} {
		require.NotContains(t, get(user), "settlement_managers", "only team admins see who they are")
	}

	// Left out or null, they stay; an empty list takes everyone off.
	require.Equal(t, http.StatusOK, env.do(http.MethodPut, "/settings?team_id="+rrTeam, rrAdmin, map[string]any{"timezone": "UTC"}).Code)
	require.Equal(t, http.StatusOK, env.putSettlementManagers(rrAdmin, nil).Code)
	require.Equal(t, []string{rrHR1, rrHR2}, env.mem.settlementManagers[rrTeam])
	require.Equal(t, http.StatusOK, env.putSettlementManagers(rrAdmin, []any{}).Code)
	require.Empty(t, env.mem.settlementManagers[rrTeam])
	require.Equal(t, false, get(rrHR1)["can_view_settlement"])
}

func TestPutSettingsRejectsUnusableSettlementManagers(t *testing.T) {
	for name, ids := range map[string][]any{
		"a duplicate":     {rrHR1, rrHR1},
		"a guest":         {rrHR1, rrGuest},
		"a bot":           {rrBotID},
		"not in the team": {rrOutsider},
		"left the team":   {rrLeftMember},
		"an empty id":     {""},
	} {
		env := newRecognitionEnv(t)
		env.addCelebrationPeople()
		env.mem.settlementManagers = map[string][]string{rrTeam: {rrHR2}}
		requireRecognitionError(t, env.putSettlementManagers(rrAdmin, ids), http.StatusBadRequest, "rr.settings.settlement_managers_invalid", "settlement_managers")
		require.Equal(t, []string{rrHR2}, env.mem.settlementManagers[rrTeam], name)
	}

	// Someone named who left stays on the list until taken off.
	env := newRecognitionEnv(t)
	env.addCelebrationPeople()
	env.mem.settlementManagers = map[string][]string{rrTeam: {rrLeftMember}}
	rec := env.putSettlementManagers(rrAdmin, []any{rrHR1, rrLeftMember})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.ElementsMatch(t, []string{rrHR1, rrLeftMember}, env.mem.settlementManagers[rrTeam])
}

func TestSettlementManagersAreTwentyAtMost(t *testing.T) {
	env := newRecognitionEnv(t)
	ids := []any{}
	for i := 0; i < 21; i++ {
		id := fmt.Sprintf("many%022d", i)
		ids = append(ids, id)
		env.addUser(id, fmt.Sprintf("many%d", i), "ko", model.SystemUserRoleId)
		env.api.On("GetTeamMember", rrTeam, id).Return(&model.TeamMember{TeamId: rrTeam, UserId: id}, nil).Maybe()
	}
	requireRecognitionError(t, env.putSettlementManagers(rrAdmin, ids), http.StatusBadRequest, "rr.settings.settlement_managers_invalid", "settlement_managers")
	require.Empty(t, env.mem.settlementManagers[rrTeam])

	require.Equal(t, http.StatusOK, env.putSettlementManagers(rrAdmin, ids[:20]).Code)
	require.Len(t, env.mem.settlementManagers[rrTeam], 20)
}

// FR-003: reading the settlement opens nothing else.
func TestSettlementManagersDoNothingElse(t *testing.T) {
	env := newSettlementEnv(t)
	requireRecognitionError(t, env.putSettlementManagers(rrHR2, []any{rrHR2}), http.StatusForbidden, "rr.forbidden", "")
	for _, call := range []struct {
		method, path string
		body         any
	}{
		{http.MethodGet, "/points/people/" + rrMember, nil},
		{http.MethodPost, "/points/adjustments", map[string]any{"user_id": rrMember, "delta": 10, "reason": "x", "request_key": "abcdefghijklmnopqrstuvwxyz"}},
		{http.MethodGet, "/audit", nil},
	} {
		rec := env.do(call.method, call.path+"?team_id="+rrTeam, rrHR2, call.body)
		requireRecognitionError(t, rec, http.StatusForbidden, "rr.forbidden", "")
	}
}
