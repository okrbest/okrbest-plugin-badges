package main

import (
	"testing"
	"time"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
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

func TestHostDeletesCardWithinFifteenMinutes(t *testing.T) {
	env := newCardEnv(t)
	acts := env.watchActions()
	r := env.freshRecognition()
	env.recordPosts(t, r)

	env.p.MessageHasBeenDeleted(nil, cardPost("x"))

	require.Empty(t, env.store.recognitions, "deleting the card cancels it (FR-024)")
	require.ElementsMatch(t, []string{"replypost", "noticepost", "cosignpost"}, *env.flow.deleted, "the card is gone already")
	require.Equal(t, []string{"mutex_rr_recognition_" + r.ID}, acts.locks)
	require.Equal(t, []string{chPublic}, acts.scopes, "open panels drop it")
}

func TestHostDeletesCardLater(t *testing.T) {
	env := newCardEnv(t)
	acts := env.watchActions()
	r := publicRecognition()
	r.CreatedAt = model.GetMillis() - recognitionEditWindow
	env.storeRecognition(r)
	env.recordPosts(t, r)

	env.p.MessageHasBeenDeleted(nil, cardPost("x"))

	require.NotNil(t, r.PostMissingAt, "hidden from now on")
	require.Len(t, env.store.recognitions, 1, "kept, with its badges")
	require.Empty(t, *env.flow.deleted, "other posts stay")
	require.False(t, recognitionVisible(r))
	require.Equal(t, []map[string]any{{"recognition_id": r.ID}}, acts.events, "open panels drop it")
	require.Equal(t, []string{chPublic}, acts.scopes)
}

func TestHostDeletesOtherRecognitionPosts(t *testing.T) {
	env := newCardEnv(t)
	acts := env.watchActions()
	r := env.freshRecognition()
	env.recordPosts(t, r)

	reply := &model.Post{Id: "replypost"}
	reply.AddProp("rr_recognition_id", r.ID)
	env.p.MessageHasBeenDeleted(nil, reply)

	posts, err := env.store.ListRecognitionPosts(r.ID)
	require.NoError(t, err)
	require.Len(t, posts, 3, "only the reply's record goes")
	require.Nil(t, r.PostMissingAt)
	require.Len(t, env.store.recognitions, 1)
	require.Len(t, acts.locks, 1)
	require.Empty(t, acts.events, "the recognition itself did not change")
}

func TestHostDeletionsToIgnore(t *testing.T) {
	env := newCardEnv(t)
	acts := env.watchActions()

	env.p.MessageHasBeenDeleted(nil, &model.Post{Id: "plain"})
	require.Empty(t, acts.locks, "not a recognition post")

	env.p.MessageHasBeenDeleted(nil, cardPost("x")) // the recognition was canceled first
	require.Empty(t, *env.flow.deleted)
	require.Empty(t, env.loggedErrors())
}

// The 15 minutes are judged at the moment of deletion, not after waiting for the lock.
func TestHostDeletesCardJustBeforeTheWindowCloses(t *testing.T) {
	env := newCardEnv(t)
	env.watchActions()
	r := publicRecognition()
	r.CreatedAt = model.GetMillis() - recognitionEditWindow + 300
	env.storeRecognition(r)
	env.api.ExpectedCalls = removeCalls(env.api.ExpectedCalls, "KVSetWithOptions")
	env.api.On("KVSetWithOptions", mock.Anything, mock.Anything, mock.Anything).Run(func(mock.Arguments) {
		time.Sleep(400 * time.Millisecond) // another change holds the recognition meanwhile
	}).Return(true, nil)

	env.p.MessageHasBeenDeleted(nil, cardPost("x"))

	require.Empty(t, env.store.recognitions, "deleted within 15 minutes, so canceled")
}

func TestHostDeletesCardWhenItCannotLock(t *testing.T) {
	env := newCardEnv(t)
	acts := env.watchActions()
	env.failLocks(t)
	r := env.freshRecognition()

	env.p.MessageHasBeenDeleted(nil, cardPost("x"))

	require.NotNil(t, r.PostMissingAt, "the card is gone, so the recognition is at least hidden")
	require.Len(t, env.store.recognitions, 1)
	require.NotEmpty(t, env.loggedErrors())
	require.Equal(t, []string{chPublic}, acts.scopes, "open panels drop it")
}

// A thank-you message is never hidden, so its deleted card leaves no recognition_hidden audit
// line either (specs/019-audit-adjustment US3 AC8).
func TestHostDeletesThankYouCardLater(t *testing.T) {
	for _, locked := range []bool{true, false} {
		env := newCardEnv(t)
		env.watchActions()
		if !locked {
			env.failLocks(t)
		}
		r := privateRecognition()
		r.CreatedAt = model.GetMillis() - recognitionEditWindow
		env.storeRecognition(r)
		post := cardPost("x")
		post.Id = "privatecard"

		env.p.MessageHasBeenDeleted(nil, post)

		require.Nil(t, r.PostMissingAt, "locked=%v: not hidden", locked)
		require.Len(t, env.store.recognitions, 1)
	}
}

// Points go back through the store's CancelRecognition, which refunds them in its transaction
// (specs/017-points-foundation FR-011, FR-012).
func TestCardDeletionAndPoints(t *testing.T) {
	t.Run("within 15 minutes, by anyone, also with points off", func(t *testing.T) {
		env := newCardEnv(t)
		r := env.freshRecognition()
		r.Points = 10
		env.recordPosts(t, r)
		canceled := []string{}
		env.store.onCancel = func(id string) { canceled = append(canceled, id) }

		env.p.MessageHasBeenDeleted(nil, cardPost("x"))

		require.Equal(t, []string{r.ID}, canceled, "the refunding cancel runs")
	})
	t.Run("closed at the store, the card is handled as deleted later", func(t *testing.T) {
		env := newCardEnv(t)
		acts := env.watchActions()
		r := env.freshRecognition()
		r.Points = 10
		env.recordPosts(t, r)
		env.store.failCancel = sqlstore.ErrEditWindowClosed

		env.p.MessageHasBeenDeleted(nil, cardPost("x"))

		require.Equal(t, recognitionEditWindow, env.store.cancelWindow)
		require.NotNil(t, r.PostMissingAt, "hidden from now on")
		require.Len(t, env.store.recognitions, 1, "kept, with its points")
		require.Empty(t, *env.flow.deleted, "other posts stay")
		require.Equal(t, []map[string]any{{"recognition_id": r.ID}}, acts.events)
	})
	t.Run("later, the points stay", func(t *testing.T) {
		env := newCardEnv(t)
		r := publicRecognition()
		r.Points = 10
		r.CreatedAt = model.GetMillis() - recognitionEditWindow
		env.storeRecognition(r)
		env.recordPosts(t, r)
		canceled := []string{}
		env.store.onCancel = func(id string) { canceled = append(canceled, id) }

		env.p.MessageHasBeenDeleted(nil, cardPost("x"))

		require.Empty(t, canceled, "no cancel, so no refund")
		require.Equal(t, 10, env.store.recognitions[r.ID].Points)
	})
}
