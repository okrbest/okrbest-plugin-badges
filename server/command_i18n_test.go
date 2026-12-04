package main

import (
	"errors"
	"testing"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/larkox/mattermost-plugin-badges/badgesmodel"
	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

const (
	adminRoles = model.SystemUserRoleId + " " + model.SystemAdminRoleId
	userRoles  = model.SystemUserRoleId
)

// runCommand executes a slash command as the user and returns the response text
// and the ephemeral messages the user received.
func runCommand(t *testing.T, env *flowEnv, userID, command string) (string, []string) {
	t.Helper()
	posts := env.captureEphemeral()
	resp, appErr := env.p.ExecuteCommand(nil, &model.CommandArgs{UserId: userID, ChannelId: "channel", Command: command})
	require.Nil(t, appErr)
	require.NotNil(t, resp)
	var messages []string
	for _, post := range *posts {
		messages = append(messages, post.Message)
	}
	return resp.Text, messages
}

func TestCommandHelpIsTranslated(t *testing.T) {
	for locale, want := range map[string]string{"en": "Available Commands:\n", "ko": "사용 가능한 명령:\n"} {
		env := newFlowEnv(t, "en")
		env.addUser("u1", "alice", locale, userRoles)

		for _, command := range []string{"/badges", "/badges nope"} {
			_, messages := runCommand(t, env, "u1", command)
			assert.Contains(t, messages, want, "%s %q", locale, command)
		}
	}
}

func TestCommandTargetHintsAreTranslated(t *testing.T) {
	cases := []struct {
		command string
		en      string
	}{
		{"/badges create", "Specify what you want to create."},
		{"/badges create nope", "You can create either badge or type"},
		{"/badges edit", "Specify what you want to create."},
		{"/badges edit nope", "You can create either badge or type"},
		{"/badges subscription", "Specify what you want to do."},
		{"/badges subscription nope", "You can either create or delete subscriptions"},
	}
	for _, c := range cases {
		env := newFlowEnv(t, "en")
		env.addUser("en", "alice", "en", userRoles)
		env.addUser("ko", "bora", "ko", userRoles)

		text, _ := runCommand(t, env, "en", c.command)
		assert.Equal(t, c.en, text, c.command)

		koText, _ := runCommand(t, env, "ko", c.command)
		assert.NotEqual(t, c.en, koText, c.command)
		assert.NotEmpty(t, koText, c.command)
	}

	env := newFlowEnv(t, "en")
	env.addUser("ko", "bora", "ko", userRoles)
	createText, _ := runCommand(t, env, "ko", "/badges create")
	editText, _ := runCommand(t, env, "ko", "/badges edit")
	assert.NotEqual(t, createText, editText, "edit hint must not say create in Korean")
}

func grantEnv(t *testing.T, locale string) *flowEnv {
	t.Helper()
	env := newFlowEnv(t, "en")
	env.addUser("granter", "alice", locale, adminRoles)
	env.store.getBadge = func(id badgesmodel.BadgeID) (*badgesmodel.Badge, error) {
		return &badgesmodel.Badge{ID: id, Name: "Helper", Type: "type1"}, nil
	}
	env.store.getType = func(id badgesmodel.BadgeType) (*badgesmodel.BadgeTypeDefinition, error) {
		return &badgesmodel.BadgeTypeDefinition{ID: id, Name: "Kudos"}, nil
	}
	return env
}

func TestCommandKnownErrorIsTranslated(t *testing.T) {
	for locale, want := range map[string]string{
		"en": "__Error: badge not found__",
		"ko": "__오류: 뱃지를 찾을 수 없습니다__",
	} {
		env := grantEnv(t, locale)
		env.store.getBadge = func(badgesmodel.BadgeID) (*badgesmodel.Badge, error) {
			return nil, sqlstore.ErrBadgeNotFound
		}
		_, messages := runCommand(t, env, "granter", "/badges grant --badge b1 --user bob")
		assert.Equal(t, []string{want}, messages, locale)
		assert.Empty(t, env.loggedErrors())
	}
}

func TestCommandFlagErrorIsTranslated(t *testing.T) {
	for locale, want := range map[string]string{
		"en": "__Error: unknown flag: --nope__",
		"ko": "__오류: 알 수 없는 옵션입니다: --nope__",
	} {
		env := grantEnv(t, locale)
		_, messages := runCommand(t, env, "granter", "/badges grant --nope")
		assert.Equal(t, []string{want}, messages, locale)
	}
}

func TestCommandUserLookupFailureHidesRawError(t *testing.T) {
	for locale, want := range map[string]string{
		"en": "__Error: Error getting user bob.__",
		"ko": "__오류: 사용자를 찾을 수 없습니다: bob__",
	} {
		env := grantEnv(t, locale)
		env.missingUsername("bob")
		_, messages := runCommand(t, env, "granter", "/badges grant --badge b1 --user @bob")
		assert.Equal(t, []string{want}, messages, locale)
	}
}

func TestCommandUnknownErrorIsLoggedAndTranslated(t *testing.T) {
	for locale, want := range map[string]string{
		"en": "An unknown error occurred. Please talk to your system administrator for help.",
		"ko": "알 수 없는 오류가 발생했습니다. 시스템 관리자에게 문의하세요.",
	} {
		env := grantEnv(t, locale)
		env.store.getBadge = func(badgesmodel.BadgeID) (*badgesmodel.Badge, error) {
			return nil, errors.New("pq: connection refused")
		}
		_, messages := runCommand(t, env, "granter", "/badges grant --badge b1 --user bob")
		assert.Equal(t, []string{want}, messages, locale)
		assert.Contains(t, env.loggedErrors(), "pq: connection refused")
	}
}

func TestCommandCleanRequiresAdminInUserLanguage(t *testing.T) {
	for locale, want := range map[string]string{
		"en": "Only a system admin can clean the badges database.",
		"ko": "시스템 관리자만 뱃지 데이터베이스를 정리할 수 있습니다.",
	} {
		env := newFlowEnv(t, "en")
		env.addUser("u1", "alice", locale, userRoles)
		text, _ := runCommand(t, env, "u1", "/badges test-clean")
		assert.Equal(t, want, text, locale)
	}
}

// captureDialog records the dialog the command opens.
func captureDialog(env *flowEnv) *model.OpenDialogRequest {
	var req model.OpenDialogRequest
	env.api.On("OpenInteractiveDialog", mock.Anything).Run(func(a mock.Arguments) {
		req = a.Get(0).(model.OpenDialogRequest)
	}).Return(nil).Maybe()
	return &req
}

func TestEditBadgeDialogIsTranslated(t *testing.T) {
	for locale, want := range map[string]struct{ title, submit, name string }{
		"en": {"Edit badge", "Edit", "Name"},
		"ko": {"뱃지 수정", "수정", "이름"},
	} {
		env := newFlowEnv(t, "en")
		env.addUser("u1", "alice", locale, adminRoles)
		env.store.getBadge = func(id badgesmodel.BadgeID) (*badgesmodel.Badge, error) {
			return &badgesmodel.Badge{ID: id, Name: "Helper", Description: "d", Image: "star", Type: "type1", Multiple: true, CreatedBy: "u1"}, nil
		}
		env.store.getRawTypes = func() (badgesmodel.BadgeTypeList, error) {
			return badgesmodel.BadgeTypeList{{ID: "type1", Name: "Kudos", CreatedBy: "u1"}}, nil
		}
		req := captureDialog(env)

		text, messages := runCommand(t, env, "u1", "/badges edit badge --id b1")
		require.Empty(t, text)
		require.Empty(t, messages)

		d := req.Dialog
		assert.Equal(t, want.title, d.Title, locale)
		assert.Equal(t, want.submit, d.SubmitLabel, locale)
		assert.Equal(t, "b1", d.State)
		require.Len(t, d.Elements, 6)
		assert.Equal(t, want.name, d.Elements[0].DisplayName)

		names := []string{}
		for _, e := range d.Elements {
			names = append(names, e.Name)
		}
		assert.Equal(t, []string{
			DialogFieldBadgeName, DialogFieldBadgeDescription, DialogFieldBadgeImage,
			DialogFieldBadgeType, DialogFieldBadgeMultiple, DialogFieldBadgeDelete,
		}, names)
		assert.Equal(t, "Helper", d.Elements[0].Default)
		assert.Equal(t, TrueString, d.Elements[4].Default)
		assert.Equal(t, "Kudos", d.Elements[3].Options[0].Text)
		assert.Equal(t, "type1", d.Elements[3].Options[0].Value)
	}
}

func TestCommandRegistrationUsesGivenLanguage(t *testing.T) {
	en, ko := testTranslators(t)
	p := &Plugin{}

	enCmd := p.getCommand(en)
	assert.Equal(t, "Badges Bot", enCmd.DisplayName)
	assert.Equal(t, "Badges", enCmd.Description)
	assert.Equal(t, "Available commands:", enCmd.AutoCompleteDesc)
	assert.Equal(t, "[command]", enCmd.AutoCompleteHint)
	assert.Equal(t, "Grant a badge to a user", enCmd.AutocompleteData.SubCommands[0].HelpText)

	koCmd := p.getCommand(ko)
	assert.Equal(t, "badges", koCmd.Trigger)
	assert.Equal(t, "뱃지 봇", koCmd.DisplayName)
	assert.Equal(t, "뱃지", koCmd.Description)
	assert.Equal(t, "사용 가능한 명령:", koCmd.AutoCompleteDesc)
	assert.Equal(t, "[명령]", koCmd.AutoCompleteHint)

	// Every description is translated; command paths, argument names and the
	// syntax hints of subcommands stay. Only the root "[command]" hint is a word.
	assert.Equal(t, "[명령]", koCmd.AutocompleteData.Hint)
	var walk func(enData, koData *model.AutocompleteData, root bool)
	walk = func(enData, koData *model.AutocompleteData, root bool) {
		assert.Equal(t, enData.Trigger, koData.Trigger)
		if !root {
			assert.Equal(t, enData.Hint, koData.Hint, koData.Trigger)
		}
		assert.NotEqual(t, enData.HelpText, koData.HelpText, koData.Trigger)
		require.Len(t, koData.Arguments, len(enData.Arguments))
		for i := range enData.Arguments {
			assert.Equal(t, enData.Arguments[i].Name, koData.Arguments[i].Name)
			if enData.Arguments[i].Type == model.AutocompleteArgTypeText {
				assert.NotEqual(t, enData.Arguments[i].HelpText, koData.Arguments[i].HelpText, koData.Arguments[i].Name)
			}
		}
		require.Len(t, koData.SubCommands, len(enData.SubCommands))
		for i := range enData.SubCommands {
			walk(enData.SubCommands[i], koData.SubCommands[i], false)
		}
	}
	walk(enCmd.AutocompleteData, koCmd.AutocompleteData, true)
}

// --help is an ordinary user action, not an unexpected error.
func TestCommandHelpFlagIsAUserError(t *testing.T) {
	for locale, want := range map[string]string{
		"en": "__Error: pflag: help requested__",
		"ko": "__오류: 도움말 옵션은 지원하지 않습니다. /badges로 사용 가능한 명령을 확인하세요.__",
	} {
		env := grantEnv(t, locale)
		_, messages := runCommand(t, env, "granter", "/badges grant --help")
		assert.Equal(t, []string{want}, messages, locale)
		assert.Empty(t, env.loggedErrors(), locale)
	}
}
