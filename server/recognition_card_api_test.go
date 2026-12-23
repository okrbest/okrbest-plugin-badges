package main

import (
	"net/http"
	"strings"
	"testing"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// Tests for the recognition card API (specs/009-recognition-cards/contracts/api.md).

// readAccess sets whether userID has the read_channel permission on channelID, as a member
// does. Without it the user may still read a public channel through the team (publicReadAccess).
func (e *cardEnv) readAccess(channelID, userID string, canRead bool) {
	e.api.ExpectedCalls = removeCallsWith(e.api.ExpectedCalls, "HasPermissionToChannel", userID, channelID, model.PermissionReadChannel)
	e.api.On("HasPermissionToChannel", userID, channelID, model.PermissionReadChannel).Return(canRead).Maybe()
	e.api.On("HasPermissionToTeam", userID, rrTeam, model.PermissionReadPublicChannel).Return(false).Maybe()
}

// publicReadAccess sets whether userID may read the public channels of rrTeam without joining
// them: true for team members, false for guests.
func (e *cardEnv) publicReadAccess(userID string, canRead bool) {
	e.api.ExpectedCalls = removeCallsWith(e.api.ExpectedCalls, "HasPermissionToTeam", userID, rrTeam, model.PermissionReadPublicChannel)
	e.api.On("HasPermissionToTeam", userID, rrTeam, model.PermissionReadPublicChannel).Return(canRead).Maybe()
}

// complianceMode turns the host's compliance mode on or off.
func (e *cardEnv) complianceMode(on bool) {
	e.api.ExpectedCalls = removeCallsWith(e.api.ExpectedCalls, "GetConfig")
	e.api.On("GetConfig").Return(&model.Config{
		LocalizationSettings: model.LocalizationSettings{DefaultServerLocale: model.NewPointer("ko")},
		ComplianceSettings:   model.ComplianceSettings{Enable: model.NewPointer(on)},
	}).Maybe()
}

// A team member who has not joined a public channel can still read it, so they see its
// recognitions and may cosign them (009 FR-005·FR-006, specs/010-recognition-panel FR-001·FR-002).
func TestPublicChannelOutsiderSeesAndCosigns(t *testing.T) {
	env := newCardEnv(t)
	r := env.freshRecognition()
	outsider := env.addTeamUser("outsider2aaaaaaaaaaaaaaaaa", "minsu", "ko", nil)
	env.readAccess(chPublic, outsider.Id, false)
	env.publicReadAccess(outsider.Id, true)

	rec := env.do(http.MethodGet, "/recognitions/"+r.ID, outsider.Id, nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Equal(t, true, decodeJSON(t, rec)["viewer"].(map[string]any)["can_cosign"])

	rec = env.do(http.MethodPost, "/recognitions/"+r.ID+"/cosign", outsider.Id, nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.EqualValues(t, 1, decodeJSON(t, rec)["cosign_count"])
}

// freshRecognition is a public recognition sent a minute ago in chPublic.
func (e *cardEnv) freshRecognition() *sqlstore.Recognition {
	r := publicRecognition()
	r.CreatedAt = model.GetMillis() - 60_000
	return e.storeRecognition(r)
}

func TestGetRecognitionState(t *testing.T) {
	env := newCardEnv(t)
	r := env.freshRecognition()
	env.readAccess(chPublic, rrMember, true)
	env.readAccess(chPublic, rrAdmin, true)

	rec := env.do(http.MethodGet, "/recognitions/"+r.ID, rrMember, nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	body := decodeJSON(t, rec)
	require.Equal(t, r.ID, body["id"])
	require.Equal(t, "public", body["visibility"])
	require.Equal(t, rrTeam, body["team_id"])
	require.Equal(t, chPublic, body["channel_id"])
	require.Equal(t, "cardpost", body["post_id"])
	require.Equal(t, rrMember, body["sender"].(map[string]any)["id"])
	require.Len(t, body["recipients"], 2)
	require.Equal(t, []any{}, body["values"])
	require.Nil(t, body["badge"])
	require.Equal(t, "", body["source_post_link"])
	require.EqualValues(t, 0, body["cosign_count"])
	senderView := body["viewer"].(map[string]any)
	require.Equal(t, false, senderView["can_cosign"])
	require.EqualValues(t, r.CreatedAt+recognitionEditWindow, senderView["editable_until"])

	adminView := decodeJSON(t, env.do(http.MethodGet, "/recognitions/"+r.ID, rrAdmin, nil))["viewer"].(map[string]any)
	require.Equal(t, true, adminView["can_cosign"], "the same recognition looks different to another person")
	require.EqualValues(t, 0, adminView["editable_until"])
}

func TestGetRecognitionStateNotFound(t *testing.T) {
	env := newCardEnv(t)
	r := env.freshRecognition()
	env.readAccess(chPublic, rrMember, true)
	env.readAccess(chPublic, rrOutsider, false)

	noPost := publicRecognition()
	noPost.ID, noPost.PostID = "nopostaaaaaaaaaaaaaaaaaaaa", nil
	env.storeRecognition(noPost)
	missing := publicRecognition()
	missing.ID, missing.PostMissingAt = "missingaaaaaaaaaaaaaaaaaaa", model.NewPointer(int64(5))
	env.storeRecognition(missing)
	private := privateRecognition()
	private.ID = "privateaaaaaaaaaaaaaaaaaaa"
	env.storeRecognition(private)
	env.api.On("GetUser", "nosuchuseraaaaaaaaaaaaaaaa").Return(nil, model.NewAppError("GetUser", "x", nil, "", http.StatusNotFound)).Maybe()

	cases := map[string]struct{ id, user string }{
		"no such recognition":   {"absentaaaaaaaaaaaaaaaaaaaa", rrMember},
		"never posted":          {noPost.ID, rrMember},
		"card deleted":          {missing.ID, rrMember},
		"cannot read channel":   {r.ID, rrOutsider},
		"thank-you to others":   {private.ID, rrAdmin},
		"thank-you, no account": {private.ID, "nosuchuseraaaaaaaaaaaaaaaa"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			requireRecognitionError(t, env.do(http.MethodGet, "/recognitions/"+c.id, c.user, nil), http.StatusNotFound, "rr.recognitions.not_found", "")
		})
	}

	for _, user := range []string{rrMember, sdJunho} {
		rec := env.do(http.MethodGet, "/recognitions/"+private.ID, user, nil)
		require.Equal(t, http.StatusOK, rec.Code, "the sender and recipients see a thank-you message")
	}
}

func TestPublishRecognitionChanged(t *testing.T) {
	env := newCardEnv(t)
	type sent struct {
		data      map[string]any
		broadcast *model.WebsocketBroadcast
	}
	var events []sent
	env.api.ExpectedCalls = removeCalls(env.api.ExpectedCalls, "PublishWebSocketEvent")
	env.api.On("PublishWebSocketEvent", recognitionChangedEvent, mock.Anything, mock.Anything).Run(func(a mock.Arguments) {
		events = append(events, sent{a.Get(1).(map[string]any), a.Get(2).(*model.WebsocketBroadcast)})
	}).Return()
	watchCultureEvents(env.api)

	env.p.publishRecognitionChanged(publicRecognition())
	require.Len(t, events, 1)
	require.Equal(t, map[string]any{"recognition_id": "recaaaaaaaaaaaaaaaaaaaaaaa"}, events[0].data, "no content in the event")
	require.Equal(t, chPublic, events[0].broadcast.ChannelId)
	require.Empty(t, events[0].broadcast.UserId)

	events = nil
	env.p.publishRecognitionChanged(privateRecognition())
	users := []string{}
	for _, e := range events {
		require.Empty(t, e.broadcast.ChannelId)
		users = append(users, e.broadcast.UserId)
	}
	require.Equal(t, []string{rrMember, sdJunho, sdSora}, users, "the sender and each recipient")
}

// cardActions records what a card request did around the store: locks taken, events sent and
// posts edited.
type cardActions struct {
	locks  []string
	events []map[string]any
	edited *[]string

	// scopes holds where each event went: a channel ID, or "user:" and a user ID.
	scopes []string

	// culture lists the teams told that their public recognitions changed (028).
	culture *[]string
}

func (e *cardEnv) watchActions() *cardActions {
	a := &cardActions{edited: e.trackPostEdits()}
	e.api.ExpectedCalls = removeCalls(e.api.ExpectedCalls, "KVSetWithOptions")
	e.api.ExpectedCalls = removeCalls(e.api.ExpectedCalls, "PublishWebSocketEvent")
	e.api.On("KVSetWithOptions", mock.Anything, mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
		if args.Get(1) != nil && len(args.Get(1).([]byte)) > 0 {
			a.locks = append(a.locks, args.String(0))
		}
	}).Return(true, nil).Maybe()
	a.culture = watchCultureEvents(e.api)
	e.api.On("PublishWebSocketEvent", recognitionChangedEvent, mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
		a.events = append(a.events, args.Get(1).(map[string]any))
		b := args.Get(2).(*model.WebsocketBroadcast)
		if b.UserId != "" {
			a.scopes = append(a.scopes, "user:"+b.UserId)
		} else {
			a.scopes = append(a.scopes, b.ChannelId)
		}
	}).Return().Maybe()
	return a
}

func TestCosignRecognition(t *testing.T) {
	env := newCardEnv(t)
	acts := env.watchActions()
	r := env.freshRecognition()
	env.readAccess(chPublic, rrAdmin, true)

	rec := env.do(http.MethodPost, "/recognitions/"+r.ID+"/cosign", rrAdmin, nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	body := decodeJSON(t, rec)
	require.EqualValues(t, 1, body["cosign_count"])
	require.Equal(t, true, body["viewer"].(map[string]any)["cosigned"])
	require.Equal(t, []string{"mutex_rr_recognition_" + r.ID}, acts.locks, "one lock per recognition")
	require.Len(t, acts.events, 1)
	require.Equal(t, map[string]any{"recognition_id": r.ID}, acts.events[0])
	junho, _ := env.cosignNoticeFor(t, r, sdJunho)
	require.NotNil(t, junho, "each recipient hears")

	// Cosigning again changes nothing.
	rec = env.do(http.MethodPost, "/recognitions/"+r.ID+"/cosign", rrAdmin, nil)
	require.Equal(t, http.StatusOK, rec.Code)
	require.EqualValues(t, 1, decodeJSON(t, rec)["cosign_count"])
	require.Len(t, acts.events, 1, "no event without a change")

	// Withdrawing removes the cosign and the notices; doing it again changes nothing.
	rec = env.do(http.MethodDelete, "/recognitions/"+r.ID+"/cosign", rrAdmin, nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	body = decodeJSON(t, rec)
	require.EqualValues(t, 0, body["cosign_count"])
	require.Equal(t, false, body["viewer"].(map[string]any)["cosigned"])
	require.Len(t, acts.events, 2)
	gone, _ := env.cosignNoticeFor(t, r, sdJunho)
	require.Nil(t, gone)
	rec = env.do(http.MethodDelete, "/recognitions/"+r.ID+"/cosign", rrAdmin, nil)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Len(t, acts.events, 2)

	require.NotContains(t, *acts.edited, "cardpost", "cosigning never edits the card (FR-008)")
}

func TestCosignFromOutsideTheChannel(t *testing.T) {
	env := newCardEnv(t)
	env.watchActions()
	r := env.freshRecognition()
	jihoon := env.addTeamUser("jihoonaaaaaaaaaaaaaaaaaaaa", "jihoon", "ko", nil)
	env.readAccess(chPublic, jihoon.Id, true) // a team member may read a public channel without joining it

	rec := env.do(http.MethodPost, "/recognitions/"+r.ID+"/cosign", jihoon.Id, nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
}

func TestCosignRefused(t *testing.T) {
	env := newCardEnv(t)
	env.watchActions()
	r := env.freshRecognition()
	env.readAccess(chPublic, rrMember, true)
	env.readAccess(chPublic, sdJunho, true)
	env.readAccess(chPublic, rrOutsider, false)
	private := privateRecognition()
	private.ID = "privateaaaaaaaaaaaaaaaaaaa"
	env.storeRecognition(private)

	for _, method := range []string{http.MethodPost, http.MethodDelete} {
		requireRecognitionError(t, env.do(method, "/recognitions/"+r.ID+"/cosign", rrMember, nil), http.StatusForbidden, "rr.recognitions.cosign_not_allowed", "")
		requireRecognitionError(t, env.do(method, "/recognitions/"+r.ID+"/cosign", sdJunho, nil), http.StatusForbidden, "rr.recognitions.cosign_not_allowed", "")
		requireRecognitionError(t, env.do(method, "/recognitions/"+private.ID+"/cosign", sdJunho, nil), http.StatusForbidden, "rr.recognitions.cosign_not_allowed", "")
		requireRecognitionError(t, env.do(method, "/recognitions/"+r.ID+"/cosign", rrOutsider, nil), http.StatusNotFound, "rr.recognitions.not_found", "")
		requireRecognitionError(t, env.do(method, "/recognitions/absentaaaaaaaaaaaaaaaaaaaa/cosign", rrMember, nil), http.StatusNotFound, "rr.recognitions.not_found", "")
	}
}

func TestCosignAfterCancel(t *testing.T) {
	env := newCardEnv(t)
	acts := env.watchActions()
	r := env.freshRecognition()
	env.readAccess(chPublic, rrAdmin, true)
	env.store.failAddCosign = sqlstore.ErrRecognitionNotFound // canceled on another node meanwhile

	requireRecognitionError(t, env.do(http.MethodPost, "/recognitions/"+r.ID+"/cosign", rrAdmin, nil), http.StatusNotFound, "rr.recognitions.not_found", "")
	require.Empty(t, acts.events)
}

// recordPosts gives r a card post and the posts that sending and cosigning made.
func (e *cardEnv) recordPosts(t *testing.T, r *sqlstore.Recognition) []string {
	t.Helper()
	posts := []struct{ id, kind, user string }{
		{"cardpost", sqlstore.RecognitionPostCard, ""},
		{"replypost", sqlstore.RecognitionPostReply, ""},
		{"noticepost", sqlstore.RecognitionPostNoticeDM, sdSora},
		{"cosignpost", sqlstore.RecognitionPostCosignDM, sdJunho},
	}
	ids := []string{}
	for _, p := range posts {
		require.NoError(t, e.store.AddRecognitionPost(r.ID, p.id, p.kind, p.user))
		ids = append(ids, p.id)
	}
	return ids
}

func TestCancelRecognition(t *testing.T) {
	env := newCardEnv(t)
	acts := env.watchActions()
	r := env.freshRecognition()
	env.readAccess(chPublic, rrMember, true)
	ids := env.recordPosts(t, r)
	deletedAtCancel := -1
	env.store.onCancel = func(string) { deletedAtCancel = len(*env.flow.deleted) }

	rec := env.do(http.MethodDelete, "/recognitions/"+r.ID, rrMember, nil)
	require.Equal(t, http.StatusNoContent, rec.Code, rec.Body.String())
	require.Equal(t, 0, deletedAtCancel, "the store goes first, so the delete hook finds nothing (R7)")
	require.ElementsMatch(t, ids, *env.flow.deleted)
	require.Empty(t, env.store.recognitions)
	require.Equal(t, []string{"mutex_rr_recognition_" + r.ID}, acts.locks)
	// The channel card goes with its post, but an open panel lists it apart from the post, so
	// it hears of the cancel (specs/010-recognition-panel research R7).
	require.Equal(t, []map[string]any{{"recognition_id": r.ID}}, acts.events)
	require.Equal(t, []string{chPublic}, acts.scopes)
}

// Canceling a thank-you message tells its sender and recipients only (research R7).
func TestCancelThankYouMessageTellsThoseInvolved(t *testing.T) {
	env := newCardEnv(t)
	acts := env.watchActions()
	r := privateRecognition()
	r.CreatedAt = model.GetMillis() - 60_000
	env.storeRecognition(r)

	require.Equal(t, http.StatusNoContent, env.do(http.MethodDelete, "/recognitions/"+r.ID, rrMember, nil).Code)
	require.Len(t, acts.events, 3)
	require.Equal(t, []string{"user:" + rrMember, "user:" + sdJunho, "user:" + sdSora}, acts.scopes)
}

func TestCancelRecognitionWithoutRecordedCard(t *testing.T) {
	env := newCardEnv(t)
	env.watchActions()
	r := env.freshRecognition() // sent by 008: the card post has no record
	env.readAccess(chPublic, rrMember, true)

	require.Equal(t, http.StatusNoContent, env.do(http.MethodDelete, "/recognitions/"+r.ID, rrMember, nil).Code)
	require.Equal(t, []string{"cardpost"}, *env.flow.deleted)
}

func TestCancelRecognitionKeepsGoingWhenAPostStays(t *testing.T) {
	env := newCardEnv(t)
	env.watchActions()
	r := env.freshRecognition()
	env.readAccess(chPublic, rrMember, true)
	env.recordPosts(t, r)
	env.api.ExpectedCalls = removeCalls(env.api.ExpectedCalls, "DeletePost")
	env.api.On("DeletePost", "replypost").Return(model.NewAppError("DeletePost", "x", nil, "", http.StatusInternalServerError))
	env.api.On("DeletePost", mock.Anything).Run(func(a mock.Arguments) {
		*env.flow.deleted = append(*env.flow.deleted, a.String(0))
	}).Return(nil)

	require.Equal(t, http.StatusNoContent, env.do(http.MethodDelete, "/recognitions/"+r.ID, rrMember, nil).Code)
	require.ElementsMatch(t, []string{"cardpost", "noticepost", "cosignpost"}, *env.flow.deleted)
	require.Contains(t, strings.Join(env.loggedErrors(), "\n"), "replypost")
}

func TestCancelRecognitionRefused(t *testing.T) {
	env := newCardEnv(t)
	env.watchActions()
	r := env.freshRecognition()
	env.readAccess(chPublic, rrMember, true)
	env.readAccess(chPublic, rrAdmin, true)
	env.readAccess(chPublic, rrOutsider, false)
	late := publicRecognition()
	late.ID, late.CreatedAt = "lateaaaaaaaaaaaaaaaaaaaaaa", model.GetMillis()-recognitionEditWindow
	env.storeRecognition(late)

	requireRecognitionError(t, env.do(http.MethodDelete, "/recognitions/"+r.ID, rrAdmin, nil), http.StatusForbidden, "rr.recognitions.not_sender", "")
	requireRecognitionError(t, env.do(http.MethodDelete, "/recognitions/"+late.ID, rrMember, nil), http.StatusConflict, "rr.recognitions.edit_window_closed", "")
	requireRecognitionError(t, env.do(http.MethodDelete, "/recognitions/"+r.ID, rrOutsider, nil), http.StatusNotFound, "rr.recognitions.not_found", "")
	require.Len(t, env.store.recognitions, 2, "nothing was canceled")
	require.Empty(t, *env.flow.deleted)
}

func TestRecognitionRoutesRefuseMalformedIDs(t *testing.T) {
	env := newCardEnv(t)
	acts := env.watchActions()
	bad := strings.Repeat("x", 300)
	for _, method := range []string{http.MethodPost, http.MethodDelete} {
		requireRecognitionError(t, env.do(method, "/recognitions/"+bad+"/cosign", rrMember, nil), http.StatusNotFound, "rr.recognitions.not_found", "")
	}
	requireRecognitionError(t, env.do(http.MethodDelete, "/recognitions/"+bad, rrMember, nil), http.StatusNotFound, "rr.recognitions.not_found", "")
	requireRecognitionError(t, env.do(http.MethodGet, "/recognitions/"+bad, rrMember, nil), http.StatusNotFound, "rr.recognitions.not_found", "")
	require.Empty(t, acts.locks, "no lock key is made from a malformed ID")
}

func TestCancelRecognitionWithPointsUsesTheRefundingCancel(t *testing.T) {
	env := newCardEnv(t)
	r := env.freshRecognition()
	r.Points = 10
	env.readAccess(chPublic, rrMember, true)
	env.recordPosts(t, r)
	canceled := []string{}
	env.store.onCancel = func(id string) { canceled = append(canceled, id) }

	rec := env.do(http.MethodDelete, "/recognitions/"+r.ID, rrMember, nil)

	require.Equal(t, http.StatusNoContent, rec.Code, rec.Body.String())
	require.Equal(t, []string{r.ID}, canceled)
}

// US6 AC3: the plugin's own check passed, but by the time the balances were locked the database
// clock says the 15 minutes are over. The answer is the same as a late cancel, and nothing goes.
func TestCancelRecognitionClosedAtTheStore(t *testing.T) {
	env := newCardEnv(t)
	env.watchActions()
	r := env.freshRecognition()
	r.Points = 10
	env.readAccess(chPublic, rrMember, true)
	env.recordPosts(t, r)
	env.store.failCancel = sqlstore.ErrEditWindowClosed

	requireRecognitionError(t, env.do(http.MethodDelete, "/recognitions/"+r.ID, rrMember, nil),
		http.StatusConflict, "rr.recognitions.edit_window_closed", "")
	require.Equal(t, recognitionEditWindow, env.store.cancelWindow, "the store judges the same 15 minutes")
	require.Len(t, env.store.recognitions, 1)
	require.Empty(t, *env.flow.deleted, "no post is deleted")
}
