package main

import (
	"net/http"
	"strings"
	"testing"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/stretchr/testify/require"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// A private thank-you is known to its sender and its recipients only
// (specs/030-security-privacy US2).

// privateMarker is the text of the thank-you these tests follow around.
const privateMarker = "ZQX-조용히-전하는-감사-ZQX"

// markedThanks is a thank-you the member sent to the leader and junho a minute ago.
func (e *matrixEnv) markedThanks() *sqlstore.Recognition {
	r := privateRecognition()
	r.ID = "privaaaaaaaaaaaaaaaaaaaaaa"
	r.Message = privateMarker
	r.CreatedAt = model.GetMillis() - 60_000
	r.RecipientIDs = []string{pmLeader, sdJunho}
	return e.fb.storeRecognition(r)
}

func recipientIDs(t *testing.T, state map[string]any) []string {
	t.Helper()
	ids := []string{}
	for _, r := range state["recipients"].([]any) {
		ids = append(ids, r.(map[string]any)["id"].(string))
	}
	return ids
}

// A recipient of a thank-you sent to several people is shown as its only recipient: who else
// got it is the sender's to know (specs/008-recognition-send/contracts/messages.md).
func TestPrivateThanksShowsARecipientOnlyThemselves(t *testing.T) {
	env := newMatrixEnv(t, false)
	r := env.markedThanks()
	env.fallBack()

	state := decodeJSON(t, env.do(http.MethodGet, "/recognitions/"+r.ID, pmLeader, nil))
	require.Equal(t, []string{pmLeader}, recipientIDs(t, state), "the leader sees themselves")
	state = decodeJSON(t, env.do(http.MethodGet, "/recognitions/"+r.ID, sdJunho, nil))
	require.Equal(t, []string{sdJunho}, recipientIDs(t, state), "junho sees themselves")
	state = decodeJSON(t, env.do(http.MethodGet, "/recognitions/"+r.ID, rrMember, nil))
	require.Equal(t, []string{pmLeader, sdJunho}, recipientIDs(t, state), "the sender sees everyone they sent it to")

	rec := env.do(http.MethodGet, "/recognitions"+matrixTeam+"&tab=received", pmLeader, nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Contains(t, rec.Body.String(), privateMarker, "it is in the leader's received list")
	require.NotContains(t, rec.Body.String(), sdJunho, "without the other recipient")
	for _, item := range decodeJSON(t, rec)["items"].([]any) {
		require.Equal(t, []string{pmLeader}, recipientIDs(t, item.(map[string]any)))
	}
}

// A public recognition still shows all its recipients to everyone who can read it.
func TestPublicRecognitionShowsAllItsRecipients(t *testing.T) {
	env := newMatrixEnv(t, false)
	r := env.publicCard()
	env.fallBack()

	state := decodeJSON(t, env.do(http.MethodGet, "/recognitions/"+r.ID, pmLeader, nil))
	require.Equal(t, []string{sdJunho, sdSora}, recipientIDs(t, state))
}

// Every route, asked by every caller, with the thank-you in the team: its text reaches no one
// but the member who sent it and the two who received it. This covers what the handlers add to
// an answer; what the queries leave out is the store tests' to show.
func TestPrivateThanksTextStaysWithItsPeople(t *testing.T) {
	inIt := map[string]bool{asMember: true, asLeader: true}
	for _, r := range matrixRoutes() {
		if r.celebrations {
			continue // the celebration team has no recognitions to read
		}
		for _, caller := range matrixCallers {
			env := newMatrixEnv(t, false)
			route := r
			if route.prepare != nil {
				path, body := route.prepare(env)
				if !strings.HasPrefix(path, "/dialog") {
					path = v1(path)
				}
				route.path, route.body = path, body
			}
			env.markedThanks()
			env.fallBack()
			_, body := env.call(route, caller)
			if !inIt[caller] {
				require.NotContains(t, body, privateMarker, "%s %s %s as %s", r.method, r.template, r.name, caller)
			}
			env.mu.Lock()
			logs := strings.Join(append(append([]string{}, env.errorLog...), env.warnLog...), "\n")
			env.mu.Unlock()
			require.NotContains(t, logs, privateMarker, "%s %s %s as %s: logs", r.method, r.template, r.name, caller)
		}
	}
}

// A thank-you sent from the dialog: the bot tells each recipient apart, without naming the other,
// and tells the sender; nobody else gets a post, and a failed delivery is logged without saying
// whose it was.
func TestPrivateThanksSentFromTheDialogReachesOnlyItsPeople(t *testing.T) {
	env := newMatrixEnv(t, false)
	env.fb.failPost("dm-"+sdJunho, true)
	env.fallBack()

	route := matrixRoute{
		method: "POST", path: DialogPath + dialogPathRecognitionSend,
		body: model.SubmitDialogRequest{
			CallbackId: recognitionDialogCallbackID, State: submitState(rrTeam, chPublic),
			Submission: map[string]any{sendFieldRecipients: []string{"sora", "junho"}, sendFieldMessage: privateMarker, dialogFieldVisibility: sqlstore.RecognitionPrivate},
		},
	}
	code, body := env.call(route, asMember)
	require.Equal(t, http.StatusOK, code, body)

	env.mu.Lock()
	posts := append([]*model.Post{}, *env.fb.flow.posts...)
	logs := strings.Join(append(append([]string{}, env.errorLog...), env.warnLog...), "\n")
	env.mu.Unlock()
	withText := 0
	for _, post := range posts {
		if !strings.Contains(post.Message, privateMarker) {
			continue
		}
		withText++
		switch post.ChannelId {
		case "dm-" + sdSora:
			require.NotContains(t, post.Message, "junho", "sora is not told who else got it")
			require.NotContains(t, strings.ToLower(post.Message), "junho")
		case "dm-" + rrMember:
		default:
			t.Fatalf("the thank-you went to %s", post.ChannelId)
		}
	}
	require.Equal(t, 2, withText, "sora's card and the sender's copy; junho's delivery failed")

	require.Contains(t, logs, "Failed to deliver thank-you message", "the failure is logged")
	require.NotContains(t, logs, privateMarker)
	for _, id := range []string{sdJunho, sdSora, rrMember} {
		require.NotContains(t, logs, id, "a log line about a thank-you names no one")
	}
}
