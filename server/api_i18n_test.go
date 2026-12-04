package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/larkox/mattermost-plugin-badges/badgesmodel"
)

type dialogHandler func(http.ResponseWriter, *http.Request, string)

// submitDialog calls a dialog handler as the user and decodes its response.
func submitDialog(t *testing.T, handler dialogHandler, userID string, req *model.SubmitDialogRequest) model.SubmitDialogResponse {
	t.Helper()
	body, err := json.Marshal(req)
	require.NoError(t, err)
	w := httptest.NewRecorder()
	handler(w, httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(body)), userID)

	var resp model.SubmitDialogResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp), w.Body.String())
	return resp
}

func TestDialogEmptyFieldIsTranslated(t *testing.T) {
	for locale, want := range map[string][2]string{
		"en": {"Error: Invalid argument", "Field empty or not recognized."},
		"ko": {"오류: 입력값이 올바르지 않습니다", "값이 비었거나 인식할 수 없습니다."},
	} {
		env := newFlowEnv(t, "en")
		env.addUser("u1", "alice", locale, userRoles)
		resp := submitDialog(t, env.p.dialogCreateBadge, "u1", &model.SubmitDialogRequest{Submission: map[string]any{}})
		assert.Equal(t, want[0], resp.Error, locale)
		assert.Equal(t, map[string]string{DialogFieldBadgeName: want[1]}, resp.Errors, locale)
	}
}

func TestDialogUnknownAllowlistUserHidesRawError(t *testing.T) {
	for locale, want := range map[string][2]string{
		"en": {"Error: Cannot find user", "Error getting user bob."},
		"ko": {"오류: 사용자를 찾을 수 없습니다", "사용자를 찾을 수 없습니다: bob"},
	} {
		env := newFlowEnv(t, "en")
		env.addUser("admin", "alice", locale, adminRoles)
		env.missingUsername("bob")
		resp := submitDialog(t, env.p.dialogCreateType, "admin", &model.SubmitDialogRequest{Submission: map[string]any{
			DialogFieldTypeName:               "Kudos",
			DialogFieldTypeAllowlistCanCreate: "bob",
		}})
		assert.Equal(t, want[0], resp.Error, locale)
		assert.Equal(t, map[string]string{DialogFieldTypeAllowlistCanCreate: want[1]}, resp.Errors, locale)
	}
}

func TestDialogUnknownErrorIsLoggedAndTranslated(t *testing.T) {
	for locale, want := range map[string]string{
		"en": "Error: An unknown error occurred. Please talk to your system administrator for help.",
		"ko": "오류: 알 수 없는 오류가 발생했습니다. 시스템 관리자에게 문의하세요.",
	} {
		env := newFlowEnv(t, "en")
		env.addUser("admin", "alice", locale, adminRoles)
		env.store.addType = func(*badgesmodel.BadgeTypeDefinition) (*badgesmodel.BadgeTypeDefinition, error) {
			return nil, errors.New("pq: connection refused")
		}
		resp := submitDialog(t, env.p.dialogCreateType, "admin", &model.SubmitDialogRequest{Submission: map[string]any{
			DialogFieldTypeName: "Kudos",
		}})
		assert.Equal(t, want, resp.Error, locale)
		assert.Contains(t, strings.Join(env.loggedErrors(), "\n"), "pq: connection refused")
	}
}

func TestDialogKnownErrorIsTranslated(t *testing.T) {
	for locale, want := range map[string]string{
		"en": "Error: invalid badge",
		"ko": "오류: 뱃지 정보가 올바르지 않습니다",
	} {
		env := newFlowEnv(t, "en")
		env.addUser("admin", "alice", locale, adminRoles)
		env.store.getType = func(id badgesmodel.BadgeType) (*badgesmodel.BadgeTypeDefinition, error) {
			return &badgesmodel.BadgeTypeDefinition{ID: id, Name: "Kudos"}, nil
		}
		env.store.addBadge = func(*badgesmodel.Badge) (*badgesmodel.Badge, error) {
			return nil, errInvalidBadge
		}
		resp := submitDialog(t, env.p.dialogCreateBadge, "admin", &model.SubmitDialogRequest{Submission: map[string]any{
			DialogFieldBadgeName:        "Helper",
			DialogFieldBadgeDescription: "d",
			DialogFieldBadgeImage:       "star",
			DialogFieldBadgeType:        "type1",
		}})
		assert.Equal(t, want, resp.Error, locale)
	}
}

func TestDialogSuccessMessageIsTranslated(t *testing.T) {
	for locale, want := range map[string]string{
		"en": "Type `Kudos` created.",
		"ko": "`Kudos` 유형을 만들었습니다.",
	} {
		env := newFlowEnv(t, "en")
		env.addUser("admin", "alice", locale, adminRoles)
		env.store.addType = func(bt *badgesmodel.BadgeTypeDefinition) (*badgesmodel.BadgeTypeDefinition, error) {
			return bt, nil
		}
		posts := env.captureEphemeral()
		resp := submitDialog(t, env.p.dialogCreateType, "admin", &model.SubmitDialogRequest{Submission: map[string]any{
			DialogFieldTypeName: "Kudos",
		}})
		assert.Empty(t, resp.Error)
		require.Len(t, *posts, 1)
		assert.Equal(t, want, (*posts)[0].Message, locale)
	}
}

// The select dialog reopens the edit dialog by running the edit command as the
// same user, so the reopened dialog follows that user's language.
func TestSelectTypeReopensEditDialogInUserLanguage(t *testing.T) {
	env := newFlowEnv(t, "en")
	env.addUser("admin", "alice", "ko", adminRoles)
	env.store.getType = func(id badgesmodel.BadgeType) (*badgesmodel.BadgeTypeDefinition, error) {
		return &badgesmodel.BadgeTypeDefinition{ID: id, Name: "Kudos"}, nil
	}

	var executed *model.CommandArgs
	env.api.On("ExecuteSlashCommand", mock.Anything).Run(func(a mock.Arguments) {
		executed = a.Get(0).(*model.CommandArgs)
	}).Return(&model.CommandResponse{}, nil)

	submitDialog(t, env.p.dialogSelectType, "admin", &model.SubmitDialogRequest{Submission: map[string]any{
		DialogFieldBadgeType: "type1",
	}})
	require.NotNil(t, executed)
	assert.Equal(t, "admin", executed.UserId)
	assert.True(t, strings.HasPrefix(executed.Command, "/badges edit type --type type1"))

	req := captureDialog(env)
	_, messages := runCommand(t, env, executed.UserId, executed.Command)
	require.Empty(t, messages)
	assert.Equal(t, "유형 수정", req.Dialog.Title)
	assert.Equal(t, "이름", req.Dialog.Elements[0].DisplayName)
	assert.Equal(t, "Kudos", req.Dialog.Elements[0].Default)
}

func TestDialogGrantStoreFailureIsLoggedAndTranslated(t *testing.T) {
	for locale, want := range map[string]string{
		"en": "Error: An unknown error occurred. Please talk to your system administrator for help.",
		"ko": "오류: 알 수 없는 오류가 발생했습니다. 시스템 관리자에게 문의하세요.",
	} {
		env := grantEnv(t, locale)
		env.addUser("bob", "bob", "en", userRoles)
		env.store.grantBadge = func(badgesmodel.BadgeID, string, string, string) (bool, error) {
			return false, errors.New("pq: connection refused")
		}
		resp := submitDialog(t, env.p.dialogGrant, "granter", &model.SubmitDialogRequest{
			State:      "bob",
			Submission: map[string]any{DialogFieldBadge: "b1"},
		})
		assert.Equal(t, want, resp.Error, locale)
		assert.Contains(t, strings.Join(env.loggedErrors(), "\n"), "pq: connection refused")
	}
}

// A grant time the server cannot parse is an unexpected error (FR-008).
func TestDialogUngrantBadGrantTimeIsLoggedAndUnknown(t *testing.T) {
	for locale, want := range map[string]string{
		"en": "Error: An unknown error occurred. Please talk to your system administrator for help.",
		"ko": "오류: 알 수 없는 오류가 발생했습니다. 시스템 관리자에게 문의하세요.",
	} {
		env := newFlowEnv(t, "en")
		env.addUser("admin", "alice", locale, adminRoles)
		resp := submitDialog(t, env.p.dialogUngrant, "admin", &model.SubmitDialogRequest{
			State:      "b1|bob",
			Submission: map[string]any{DialogFieldUngrantGrant: "not-a-time"},
		})
		assert.Equal(t, want, resp.Error, locale)
		assert.Contains(t, strings.Join(env.loggedErrors(), "\n"), "not-a-time")
	}
}
