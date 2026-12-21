package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// Making feedback a public recognition (specs/025-peer-feedback/contracts/api.md, research R8~R10).

const feedbackSuggestions = "예시가 하나 더 있으면 좋겠어요"

func feedbackItemPath(id, action string) string {
	return "/feedback/" + id + action + "?team_id=" + rrTeam
}

// received has junho answer rrMember's request: rrMember received it, junho gave it.
func (e *feedbackEnv) received(t *testing.T) string {
	t.Helper()
	id := e.request(t)["id"].(string)
	return e.answer(t, id, sdJunho, feedbackStrengths, feedbackSuggestions)["id"].(string)
}

func (e *feedbackEnv) askToPublish(t *testing.T, feedbackID string) map[string]any {
	t.Helper()
	rec := e.do(http.MethodPost, feedbackItemPath(feedbackID, "/publish_request"), rrMember, nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	return decodeJSON(t, rec)
}

func (e *feedbackEnv) decide(feedbackID, userID string, agree bool) *httptest.ResponseRecorder {
	return e.do(http.MethodPost, feedbackItemPath(feedbackID, "/publish"), userID, map[string]any{"agree": agree})
}

func (e *feedbackEnv) noRecognitionChannel() {
	settings := e.mem.settings[rrTeam]
	settings.RecognitionChannelID = nil
	e.mem.settings[rrTeam] = settings
}

// publishCards returns junho's consent cards.
func (e *feedbackEnv) publishCards() []map[string]any {
	out := []map[string]any{}
	for _, post := range e.postsTo(sdJunho) {
		if post.Type == feedbackPublishPostType {
			out = append(out, map[string]any{"message": post.Message, "id": post.GetProp("rr_feedback_id"),
				"team": post.GetProp("rr_feedback_team_id"), "from_plugin": post.GetProp("from_plugin")})
		}
	}
	return out
}

func TestGetOneFeedbackOnlyForItsTwoPeople(t *testing.T) {
	env := newFeedbackEnv(t)
	id := env.received(t)

	for _, who := range []string{rrMember, sdJunho} {
		rec := env.do(http.MethodGet, feedbackItemPath(id, ""), who, nil)
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		require.Equal(t, feedbackStrengths, decodeJSON(t, rec)["strengths"])
	}
	requireRecognitionError(t, env.do(http.MethodGet, feedbackItemPath(id, ""), sdSora, nil), http.StatusNotFound, "rr.feedback.not_found", "")
	requireRecognitionError(t, env.do(http.MethodGet, feedbackItemPath("nope", ""), rrMember, nil), http.StatusNotFound, "rr.feedback.not_found", "")
	requireRecognitionError(t, env.do(http.MethodGet, feedbackItemPath(id, ""), sdGuest, nil), http.StatusForbidden, "rr.forbidden", "")
}

func TestPublishRequestAsksTheGiverOnce(t *testing.T) {
	env := newFeedbackEnv(t)
	id := env.received(t)

	body := env.askToPublish(t, id)
	require.Equal(t, "asked", body["publish"])
	cards := env.publishCards()
	require.Len(t, cards, 1)
	require.Equal(t, id, cards[0]["id"])
	require.Equal(t, rrTeam, cards[0]["team"])
	require.Equal(t, true, cards[0]["from_plugin"])
	message := cards[0]["message"].(string)
	require.Contains(t, message, "@member 님이 보내 주신 좋았던 점을 공개 칭찬으로 올리고 싶어 해요.")
	require.Contains(t, message, "> "+feedbackStrengths)
	require.Contains(t, message, "동의하면 내 이름으로 칭찬 채널에 올라가요. 더 좋아질 점은 공개되지 않아요.")
	require.NotContains(t, message, feedbackSuggestions)

	requireRecognitionError(t, env.do(http.MethodPost, feedbackItemPath(id, "/publish_request"), rrMember, nil), http.StatusConflict, "rr.feedback.publish_done", "")
	require.Len(t, env.publishCards(), 1)
}

func TestPublishRequestChecksWhoAndWhere(t *testing.T) {
	env := newFeedbackEnv(t)
	id := env.received(t)
	ask := func(userID string) *httptest.ResponseRecorder {
		return env.do(http.MethodPost, feedbackItemPath(id, "/publish_request"), userID, nil)
	}

	requireRecognitionError(t, ask(sdJunho), http.StatusNotFound, "rr.feedback.not_found", "")
	requireRecognitionError(t, ask(sdSora), http.StatusNotFound, "rr.feedback.not_found", "")
	env.leave(sdJunho)
	requireRecognitionError(t, ask(rrMember), http.StatusConflict, "rr.feedback.giver_inactive", "")
	env.noRecognitionChannel()
	requireRecognitionError(t, ask(rrMember), http.StatusConflict, "rr.feedback.no_channel", "")
	require.Empty(t, env.publishCards())
	got, err := env.mem.GetFeedback(id)
	require.NoError(t, err)
	require.Nil(t, got.PublishState)
}

func TestPublishPostsTheStrengthsAsTheGiversRecognition(t *testing.T) {
	env := newFeedbackEnv(t)
	id := env.received(t)
	env.askToPublish(t, id)
	before := len(env.flow.postsIn(chPublic))

	rec := env.decide(id, sdJunho, true)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	body := decodeJSON(t, rec)
	require.Equal(t, "published", body["publish"])

	posts := env.flow.postsIn(chPublic)[before:]
	require.Len(t, posts, 1)
	card := posts[0]
	require.Equal(t, sdJunho, card.UserId)
	require.Equal(t, recognitionPostType, card.Type)
	require.Contains(t, card.Message, feedbackStrengths)
	require.NotContains(t, card.Message, feedbackSuggestions)
	require.Equal(t, card.Id, body["recognition_post_id"])

	r := env.flow.store.recognitions[card.GetProp("rr_recognition_id").(string)]
	require.NotNil(t, r)
	require.Equal(t, sdJunho, r.SenderID)
	require.Equal(t, []string{rrMember}, r.RecipientIDs)
	require.Equal(t, sqlstore.RecognitionPublic, r.Visibility)
	require.Equal(t, feedbackStrengths, r.Message)
	require.Zero(t, r.Points)
	require.Nil(t, r.BadgeID)
	saved, err := env.mem.GetFeedback(id)
	require.NoError(t, err)
	require.Equal(t, r.ID, *saved.RecognitionID)
	confirmed := false
	for _, e := range *env.flow.ephemeral {
		confirmed = confirmed || (e.UserId == "bot" && e.ChannelId == "dm-"+sdJunho)
	}
	require.True(t, confirmed, "the giver is told in the bot DM")

	requireRecognitionError(t, env.decide(id, sdJunho, true), http.StatusConflict, "rr.feedback.publish_done", "")
	require.Len(t, env.flow.postsIn(chPublic), before+1, "one recognition")

	delete(env.flow.store.recognitions, r.ID)
	mine, _ := env.tab(t, rrMember)
	require.Equal(t, "withdrawn", mine["received"].([]any)[0].(map[string]any)["publish"])
}

func TestPublishDeclineIsFinal(t *testing.T) {
	env := newFeedbackEnv(t)
	id := env.received(t)
	env.askToPublish(t, id)
	before := len(env.flow.postsIn(chPublic))

	rec := env.decide(id, sdJunho, false)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Equal(t, "declined", decodeJSON(t, rec)["publish"])
	requireRecognitionError(t, env.decide(id, sdJunho, true), http.StatusConflict, "rr.feedback.publish_done", "")
	requireRecognitionError(t, env.do(http.MethodPost, feedbackItemPath(id, "/publish_request"), rrMember, nil), http.StatusConflict, "rr.feedback.publish_done", "")
	require.Len(t, env.flow.postsIn(chPublic), before)
}

func TestPublishChecksWhoAndWhen(t *testing.T) {
	env := newFeedbackEnv(t)
	id := env.received(t)

	requireRecognitionError(t, env.decide(id, sdJunho, true), http.StatusConflict, "rr.feedback.publish_done", "") // not asked yet
	env.askToPublish(t, id)
	requireRecognitionError(t, env.decide(id, rrMember, true), http.StatusNotFound, "rr.feedback.not_found", "")
	requireRecognitionError(t, env.decide(id, sdSora, true), http.StatusNotFound, "rr.feedback.not_found", "")
	env.leave(rrMember)
	requireRecognitionError(t, env.decide(id, sdJunho, true), http.StatusConflict, "rr.feedback.receiver_inactive", "")
	env.noRecognitionChannel()
	requireRecognitionError(t, env.decide(id, sdJunho, true), http.StatusConflict, "rr.feedback.no_channel", "")
	got, err := env.mem.GetFeedback(id)
	require.NoError(t, err)
	require.Equal(t, sqlstore.FeedbackPublishAsked, *got.PublishState)
}

func TestPublishFailureCanBeTriedAgain(t *testing.T) {
	env := newFeedbackEnv(t)
	id := env.received(t)
	env.askToPublish(t, id)

	env.failPosts[chPublic] = true
	requireRecognitionError(t, env.decide(id, sdJunho, true), http.StatusInternalServerError, "rr.feedback.publish_failed", "")
	got, err := env.mem.GetFeedback(id)
	require.NoError(t, err)
	require.Equal(t, sqlstore.FeedbackPublishAsked, *got.PublishState)
	require.Nil(t, got.RecognitionID)
	require.Empty(t, env.flow.store.recognitions, "nothing left behind")

	env.failPosts[chPublic] = false
	rec := env.decide(id, sdJunho, true)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Equal(t, "published", decodeJSON(t, rec)["publish"])
}

func TestPublishRequestUndoneWhenTheConsentDMFails(t *testing.T) {
	env := newFeedbackEnv(t)
	id := env.received(t)

	env.failPosts["dm-"+sdJunho] = true
	rec := env.do(http.MethodPost, feedbackItemPath(id, "/publish_request"), rrMember, nil)
	requireRecognitionError(t, rec, http.StatusInternalServerError, "rr.feedback.publish_failed", "")
	got, err := env.mem.GetFeedback(id)
	require.NoError(t, err)
	require.Nil(t, got.PublishState, "the giver never saw it, so the receiver can ask again")
	require.Nil(t, got.PublishAskedAt)

	env.failPosts["dm-"+sdJunho] = false
	require.Equal(t, "asked", env.askToPublish(t, id)["publish"])
	require.Len(t, env.publishCards(), 1)
}
