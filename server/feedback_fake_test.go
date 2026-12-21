package main

import (
	"slices"
	"sort"
	"sync"
	"testing"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/stretchr/testify/require"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// memFeedback keeps peer feedback in memory with the semantics of the SQL store
// (specs/025-peer-feedback). Its clock is notificationNow, as the database's would be.
type memFeedback struct {
	mu       sync.Mutex
	requests []*sqlstore.FeedbackRequest
	// feedback is in the order it was given.
	feedback []*sqlstore.Feedback
	// gone are recognitions made public and then canceled.
	gone map[string]bool
	// recognition, when set, reads a recognition's post as the store would: ok is false when the
	// recognition is gone. Without it, every recognition not in gone has a made-up post.
	recognition func(id string) (postID *string, ok bool)
}

var _ FeedbackStore = (*memRecognitionStore)(nil)

func TestMemFeedbackAnswersLikeTheStore(t *testing.T) {
	m := &memRecognitionStore{}
	now := notificationNow().UnixMilli()
	r := sqlstore.FeedbackRequest{ID: "q1", TeamID: "t", RequesterID: "a", Topic: "가", DueOn: "2027-01-08",
		DueUntil: now + 1000, UserIDs: []string{"b"}}
	require.NoError(t, m.CreateFeedbackRequest(r, 1))
	require.ErrorIs(t, m.CreateFeedbackRequest(sqlstore.FeedbackRequest{ID: "q2", TeamID: "t", RequesterID: "a", DueUntil: now + 1000}, 1),
		sqlstore.ErrFeedbackTooManyOpen)
	id := "q1"
	require.ErrorIs(t, m.AnswerFeedback(sqlstore.Feedback{ID: "f0", RequestID: &id, GiverID: "c"}), sqlstore.ErrFeedbackNotFound)
	require.NoError(t, m.AnswerFeedback(sqlstore.Feedback{ID: "f1", RequestID: &id, GiverID: "b", Strengths: "좋았어요"}))
	require.ErrorIs(t, m.AnswerFeedback(sqlstore.Feedback{ID: "f2", RequestID: &id, GiverID: "b"}), sqlstore.ErrFeedbackAnswered)
	got, err := m.GetFeedback("f1")
	require.NoError(t, err)
	require.Equal(t, "a", got.ReceiverID)
	require.Equal(t, "가", got.Topic)
}

func TestMemFeedbackClaimsLikeTheStore(t *testing.T) {
	m := &memRecognitionStore{}
	now := notificationNow().UnixMilli()
	for _, r := range []sqlstore.FeedbackRequest{
		{ID: "due", TeamID: "t", RequesterID: "a", DueOn: "2027-01-01", DueUntil: now + 1000, CreatedAt: now - 2000},
		{ID: "new", TeamID: "t", RequesterID: "b", DueOn: "2027-01-01", DueUntil: now + 1000, CreatedAt: now},
		{ID: "past", TeamID: "t", RequesterID: "c", DueOn: "2026-12-31", DueUntil: now, CreatedAt: now - 9000},
	} {
		require.NoError(t, m.CreateFeedbackRequest(r, 10))
	}
	got, err := m.ClaimFeedbackReminders("t", "2027-01-01", now-1000, now)
	require.NoError(t, err)
	require.Len(t, got, 1)
	require.Equal(t, "due", got[0].ID)
	again, err := m.ClaimFeedbackReminders("t", "2027-01-01", now-1000, now)
	require.NoError(t, err)
	require.Empty(t, again)

	closed, err := m.ClaimFeedbackClosing("t", now)
	require.NoError(t, err)
	require.Len(t, closed, 1)
	require.Equal(t, "past", closed[0].ID)
	require.Equal(t, sqlstore.FeedbackClosed, closed[0].Status)
	none, err := m.ClaimFeedbackClosing("t", now)
	require.NoError(t, err)
	require.Empty(t, none)
}

func TestMemFeedbackPublishesLikeTheStore(t *testing.T) {
	m := &memRecognitionStore{}
	require.NoError(t, m.GiveFeedback(sqlstore.Feedback{ID: "f1", TeamID: "t", GiverID: "b", ReceiverID: "a", Strengths: "좋았어요"}))
	decide := func(agree bool) bool {
		ok, err := m.DecideFeedbackPublish("f1", agree, 5)
		require.NoError(t, err)
		return ok
	}
	require.False(t, decide(true), "not asked")
	ok, err := m.AskFeedbackPublish("f1", 4)
	require.NoError(t, err)
	require.True(t, ok)
	ok, err = m.AskFeedbackPublish("f1", 4)
	require.NoError(t, err)
	require.False(t, ok)
	require.True(t, decide(true))
	require.False(t, decide(true))
	require.NoError(t, m.RevertFeedbackPublish("f1"))
	got, err := m.GetFeedback("f1")
	require.NoError(t, err)
	require.Equal(t, sqlstore.FeedbackPublishAsked, *got.PublishState)
	require.True(t, decide(true))
	require.NoError(t, m.SetFeedbackRecognition("f1", "r1"))
	require.NoError(t, m.RevertFeedbackPublish("f1"))
	got, err = m.GetFeedback("f1")
	require.NoError(t, err)
	require.Equal(t, sqlstore.FeedbackPublishPublished, *got.PublishState)
	require.Equal(t, "r1", *got.RecognitionID)
}

func cloneFeedbackRequest(r *sqlstore.FeedbackRequest) *sqlstore.FeedbackRequest {
	c := *r
	c.UserIDs = append([]string{}, r.UserIDs...)
	sort.Strings(c.UserIDs)
	return &c
}

func (m *memFeedback) request(id string) *sqlstore.FeedbackRequest {
	for _, r := range m.requests {
		if r.ID == id {
			return r
		}
	}
	return nil
}

func (m *memFeedback) answered(requestID, userID string) bool {
	for _, f := range m.feedback {
		if f.RequestID != nil && *f.RequestID == requestID && f.GiverID == userID {
			return true
		}
	}
	return false
}

// shown is the feedback as the store reads it: the request's topic and the recognition's state.
func (m *memFeedback) shown(f *sqlstore.Feedback) *sqlstore.Feedback {
	c := *f
	if f.RequestID != nil {
		if r := m.request(*f.RequestID); r != nil {
			c.Topic = r.Topic
		}
	}
	if f.RecognitionID != nil && m.recognition != nil {
		if post, ok := m.recognition(*f.RecognitionID); ok {
			c.RecognitionPostID = post
		} else {
			c.RecognitionGone = true
		}
	} else if f.RecognitionID != nil {
		if m.gone[*f.RecognitionID] {
			c.RecognitionGone = true
		} else {
			post := "post-" + *f.RecognitionID
			c.RecognitionPostID = &post
		}
	}
	return &c
}

func (m *memRecognitionStore) CreateFeedbackRequest(r sqlstore.FeedbackRequest, maxOpen int) error {
	m.feedback.mu.Lock()
	defer m.feedback.mu.Unlock()
	now := notificationNow().UnixMilli()
	open := 0
	for _, q := range m.feedback.requests {
		if q.TeamID == r.TeamID && q.RequesterID == r.RequesterID && q.Status == sqlstore.FeedbackOpen && q.DueUntil > now {
			open++
		}
	}
	if open >= maxOpen {
		return sqlstore.ErrFeedbackTooManyOpen
	}
	c := cloneFeedbackRequest(&r)
	c.Status = sqlstore.FeedbackOpen
	m.feedback.requests = append(m.feedback.requests, c)
	return nil
}

func (m *memRecognitionStore) FeedbackRequest(id string) (*sqlstore.FeedbackRequest, error) {
	m.feedback.mu.Lock()
	defer m.feedback.mu.Unlock()
	if r := m.feedback.request(id); r != nil {
		return cloneFeedbackRequest(r), nil
	}
	return nil, sqlstore.ErrFeedbackNotFound
}

func (m *memRecognitionStore) FeedbackAsks(requestIDs []string) ([]sqlstore.FeedbackAsk, error) {
	m.feedback.mu.Lock()
	defer m.feedback.mu.Unlock()
	ids := append([]string{}, requestIDs...)
	sort.Strings(ids)
	out := []sqlstore.FeedbackAsk{}
	for _, id := range ids {
		if r := m.feedback.request(id); r != nil {
			for _, u := range cloneFeedbackRequest(r).UserIDs {
				out = append(out, sqlstore.FeedbackAsk{RequestID: id, UserID: u, Answered: m.feedback.answered(id, u)})
			}
		}
	}
	return out, nil
}

func (m *memRecognitionStore) AnswerFeedback(f sqlstore.Feedback) error {
	m.feedback.mu.Lock()
	defer m.feedback.mu.Unlock()
	if f.RequestID == nil {
		return sqlstore.ErrFeedbackNotFound
	}
	r := m.feedback.request(*f.RequestID)
	if r == nil || !slices.Contains(r.UserIDs, f.GiverID) {
		return sqlstore.ErrFeedbackNotFound
	}
	if r.Status != sqlstore.FeedbackOpen || notificationNow().UnixMilli() >= r.DueUntil {
		return sqlstore.ErrFeedbackClosed
	}
	if m.feedback.answered(r.ID, f.GiverID) {
		return sqlstore.ErrFeedbackAnswered
	}
	c := f
	c.ReceiverID, c.Topic, c.TeamID = r.RequesterID, "", r.TeamID
	m.feedback.feedback = append(m.feedback.feedback, &c)
	return nil
}

func (m *memRecognitionStore) GiveFeedback(f sqlstore.Feedback) error {
	m.feedback.mu.Lock()
	defer m.feedback.mu.Unlock()
	c := f
	c.RequestID = nil
	m.feedback.feedback = append(m.feedback.feedback, &c)
	return nil
}

func (m *memRecognitionStore) GetFeedback(id string) (*sqlstore.Feedback, error) {
	m.feedback.mu.Lock()
	defer m.feedback.mu.Unlock()
	for _, f := range m.feedback.feedback {
		if f.ID == id {
			return m.feedback.shown(f), nil
		}
	}
	return nil, sqlstore.ErrFeedbackNotFound
}

func (m *memRecognitionStore) FeedbackToAnswer(teamID, userID string) ([]*sqlstore.FeedbackRequest, error) {
	m.feedback.mu.Lock()
	defer m.feedback.mu.Unlock()
	now := notificationNow().UnixMilli()
	out := []*sqlstore.FeedbackRequest{}
	for _, r := range m.feedback.requests {
		if r.TeamID == teamID && r.Status == sqlstore.FeedbackOpen && r.DueUntil > now && slices.Contains(r.UserIDs, userID) &&
			!m.feedback.answered(r.ID, userID) {
			c := *r
			c.UserIDs = nil
			out = append(out, &c)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].DueUntil < out[j].DueUntil })
	return out, nil
}

func (m *memRecognitionStore) FeedbackRequestsBy(teamID, requesterID string, limit int) ([]*sqlstore.FeedbackRequest, error) {
	m.feedback.mu.Lock()
	defer m.feedback.mu.Unlock()
	out := []*sqlstore.FeedbackRequest{}
	for i := len(m.feedback.requests) - 1; i >= 0 && len(out) < limit; i-- {
		if r := m.feedback.requests[i]; r.TeamID == teamID && r.RequesterID == requesterID {
			out = append(out, cloneFeedbackRequest(r))
		}
	}
	return out, nil
}

func (m *memRecognitionStore) FeedbackReceived(teamID, userID string, limit int) ([]*sqlstore.Feedback, error) {
	return m.feedbackList(func(f *sqlstore.Feedback) bool { return f.TeamID == teamID && f.ReceiverID == userID }, limit), nil
}

func (m *memRecognitionStore) FeedbackSent(teamID, userID string, limit int) ([]*sqlstore.Feedback, error) {
	return m.feedbackList(func(f *sqlstore.Feedback) bool { return f.TeamID == teamID && f.GiverID == userID }, limit), nil
}

func (m *memRecognitionStore) feedbackList(keep func(*sqlstore.Feedback) bool, limit int) []*sqlstore.Feedback {
	m.feedback.mu.Lock()
	defer m.feedback.mu.Unlock()
	out := []*sqlstore.Feedback{}
	for i := len(m.feedback.feedback) - 1; i >= 0 && len(out) < limit; i-- {
		if f := m.feedback.feedback[i]; keep(f) {
			out = append(out, m.feedback.shown(f))
		}
	}
	return out
}

func (m *memRecognitionStore) ClaimFeedbackReminders(teamID, dueOn string, createdBefore, now int64) ([]*sqlstore.FeedbackRequest, error) {
	m.feedback.mu.Lock()
	defer m.feedback.mu.Unlock()
	out := []*sqlstore.FeedbackRequest{}
	for _, r := range m.feedback.requests {
		if r.TeamID == teamID && r.Status == sqlstore.FeedbackOpen && r.DueOn == dueOn && r.CreatedAt < createdBefore && r.RemindedAt == nil {
			at := now
			r.RemindedAt = &at
			out = append(out, cloneFeedbackRequest(r))
		}
	}
	return out, nil
}

// ClaimFeedbackClosing stands in notificationNow for the database's clock.
func (m *memRecognitionStore) ClaimFeedbackClosing(teamID string, now int64) ([]*sqlstore.FeedbackRequest, error) {
	m.feedback.mu.Lock()
	defer m.feedback.mu.Unlock()
	clock := notificationNow().UnixMilli()
	out := []*sqlstore.FeedbackRequest{}
	for _, r := range m.feedback.requests {
		if r.TeamID == teamID && r.Status == sqlstore.FeedbackOpen && r.DueUntil <= clock {
			at := now
			r.Status, r.ClosedAt = sqlstore.FeedbackClosed, &at
			out = append(out, cloneFeedbackRequest(r))
		}
	}
	return out, nil
}

// find returns the stored feedback with the id, or nil. The caller holds the lock.
func (m *memFeedback) find(id string) *sqlstore.Feedback {
	for _, f := range m.feedback {
		if f.ID == id {
			return f
		}
	}
	return nil
}

func (m *memRecognitionStore) AskFeedbackPublish(id string, at int64) (bool, error) {
	m.feedback.mu.Lock()
	defer m.feedback.mu.Unlock()
	f := m.feedback.find(id)
	if f == nil || f.PublishState != nil {
		return false, nil
	}
	f.PublishState, f.PublishAskedAt = model.NewPointer(sqlstore.FeedbackPublishAsked), &at
	return true, nil
}

func (m *memRecognitionStore) DecideFeedbackPublish(id string, agree bool, at int64) (bool, error) {
	m.feedback.mu.Lock()
	defer m.feedback.mu.Unlock()
	f := m.feedback.find(id)
	if f == nil || f.PublishState == nil || *f.PublishState != sqlstore.FeedbackPublishAsked {
		return false, nil
	}
	state := sqlstore.FeedbackPublishDeclined
	if agree {
		state = sqlstore.FeedbackPublishPublished
	}
	f.PublishState, f.PublishDecidedAt = &state, &at
	return true, nil
}

func (m *memRecognitionStore) SetFeedbackRecognition(id, recognitionID string) error {
	m.feedback.mu.Lock()
	defer m.feedback.mu.Unlock()
	if f := m.feedback.find(id); f != nil && f.PublishState != nil && *f.PublishState == sqlstore.FeedbackPublishPublished && f.RecognitionID == nil {
		f.RecognitionID = &recognitionID
	}
	return nil
}

func (m *memRecognitionStore) UnaskFeedbackPublish(id string) error {
	m.feedback.mu.Lock()
	defer m.feedback.mu.Unlock()
	if f := m.feedback.find(id); f != nil && f.PublishState != nil && *f.PublishState == sqlstore.FeedbackPublishAsked {
		f.PublishState, f.PublishAskedAt = nil, nil
	}
	return nil
}

func (m *memRecognitionStore) RevertFeedbackPublish(id string) error {
	m.feedback.mu.Lock()
	defer m.feedback.mu.Unlock()
	if f := m.feedback.find(id); f != nil && f.PublishState != nil && *f.PublishState == sqlstore.FeedbackPublishPublished && f.RecognitionID == nil {
		f.PublishState, f.PublishDecidedAt = model.NewPointer(sqlstore.FeedbackPublishAsked), nil
	}
	return nil
}
