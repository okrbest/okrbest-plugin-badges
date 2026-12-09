package main

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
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

const (
	srcPost     = "srcpostaaaaaaaaaaaaaaaaaaa"
	srcReply    = "srcreplyaaaaaaaaaaaaaaaaaa"
	srcMissing  = "srcmissingaaaaaaaaaaaaaaaa"
	srcHidden   = "srchiddenaaaaaaaaaaaaaaaaa"
	srcOther    = "srcotheraaaaaaaaaaaaaaaaaa"
	srcDeleted  = "srcdeletedaaaaaaaaaaaaaaaa"
	srcBotPost  = "srcbotaaaaaaaaaaaaaaaaaaaa"
	srcSelfPost = "srcselfaaaaaaaaaaaaaaaaaaa"
)

// addSourcePosts registers messages to recognize. srcPost and srcReply are junho's messages in
// chPublic2, which rrMember can read; srcHidden is in chPrivate, which rrMember cannot read.
func (e *sendEnv) addSourcePosts() {
	long := strings.Repeat("가", 90)
	add := func(id, channelID, userID, message string, edit func(*model.Post)) {
		p := &model.Post{Id: id, ChannelId: channelID, UserId: userID, Message: message}
		if edit != nil {
			edit(p)
		}
		e.api.On("GetPost", id).Return(p, nil).Maybe()
	}
	add(srcPost, chPublic2, sdJunho, "배포 장애를\n밤새 막았어요 "+long, nil)
	add(srcReply, chPublic2, sdJunho, "답글이에요", func(p *model.Post) { p.RootId = srcPost })
	add(srcHidden, chPrivate, sdJunho, "비밀", nil)
	add(srcOther, chOther, sdJunho, "다른 팀", nil)
	add(srcDeleted, chPublic2, sdJunho, "지워짐", func(p *model.Post) { p.DeleteAt = 9 })
	add(srcBotPost, chPublic2, sdBot, "봇 메시지", nil)
	add(srcSelfPost, chPublic2, rrMember, "내 메시지", nil)
	e.api.On("GetPost", srcMissing).Return(nil, model.NewAppError("GetPost", "app.post.get.app_error", nil, "", http.StatusNotFound)).Maybe()
	for _, ch := range []string{chPublic2, chOther} {
		e.api.On("HasPermissionToChannel", rrMember, ch, model.PermissionReadChannel).Return(true).Maybe()
	}
	e.api.On("HasPermissionToChannel", rrMember, chPrivate, model.PermissionReadChannel).Return(false).Maybe()
}

func TestRecognizeMessageOpensPrefilledDialog(t *testing.T) {
	env := newSendEnv(t)
	env.addSourcePosts()
	env.channelAccess(chPublic2, rrMember, true, true)
	opened := env.captureDialogs()

	posts := env.runRecognitionCommand(t, rrMember, "/kudos --post "+srcPost)
	require.Empty(t, posts)
	require.Len(t, *opened, 1)
	d := (*opened)[0].Dialog
	require.Equal(t, "junho", element(t, d, "recipients").Default, "the author")

	var state recognitionDialogState
	require.NoError(t, json.Unmarshal([]byte(d.State), &state))
	require.Equal(t, recognitionDialogState{TeamID: rrTeam, ChannelID: chPublic2, SourcePostID: srcPost}, state,
		"the current channel is the message's channel")
	require.Contains(t, d.IntroductionText, "배포 장애를 밤새 막았어요", "line breaks become spaces")
	require.Contains(t, d.IntroductionText, "…")
	require.NotContains(t, d.IntroductionText, strings.Repeat("가", 90), "only the first 80 characters")
}

func TestRecognizeMessageLeavesRecipientsEmptyForSelfAndBots(t *testing.T) {
	env := newSendEnv(t)
	env.addSourcePosts()
	env.channelAccess(chPublic2, rrMember, true, true)
	opened := env.captureDialogs()

	for _, id := range []string{srcSelfPost, srcBotPost} {
		env.runRecognitionCommand(t, rrMember, "/kudos --post "+id)
	}
	require.Len(t, *opened, 2)
	for _, req := range *opened {
		require.Empty(t, element(t, req.Dialog, "recipients").Default)
	}
}

func TestRecognizeMessageRefusesUnreadableSource(t *testing.T) {
	env := newSendEnv(t)
	env.addSourcePosts()
	opened := env.captureDialogs()
	want := env.p.i18n.For("ko")("badges.server.rr.send.source_not_readable")

	for _, id := range []string{srcMissing, srcHidden, srcOther, srcDeleted, ""} {
		posts := env.runRecognitionCommand(t, rrMember, "/kudos --post "+id)
		require.Len(t, posts, 1, id)
		require.Equal(t, want, posts[0].Message, id)
	}
	require.Empty(t, *opened)
}

func sourceState(channelID, sourceID string) string {
	b, _ := json.Marshal(recognitionDialogState{TeamID: rrTeam, ChannelID: channelID, SourcePostID: sourceID})
	return string(b)
}

func TestRecognizeMessageSubmitPublic(t *testing.T) {
	env, f, req := publicSendEnv(t)
	env.addSourcePosts()
	env.saveChannel(chPublic) // the recognition channel, where rrMember and junho are members
	env.channelAccess(chPublic2, rrMember, true, true)
	env.channelAccess(chPublic2, sdJunho, true, true)

	resp := env.submit(t, rrMember, sourceState(chPublic2, srcReply), map[string]any{
		"recipients": []any{"junho"}, "message": req.message, "visibility": "public",
	})
	require.Empty(t, resp.Error)
	require.Empty(t, resp.Errors)

	r := f.store.only(t)
	require.Equal(t, srcReply, *r.SourcePostID)
	require.Equal(t, chPublic, *r.ChannelID)

	require.Len(t, f.postsIn(chPublic), 1)
	recognition := f.postsIn(chPublic)[0]
	require.Len(t, f.postsIn(chPublic2), 1, "one thread reply")
	reply := f.postsIn(chPublic2)[0]
	require.Empty(t, recognition.RootId)
	require.Contains(t, recognition.Message, "↪ 원본 메시지: /dev/pl/"+srcReply)
	require.Equal(t, srcPost, reply.RootId, "the reply joins the thread of the message")
	require.Equal(t, rrMember, reply.UserId)
	require.Equal(t, "이 메시지로 junho 님을 칭찬했어요 → /dev/pl/"+recognition.Id, reply.Message)
	require.NotContains(t, reply.Message, "@", "no second mention")
	require.NotContains(t, reply.Message, req.message, "the message stays in the recognition")
}

// When the recognition is posted in the message's own channel, a thread reply would only notify
// the author a second time (SC-002); the recognition already links the message.
func TestRecognizeMessageInItsOwnChannelHasNoThreadReply(t *testing.T) {
	env, f, req := publicSendEnv(t)
	env.addSourcePosts()
	env.channelAccess(chPublic2, rrMember, true, true)
	env.channelAccess(chPublic2, sdJunho, true, true)

	resp := env.submit(t, rrMember, sourceState(chPublic, srcReply), map[string]any{
		"recipients": []any{"junho"}, "message": req.message, "visibility": "public",
	})
	require.Empty(t, resp.Error)

	r := f.store.only(t)
	require.Equal(t, chPublic2, *r.ChannelID, "no recognition channel: the message's channel, whatever the state says")
	posts := f.postsIn(chPublic2)
	require.Len(t, posts, 1, "the recognition only")
	require.Contains(t, posts[0].Message, "↪ 원본 메시지: /dev/pl/"+srcReply)
}

func TestRecognizeMessageSkipsReplyWhereSenderCannotPost(t *testing.T) {
	env, f, req := publicSendEnv(t)
	env.addSourcePosts()
	env.channelAccess(chPublic2, rrMember, true, false) // can read, cannot post
	source, _ := env.p.API.GetPost(srcPost)
	req.sourcePost = source

	require.Nil(t, env.p.sendRecognition(req))
	require.Len(t, f.postsIn(chPublic), 1, "the recognition is sent")
	require.Empty(t, f.postsIn(chPublic2), "no reply in a channel the sender cannot post in")
}

func TestRecognizeDirectMessageHasNoThreadReply(t *testing.T) {
	env, f, req := publicSendEnv(t)
	env.addDirectChannels()
	env.channelAccess(chDM, rrMember, true, true)
	env.channelAccess(chGroup, rrMember, true, true)
	req.sourcePost = &model.Post{Id: srcPost, ChannelId: chDM, UserId: sdJunho}

	require.Nil(t, env.p.sendRecognition(req))
	require.Len(t, f.postsIn(chPublic), 1)
	require.Empty(t, f.postsIn(chDM), "every post in a DM notifies; the recognition is enough")

	req.sourcePost = &model.Post{Id: srcPost, ChannelId: chGroup, UserId: sdJunho}
	require.Nil(t, env.p.sendRecognition(req))
	require.Empty(t, f.postsIn(chGroup))
}

func TestRecognitionTriggerIgnoresCase(t *testing.T) {
	for _, command := range []string{"/Kudos", "/KUDOS @junho", "/kudos\t@junho"} {
		_, ok := recognitionCommandText(command)
		require.True(t, ok, command)
	}
	text, _ := recognitionCommandText("/Kudos @junho thanks")
	require.Equal(t, "@junho thanks", text)
	_, ok := recognitionCommandText("/kudosx")
	require.False(t, ok)
}

func TestRecognizeMessageFlagMustBeItsOwnWord(t *testing.T) {
	env, f, req := publicSendEnv(t)
	opened := env.captureDialogs()

	posts := env.runRecognitionCommand(t, rrMember, "/kudos --posted "+req.message)

	require.Empty(t, *opened)
	require.Empty(t, f.store.recognitions)
	require.Len(t, posts, 1)
	require.NotContains(t, posts[0].Message, env.p.i18n.For("ko")("badges.server.rr.send.source_not_readable"))
	require.Contains(t, posts[0].Message, env.p.i18n.For("ko")("badges.server.rr.send.recipients_required"))
}

func TestRecognizeMessageSubmitPrivateHasNoThreadReply(t *testing.T) {
	env, f, req := publicSendEnv(t)
	env.addSourcePosts()

	resp := env.submit(t, rrMember, sourceState(chPublic2, srcPost), map[string]any{
		"recipients": []any{"junho"}, "message": req.message, "visibility": "private",
	})
	require.Empty(t, resp.Error)
	require.Empty(t, f.postsIn(chPublic2))
	dms := f.postsIn("dm-" + sdJunho)
	require.Len(t, dms, 1)
	require.Contains(t, dms[0].Message, "↪ 원본 메시지: /dev/pl/"+srcPost)
}

func TestRecognizeMessageSubmitRechecksSource(t *testing.T) {
	env, f, req := publicSendEnv(t)
	env.addSourcePosts()

	resp := env.submit(t, rrMember, sourceState(chPublic2, srcHidden), map[string]any{
		"recipients": []any{"junho"}, "message": req.message, "visibility": "public",
	})
	require.Equal(t, env.p.i18n.For("ko")("badges.server.rr.send.source_not_readable"), resp.Error)
	require.Empty(t, f.store.recognitions)
}

func TestOneLineSendsPublicRecognition(t *testing.T) {
	env, f, req := publicSendEnv(t)
	opened := env.captureDialogs()

	posts := env.runRecognitionCommand(t, rrMember, "/칭찬 @junho @sora #주도성 "+req.message)

	require.Empty(t, *opened, "no dialog")
	r := f.store.only(t)
	require.Equal(t, sqlstore.RecognitionPublic, r.Visibility)
	require.Equal(t, []string{sdJunho, sdSora}, r.RecipientIDs)
	require.Equal(t, []string{req.values[0].ID}, r.ValueIDs)
	require.Equal(t, req.message, r.Message)
	require.Nil(t, r.SourcePostID)
	require.Len(t, f.postsIn(chPublic), 1, "no recognition channel, so the current channel")
	require.Len(t, posts, 1)
	require.Equal(t, "칭찬을 보냈어요: /dev/pl/"+f.postsIn(chPublic)[0].Id, posts[0].Message)
}

func TestOneLineWithRecipientsOnlyOpensPrefilledDialog(t *testing.T) {
	env, f, req := publicSendEnv(t)
	opened := env.captureDialogs()

	posts := env.runRecognitionCommand(t, rrMember, "/kudos @junho @sora #주도성")

	require.Empty(t, posts)
	require.Empty(t, f.store.recognitions)
	require.Len(t, *opened, 1)
	d := (*opened)[0].Dialog
	require.Equal(t, "junho,sora", element(t, d, "recipients").Default)
	require.Equal(t, req.values[0].ID, element(t, d, "values").Default)
}

func TestOneLineReportsEveryIssueAtOnce(t *testing.T) {
	env, f, _ := publicSendEnv(t)
	opened := env.captureDialogs()
	ko := env.p.i18n.For("ko")

	posts := env.runRecognitionCommand(t, rrMember, "/kudos #주도성 #없는가치 짧아요")

	require.Empty(t, *opened)
	require.Empty(t, f.store.recognitions, "nothing is stored")
	require.Empty(t, *f.posts)
	require.Len(t, posts, 1, "one ephemeral message")
	msg := posts[0].Message
	require.Equal(t, "bot", posts[0].UserId)
	require.Contains(t, msg, ko("badges.server.rr.send.recipients_required"))
	require.Contains(t, msg, ko("badges.server.rr.send.value_not_usable", "없는가치"))
	require.Contains(t, msg, ko("badges.server.rr.send.message_too_short", minMessageLength))
	require.Contains(t, msg, ko("badges.server.rr.send.usage"))
}

func TestOneLineRefusesRecipientsThatCannotBeRecognized(t *testing.T) {
	env, f, req := publicSendEnv(t)
	ko := env.p.i18n.For("ko")

	posts := env.runRecognitionCommand(t, rrMember, "/kudos @junho @nobody "+req.message)

	require.Empty(t, f.store.recognitions)
	require.Len(t, posts, 1)
	require.Contains(t, posts[0].Message, ko("badges.server.rr.send.recipient_not_allowed", "nobody"))
	require.Contains(t, posts[0].Message, ko("badges.server.rr.send.usage"))
}

func TestOneLineShowsSendFailureWithoutUsage(t *testing.T) {
	env, f, req := publicSendEnv(t)
	env.channelAccess(chPublic, rrMember, true, false)
	ko := env.p.i18n.For("ko")

	posts := env.runRecognitionCommand(t, rrMember, "/kudos @junho "+req.message)

	require.Empty(t, f.store.recognitions)
	require.Len(t, posts, 1)
	require.Equal(t, ko("badges.server.rr.send.channel_not_writable"), posts[0].Message)
}
