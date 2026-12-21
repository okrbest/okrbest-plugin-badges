package main

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/stretchr/testify/require"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// Peer feedback (specs/025-peer-feedback/contracts/api.md, messages.md).

// feedbackEnv is the award environment, at 9:00 on January 1 2027 in Seoul, with the messages
// rrMember can read and point to.
type feedbackEnv struct {
	*awardEnv
}

func newFeedbackEnv(t *testing.T) *feedbackEnv {
	t.Helper()
	env := &feedbackEnv{newAwardEnv(t)}
	env.addSourcePosts()
	return env
}

func feedbackRequestPath(teamID string) string { return "/feedback/requests?team_id=" + teamID }

func feedbackRequestBody(topic string, userIDs []string, dueOn string, source any) map[string]any {
	ids := make([]any, 0, len(userIDs))
	for _, id := range userIDs {
		ids = append(ids, id)
	}
	return map[string]any{"topic": topic, "user_ids": ids, "due_on": dueOn, "source_post_id": source}
}

// request has rrMember ask junho and sora about the launch, due January 8.
func (e *feedbackEnv) request(t *testing.T) map[string]any {
	t.Helper()
	rec := e.do(http.MethodPost, feedbackRequestPath(rrTeam), rrMember, feedbackRequestBody("출시 발표 어땠나요", []string{sdJunho, sdSora}, "2027-01-08", nil))
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	return decodeJSON(t, rec)
}

// feedbackPosts returns the bot's posts to userID.
func (e *feedbackEnv) postsTo(userID string) []*model.Post {
	e.mu.Lock()
	defer e.mu.Unlock()
	out := []*model.Post{}
	for _, post := range *e.flow.posts {
		if post.ChannelId == "dm-"+userID {
			out = append(out, post)
		}
	}
	return out
}

func TestRequestFeedbackAsksEachPersonInADM(t *testing.T) {
	env := newFeedbackEnv(t)

	body := env.request(t)
	require.NotEmpty(t, body["id"])
	require.Equal(t, "출시 발표 어땠나요", body["topic"])
	require.Equal(t, "2027-01-08", body["due_on"])
	require.Equal(t, "open", body["status"])
	require.Nil(t, body["source_post_id"])
	asks := body["asks"].([]any)
	require.Len(t, asks, 2)
	for _, a := range asks {
		ask := a.(map[string]any)
		require.Equal(t, false, ask["answered"])
		user := ask["user"].(map[string]any)
		require.Contains(t, []any{sdJunho, sdSora}, user["id"])
		require.Equal(t, true, user["active"])
	}

	saved, err := env.mem.FeedbackRequest(body["id"].(string))
	require.NoError(t, err)
	require.Equal(t, rrMember, saved.RequesterID)
	require.Equal(t, time.Date(2027, 1, 9, 0, 0, 0, 0, env.seoul).UnixMilli(), saved.DueUntil)
	require.ElementsMatch(t, []string{sdJunho, sdSora}, saved.UserIDs)

	junho := env.postsTo(sdJunho)
	require.Len(t, junho, 1)
	require.Equal(t, "custom_rr_feedback_request", junho[0].Type)
	require.Equal(t, body["id"], junho[0].GetProp("rr_feedback_request_id"))
	require.Equal(t, "request", junho[0].GetProp("rr_feedback_kind"))
	require.Contains(t, junho[0].Message, "@member 님이 피드백을 요청했어요: 출시 발표 어땠나요")
	require.Contains(t, junho[0].Message, "1월 8일까지 응답해 주세요.")
	sora := env.postsTo(sdSora)
	require.Len(t, sora, 1)
	require.Contains(t, sora[0].Message, "@member asked for your feedback: 출시 발표 어땠나요")
	require.Contains(t, sora[0].Message, "Please answer by Jan 8.")
	require.Empty(t, env.postsTo(rrMember))
}

func TestRequestFeedbackLinksTheMessageAndQuietsMentions(t *testing.T) {
	env := newFeedbackEnv(t)

	rec := env.do(http.MethodPost, feedbackRequestPath(rrTeam), rrMember, feedbackRequestBody("  @all 발표 어땠나요  ", []string{sdJunho}, "2027-01-02", srcPost))
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	body := decodeJSON(t, rec)
	require.Equal(t, "@all 발표 어땠나요", body["topic"])
	require.Equal(t, srcPost, body["source_post_id"])

	dm := env.postsTo(sdJunho)
	require.Len(t, dm, 1)
	require.Contains(t, dm[0].Message, "@\u200ball 발표 어땠나요")
	require.Contains(t, dm[0].Message, "/pl/"+srcPost)
}

func TestRequestFeedbackChecksTheCaller(t *testing.T) {
	env := newFeedbackEnv(t)
	body := feedbackRequestBody("발표", []string{sdJunho}, "2027-01-08", nil)

	for name, caller := range map[string]string{
		"guest":         sdGuest,
		"outsider":      rrOutsider,
		"left the team": rrLeftMember,
	} {
		t.Run(name, func(t *testing.T) {
			requireRecognitionError(t, env.do(http.MethodPost, feedbackRequestPath(rrTeam), caller, body), http.StatusForbidden, "rr.forbidden", "")
		})
	}
	require.Empty(t, env.postsTo(sdJunho))
}

func TestRequestFeedbackChecksTheRequest(t *testing.T) {
	env := newFeedbackEnv(t)
	ok := func(edit func(map[string]any)) map[string]any {
		b := feedbackRequestBody("발표 어땠나요", []string{sdJunho}, "2027-01-08", nil)
		edit(b)
		return b
	}
	ids := func(ids ...string) func(map[string]any) {
		return func(b map[string]any) {
			list := []any{}
			for _, id := range ids {
				list = append(list, id)
			}
			b["user_ids"] = list
		}
	}
	due := func(d string) func(map[string]any) { return func(b map[string]any) { b["due_on"] = d } }

	for name, c := range map[string]struct {
		body  map[string]any
		id    string
		field string
	}{
		"empty topic":         {ok(func(b map[string]any) { b["topic"] = "   " }), "rr.feedback.topic_length", "topic"},
		"long topic":          {ok(func(b map[string]any) { b["topic"] = strings.Repeat("가", 101) }), "rr.feedback.topic_length", "topic"},
		"no one":              {ok(ids()), "rr.feedback.asks_invalid", "user_ids"},
		"six people":          {ok(ids(sdJunho, sdSora, rrAdmin, rrHR1, rrHR2, rrOutsider)), "rr.feedback.asks_invalid", "user_ids"},
		"twice":               {ok(ids(sdJunho, sdJunho)), "rr.feedback.asks_invalid", "user_ids"},
		"self":                {ok(ids(rrMember)), "rr.feedback.asks_invalid", "user_ids"},
		"guest":               {ok(ids(sdJunho, sdGuest)), "rr.feedback.ask_not_allowed", "user_ids"},
		"bot":                 {ok(ids(sdBot)), "rr.feedback.ask_not_allowed", "user_ids"},
		"deactivated":         {ok(ids(sdInactive)), "rr.feedback.ask_not_allowed", "user_ids"},
		"outsider":            {ok(ids(rrOutsider)), "rr.feedback.ask_not_allowed", "user_ids"},
		"left the team":       {ok(ids(rrLeftMember)), "rr.feedback.ask_not_allowed", "user_ids"},
		"due today":           {ok(due("2027-01-01")), "rr.feedback.due_invalid", "due_on"},
		"due past":            {ok(due("2026-12-31")), "rr.feedback.due_invalid", "due_on"},
		"due after 30 days":   {ok(due("2027-02-01")), "rr.feedback.due_invalid", "due_on"},
		"due not a date":      {ok(due("2027-1-8")), "rr.feedback.due_invalid", "due_on"},
		"source unreadable":   {ok(func(b map[string]any) { b["source_post_id"] = srcHidden }), "rr.feedback.source_invalid", "source_post_id"},
		"source missing":      {ok(func(b map[string]any) { b["source_post_id"] = srcMissing }), "rr.feedback.source_invalid", "source_post_id"},
		"source another team": {ok(func(b map[string]any) { b["source_post_id"] = srcOther }), "rr.feedback.source_invalid", "source_post_id"},
	} {
		t.Run(name, func(t *testing.T) {
			requireRecognitionError(t, env.do(http.MethodPost, feedbackRequestPath(rrTeam), rrMember, c.body), http.StatusBadRequest, c.id, c.field)
		})
	}

	rec := env.do(http.MethodPost, feedbackRequestPath(rrTeam), rrMember, "not an object")
	requireRecognitionError(t, rec, http.StatusBadRequest, "rr.request.invalid", "")

	rec = env.do(http.MethodPost, feedbackRequestPath(rrTeam), rrMember, ok(due("2027-01-31")))
	require.Equal(t, http.StatusCreated, rec.Code, "30 days ahead is the last due day: %s", rec.Body.String())
	rec = env.do(http.MethodPost, feedbackRequestPath(rrTeam), rrMember, ok(due("2027-01-02")))
	require.Equal(t, http.StatusCreated, rec.Code, "tomorrow is the first due day: %s", rec.Body.String())
	require.Len(t, env.postsTo(sdJunho), 2)
}

func TestRequestFeedbackKeepsTenOpen(t *testing.T) {
	env := newFeedbackEnv(t)
	for range sqlstore.FeedbackMaxOpen {
		env.request(t)
	}

	rec := env.do(http.MethodPost, feedbackRequestPath(rrTeam), rrMember, feedbackRequestBody("하나 더", []string{sdJunho}, "2027-01-08", nil))
	requireRecognitionError(t, rec, http.StatusConflict, "rr.feedback.too_many_open", "")
	require.Len(t, env.postsTo(sdJunho), sqlstore.FeedbackMaxOpen)
}

func TestRequestFeedbackStandsWhenADMFails(t *testing.T) {
	env := newFeedbackEnv(t)
	env.failPost("dm-"+sdJunho, true)

	body := env.request(t)
	require.Empty(t, env.postsTo(sdJunho))
	require.Len(t, env.postsTo(sdSora), 1)
	_, err := env.mem.FeedbackRequest(body["id"].(string))
	require.NoError(t, err)
}
