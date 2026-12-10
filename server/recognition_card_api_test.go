package main

import (
	"net/http"
	"testing"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// Tests for the recognition card API (specs/009-recognition-cards/contracts/api.md).

// readAccess sets whether userID may read channelID.
func (e *cardEnv) readAccess(channelID, userID string, canRead bool) {
	e.api.ExpectedCalls = removeCallsWith(e.api.ExpectedCalls, "HasPermissionToChannel", userID, channelID, model.PermissionReadChannel)
	e.api.On("HasPermissionToChannel", userID, channelID, model.PermissionReadChannel).Return(canRead).Maybe()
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
	env.api.On("PublishWebSocketEvent", recognitionChangedEvent, mock.Anything, mock.Anything).Run(func(a mock.Arguments) {
		events = append(events, sent{a.Get(1).(map[string]any), a.Get(2).(*model.WebsocketBroadcast)})
	}).Return()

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
}

func (e *cardEnv) watchActions() *cardActions {
	a := &cardActions{edited: e.trackPostEdits()}
	e.api.On("KVSetWithOptions", mock.Anything, mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
		if args.Get(1) != nil && len(args.Get(1).([]byte)) > 0 {
			a.locks = append(a.locks, args.String(0))
		}
	}).Return(true, nil).Maybe()
	e.api.On("PublishWebSocketEvent", recognitionChangedEvent, mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
		a.events = append(a.events, args.Get(1).(map[string]any))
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
	env.store.failAddCosign = sqlstore.ErrRecognitionNotFound // cancelled on another node meanwhile

	requireRecognitionError(t, env.do(http.MethodPost, "/recognitions/"+r.ID+"/cosign", rrAdmin, nil), http.StatusNotFound, "rr.recognitions.not_found", "")
	require.Empty(t, acts.events)
}
