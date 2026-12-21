package main

import (
	"testing"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/stretchr/testify/require"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// The daily feedback job: the due day's reminder and the next day's close
// (specs/025-peer-feedback/research.md R5, R6, contracts/messages.md).

func (e *feedbackEnv) runFeedback(t *testing.T) {
	t.Helper()
	require.NoError(t, e.p.runFeedback(rrTeam))
}

// reminders returns the bot's reminder DMs to userID.
func (e *feedbackEnv) reminders(userID string) []*model.Post {
	out := []*model.Post{}
	for _, post := range e.postsTo(userID) {
		if post.GetProp("rr_feedback_kind") == feedbackKindReminder {
			out = append(out, post)
		}
	}
	return out
}

func TestFeedbackJobIsScheduled(t *testing.T) {
	for _, job := range notificationJobs {
		if job.Kind == feedbackKind {
			require.Equal(t, Daily{Hour: 9}, job.Schedule)
			return
		}
	}
	t.Fatal("the feedback job is not registered")
}

func TestFeedbackJobRemindsOnTheDueDayOnce(t *testing.T) {
	env := newFeedbackEnv(t)
	id := env.request(t)["id"].(string)
	env.answer(t, id, sdSora, feedbackStrengths, "")

	env.at("2027-01-07", 9)
	env.runFeedback(t)
	require.Empty(t, env.reminders(sdJunho), "not yet the due day")

	env.at("2027-01-08", 9)
	env.runFeedback(t)
	env.runFeedback(t)
	got := env.reminders(sdJunho)
	require.Len(t, got, 1, "reminded once")
	require.Equal(t, feedbackRequestPostType, got[0].Type)
	require.Equal(t, id, got[0].GetProp("rr_feedback_request_id"))
	require.Equal(t, rrTeam, got[0].GetProp("rr_feedback_team_id"))
	require.Equal(t, "오늘이 @member 님 피드백 요청(출시 발표 어땠나요)의 마감일이에요.", got[0].Message)
	require.Empty(t, env.reminders(sdSora), "answered")
	require.Empty(t, env.reminders(rrMember))

	saved, err := env.mem.FeedbackRequest(id)
	require.NoError(t, err)
	require.Equal(t, sqlstore.FeedbackOpen, saved.Status, "answers are taken until the day ends")
}

func TestFeedbackJobSkipsPeopleWhoLeftAndRequestsMadeToday(t *testing.T) {
	env := newFeedbackEnv(t)
	env.request(t)
	env.leave(sdJunho)
	env.at("2027-01-08", 9)
	today := env.now.UnixMilli()
	require.NoError(t, env.mem.CreateFeedbackRequest(sqlstore.FeedbackRequest{
		ID: "made-today", TeamID: rrTeam, RequesterID: sdJunho, Topic: "오늘", DueOn: "2027-01-08",
		DueUntil: today + 1000, CreatedAt: today - 1000, UserIDs: []string{sdSora},
	}, 10))

	env.runFeedback(t)
	require.Empty(t, env.reminders(sdJunho), "left the team")
	got := env.reminders(sdSora)
	require.Len(t, got, 1, "only the request made before today")
	require.Equal(t, "Today is the due date of @member's feedback request: 출시 발표 어땠나요.", got[0].Message)
}

func TestFeedbackJobClosesTheNextDayAndTellsTheRequester(t *testing.T) {
	env := newFeedbackEnv(t)
	id := env.request(t)["id"].(string)
	env.answer(t, id, sdJunho, feedbackStrengths, "")
	before := len(env.postsTo(rrMember))

	env.at("2027-01-09", 9)
	env.runFeedback(t)
	env.runFeedback(t)
	saved, err := env.mem.FeedbackRequest(id)
	require.NoError(t, err)
	require.Equal(t, sqlstore.FeedbackClosed, saved.Status)
	require.Empty(t, env.reminders(sdSora), "the due day passed while nothing ran")
	got := env.postsTo(rrMember)[before:]
	require.Len(t, got, 1, "told once")
	require.Equal(t, "피드백 요청(출시 발표 어땠나요)이 닫혔어요. 2명 중 1명이 응답했어요.", got[0].Message)
	require.Equal(t, "Your feedback request (발표) is closed. 1 of 2 people answered.",
		env.p.i18n.For("en")("badges.server.rr.feedback.dm.closed", "발표", 2, 1))
}

func TestFeedbackJobClosesWithoutTellingARequesterWhoLeft(t *testing.T) {
	env := newFeedbackEnv(t)
	id := env.request(t)["id"].(string)
	before := len(env.postsTo(rrMember))
	env.leave(rrMember)

	env.at("2027-01-09", 9)
	env.runFeedback(t)
	saved, err := env.mem.FeedbackRequest(id)
	require.NoError(t, err)
	require.Equal(t, sqlstore.FeedbackClosed, saved.Status)
	require.Len(t, env.postsTo(rrMember), before)
}

func TestFeedbackJobDoesNotRemindForAGoneRequester(t *testing.T) {
	env := newFeedbackEnv(t)
	env.request(t)
	env.leave(rrMember)

	env.at("2027-01-08", 9)
	env.runFeedback(t)
	require.Empty(t, env.reminders(sdJunho))
	require.Empty(t, env.reminders(sdSora))
}
