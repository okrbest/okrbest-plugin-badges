package main

import (
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// Giving feedback first (specs/025-peer-feedback/contracts/api.md POST /feedback, FR-007, FR-008).

func feedbackGivePath() string { return "/feedback?team_id=" + rrTeam }

func feedbackGiveBody(receiverID, topic, strengths, suggestions string) map[string]any {
	return map[string]any{"receiver_id": receiverID, "topic": topic, "strengths": strengths, "suggestions": suggestions}
}

func TestGiveFeedbackSavesAndTellsTheReceiver(t *testing.T) {
	env := newFeedbackEnv(t)

	rec := env.do(http.MethodPost, feedbackGivePath(), rrMember, feedbackGiveBody(sdJunho, "  @all 발표  ", feedbackStrengths, "예시가 하나 더 있으면 좋겠어요"))
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	body := decodeJSON(t, rec)
	require.Nil(t, body["request_id"])
	require.Equal(t, "@all 발표", body["topic"])
	require.Equal(t, rrMember, body["giver"].(map[string]any)["id"])
	require.Equal(t, sdJunho, body["receiver"].(map[string]any)["id"])
	require.Equal(t, feedbackStrengths, body["strengths"])
	require.Equal(t, "none", body["publish"])

	saved, err := env.mem.GetFeedback(body["id"].(string))
	require.NoError(t, err)
	require.Nil(t, saved.RequestID)
	require.Equal(t, "@all 발표", saved.Topic)

	dm := env.postsTo(sdJunho)
	require.Len(t, dm, 1)
	require.Equal(t, "", dm[0].Type)
	require.Contains(t, dm[0].Message, "@member 님이 피드백을 먼저 보냈어요: @\u200ball 발표")
	require.Contains(t, dm[0].Message, "> "+feedbackStrengths)
	require.Contains(t, dm[0].Message, "> 예시가 하나 더 있으면 좋겠어요")

	junho, _ := env.tab(t, sdJunho)
	require.Len(t, junho["received"], 1)
	mine, _ := env.tab(t, rrMember)
	require.Len(t, mine["sent"], 1)
}

func TestGiveFeedbackWithoutATopic(t *testing.T) {
	env := newFeedbackEnv(t)

	rec := env.do(http.MethodPost, feedbackGivePath(), rrMember, feedbackGiveBody(sdSora, "   ", feedbackStrengths, ""))
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	require.Equal(t, "", decodeJSON(t, rec)["topic"])

	dm := env.postsTo(sdSora)
	require.Len(t, dm, 1)
	require.True(t, strings.HasPrefix(dm[0].Message, "@member gave you feedback.\n"), dm[0].Message)
	require.NotContains(t, dm[0].Message, "%!")
	require.NotContains(t, dm[0].Message, "Suggestions")
}

func TestGiveFeedbackChecksTheReceiverAndTexts(t *testing.T) {
	env := newFeedbackEnv(t)

	for name, c := range map[string]struct {
		body  map[string]any
		id    string
		field string
	}{
		"self":             {feedbackGiveBody(rrMember, "", feedbackStrengths, ""), "rr.feedback.receiver_invalid", "receiver_id"},
		"no one":           {feedbackGiveBody("", "", feedbackStrengths, ""), "rr.feedback.receiver_invalid", "receiver_id"},
		"guest":            {feedbackGiveBody(sdGuest, "", feedbackStrengths, ""), "rr.feedback.receiver_invalid", "receiver_id"},
		"bot":              {feedbackGiveBody(sdBot, "", feedbackStrengths, ""), "rr.feedback.receiver_invalid", "receiver_id"},
		"deactivated":      {feedbackGiveBody(sdInactive, "", feedbackStrengths, ""), "rr.feedback.receiver_invalid", "receiver_id"},
		"outsider":         {feedbackGiveBody(rrOutsider, "", feedbackStrengths, ""), "rr.feedback.receiver_invalid", "receiver_id"},
		"left the team":    {feedbackGiveBody(rrLeftMember, "", feedbackStrengths, ""), "rr.feedback.receiver_invalid", "receiver_id"},
		"long topic":       {feedbackGiveBody(sdJunho, strings.Repeat("가", 101), feedbackStrengths, ""), "rr.feedback.topic_length", "topic"},
		"short strengths":  {feedbackGiveBody(sdJunho, "", "좋았어요", ""), "rr.feedback.strengths_length", "strengths"},
		"long suggestions": {feedbackGiveBody(sdJunho, "", feedbackStrengths, strings.Repeat("가", 1001)), "rr.feedback.suggestions_length", "suggestions"},
	} {
		t.Run(name, func(t *testing.T) {
			requireRecognitionError(t, env.do(http.MethodPost, feedbackGivePath(), rrMember, c.body), http.StatusBadRequest, c.id, c.field)
		})
	}
	requireRecognitionError(t, env.do(http.MethodPost, feedbackGivePath(), sdGuest, feedbackGiveBody(sdJunho, "", feedbackStrengths, "")), http.StatusForbidden, "rr.forbidden", "")
	require.Empty(t, env.mem.feedback.feedback)
	require.Empty(t, env.postsTo(sdJunho))
}
