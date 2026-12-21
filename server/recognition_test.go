package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/stretchr/testify/require"
)

const (
	rrTeam        = "teamaaaaaaaaaaaaaaaaaaaaaa"
	rrAdmin       = "adminaaaaaaaaaaaaaaaaaaaaa"
	rrMember      = "memberaaaaaaaaaaaaaaaaaaaa"
	rrSysadmin    = "sysadminaaaaaaaaaaaaaaaaaa"
	rrOutsider    = "outsideraaaaaaaaaaaaaaaaaa"
	rrLeftMember  = "leftmemberaaaaaaaaaaaaaaaa"
	rrOtherTeamID = "otherteamaaaaaaaaaaaaaaaaa"
)

// addRecognitionUsers registers the four kinds of user the recognition API distinguishes,
// plus one who left the team. Team admins and system admins hold manage_team on the team.
func (e *flowEnv) addRecognitionUsers() {
	e.addUser(rrAdmin, "teamadmin", "ko", model.SystemUserRoleId)
	e.addUser(rrMember, "member", "ko", model.SystemUserRoleId)
	e.addUser(rrSysadmin, "sysadmin", "en", model.SystemAdminRoleId+" "+model.SystemUserRoleId)
	e.addUser(rrOutsider, "outsider", "ko", model.SystemUserRoleId)
	e.addUser(rrLeftMember, "left", "ko", model.SystemUserRoleId)

	for _, team := range []string{rrTeam, rrOtherTeamID} {
		for _, u := range []string{rrAdmin, rrMember, rrOutsider, rrLeftMember} {
			e.api.On("HasPermissionToTeam", u, team, model.PermissionManageTeam).Return(u == rrAdmin && team == rrTeam).Maybe()
		}
		e.api.On("HasPermissionToTeam", rrSysadmin, team, model.PermissionManageTeam).Return(true).Maybe()
	}

	notFound := model.NewAppError("GetTeamMember", "app.team.get_member.missing.app_error", nil, "", http.StatusNotFound)
	member := func(u string) *model.TeamMember { return &model.TeamMember{TeamId: rrTeam, UserId: u} }
	e.api.On("GetTeamMember", rrTeam, rrAdmin).Return(member(rrAdmin), nil).Maybe()
	e.api.On("GetTeamMember", rrTeam, rrMember).Return(member(rrMember), nil).Maybe()
	left := member(rrLeftMember)
	left.DeleteAt = 1
	e.api.On("GetTeamMember", rrTeam, rrLeftMember).Return(left, nil).Maybe()
	for _, u := range []string{rrSysadmin, rrOutsider} {
		e.api.On("GetTeamMember", rrTeam, u).Return(nil, notFound).Maybe()
	}
	for _, u := range []string{rrAdmin, rrMember, rrSysadmin, rrOutsider, rrLeftMember} {
		e.api.On("GetTeamMember", rrOtherTeamID, u).Return(nil, notFound).Maybe()
	}
}

func TestRecognitionAccess(t *testing.T) {
	env := newFlowEnv(t, "ko")
	env.addRecognitionUsers()

	cases := []struct {
		user          string
		member, admin bool
	}{
		{rrAdmin, true, true},
		{rrMember, true, false},
		{rrSysadmin, true, true},
		{rrOutsider, false, false},
		{rrLeftMember, false, false},
	}
	for _, c := range cases {
		got := env.p.recognitionAccessFor(c.user, rrTeam)
		require.Equal(t, c.member, got.member, c.user)
		require.Equal(t, c.admin, got.admin, c.user)
	}
}

func decodeAPIError(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var body map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	return body
}

func TestWriteRecognitionErrorTranslatesForRequester(t *testing.T) {
	env := newFlowEnv(t, "ko")
	env.addRecognitionUsers()

	rec := httptest.NewRecorder()
	env.p.writeRecognitionError(rec, rrMember, recognitionError{id: rrErrNameLength, status: http.StatusBadRequest, field: "name"})
	require.Equal(t, http.StatusBadRequest, rec.Code)
	body := decodeAPIError(t, rec)
	require.Equal(t, "rr.values.name_length", body["id"])
	require.Equal(t, "name", body["field"])
	require.Contains(t, body["message"], "30자")
	require.NotContains(t, body, "existing_value")

	rec = httptest.NewRecorder()
	env.p.writeRecognitionError(rec, rrSysadmin, recognitionError{id: rrErrNameLength, status: http.StatusBadRequest, field: "name"})
	require.Contains(t, decodeAPIError(t, rec)["message"], "30 characters")
}

var errSecretDetail = errors.New("secret db detail")

func TestWriteRecognitionErrorHidesInternalDetail(t *testing.T) {
	env := newFlowEnv(t, "ko")
	env.addRecognitionUsers()

	rec := httptest.NewRecorder()
	env.p.writeRecognitionInternalError(rec, rrMember, errSecretDetail)
	require.Equal(t, http.StatusInternalServerError, rec.Code)
	body := decodeAPIError(t, rec)
	require.Equal(t, "rr.internal", body["id"])
	require.NotContains(t, body["message"], "secret")
	require.NotEmpty(t, env.loggedErrors(), "the cause is logged on the server")
}

func TestRecognitionErrorIDsAllTranslate(t *testing.T) {
	env := newFlowEnv(t, "ko")
	for id, key := range recognitionErrorKeys {
		for _, locale := range []string{"ko", "en"} {
			require.NotEqual(t, key, env.p.i18n.For(locale)(key), "%s has no %s message", id, locale)
		}
	}
	require.Len(t, recognitionErrorKeys, 109)
}
