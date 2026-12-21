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

func feedbackRequestItemPath(id string) string {
	return "/feedback/requests/" + id + "?team_id=" + rrTeam
}

func feedbackAnswerPath(id string) string {
	return "/feedback/requests/" + id + "/answer?team_id=" + rrTeam
}

const feedbackStrengths = "흐름이 분명해서 따라가기 쉬웠어요"

func (e *feedbackEnv) answer(t *testing.T, requestID, giver, strengths, suggestions string) map[string]any {
	t.Helper()
	rec := e.do(http.MethodPost, feedbackAnswerPath(requestID), giver, map[string]any{"strengths": strengths, "suggestions": suggestions})
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	return decodeJSON(t, rec)
}

// leave makes userID a former member of rrTeam.
func (e *feedbackEnv) leave(userID string) {
	e.api.ExpectedCalls = removeCallsWith(e.api.ExpectedCalls, "GetTeamMember", rrTeam, userID)
	e.api.On("GetTeamMember", rrTeam, userID).Return(&model.TeamMember{TeamId: rrTeam, UserId: userID, DeleteAt: 1}, nil).Maybe()
}

func TestGetFeedbackRequestShowsTheAsksOnlyToTheRequester(t *testing.T) {
	env := newFeedbackEnv(t)
	id := env.request(t)["id"].(string)
	env.answer(t, id, sdJunho, feedbackStrengths, "")

	rec := env.do(http.MethodGet, feedbackRequestItemPath(id), rrMember, nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	mine := decodeJSON(t, rec)
	require.Equal(t, true, mine["is_requester"])
	require.Equal(t, true, mine["open"])
	require.Equal(t, "출시 발표 어땠나요", mine["topic"])
	require.Equal(t, rrMember, mine["requester"].(map[string]any)["id"])
	answered := map[any]any{}
	for _, a := range mine["asks"].([]any) {
		ask := a.(map[string]any)
		answered[ask["user"].(map[string]any)["id"]] = ask["answered"]
	}
	require.Equal(t, map[any]any{sdJunho: true, sdSora: false}, answered)

	for user, done := range map[string]bool{sdJunho: true, sdSora: false} {
		rec = env.do(http.MethodGet, feedbackRequestItemPath(id), user, nil)
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		asked := decodeJSON(t, rec)
		require.Equal(t, false, asked["is_requester"])
		require.Equal(t, done, asked["answered"])
		require.NotContains(t, asked, "asks", "a person asked does not see who else was (FR-012)")
	}

	env.at("2027-01-09", 0)
	require.Equal(t, false, decodeJSON(t, env.do(http.MethodGet, feedbackRequestItemPath(id), sdSora, nil))["open"])
}

func TestGetFeedbackRequestHidesItFromOthers(t *testing.T) {
	env := newFeedbackEnv(t)
	id := env.request(t)["id"].(string)

	for name, user := range map[string]string{"another member": rrAdmin, "unknown request": ""} {
		t.Run(name, func(t *testing.T) {
			path := feedbackRequestItemPath(id)
			caller := user
			if user == "" {
				path, caller = feedbackRequestItemPath(model.NewId()), rrMember
			}
			requireRecognitionError(t, env.do(http.MethodGet, path, caller, nil), http.StatusNotFound, "rr.feedback.not_found", "")
		})
	}
	requireRecognitionError(t, env.do(http.MethodGet, "/feedback/requests/"+id+"?team_id="+rrOtherTeamID, rrMember, nil), http.StatusForbidden, "rr.forbidden", "")
	requireRecognitionError(t, env.do(http.MethodGet, feedbackRequestItemPath(id), rrOutsider, nil), http.StatusForbidden, "rr.forbidden", "")
}

func TestAnswerFeedbackTellsTheRequester(t *testing.T) {
	env := newFeedbackEnv(t)
	id := env.request(t)["id"].(string)

	body := env.answer(t, id, sdJunho, "  "+feedbackStrengths+" @all  ", "  예시가 하나 더 있으면 좋겠어요  ")
	require.NotEmpty(t, body["id"])
	require.Equal(t, id, body["request_id"])
	require.Equal(t, "출시 발표 어땠나요", body["topic"])
	require.Equal(t, sdJunho, body["giver"].(map[string]any)["id"])
	require.Equal(t, rrMember, body["receiver"].(map[string]any)["id"])
	require.Equal(t, feedbackStrengths+" @all", body["strengths"])
	require.Equal(t, "예시가 하나 더 있으면 좋겠어요", body["suggestions"])
	require.Equal(t, "none", body["publish"])
	require.Nil(t, body["recognition_post_id"])

	dms := env.postsTo(rrMember)
	require.Len(t, dms, 1)
	require.Contains(t, dms[0].Message, "@junho 님이 피드백을 보냈어요: 출시 발표 어땠나요")
	require.Contains(t, dms[0].Message, "> "+feedbackStrengths+" @\u200ball")
	require.Contains(t, dms[0].Message, "> 예시가 하나 더 있으면 좋겠어요")

	env.answer(t, id, sdSora, feedbackStrengths, "")
	dms = env.postsTo(rrMember)
	require.Len(t, dms, 2)
	require.Contains(t, dms[1].Message, "@sora 님이 피드백을 보냈어요")
	require.NotContains(t, dms[1].Message, "더 좋아질 점", "no suggestions, no suggestions line")
}

func TestAnswerFeedbackChecksTheAnswer(t *testing.T) {
	env := newFeedbackEnv(t)
	id := env.request(t)["id"].(string)

	for name, c := range map[string]struct {
		strengths, suggestions, id, field string
	}{
		"short strengths":  {"아홉 글자예요요요", "", "rr.feedback.strengths_length", "strengths"},
		"blank strengths":  {"          ", "", "rr.feedback.strengths_length", "strengths"},
		"long strengths":   {strings.Repeat("가", 1001), "", "rr.feedback.strengths_length", "strengths"},
		"long suggestions": {feedbackStrengths, strings.Repeat("가", 1001), "rr.feedback.suggestions_length", "suggestions"},
	} {
		t.Run(name, func(t *testing.T) {
			rec := env.do(http.MethodPost, feedbackAnswerPath(id), sdJunho, map[string]any{"strengths": c.strengths, "suggestions": c.suggestions})
			requireRecognitionError(t, rec, http.StatusBadRequest, c.id, c.field)
		})
	}
	requireRecognitionError(t, env.do(http.MethodPost, feedbackAnswerPath(id), sdJunho, "x"), http.StatusBadRequest, "rr.request.invalid", "")
	requireRecognitionError(t, env.do(http.MethodPost, feedbackAnswerPath(id), rrAdmin, map[string]any{"strengths": feedbackStrengths}), http.StatusNotFound, "rr.feedback.not_found", "")
	requireRecognitionError(t, env.do(http.MethodPost, feedbackAnswerPath(id), sdGuest, map[string]any{"strengths": feedbackStrengths}), http.StatusForbidden, "rr.forbidden", "")

	env.answer(t, id, sdJunho, strings.Repeat("가", 1000), strings.Repeat("나", 1000))
	requireRecognitionError(t, env.do(http.MethodPost, feedbackAnswerPath(id), sdJunho, map[string]any{"strengths": feedbackStrengths}), http.StatusConflict, "rr.feedback.answered", "")
	require.Len(t, env.postsTo(rrMember), 1)
}

func TestAnswerFeedbackOnlyBeforeTheDueAndToAMember(t *testing.T) {
	env := newFeedbackEnv(t)
	id := env.request(t)["id"].(string)

	env.at("2027-01-08", 23)
	env.answer(t, id, sdJunho, feedbackStrengths, "")
	env.at("2027-01-09", 0)
	requireRecognitionError(t, env.do(http.MethodPost, feedbackAnswerPath(id), sdSora, map[string]any{"strengths": feedbackStrengths}), http.StatusConflict, "rr.feedback.closed", "")

	other := newFeedbackEnv(t)
	id = other.request(t)["id"].(string)
	other.leave(rrMember)
	requireRecognitionError(t, other.do(http.MethodPost, feedbackAnswerPath(id), sdSora, map[string]any{"strengths": feedbackStrengths}), http.StatusConflict, "rr.feedback.closed", "")
	require.Empty(t, other.postsTo(rrMember))
}
