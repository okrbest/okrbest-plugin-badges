package main

import (
	"testing"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// runRecognitionCommand executes a slash command in rrTeam's chPublic channel and returns the
// ephemeral messages the user received.
func (e *sendEnv) runRecognitionCommand(t *testing.T, userID, command string) []*model.Post {
	t.Helper()
	posts := e.captureEphemeral()
	resp, appErr := e.p.ExecuteCommand(nil, &model.CommandArgs{
		UserId: userID, TeamId: rrTeam, ChannelId: chPublic, Command: command, TriggerId: "trigger1",
	})
	require.Nil(t, appErr)
	require.NotNil(t, resp)
	return *posts
}

func TestRegisterCommandsAddsRecognitionTriggers(t *testing.T) {
	env := newSendEnv(t)
	var registered []*model.Command
	env.api.On("RegisterCommand", mock.Anything).Run(func(a mock.Arguments) {
		registered = append(registered, a.Get(0).(*model.Command))
	}).Return(nil)

	require.NoError(t, env.p.registerCommands())

	triggers := []string{}
	for _, c := range registered {
		triggers = append(triggers, c.Trigger)
	}
	require.Equal(t, []string{"badges", "칭찬", "kudos"}, triggers)

	ko := env.p.i18n.For("ko")
	for _, c := range registered[1:] {
		require.True(t, c.AutoComplete, c.Trigger)
		require.Equal(t, ko("badges.server.rr.command.display_name"), c.DisplayName, "server language")
		require.Equal(t, ko("badges.server.rr.command.description"), c.Description)
		require.Equal(t, ko("badges.server.rr.command.autocomplete_desc"), c.AutoCompleteDesc)
		require.Equal(t, ko("badges.server.rr.command.autocomplete_hint"), c.AutoCompleteHint)
	}
}

func TestRecognitionCommandRefusesGuests(t *testing.T) {
	env := newSendEnv(t)
	for _, command := range []string{"/칭찬", "/kudos", "/kudos @junho thanks for all the help", "/칭찬 --post abc"} {
		posts := env.runRecognitionCommand(t, sdGuest, command)
		require.Len(t, posts, 1, command)
		require.Equal(t, env.p.i18n.For("ko")("badges.server.rr.send.guest"), posts[0].Message, command)
		require.Equal(t, "bot", posts[0].UserId)
	}
}

func TestRecognitionCommandRefusesNonMembers(t *testing.T) {
	env := newSendEnv(t)
	posts := env.runRecognitionCommand(t, rrOutsider, "/kudos")
	require.Len(t, posts, 1)
	require.Equal(t, env.p.i18n.For("ko")("badges.server.rr.send.sender_not_allowed"), posts[0].Message)
}

func TestBadgesCommandIsUnchanged(t *testing.T) {
	env := newSendEnv(t)
	posts := env.runRecognitionCommand(t, rrMember, "/badges")
	require.Len(t, posts, 1)
	require.Contains(t, posts[0].Message, "사용 가능한 명령:")
}
