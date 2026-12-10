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
