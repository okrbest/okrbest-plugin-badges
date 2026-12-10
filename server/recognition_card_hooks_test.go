package main

import (
	"testing"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// Tests for host edits and deletions of recognition posts (research.md R3, R4).

func cardPost(message string) *model.Post {
	post := &model.Post{Id: "cardpost", ChannelId: chPublic, UserId: rrMember, Type: recognitionPostType, Message: message}
	post.AddProp("from_plugin", true)
	post.AddProp("rr_recognition_id", "recaaaaaaaaaaaaaaaaaaaaaaa")
	return post
}

func TestHostEditOfRecognitionCards(t *testing.T) {
	env := newCardEnv(t)
	refused := env.p.i18n.For("ko")("badges.server.rr.post.edit_refused")

	plain := &model.Post{Id: "plain", Message: "before"}
	changed := plain.Clone()
	changed.Message = "after"
	got, reason := env.p.MessageWillBeUpdated(nil, changed, plain)
	require.Empty(t, reason, "other posts are not ours")
	require.Equal(t, "after", got.Message)

	old := cardPost("before")
	pinned := old.Clone()
	pinned.IsPinned = true
	got, reason = env.p.MessageWillBeUpdated(nil, pinned, old)
	require.Empty(t, reason, "pinning keeps the text")
	require.True(t, got.IsPinned)

	edited := old.Clone()
	edited.Message = "after"
	got, reason = env.p.MessageWillBeUpdated(nil, edited, old)
	require.Nil(t, got)
	require.Equal(t, refused, reason, "the card's Edit is the way to change it")

	retyped := old.Clone()
	retyped.Type = ""
	_, reason = env.p.MessageWillBeUpdated(nil, retyped, old)
	require.Equal(t, refused, reason)

	relinked := old.Clone()
	relinked.AddProp("rr_recognition_id", "otheraaaaaaaaaaaaaaaaaaaaa")
	_, reason = env.p.MessageWillBeUpdated(nil, relinked, old)
	require.Equal(t, refused, reason)

	allowCardEdit("cardpost", "after")
	got, reason = env.p.MessageWillBeUpdated(nil, edited, old)
	require.Empty(t, reason, "the plugin's own edit")
	require.Equal(t, "after", got.Message)
	forgetCardEdit("cardpost")
	_, reason = env.p.MessageWillBeUpdated(nil, edited, old)
	require.Equal(t, refused, reason, "allowed once only")
}

func TestPluginCardEditsPassTheHook(t *testing.T) {
	env := newCardEnv(t)
	old := cardPost("before")
	*env.flow.posts = append(*env.flow.posts, old)
	env.trackPostEdits()
	var reasons []string
	env.api.ExpectedCalls = removeCalls(env.api.ExpectedCalls, "UpdatePost")
	env.api.On("UpdatePost", mock.Anything).Return(func(post *model.Post) *model.Post {
		_, reason := env.p.MessageWillBeUpdated(nil, post, old)
		reasons = append(reasons, reason)
		return post.Clone()
	}, nil)

	require.True(t, env.p.editPostMessage("cardpost", "after"))
	require.Equal(t, []string{""}, reasons, "the host lets the plugin's edit through")

	edited := old.Clone()
	edited.Message = "after"
	_, reason := env.p.MessageWillBeUpdated(nil, edited, old)
	require.NotEmpty(t, reason, "the allowance ends with the edit")
}
