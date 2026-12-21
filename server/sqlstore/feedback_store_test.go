package sqlstore

import (
	"sync"
	"testing"
	"time"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Tests for peer feedback (specs/025-peer-feedback/data-model.md).

func TestFeedbackMigrationRoundTrip(t *testing.T) {
	s := newTestStore(t)
	down, err := Assets.ReadFile("migrations/000018_feedback.down.sql")
	require.NoError(t, err)
	up, err := Assets.ReadFile("migrations/000018_feedback.up.sql")
	require.NoError(t, err)
	tables := func() (n int) {
		require.NoError(t, s.db.Get(&n, `SELECT count(*) FROM information_schema.tables
			WHERE table_schema = current_schema() AND table_name IN ('rr_feedback_requests', 'rr_feedback_asks', 'rr_feedback')`))
		return n
	}
	require.Equal(t, 3, tables())
	_, err = s.db.Exec(string(up))
	require.NoError(t, err, "up can run twice")
	_, err = s.db.Exec(string(down))
	require.NoError(t, err)
	require.Equal(t, 0, tables())
	_, err = s.db.Exec(string(up))
	require.NoError(t, err)
	require.Equal(t, 3, tables())
}

func TestFeedbackTableRules(t *testing.T) {
	s := newTestStore(t)
	request := func(id, status string) error {
		_, err := s.db.Exec(`INSERT INTO rr_feedback_requests (id, team_id, requester_id, topic, due_on, due_until, status, created_at)
			VALUES ($1, 't1', 'a', '발표', '2027-01-08', 9, $2, 1)`, id, status)
		return err
	}
	require.NoError(t, request("q1", "open"))
	require.NoError(t, request("q2", "closed"))
	require.Error(t, request("q3", "done"))
	var status string
	_, err := s.db.Exec(`INSERT INTO rr_feedback_requests (id, team_id, requester_id, topic, due_on, due_until, created_at)
		VALUES ('q4', 't1', 'a', '발표', '2027-01-08', 9, 1)`)
	require.NoError(t, err)
	require.NoError(t, s.db.Get(&status, `SELECT status FROM rr_feedback_requests WHERE id = 'q4'`))
	require.Equal(t, "open", status)

	ask := func(request, user string) error {
		_, err := s.db.Exec(`INSERT INTO rr_feedback_asks (request_id, user_id) VALUES ($1, $2)`, request, user)
		return err
	}
	require.NoError(t, ask("q1", "b"))
	require.Error(t, ask("q1", "b"), "asked once")

	feedback := func(id string, request any, giver, receiver string, publish any) error {
		_, err := s.db.Exec(`INSERT INTO rr_feedback (id, team_id, request_id, giver_id, receiver_id, strengths, publish_state, created_at)
			VALUES ($1, 't1', $2, $3, $4, '좋았어요 정말로요', $5, 1)`, id, request, giver, receiver, publish)
		return err
	}
	require.NoError(t, feedback("f1", "q1", "b", "a", nil))
	require.Error(t, feedback("f2", "q1", "b", "a", nil), "one answer each")
	require.NoError(t, feedback("f3", nil, "b", "a", "asked"), "giving first more than once")
	require.NoError(t, feedback("f4", nil, "b", "a", "published"))
	require.Error(t, feedback("f5", nil, "a", "a", nil), "oneself")
	require.Error(t, feedback("f6", nil, "b", "a", "shown"))
	var suggestions string
	require.NoError(t, s.db.Get(&suggestions, `SELECT suggestions FROM rr_feedback WHERE id = 'f1'`))
	require.Equal(t, "", suggestions)
}

// feedbackRequest saves a request of a to the users, open for the given time from now.
func feedbackRequest(t *testing.T, s *SQLStore, requester string, open time.Duration, users ...string) *FeedbackRequest {
	t.Helper()
	r := FeedbackRequest{
		ID: model.NewId(), TeamID: "t1", RequesterID: requester, Topic: "발표 어땠나요", DueOn: "2027-01-08",
		DueUntil: time.Now().Add(open).UnixMilli(), CreatedAt: time.Now().UnixMilli(), UserIDs: users,
	}
	require.NoError(t, s.CreateFeedbackRequest(r, FeedbackMaxOpen))
	return &r
}

func answer(s *SQLStore, requestID, giver string) (*Feedback, error) {
	f := Feedback{ID: model.NewId(), TeamID: "t1", RequestID: &requestID, GiverID: giver,
		Strengths: "설명이 아주 또렷했어요", Suggestions: "", CreatedAt: time.Now().UnixMilli()}
	return &f, s.AnswerFeedback(f)
}

func TestCreateFeedbackRequest(t *testing.T) {
	s := newTestStore(t)
	src := "post1"
	r := FeedbackRequest{ID: model.NewId(), TeamID: "t1", RequesterID: "a", Topic: "발표", SourcePostID: &src,
		DueOn: "2027-01-08", DueUntil: 99, CreatedAt: 5, UserIDs: []string{"c", "b"}}
	require.NoError(t, s.CreateFeedbackRequest(r, FeedbackMaxOpen))
	got, err := s.FeedbackRequest(r.ID)
	require.NoError(t, err)
	require.Equal(t, "발표", got.Topic)
	require.Equal(t, "2027-01-08", got.DueOn)
	require.Equal(t, FeedbackOpen, got.Status)
	require.Equal(t, &src, got.SourcePostID)
	require.Equal(t, []string{"b", "c"}, got.UserIDs)
	_, err = s.FeedbackRequest("nope")
	require.ErrorIs(t, err, ErrFeedbackNotFound)
}

func TestFeedbackRequestsOpenAtMostTen(t *testing.T) {
	s := newTestStore(t)
	for i := 0; i < FeedbackMaxOpen-1; i++ {
		feedbackRequest(t, s, "a", time.Hour, "b")
	}
	// One past its due does not count.
	feedbackRequest(t, s, "a", -time.Hour, "b")
	var wg sync.WaitGroup
	errs := make([]error, 6)
	for i := range errs {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			errs[i] = s.CreateFeedbackRequest(FeedbackRequest{ID: model.NewId(), TeamID: "t1", RequesterID: "a", Topic: "가",
				DueOn: "2027-01-08", DueUntil: time.Now().Add(time.Hour).UnixMilli(), CreatedAt: 1, UserIDs: []string{"b"}}, FeedbackMaxOpen)
		}(i)
	}
	wg.Wait()
	ok := 0
	for _, err := range errs {
		if err == nil {
			ok++
		} else {
			require.ErrorIs(t, err, ErrFeedbackTooManyOpen)
		}
	}
	require.Equal(t, 1, ok, "the tenth is the last")
	feedbackRequest(t, s, "z", time.Hour, "b")
}

func TestAnswerFeedbackOnce(t *testing.T) {
	s := newTestStore(t)
	r := feedbackRequest(t, s, "a", time.Hour, "b", "c")
	f, err := answer(s, r.ID, "b")
	require.NoError(t, err)
	got, err := s.GetFeedback(f.ID)
	require.NoError(t, err)
	require.Equal(t, "a", got.ReceiverID, "an answer goes to the requester")
	require.Equal(t, "발표 어땠나요", got.Topic, "an answer has the request's topic")
	_, err = answer(s, r.ID, "b")
	require.ErrorIs(t, err, ErrFeedbackAnswered)
	_, err = answer(s, r.ID, "d")
	require.ErrorIs(t, err, ErrFeedbackNotFound, "not asked")
	_, err = answer(s, r.ID, "a")
	require.ErrorIs(t, err, ErrFeedbackNotFound, "the requester")
	_, err = answer(s, "nope", "b")
	require.ErrorIs(t, err, ErrFeedbackNotFound)

	var wg sync.WaitGroup
	errs := make([]error, 8)
	for i := range errs {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, errs[i] = answer(s, r.ID, "c")
		}(i)
	}
	wg.Wait()
	require.Equal(t, 1, rowCount(t, s, `SELECT count(*) FROM rr_feedback WHERE request_id = $1 AND giver_id = 'c'`, r.ID))
}

func TestAnswerFeedbackOnlyBeforeTheDue(t *testing.T) {
	s := newTestStore(t)
	late := feedbackRequest(t, s, "a", -time.Millisecond, "b")
	_, err := answer(s, late.ID, "b")
	require.ErrorIs(t, err, ErrFeedbackClosed)
	closed := feedbackRequest(t, s, "a", time.Hour, "b")
	_, err = s.db.Exec(`UPDATE rr_feedback_requests SET status = 'closed' WHERE id = $1`, closed.ID)
	require.NoError(t, err)
	_, err = answer(s, closed.ID, "b")
	require.ErrorIs(t, err, ErrFeedbackClosed)
}

func TestGiveFeedback(t *testing.T) {
	s := newTestStore(t)
	f := Feedback{ID: model.NewId(), TeamID: "t1", GiverID: "b", ReceiverID: "a", Topic: "회의 진행",
		Strengths: "시간을 잘 지켰어요", Suggestions: "자료를 먼저 주면 좋겠어요", CreatedAt: 3}
	require.NoError(t, s.GiveFeedback(f))
	got, err := s.GetFeedback(f.ID)
	require.NoError(t, err)
	require.Nil(t, got.RequestID)
	require.Equal(t, "회의 진행", got.Topic)
	require.Equal(t, "자료를 먼저 주면 좋겠어요", got.Suggestions)
	f.ID, f.Topic = model.NewId(), ""
	require.NoError(t, s.GiveFeedback(f), "giving first again")
	got, err = s.GetFeedback(f.ID)
	require.NoError(t, err)
	require.Equal(t, "", got.Topic)
	_, err = s.GetFeedback("nope")
	require.ErrorIs(t, err, ErrFeedbackNotFound)
}

func TestFeedbackLists(t *testing.T) {
	s := newTestStore(t)
	mine := feedbackRequest(t, s, "a", time.Hour, "b", "c")
	theirs := feedbackRequest(t, s, "d", time.Hour, "a")
	answered := feedbackRequest(t, s, "e", time.Hour, "a")
	feedbackRequest(t, s, "f", -time.Hour, "a")
	other := FeedbackRequest{ID: model.NewId(), TeamID: "t2", RequesterID: "g", Topic: "가", DueOn: "2027-01-08",
		DueUntil: time.Now().Add(time.Hour).UnixMilli(), CreatedAt: 1, UserIDs: []string{"a"}}
	require.NoError(t, s.CreateFeedbackRequest(other, FeedbackMaxOpen))
	_, err := answer(s, answered.ID, "a")
	require.NoError(t, err)
	_, err = answer(s, mine.ID, "b")
	require.NoError(t, err)
	require.NoError(t, s.GiveFeedback(Feedback{ID: model.NewId(), TeamID: "t1", GiverID: "c", ReceiverID: "a",
		Strengths: "먼저 드리는 피드백이에요", CreatedAt: time.Now().UnixMilli() + 10}))

	toAnswer, err := s.FeedbackToAnswer("t1", "a")
	require.NoError(t, err)
	require.Len(t, toAnswer, 1, "not answered, not late, not another team's")
	require.Equal(t, theirs.ID, toAnswer[0].ID)
	require.Empty(t, toAnswer[0].UserIDs, "the others asked are not shown")

	requests, err := s.FeedbackRequestsBy("t1", "a", 20)
	require.NoError(t, err)
	require.Len(t, requests, 1)
	asks, err := s.FeedbackAsks([]string{mine.ID})
	require.NoError(t, err)
	require.Equal(t, []FeedbackAsk{{RequestID: mine.ID, UserID: "b", Answered: true}, {RequestID: mine.ID, UserID: "c"}}, asks)

	received, err := s.FeedbackReceived("t1", "a", 50)
	require.NoError(t, err)
	require.Len(t, received, 2, "the answer and the one given first")
	require.Equal(t, "c", received[0].GiverID, "the newest first")
	require.Equal(t, "b", received[1].GiverID)
	require.Equal(t, "발표 어땠나요", received[1].Topic)
	received, err = s.FeedbackReceived("t1", "a", 1)
	require.NoError(t, err)
	require.Len(t, received, 1)

	sent, err := s.FeedbackSent("t1", "a", 20)
	require.NoError(t, err)
	require.Len(t, sent, 1)
	require.Equal(t, "e", sent[0].ReceiverID)
}

func TestClaimFeedbackReminders(t *testing.T) {
	s := newTestStore(t)
	mk := func(team, dueOn string, createdAt int64, users ...string) string {
		r := FeedbackRequest{ID: model.NewId(), TeamID: team, RequesterID: "a", Topic: "발표", DueOn: dueOn,
			DueUntil: time.Now().Add(time.Hour).UnixMilli(), CreatedAt: createdAt, UserIDs: users}
		require.NoError(t, s.CreateFeedbackRequest(r, FeedbackMaxOpen))
		return r.ID
	}
	due := mk("t1", "2027-01-08", 100, "b", "c")
	mk("t1", "2027-01-08", 500, "b") // made on the due day itself
	mk("t1", "2027-01-09", 100, "b") // due another day
	mk("t2", "2027-01-08", 100, "b") // another team
	closed := mk("t1", "2027-01-08", 100, "b")
	_, err := s.db.Exec(`UPDATE rr_feedback_requests SET status = 'closed' WHERE id = $1`, closed)
	require.NoError(t, err)

	got, err := s.ClaimFeedbackReminders("t1", "2027-01-08", 500, 777)
	require.NoError(t, err)
	require.Len(t, got, 1)
	require.Equal(t, due, got[0].ID)
	require.Equal(t, "2027-01-08", got[0].DueOn)
	require.Equal(t, int64(777), *got[0].RemindedAt)

	again, err := s.ClaimFeedbackReminders("t1", "2027-01-08", 500, 888)
	require.NoError(t, err)
	require.Empty(t, again, "a request is reminded of once")
}

func TestClaimFeedbackClosing(t *testing.T) {
	s := newTestStore(t)
	past := feedbackRequest(t, s, "a", -time.Minute, "b", "c")
	feedbackRequest(t, s, "a", time.Hour, "b")
	other := FeedbackRequest{ID: model.NewId(), TeamID: "t2", RequesterID: "a", Topic: "발표", DueOn: "2027-01-08",
		DueUntil: time.Now().Add(-time.Minute).UnixMilli(), CreatedAt: 1, UserIDs: []string{"b"}}
	require.NoError(t, s.CreateFeedbackRequest(other, FeedbackMaxOpen))

	var wg sync.WaitGroup
	claims := make([][]*FeedbackRequest, 6)
	for i := range claims {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			var err error
			claims[i], err = s.ClaimFeedbackClosing("t1", 999)
			assert.NoError(t, err)
		}(i)
	}
	wg.Wait()
	var won []*FeedbackRequest
	for _, c := range claims {
		won = append(won, c...)
	}
	require.Len(t, won, 1, "a request closes once")
	require.Equal(t, past.ID, won[0].ID)
	require.Equal(t, FeedbackClosed, won[0].Status)
	require.Equal(t, int64(999), *won[0].ClosedAt)

	saved, err := s.FeedbackRequest(past.ID)
	require.NoError(t, err)
	require.Equal(t, FeedbackClosed, saved.Status)
	_, err = answer(s, past.ID, "b")
	require.ErrorIs(t, err, ErrFeedbackClosed)
}

func givenFeedback(t *testing.T, s *SQLStore) *Feedback {
	t.Helper()
	f := Feedback{ID: model.NewId(), TeamID: "t1", GiverID: "b", ReceiverID: "a", Strengths: "시간을 잘 지켰어요", CreatedAt: 3}
	require.NoError(t, s.GiveFeedback(f))
	return &f
}

func TestFeedbackPublishAskAndDecline(t *testing.T) {
	s := newTestStore(t)
	f := givenFeedback(t, s)

	ok, err := s.DecideFeedbackPublish(f.ID, false, 5)
	require.NoError(t, err)
	require.False(t, ok, "not asked yet")
	ok, err = s.AskFeedbackPublish(f.ID, 4)
	require.NoError(t, err)
	require.True(t, ok)
	ok, err = s.AskFeedbackPublish(f.ID, 4)
	require.NoError(t, err)
	require.False(t, ok, "asked once")

	ok, err = s.DecideFeedbackPublish(f.ID, false, 5)
	require.NoError(t, err)
	require.True(t, ok)
	got, err := s.GetFeedback(f.ID)
	require.NoError(t, err)
	require.Equal(t, FeedbackPublishDeclined, *got.PublishState)
	require.Equal(t, int64(4), *got.PublishAskedAt)
	require.Equal(t, int64(5), *got.PublishDecidedAt)

	for _, agree := range []bool{true, false} {
		ok, err = s.DecideFeedbackPublish(f.ID, agree, 6)
		require.NoError(t, err)
		require.False(t, ok, "decided once")
	}
	ok, err = s.AskFeedbackPublish(f.ID, 7)
	require.NoError(t, err)
	require.False(t, ok, "not asked again after a no")
}

func TestFeedbackPublishAgreesOnceAndLinksTheRecognition(t *testing.T) {
	s := newTestStore(t)
	f := givenFeedback(t, s)
	_, err := s.AskFeedbackPublish(f.ID, 4)
	require.NoError(t, err)

	var wg sync.WaitGroup
	won := make([]bool, 6)
	for i := range won {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			var err error
			won[i], err = s.DecideFeedbackPublish(f.ID, true, 5)
			assert.NoError(t, err)
		}(i)
	}
	wg.Wait()
	n := 0
	for _, w := range won {
		if w {
			n++
		}
	}
	require.Equal(t, 1, n, "one agreement makes a recognition")

	rid := model.NewId()
	_, err = s.db.Exec(`INSERT INTO rr_recognitions (id, team_id, sender_id, message, visibility, post_id, created_at)
		VALUES ($1, 't1', 'b', 'thanks', 'public', 'post1', 5)`, rid)
	require.NoError(t, err)
	require.NoError(t, s.SetFeedbackRecognition(f.ID, rid))
	got, err := s.GetFeedback(f.ID)
	require.NoError(t, err)
	require.Equal(t, FeedbackPublishPublished, *got.PublishState)
	require.Equal(t, rid, *got.RecognitionID)
	require.Equal(t, "post1", *got.RecognitionPostID)
	require.False(t, got.RecognitionGone)
	require.NoError(t, s.RevertFeedbackPublish(f.ID), "a linked recognition is not undone")
	got, err = s.GetFeedback(f.ID)
	require.NoError(t, err)
	require.Equal(t, FeedbackPublishPublished, *got.PublishState)

	_, err = s.db.Exec(`UPDATE rr_recognitions SET post_missing_at = 7 WHERE id = $1`, rid)
	require.NoError(t, err)
	got, err = s.GetFeedback(f.ID)
	require.NoError(t, err)
	require.True(t, got.RecognitionGone, "a card deleted after the edit window shows as withdrawn")

	_, err = s.db.Exec(`DELETE FROM rr_recognitions WHERE id = $1`, rid)
	require.NoError(t, err)
	got, err = s.GetFeedback(f.ID)
	require.NoError(t, err)
	require.True(t, got.RecognitionGone, "canceled recognition shows as withdrawn")
}

func TestFeedbackPublishRevertsWhenTheRecognitionFails(t *testing.T) {
	s := newTestStore(t)
	f := givenFeedback(t, s)
	_, err := s.AskFeedbackPublish(f.ID, 4)
	require.NoError(t, err)
	ok, err := s.DecideFeedbackPublish(f.ID, true, 5)
	require.NoError(t, err)
	require.True(t, ok)

	require.NoError(t, s.RevertFeedbackPublish(f.ID))
	got, err := s.GetFeedback(f.ID)
	require.NoError(t, err)
	require.Equal(t, FeedbackPublishAsked, *got.PublishState)
	require.Nil(t, got.PublishDecidedAt)
	ok, err = s.DecideFeedbackPublish(f.ID, true, 6)
	require.NoError(t, err)
	require.True(t, ok, "can agree again")
}

func TestWeeklySummaryCountsFeedbackReceived(t *testing.T) {
	s := newTestStore(t)
	const from, to = int64(1000), int64(2000)
	give := func(team, receiver string, at int64) {
		require.NoError(t, s.GiveFeedback(Feedback{ID: model.NewId(), TeamID: team, GiverID: "g", ReceiverID: receiver, Strengths: "시간을 잘 지켰어요", CreatedAt: at}))
	}
	putRecognition(t, s, "team1", "s1", RecognitionPublic, 1500, []string{"u1"}, nil, "m")
	give("team1", "u1", 1500)
	give("team1", "u9", from)
	give("team1", "u9", 1999)
	give("team1", "u8", to)
	give("team1", "u7", from-1)
	give("team2", "u6", 1500)

	got, err := s.WeeklySummaryRecipients("team1", from, to)
	require.NoError(t, err)
	require.Equal(t, []string{"u1"}, got, "feedback stays out of the recognition recipients the leader nudge reads")
	receivers, err := s.WeeklyFeedbackReceivers("team1", from, to)
	require.NoError(t, err)
	require.Equal(t, []string{"u1", "u9"}, receivers, "feedback alone brings a summary, once each")

	only, err := s.WeeklySummaryFor("team1", "u9", from, to, 5)
	require.NoError(t, err)
	require.Equal(t, 0, only.Count)
	require.Equal(t, 2, only.FeedbackCount)
	both, err := s.WeeklySummaryFor("team1", "u1", from, to, 5)
	require.NoError(t, err)
	require.Equal(t, 1, both.Count)
	require.Equal(t, 1, both.FeedbackCount)
}

func TestFeedbackPublishUnaskOnlyFromAsked(t *testing.T) {
	s := newTestStore(t)
	f := givenFeedback(t, s)
	require.NoError(t, s.UnaskFeedbackPublish(f.ID), "nothing asked: no change")
	_, err := s.AskFeedbackPublish(f.ID, 4)
	require.NoError(t, err)

	require.NoError(t, s.UnaskFeedbackPublish(f.ID))
	got, err := s.GetFeedback(f.ID)
	require.NoError(t, err)
	require.Nil(t, got.PublishState)
	require.Nil(t, got.PublishAskedAt)

	_, err = s.AskFeedbackPublish(f.ID, 5)
	require.NoError(t, err)
	ok, err := s.DecideFeedbackPublish(f.ID, false, 6)
	require.NoError(t, err)
	require.True(t, ok)
	require.NoError(t, s.UnaskFeedbackPublish(f.ID))
	got, err = s.GetFeedback(f.ID)
	require.NoError(t, err)
	require.Equal(t, FeedbackPublishDeclined, *got.PublishState, "a decision is not undone")
}
