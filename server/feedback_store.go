package main

import "github.com/larkox/mattermost-plugin-badges/server/sqlstore"

// FeedbackStore keeps peer feedback (specs/025-peer-feedback/data-model.md).
type FeedbackStore interface {
	// CreateFeedbackRequest returns sqlstore.ErrFeedbackTooManyOpen when the requester has
	// maxOpen requests before their due.
	CreateFeedbackRequest(r sqlstore.FeedbackRequest, maxOpen int) error
	FeedbackRequest(id string) (*sqlstore.FeedbackRequest, error)
	FeedbackAsks(requestIDs []string) ([]sqlstore.FeedbackAsk, error)
	// AnswerFeedback returns sqlstore.ErrFeedbackNotFound, ErrFeedbackClosed or
	// ErrFeedbackAnswered when it saved nothing.
	AnswerFeedback(f sqlstore.Feedback) error
	GiveFeedback(f sqlstore.Feedback) error
	GetFeedback(id string) (*sqlstore.Feedback, error)
	FeedbackToAnswer(teamID, userID string) ([]*sqlstore.FeedbackRequest, error)
	FeedbackRequestsBy(teamID, requesterID string, limit int) ([]*sqlstore.FeedbackRequest, error)
	FeedbackReceived(teamID, userID string, limit int) ([]*sqlstore.Feedback, error)
	FeedbackSent(teamID, userID string, limit int) ([]*sqlstore.Feedback, error)
	// ClaimFeedbackReminders and ClaimFeedbackClosing return each request once (research R5).
	ClaimFeedbackReminders(teamID, dueOn string, createdBefore, now int64) ([]*sqlstore.FeedbackRequest, error)
	ClaimFeedbackClosing(teamID string, now int64) ([]*sqlstore.FeedbackRequest, error)
	// AskFeedbackPublish and DecideFeedbackPublish report whether the call moved the publish state
	// (research R8).
	AskFeedbackPublish(id string, at int64) (bool, error)
	UnaskFeedbackPublish(id string) error
	DecideFeedbackPublish(id string, agree bool, at int64) (bool, error)
	SetFeedbackRecognition(id, recognitionID string) error
	RevertFeedbackPublish(id string) error
}

func (s *sqlStoreAdapter) CreateFeedbackRequest(r sqlstore.FeedbackRequest, maxOpen int) error {
	return s.sql.CreateFeedbackRequest(r, maxOpen)
}

func (s *sqlStoreAdapter) FeedbackRequest(id string) (*sqlstore.FeedbackRequest, error) {
	return s.sql.FeedbackRequest(id)
}

func (s *sqlStoreAdapter) FeedbackAsks(requestIDs []string) ([]sqlstore.FeedbackAsk, error) {
	return s.sql.FeedbackAsks(requestIDs)
}

func (s *sqlStoreAdapter) AnswerFeedback(f sqlstore.Feedback) error { return s.sql.AnswerFeedback(f) }

func (s *sqlStoreAdapter) GiveFeedback(f sqlstore.Feedback) error { return s.sql.GiveFeedback(f) }

func (s *sqlStoreAdapter) GetFeedback(id string) (*sqlstore.Feedback, error) {
	return s.sql.GetFeedback(id)
}

func (s *sqlStoreAdapter) FeedbackToAnswer(teamID, userID string) ([]*sqlstore.FeedbackRequest, error) {
	return s.sql.FeedbackToAnswer(teamID, userID)
}

func (s *sqlStoreAdapter) FeedbackRequestsBy(teamID, requesterID string, limit int) ([]*sqlstore.FeedbackRequest, error) {
	return s.sql.FeedbackRequestsBy(teamID, requesterID, limit)
}

func (s *sqlStoreAdapter) FeedbackReceived(teamID, userID string, limit int) ([]*sqlstore.Feedback, error) {
	return s.sql.FeedbackReceived(teamID, userID, limit)
}

func (s *sqlStoreAdapter) FeedbackSent(teamID, userID string, limit int) ([]*sqlstore.Feedback, error) {
	return s.sql.FeedbackSent(teamID, userID, limit)
}

func (s *sqlStoreAdapter) ClaimFeedbackReminders(teamID, dueOn string, createdBefore, now int64) ([]*sqlstore.FeedbackRequest, error) {
	return s.sql.ClaimFeedbackReminders(teamID, dueOn, createdBefore, now)
}

func (s *sqlStoreAdapter) ClaimFeedbackClosing(teamID string, now int64) ([]*sqlstore.FeedbackRequest, error) {
	return s.sql.ClaimFeedbackClosing(teamID, now)
}

func (s *sqlStoreAdapter) AskFeedbackPublish(id string, at int64) (bool, error) {
	return s.sql.AskFeedbackPublish(id, at)
}

func (s *sqlStoreAdapter) DecideFeedbackPublish(id string, agree bool, at int64) (bool, error) {
	return s.sql.DecideFeedbackPublish(id, agree, at)
}

func (s *sqlStoreAdapter) SetFeedbackRecognition(id, recognitionID string) error {
	return s.sql.SetFeedbackRecognition(id, recognitionID)
}

func (s *sqlStoreAdapter) UnaskFeedbackPublish(id string) error {
	return s.sql.UnaskFeedbackPublish(id)
}

func (s *sqlStoreAdapter) RevertFeedbackPublish(id string) error {
	return s.sql.RevertFeedbackPublish(id)
}
