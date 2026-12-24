package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

const cheerCard = "cardaaaaaaaaaaaaaaaaaaaaaa"

// newCheerEnv has a birthday card for rrHR2 in chPublic, which rrMember belongs to and may post in
// (specs/016-celebrations/contracts/api.md §6).
func newCheerEnv(t *testing.T) *celebrationEnv {
	t.Helper()
	env := newCelebrationTabEnv(t)
	env.cheerCard(cheerCard, chPublic, celebrationPostType)
	env.channelAccess(chPublic, rrMember, true, true)
	// Members may join the team's public channels, as on a host with the default permissions (030).
	env.api.On("HasPermissionToTeam", rrMember, rrTeam, model.PermissionJoinPublicChannels).Return(true).Maybe()
	return env
}

func (e *celebrationEnv) cheerCard(id, channelID, postType string) *model.Post {
	post := &model.Post{Id: id, ChannelId: channelID, UserId: "bot", Type: postType}
	post.AddProp("rr_celebration_user_id", rrHR2)
	e.api.On("GetPost", id).Return(func(string) *model.Post { return post.Clone() }, nil).Maybe()
	e.api.On("UpdatePost", mock.MatchedBy(func(p *model.Post) bool { return p.Id == id })).Return(func(p *model.Post) *model.Post {
		*post = *p.Clone()
		return p
	}, nil).Maybe()
	e.api.On("KVSetWithOptions", mock.Anything, mock.Anything, mock.Anything).Return(true, nil).Maybe()
	e.api.On("KVDelete", mock.Anything).Return(nil).Maybe()
	return post
}

func (e *celebrationEnv) cheer(userID, postID, message string) *httptest.ResponseRecorder {
	return e.do(http.MethodPost, "/celebrations/cheer", userID, map[string]any{"post_id": postID, "message": message})
}

// replies are the posts people made in chPublic.
func (e *celebrationEnv) replies() []*model.Post {
	var out []*model.Post
	for _, p := range e.dmsTo(chPublic) {
		if p.UserId != "bot" {
			out = append(out, p)
		}
	}
	return out
}

func TestCheerRepliesToTheCardAsTheMember(t *testing.T) {
	env := newCheerEnv(t)

	rec := env.cheer(rrMember, cheerCard, "  생일 축하해요!  ")
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Contains(t, decodeJSON(t, rec), "post_id")
	replies := env.replies()
	require.Len(t, replies, 1)
	require.Equal(t, rrMember, replies[0].UserId)
	require.Equal(t, chPublic, replies[0].ChannelId)
	require.Equal(t, cheerCard, replies[0].RootId)
	require.Equal(t, "생일 축하해요!", replies[0].Message, "spaces at either end are dropped")
	env.api.AssertNotCalled(t, "AddChannelMember", chPublic, rrMember)
}

// The card counts the people who cheered, each once (research R3, contracts/api.md §6).
func TestCheerAddsThePersonToTheCardOnce(t *testing.T) {
	env := newCelebrationTabEnv(t)
	card := env.cheerCard(cheerCard, chPublic, celebrationPostType)
	env.channelAccess(chPublic, rrMember, true, true)
	env.channelAccess(chPublic, rrHR1, true, true)
	var locks []string
	env.api.ExpectedCalls = removeCalls(env.api.ExpectedCalls, "KVSetWithOptions")
	env.api.On("KVSetWithOptions", mock.Anything, mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
		if v, _ := args.Get(1).([]byte); len(v) > 0 {
			locks = append(locks, args.String(0))
		}
	}).Return(true, nil).Maybe()

	for _, u := range []string{rrMember, rrMember, rrHR1} {
		rec := env.cheer(u, cheerCard, "축하해요")
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	}
	require.Len(t, env.replies(), 3, "every cheer is a reply")
	require.Equal(t, []string{rrMember, rrHR1}, cheeredBy(card), "a second cheer from the same person is not counted")
	require.Len(t, locks, 3)
	require.Contains(t, locks[0], cheerCard, "the lock is the card's")
	require.Zero(t, card.EditAt)

	// A card read back from the database holds the list as []any.
	card.AddProp(celebrationCheeredByProp, []any{rrMember})
	require.Equal(t, http.StatusOK, env.cheer(rrHR1, cheerCard, "축하해요").Code)
	require.Equal(t, []string{rrMember, rrHR1}, cheeredBy(card))
}

func TestCheerKeepsTheReplyWhenTheCountCannotBeSaved(t *testing.T) {
	env := newCheerEnv(t)
	env.api.ExpectedCalls = removeCalls(env.api.ExpectedCalls, "UpdatePost")
	env.api.On("UpdatePost", mock.Anything).Return(nil, model.NewAppError("UpdatePost", "x", nil, "", http.StatusInternalServerError))

	rec := env.cheer(rrMember, cheerCard, "축하해요")
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Len(t, env.replies(), 1)
}

func TestCheerAddsANonMemberToAPublicChannel(t *testing.T) {
	env := newCheerEnv(t)
	// Not a member yet; once in, a member of this channel may post (the right is checked after joining, 030).
	env.channelAccess(chPublic, rrMember, false, true)
	env.api.On("AddChannelMember", chPublic, rrMember).Return(&model.ChannelMember{ChannelId: chPublic, UserId: rrMember}, nil).Once()

	rec := env.cheer(rrMember, cheerCard, "축하해요")
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	env.api.AssertCalled(t, "AddChannelMember", chPublic, rrMember)
	require.Len(t, env.replies(), 1)
}

func TestCheerCannotPost(t *testing.T) {
	t.Run("joining fails", func(t *testing.T) {
		env := newCheerEnv(t)
		env.channelAccess(chPublic, rrMember, false, false)
		env.api.On("AddChannelMember", chPublic, rrMember).
			Return(nil, model.NewAppError("AddChannelMember", "api.channel.add_member.failed", nil, "", http.StatusInternalServerError)).Once()
		requireRecognitionError(t, env.cheer(rrMember, cheerCard, "축하해요"), http.StatusForbidden, "rr.celebrations.cannot_post", "")
		require.Empty(t, env.replies())
	})
	t.Run("private channel, not a member", func(t *testing.T) {
		env := newCheerEnv(t)
		env.cheerCard(cheerCard+"p", chPrivate, celebrationPostType)
		env.channelAccess(chPrivate, rrMember, false, false)
		requireRecognitionError(t, env.cheer(rrMember, cheerCard+"p", "축하해요"), http.StatusForbidden, "rr.celebrations.cannot_post", "")
		env.api.AssertNotCalled(t, "AddChannelMember", chPrivate, rrMember)
		require.Empty(t, env.dmsTo(chPrivate))
	})
	t.Run("member without the right to post", func(t *testing.T) {
		env := newCheerEnv(t)
		env.channelAccess(chPublic, rrMember, true, false)
		requireRecognitionError(t, env.cheer(rrMember, cheerCard, "축하해요"), http.StatusForbidden, "rr.celebrations.cannot_post", "")
		require.Empty(t, env.replies())
	})
	t.Run("archived channel", func(t *testing.T) {
		env := newCheerEnv(t)
		env.cheerCard(cheerCard+"a", chArchived, celebrationPostType)
		env.channelAccess(chArchived, rrMember, true, true)
		requireRecognitionError(t, env.cheer(rrMember, cheerCard+"a", "축하해요"), http.StatusForbidden, "rr.celebrations.cannot_post", "")
		require.Empty(t, env.dmsTo(chArchived))
	})
}

func TestCheerNeedsAnActiveMemberOfTheTeam(t *testing.T) {
	env := newCheerEnv(t)
	for _, u := range []string{rrGuest, rrOutsider, rrLeftMember, rrBotID} {
		env.channelAccess(chPublic, u, true, true)
		requireRecognitionError(t, env.cheer(u, cheerCard, "축하해요"), http.StatusForbidden, "rr.celebrations.cannot_cheer", "")
	}
	require.Empty(t, env.replies())
}

func TestCheerIsNotForTheOwnCard(t *testing.T) {
	env := newCheerEnv(t)
	env.channelAccess(chPublic, rrHR2, true, true)
	requireRecognitionError(t, env.cheer(rrHR2, cheerCard, "고마워요"), http.StatusBadRequest, "rr.celebrations.own_card", "")
	require.Empty(t, env.replies())
}

func TestCheerMessageLength(t *testing.T) {
	env := newCheerEnv(t)
	for _, bad := range []string{"", "   \n ", strings.Repeat("가", 201)} {
		requireRecognitionError(t, env.cheer(rrMember, cheerCard, bad), http.StatusBadRequest, "rr.celebrations.message", "message")
	}
	require.Empty(t, env.replies())
	rec := env.cheer(rrMember, cheerCard, strings.Repeat("가", 200))
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
}

func TestCheerOnlyOnACelebrationCard(t *testing.T) {
	env := newCheerEnv(t)
	env.cheerCard("recognitionaaaaaaaaaaaaaaa", chPublic, recognitionPostType)
	env.cheerCard("plainaaaaaaaaaaaaaaaaaaaaa", chPublic, "")
	env.api.On("GetPost", "missingpostaaaaaaaaaaaaaaa").
		Return(nil, model.NewAppError("GetPost", "app.post.get.app_error", nil, "", http.StatusNotFound)).Maybe()
	// A member can post a message of the card's type through the API; only the bot's cards count.
	forged := &model.Post{Id: "forgedaaaaaaaaaaaaaaaaaaaa", ChannelId: chPublic, UserId: rrOutsider, Type: celebrationPostType}
	forged.AddProp("rr_celebration_user_id", rrHR2)
	env.api.On("GetPost", forged.Id).Return(forged, nil).Maybe()
	for _, id := range []string{"recognitionaaaaaaaaaaaaaaa", "plainaaaaaaaaaaaaaaaaaaaaa", "missingpostaaaaaaaaaaaaaaa", forged.Id} {
		requireRecognitionError(t, env.cheer(rrMember, id, "축하해요"), http.StatusNotFound, "rr.not_found", "")
	}
	require.Empty(t, env.replies())
}

func TestCheerRequestShape(t *testing.T) {
	env := newCheerEnv(t)
	requireRecognitionError(t, env.do(http.MethodPost, "/celebrations/cheer", rrMember, map[string]any{"message": "축하해요"}), http.StatusBadRequest, "rr.request.invalid", "")
	requireRecognitionError(t, env.do(http.MethodPost, "/celebrations/cheer", rrMember, nil), http.StatusBadRequest, "rr.request.invalid", "")
}

func cheeredBy(card *model.Post) []string {
	return celebrationCheeredBy(card)
}

// Cheering does not get a person into a channel they may not join, or a post into a channel
// they may not post in (specs/030-security-privacy).
func TestCheerFollowsTheChannelsRules(t *testing.T) {
	t.Run("public channel the person may not join", func(t *testing.T) {
		env := newCheerEnv(t)
		env.channelAccess(chPublic, rrMember, false, true)
		env.api.ExpectedCalls = removeCallsWith(env.api.ExpectedCalls, "HasPermissionToTeam", rrMember, rrTeam, model.PermissionJoinPublicChannels)
		env.api.On("HasPermissionToTeam", rrMember, rrTeam, model.PermissionJoinPublicChannels).Return(false).Maybe()

		requireRecognitionError(t, env.cheer(rrMember, cheerCard, "축하해요"), http.StatusForbidden, "rr.celebrations.cannot_post", "")
		env.api.AssertNotCalled(t, "AddChannelMember", chPublic, rrMember)
		require.Empty(t, env.replies())
	})
	t.Run("joined, but members may not post there", func(t *testing.T) {
		env := newCheerEnv(t)
		env.channelAccess(chPublic, rrMember, false, false)
		env.api.On("AddChannelMember", chPublic, rrMember).Return(&model.ChannelMember{ChannelId: chPublic, UserId: rrMember}, nil).Once()

		requireRecognitionError(t, env.cheer(rrMember, cheerCard, "축하해요"), http.StatusForbidden, "rr.celebrations.cannot_post", "")
		require.Empty(t, env.replies())
	})
}
