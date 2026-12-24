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
	r := env.privateThanks()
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
	require.NotContains(t, rec.Body.String(), "junho")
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

// The thank-you's text in the answers of every route to every caller: it is there for the member
// who sent it and the leader who received it, where the route reads a thank-you, and never for
// anyone else. This follows what a handler puts in an answer from the recognition it loaded.
// The lists behind the admin routes (point lines, reviews, the audit log, analytics) are fakes
// here; that their queries leave thank-you texts out is the store tests' to show.
func TestPrivateThanksTextStaysWithItsPeople(t *testing.T) {
	inIt := map[string]bool{asMember: true, asLeader: true}
	shown := map[string]int{}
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
			env.privateThanks()
			env.fallBack()
			_, body := env.call(route, caller)
			if strings.Contains(body, privateMarker) {
				require.True(t, inIt[caller], "%s %s %s as %s", r.method, r.template, r.name, caller)
				shown[caller]++
			}
			env.mu.Lock()
			logs := strings.Join(append(append([]string{}, env.errorLog...), env.warnLog...), "\n")
			env.mu.Unlock()
			require.NotContains(t, logs, privateMarker, "%s %s %s as %s: logs", r.method, r.template, r.name, caller)
		}
	}
	// The sweep does read the thank-you: its people get the text from the card and their lists.
	require.GreaterOrEqual(t, shown[asMember], 2, "the sender: the card and the sent list")
	require.GreaterOrEqual(t, shown[asLeader], 2, "a recipient: the card and the received list")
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
