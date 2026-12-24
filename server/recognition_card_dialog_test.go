package main

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/stretchr/testify/require"

	"github.com/larkox/mattermost-plugin-badges/badgesmodel"
	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// Tests for editing a recognition (specs/009-recognition-cards/contracts/command.md).

type editFixture struct {
	env              *cardEnv
	r                *sqlstore.Recognition
	fire, old, other *sqlstore.CompanyValue
	card             *model.Post
}

// newEditFixture: rrMember sent r a minute ago in chPublic with the values 주도성 (active) and
// 예전 가치 (switched off since). 협업 is active and not attached. rrMember lives in Seoul.
func newEditFixture(t *testing.T) *editFixture {
	t.Helper()
	env := newCardEnv(t)
	env.readAccess(chPublic, rrMember, true)
	env.readAccess(chPublic, rrAdmin, true)
	env.user(t, rrMember).Timezone = model.StringMap{"useAutomaticTimezone": "false", "manualTimezone": "Asia/Seoul"}
	f := &editFixture{env: env}
	var err error
	f.fire, err = env.mem.AddCompanyValue(&sqlstore.CompanyValue{TeamID: rrTeam, Name: "주도성", Emoji: "fire", CreatedBy: rrAdmin, CreatedAt: 1})
	require.NoError(t, err)
	f.old, err = env.mem.AddCompanyValue(&sqlstore.CompanyValue{TeamID: rrTeam, Name: "예전 가치", CreatedBy: rrAdmin, CreatedAt: 2})
	require.NoError(t, err)
	f.other, err = env.mem.AddCompanyValue(&sqlstore.CompanyValue{TeamID: rrTeam, Name: "협업", Emoji: "handshake", CreatedBy: rrAdmin, CreatedAt: 3})
	require.NoError(t, err)
	_, err = env.mem.UpdateCompanyValue(rrTeam, f.old.ID, sqlstore.CompanyValuePatch{Active: model.NewPointer(false)}, rrAdmin, 4)
	require.NoError(t, err)

	f.r = env.freshRecognition()
	f.r.ValueIDs = []string{f.fire.ID, f.old.ID}
	f.card = &model.Post{Id: "cardpost", ChannelId: chPublic, UserId: rrMember, Type: recognitionPostType, Message: "before"}
	*env.flow.posts = append(*env.flow.posts, f.card)
	return f
}

func editState(id string) string {
	b, _ := json.Marshal(recognitionEditState{RecognitionID: id})
	return string(b)
}

func (f *editFixture) submit(t *testing.T, userID string, submission map[string]any) model.SubmitDialogResponse {
	t.Helper()
	return submitResponse(t, f.env.postDialog(t, dialogPathRecognitionEdit, userID, model.SubmitDialogRequest{
		CallbackId: recognitionEditCallbackID, State: editState(f.r.ID), UserId: userID, Submission: submission,
	}))
}

func TestEditCommandOpensDialog(t *testing.T) {
	f := newEditFixture(t)
	opened := f.env.captureDialogs()

	for _, command := range []string{"/kudos --edit " + f.r.ID, "/칭찬 --edit " + f.r.ID} {
		require.Empty(t, f.env.runRecognitionCommand(t, rrMember, command), command)
	}
	require.Len(t, *opened, 2)
	req := (*opened)[0]
	require.True(t, strings.HasSuffix(req.URL, "/plugins/com.okrbest.badges/dialog/recognition/edit"), req.URL)
	d := req.Dialog
	require.Equal(t, "rr_edit", d.CallbackId)
	require.Equal(t, "칭찬 고치기", d.Title)
	require.Equal(t, "고치기", d.SubmitLabel)
	deadline := time.UnixMilli(f.r.CreatedAt + recognitionEditWindow).In(time.FixedZone("KST", 9*3600)).Format("15:04")
	require.Equal(t, "메시지와 가치만 고칠 수 있어요. "+deadline+"까지 고칠 수 있어요.", d.IntroductionText)
	require.JSONEq(t, editState(f.r.ID), d.State)
	require.Equal(t, []string{"message", "values"}, elementNames(d))
	require.Equal(t, f.r.Message, element(t, d, "message").Default)
	values := element(t, d, "values")
	options := []string{}
	for _, o := range values.Options {
		options = append(options, o.Value)
	}
	require.Equal(t, []string{f.fire.ID, f.other.ID, f.old.ID}, options, "active values, then attached ones switched off")
	require.Equal(t, f.fire.ID+","+f.old.ID, values.Default)
	require.NoError(t, req.IsValid())
}

func TestEditDialogWithoutValues(t *testing.T) {
	env := newCardEnv(t)
	env.readAccess(chPublic, rrMember, true)
	opened := env.captureDialogs()
	r := env.freshRecognition()

	require.Empty(t, env.runRecognitionCommand(t, rrMember, "/kudos --edit "+r.ID))
	require.Equal(t, []string{"message"}, elementNames((*opened)[0].Dialog))
}

func TestEditCommandRefused(t *testing.T) {
	f := newEditFixture(t)
	opened := f.env.captureDialogs()
	late := publicRecognition()
	late.ID, late.CreatedAt = "lateaaaaaaaaaaaaaaaaaaaaaa", model.GetMillis()-recognitionEditWindow
	f.env.storeRecognition(late)
	ko := f.env.p.i18n.For("ko")

	cases := map[string]struct{ user, command, key string }{
		"no ID":          {rrMember, "/kudos --edit", "badges.server.rr.edit.usage"},
		"malformed ID":   {rrMember, "/kudos --edit not-an-id", "badges.server.rr.edit.usage"},
		"no such":        {rrMember, "/kudos --edit absentaaaaaaaaaaaaaaaaaaaa", "badges.server.rr.edit.not_found"},
		"not the sender": {rrAdmin, "/kudos --edit " + f.r.ID, "badges.server.rr.edit.not_sender"},
		"too late":       {rrMember, "/kudos --edit " + late.ID, "badges.server.rr.edit.window_closed"},
	}
	for name, c := range cases {
		posts := f.env.runRecognitionCommand(t, c.user, c.command)
		require.Len(t, posts, 1, name)
		require.Equal(t, ko(c.key), posts[0].Message, name)
	}
	require.Empty(t, *opened)

	// --edit counts only as the first argument.
	f.env.channelAccess(chPublic, rrMember, true, true)
	posts := f.env.runRecognitionCommand(t, rrMember, "/kudos @junho --edit x")
	require.Empty(t, *opened)
	require.Contains(t, posts[0].Message, ko("badges.server.rr.send.usage"), "read as a one-line recognition")
}

func TestEditDialogSubmit(t *testing.T) {
	f := newEditFixture(t)
	acts := f.env.watchActions()
	f.r.BadgeID = model.NewPointer("badgeaaaaaaaaaaaaaaaaaaaaa")
	f.env.flowEnv.store.getBadge = func(id badgesmodel.BadgeID) (*badgesmodel.Badge, error) {
		return &badgesmodel.Badge{ID: id, Name: "위기 해결사", Image: "rescue", ImageType: badgesmodel.ImageTypeEmoji}, nil
	}
	require.NoError(t, f.env.store.AddRecognitionPost(f.r.ID, "noticepost", sqlstore.RecognitionPostNoticeDM, sdSora))

	resp := f.submit(t, rrMember, map[string]any{
		"message": "  롤백까지 마무리해 줘서 고마워요  ",
		"values":  []any{f.old.ID, f.other.ID},
	})
	require.Empty(t, resp.Error)
	require.Empty(t, resp.Errors)

	require.Equal(t, "롤백까지 마무리해 줘서 고마워요", f.r.Message)
	require.Equal(t, []string{f.old.ID, f.other.ID}, f.r.ValueIDs, "an attached value switched off may stay")
	require.Equal(t, []string{"cardpost"}, *acts.edited, "only the card; notices and replies stay")
	require.Equal(t, "@junho @sora 님을 칭찬했어요\n> 롤백까지 마무리해 줘서 고마워요\n예전 가치 · :handshake: 협업\n🏅 배지: :rescue: 위기 해결사", f.card.Message)
	require.Len(t, acts.events, 1)
}

func TestEditDialogSubmitChecksAgain(t *testing.T) {
	f := newEditFixture(t)
	acts := f.env.watchActions()
	brandNewOff, err := f.env.mem.AddCompanyValue(&sqlstore.CompanyValue{TeamID: rrTeam, Name: "꺼진 가치", CreatedBy: rrAdmin, CreatedAt: 5})
	require.NoError(t, err)
	_, err = f.env.mem.UpdateCompanyValue(rrTeam, brandNewOff.ID, sqlstore.CompanyValuePatch{Active: model.NewPointer(false)}, rrAdmin, 6)
	require.NoError(t, err)

	resp := f.submit(t, rrMember, map[string]any{"message": "짧아", "values": []any{brandNewOff.ID}})
	require.Contains(t, resp.Errors, "message")
	require.Contains(t, resp.Errors, "values")
	require.Equal(t, "", resp.Error)

	ko := f.env.p.i18n.For("ko")
	resp = f.submit(t, rrAdmin, map[string]any{"message": "충분히 긴 메시지예요 고마워요"})
	require.Equal(t, ko("badges.server.rr.edit.not_sender"), resp.Error)

	f.r.CreatedAt = model.GetMillis() - recognitionEditWindow
	resp = f.submit(t, rrMember, map[string]any{"message": "충분히 긴 메시지예요 고마워요"})
	require.Equal(t, ko("badges.server.rr.edit.window_closed"), resp.Error)

	require.Equal(t, "배포 장애를 밤새 막아 줘서 고마워요", f.r.Message, "nothing was saved")
	require.Empty(t, *acts.edited)
	require.Empty(t, acts.events)
}

// privateFixture is a thank-you message rrMember sent a minute ago to junho (ko) and sora (en),
// with its two cards and the sender's copy.
func privateFixture(t *testing.T) (*cardEnv, *sqlstore.Recognition, map[string]*model.Post) {
	t.Helper()
	env := newCardEnv(t)
	r := privateRecognition()
	r.ID, r.CreatedAt = "privateaaaaaaaaaaaaaaaaaaa", model.GetMillis()-60_000
	env.storeRecognition(r)
	cards := map[string]*model.Post{}
	for _, c := range []struct{ id, kind, user string }{
		{"junhocard", sqlstore.RecognitionPostPrivateCard, sdJunho},
		{"soracard", sqlstore.RecognitionPostPrivateCard, sdSora},
		{"sendercopy", sqlstore.RecognitionPostSenderCopy, rrMember},
	} {
		post := &model.Post{Id: c.id, ChannelId: "dm-" + c.user, UserId: "bot", Type: recognitionPostType, Message: "before"}
		*env.flow.posts = append(*env.flow.posts, post)
		require.NoError(t, env.store.AddRecognitionPost(r.ID, c.id, c.kind, c.user))
		cards[c.user] = post
	}
	return env, r, cards
}

func TestEditThankYouMessage(t *testing.T) {
	env, r, cards := privateFixture(t)
	acts := env.watchActions()

	resp := submitResponse(t, env.postDialog(t, dialogPathRecognitionEdit, rrMember, model.SubmitDialogRequest{
		CallbackId: recognitionEditCallbackID, State: editState(r.ID), UserId: rrMember,
		Submission: map[string]any{"message": "롤백까지 마무리해 줘서 고마워요"},
	}))
	require.Empty(t, resp.Error)
	require.Empty(t, resp.Errors)

	require.ElementsMatch(t, []string{"junhocard", "soracard", "sendercopy"}, *acts.edited)
	require.Equal(t, "member 님이 감사 메시지를 보냈어요(채널에는 올라가지 않아요)\n> 롤백까지 마무리해 줘서 고마워요", cards[sdJunho].Message, "junho reads Korean")
	require.Equal(t, "member sent you a thank-you message (it isn't posted in any channel)\n> 롤백까지 마무리해 줘서 고마워요", cards[sdSora].Message, "sora reads English")
	require.Equal(t, "junho님, sora님에게 감사 메시지를 보냈어요(채널에는 올라가지 않아요)\n> 롤백까지 마무리해 줘서 고마워요", cards[rrMember].Message)

	require.Len(t, acts.events, 3, "one per person: the sender and each recipient (TestPublishRecognitionChanged)")
}

func TestCancelThankYouMessage(t *testing.T) {
	env, r, _ := privateFixture(t)
	env.watchActions()

	require.Equal(t, http.StatusNoContent, env.do(http.MethodDelete, "/recognitions/"+r.ID, rrMember, nil).Code)
	require.ElementsMatch(t, []string{"junhocard", "soracard", "sendercopy"}, *env.flow.deleted)
	require.Empty(t, env.store.recognitions)
}

func TestThankYouMessageIsHiddenFromOthers(t *testing.T) {
	env, r, _ := privateFixture(t)
	env.watchActions()

	requireRecognitionError(t, env.do(http.MethodGet, "/recognitions/"+r.ID, rrAdmin, nil), http.StatusNotFound, "rr.recognitions.not_found", "")
	requireRecognitionError(t, env.do(http.MethodPost, "/recognitions/"+r.ID+"/cosign", sdJunho, nil), http.StatusForbidden, "rr.recognitions.cosign_not_allowed", "")
	requireRecognitionError(t, env.do(http.MethodDelete, "/recognitions/"+r.ID, sdJunho, nil), http.StatusForbidden, "rr.recognitions.not_sender", "")
}

// The card's Edit button runs the command in whatever team the sender is looking at, such as
// one where recognitions are off; the edit depends only on the recognition.
func TestEditCommandFromAnotherTeam(t *testing.T) {
	f := newEditFixture(t)
	opened := f.env.captureDialogs()
	posts := f.env.captureEphemeral()

	resp, appErr := f.env.p.ExecuteCommand(nil, &model.CommandArgs{
		UserId: rrMember, TeamId: "otherteamaaaaaaaaaaaaaaaaa", ChannelId: "dm-" + rrMember,
		Command: "/kudos --edit " + f.r.ID, TriggerId: "trigger1",
	})
	require.Nil(t, appErr)
	require.NotNil(t, resp)
	require.Empty(t, *posts)
	require.Len(t, *opened, 1)
}
