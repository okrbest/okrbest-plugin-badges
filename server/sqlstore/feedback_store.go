package sqlstore

import (
	"database/sql"

	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
	"github.com/pkg/errors"
)

// Peer feedback: requests, the people asked, and feedback given (specs/025-peer-feedback/data-model.md).

const (
	FeedbackOpen   = "open"
	FeedbackClosed = "closed"

	// FeedbackMaxOpen is how many requests one person may have open (spec FR-003).
	FeedbackMaxOpen = 10
)

// Publish states of feedback (data-model.md Feedback.publish_state, research R8).
const (
	FeedbackPublishAsked     = "asked"
	FeedbackPublishDeclined  = "declined"
	FeedbackPublishPublished = "published"
)

var (
	ErrFeedbackNotFound    = errors.New("feedback not found")
	ErrFeedbackClosed      = errors.New("feedback request closed")
	ErrFeedbackAnswered    = errors.New("feedback request already answered")
	ErrFeedbackTooManyOpen = errors.New("too many open feedback requests")
)

// FeedbackRequest is a request for feedback. UserIDs are the people asked, read only for the
// requester.
type FeedbackRequest struct {
	ID           string   `db:"id"`
	TeamID       string   `db:"team_id"`
	RequesterID  string   `db:"requester_id"`
	Topic        string   `db:"topic"`
	SourcePostID *string  `db:"source_post_id"`
	DueOn        string   `db:"due_on"`
	DueUntil     int64    `db:"due_until"`
	Status       string   `db:"status"`
	RemindedAt   *int64   `db:"reminded_at"`
	ClosedAt     *int64   `db:"closed_at"`
	CreatedAt    int64    `db:"created_at"`
	UserIDs      []string `db:"-"`
}

// FeedbackAsk is one person asked, and whether they answered.
type FeedbackAsk struct {
	RequestID string `db:"request_id"`
	UserID    string `db:"user_id"`
	Answered  bool   `db:"answered"`
}

// Feedback is one feedback given, as an answer to a request or first. Topic is the request's
// topic for an answer. RecognitionPostID is the post of the recognition made public, when it is
// still there.
type Feedback struct {
	ID                string  `db:"id"`
	TeamID            string  `db:"team_id"`
	RequestID         *string `db:"request_id"`
	GiverID           string  `db:"giver_id"`
	ReceiverID        string  `db:"receiver_id"`
	Topic             string  `db:"topic"`
	Strengths         string  `db:"strengths"`
	Suggestions       string  `db:"suggestions"`
	PublishState      *string `db:"publish_state"`
	PublishAskedAt    *int64  `db:"publish_asked_at"`
	PublishDecidedAt  *int64  `db:"publish_decided_at"`
	RecognitionID     *string `db:"recognition_id"`
	RecognitionPostID *string `db:"recognition_post_id"`
	RecognitionGone   bool    `db:"recognition_gone"`
	CreatedAt         int64   `db:"created_at"`
}

const feedbackRequestColumns = `id, team_id, requester_id, topic, source_post_id, to_char(due_on, 'YYYY-MM-DD') AS due_on,
	due_until, status, reminded_at, closed_at, created_at`

const feedbackSelect = `SELECT f.id, f.team_id, f.request_id, f.giver_id, f.receiver_id,
	COALESCE(q.topic, f.topic, '') AS topic, f.strengths, f.suggestions, f.publish_state, f.publish_asked_at,
	f.publish_decided_at, f.recognition_id, r.post_id AS recognition_post_id,
	(f.recognition_id IS NOT NULL AND (r.id IS NULL OR r.post_missing_at IS NOT NULL)) AS recognition_gone, f.created_at
	FROM rr_feedback f
	LEFT JOIN rr_feedback_requests q ON q.id = f.request_id
	LEFT JOIN rr_recognitions r ON r.id = f.recognition_id`

const dbNowSQL = `(EXTRACT(EPOCH FROM clock_timestamp()) * 1000)::bigint`

// CreateFeedbackRequest saves the request with the people asked. It returns
// ErrFeedbackTooManyOpen when the requester already has maxOpen requests before their due.
func (s *SQLStore) CreateFeedbackRequest(r FeedbackRequest, maxOpen int) error {
	tx, err := s.db.Beginx()
	if err != nil {
		return errors.Wrap(err, "failed to begin transaction")
	}
	defer func() { _ = tx.Rollback() }()
	if _, err = tx.Exec(`SELECT pg_advisory_xact_lock(hashtext('rr_feedback_open:' || $1))`, r.RequesterID); err != nil {
		return errors.Wrap(err, "failed to lock the requester's feedback requests")
	}
	var open int
	if err = tx.Get(&open, `SELECT count(*) FROM rr_feedback_requests
		WHERE team_id = $1 AND requester_id = $2 AND status = 'open' AND due_until > `+dbNowSQL, r.TeamID, r.RequesterID); err != nil {
		return errors.Wrap(err, "failed to count open feedback requests")
	}
	if open >= maxOpen {
		return ErrFeedbackTooManyOpen
	}
	if _, err = tx.Exec(`INSERT INTO rr_feedback_requests (id, team_id, requester_id, topic, source_post_id, due_on, due_until, created_at)
		VALUES ($1, $2, $3, $4, $5, $6::date, $7, $8)`,
		r.ID, r.TeamID, r.RequesterID, r.Topic, r.SourcePostID, r.DueOn, r.DueUntil, r.CreatedAt); err != nil {
		return errors.Wrap(err, "failed to save a feedback request")
	}
	if _, err = tx.Exec(`INSERT INTO rr_feedback_asks (request_id, user_id) SELECT $1, unnest($2::text[])`,
		r.ID, pq.Array(r.UserIDs)); err != nil {
		return errors.Wrap(err, "failed to save the people asked for feedback")
	}
	return errors.Wrap(tx.Commit(), "failed to commit a feedback request")
}

// FeedbackRequest returns the request with the people asked.
func (s *SQLStore) FeedbackRequest(id string) (*FeedbackRequest, error) {
	var r FeedbackRequest
	err := s.db.Get(&r, `SELECT `+feedbackRequestColumns+` FROM rr_feedback_requests WHERE id = $1`, id)
	if err == sql.ErrNoRows {
		return nil, ErrFeedbackNotFound
	}
	if err != nil {
		return nil, errors.Wrap(err, "failed to get a feedback request")
	}
	if err = s.db.Select(&r.UserIDs, `SELECT user_id FROM rr_feedback_asks WHERE request_id = $1 ORDER BY user_id`, id); err != nil {
		return nil, errors.Wrap(err, "failed to get the people asked for feedback")
	}
	return &r, nil
}

// FeedbackAsks returns the people asked in the requests and whether each answered, by request
// then person.
func (s *SQLStore) FeedbackAsks(requestIDs []string) ([]FeedbackAsk, error) {
	asks := []FeedbackAsk{}
	err := s.db.Select(&asks, `SELECT a.request_id, a.user_id,
			EXISTS (SELECT 1 FROM rr_feedback f WHERE f.request_id = a.request_id AND f.giver_id = a.user_id) AS answered
		FROM rr_feedback_asks a WHERE a.request_id = ANY($1) ORDER BY a.request_id, a.user_id`, pq.Array(requestIDs))
	return asks, errors.Wrap(err, "failed to get the people asked for feedback")
}

// AnswerFeedback saves the answer of f.GiverID to the request f.RequestID, given to its
// requester. It returns ErrFeedbackNotFound when the giver was not asked, ErrFeedbackClosed when
// the request is closed or past its due by the database's clock, and ErrFeedbackAnswered for a
// second answer (research R2, R3).
func (s *SQLStore) AnswerFeedback(f Feedback) error {
	if f.RequestID == nil {
		return ErrFeedbackNotFound
	}
	tx, err := s.db.Beginx()
	if err != nil {
		return errors.Wrap(err, "failed to begin transaction")
	}
	defer func() { _ = tx.Rollback() }()
	var req struct {
		RequesterID string `db:"requester_id"`
		Open        bool   `db:"open"`
		Asked       bool   `db:"asked"`
	}
	err = tx.Get(&req, `SELECT requester_id, status = 'open' AND `+dbNowSQL+` < due_until AS open,
			EXISTS (SELECT 1 FROM rr_feedback_asks WHERE request_id = $1 AND user_id = $2) AS asked
		FROM rr_feedback_requests WHERE id = $1 FOR SHARE`, *f.RequestID, f.GiverID)
	switch {
	case err == sql.ErrNoRows:
		return ErrFeedbackNotFound
	case err != nil:
		return errors.Wrap(err, "failed to lock a feedback request")
	case !req.Asked:
		return ErrFeedbackNotFound
	case !req.Open:
		return ErrFeedbackClosed
	}
	res, err := tx.Exec(`INSERT INTO rr_feedback (id, team_id, request_id, giver_id, receiver_id, strengths, suggestions, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8) ON CONFLICT (request_id, giver_id) WHERE request_id IS NOT NULL DO NOTHING`,
		f.ID, f.TeamID, *f.RequestID, f.GiverID, req.RequesterID, f.Strengths, f.Suggestions, f.CreatedAt)
	if err != nil {
		return errors.Wrap(err, "failed to save a feedback answer")
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrFeedbackAnswered
	}
	return errors.Wrap(tx.Commit(), "failed to commit a feedback answer")
}

// GiveFeedback saves feedback given without a request. An empty topic is kept as none.
func (s *SQLStore) GiveFeedback(f Feedback) error {
	_, err := s.db.Exec(`INSERT INTO rr_feedback (id, team_id, giver_id, receiver_id, topic, strengths, suggestions, created_at)
		VALUES ($1, $2, $3, $4, NULLIF($5, ''), $6, $7, $8)`,
		f.ID, f.TeamID, f.GiverID, f.ReceiverID, f.Topic, f.Strengths, f.Suggestions, f.CreatedAt)
	return errors.Wrap(err, "failed to save feedback")
}

// GetFeedback returns one feedback.
func (s *SQLStore) GetFeedback(id string) (*Feedback, error) {
	return getFeedback(s.db, id)
}

func getFeedback(q sqlx.Queryer, id string) (*Feedback, error) {
	var f Feedback
	err := sqlx.Get(q, &f, feedbackSelect+` WHERE f.id = $1`, id)
	if err == sql.ErrNoRows {
		return nil, ErrFeedbackNotFound
	}
	return &f, errors.Wrap(err, "failed to get feedback")
}

// FeedbackToAnswer returns the person's open requests in the team that they have not answered,
// the nearest due first. The others asked are not read.
func (s *SQLStore) FeedbackToAnswer(teamID, userID string) ([]*FeedbackRequest, error) {
	out := []*FeedbackRequest{}
	err := s.db.Select(&out, `SELECT `+feedbackRequestColumns+` FROM rr_feedback_requests q
		WHERE q.team_id = $1 AND q.status = 'open' AND q.due_until > `+dbNowSQL+`
		AND EXISTS (SELECT 1 FROM rr_feedback_asks a WHERE a.request_id = q.id AND a.user_id = $2)
		AND NOT EXISTS (SELECT 1 FROM rr_feedback f WHERE f.request_id = q.id AND f.giver_id = $2)
		ORDER BY q.due_until, q.created_at, q.id`, teamID, userID)
	return out, errors.Wrap(err, "failed to list feedback requests to answer")
}

// FeedbackRequestsBy returns the requester's latest requests in the team, newest first.
func (s *SQLStore) FeedbackRequestsBy(teamID, requesterID string, limit int) ([]*FeedbackRequest, error) {
	out := []*FeedbackRequest{}
	err := s.db.Select(&out, `SELECT `+feedbackRequestColumns+` FROM rr_feedback_requests
		WHERE team_id = $1 AND requester_id = $2 ORDER BY created_at DESC, id DESC LIMIT $3`, teamID, requesterID, limit)
	return out, errors.Wrap(err, "failed to list feedback requests")
}

// FeedbackReceived returns the latest feedback the person received in the team, newest first.
func (s *SQLStore) FeedbackReceived(teamID, userID string, limit int) ([]*Feedback, error) {
	return s.feedbackList(`f.team_id = $1 AND f.receiver_id = $2`, teamID, userID, limit)
}

// FeedbackSent returns the latest feedback the person gave in the team, newest first.
func (s *SQLStore) FeedbackSent(teamID, userID string, limit int) ([]*Feedback, error) {
	return s.feedbackList(`f.team_id = $1 AND f.giver_id = $2`, teamID, userID, limit)
}

func (s *SQLStore) feedbackList(where, teamID, userID string, limit int) ([]*Feedback, error) {
	out := []*Feedback{}
	err := s.db.Select(&out, feedbackSelect+` WHERE `+where+` ORDER BY f.created_at DESC, f.id DESC LIMIT $3`, teamID, userID, limit)
	return out, errors.Wrap(err, "failed to list feedback")
}

// ClaimFeedbackReminders marks the team's open requests due on dueOn, made before createdBefore and
// not reminded of yet, as reminded at now, and returns them. Each is claimed once, so its reminder
// goes out once (research R5).
func (s *SQLStore) ClaimFeedbackReminders(teamID, dueOn string, createdBefore, now int64) ([]*FeedbackRequest, error) {
	out := []*FeedbackRequest{}
	err := s.db.Select(&out, `UPDATE rr_feedback_requests SET reminded_at = $4
		WHERE team_id = $1 AND status = 'open' AND due_on = $2::date AND created_at < $3 AND reminded_at IS NULL
		RETURNING `+feedbackRequestColumns, teamID, dueOn, createdBefore, now)
	return out, errors.Wrap(err, "failed to claim feedback reminders")
}

// ClaimFeedbackClosing closes the team's open requests past their due by the database's clock,
// at now, and returns them. Each is closed once, so its result goes out once (research R2, R5).
func (s *SQLStore) ClaimFeedbackClosing(teamID string, now int64) ([]*FeedbackRequest, error) {
	out := []*FeedbackRequest{}
	err := s.db.Select(&out, `UPDATE rr_feedback_requests SET status = 'closed', closed_at = $2
		WHERE team_id = $1 AND status = 'open' AND due_until <= `+dbNowSQL+`
		RETURNING `+feedbackRequestColumns, teamID, now)
	return out, errors.Wrap(err, "failed to close feedback requests")
}

// claimed reports whether an UPDATE changed a row.
func claimed(res sql.Result, err error) (bool, error) {
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n == 1, err
}

// AskFeedbackPublish marks feedback no one asked to publish as asked, at at. It reports whether
// this call asked: feedback is asked once (research R8).
func (s *SQLStore) AskFeedbackPublish(id string, at int64) (bool, error) {
	ok, err := claimed(s.db.Exec(`UPDATE rr_feedback SET publish_state = 'asked', publish_asked_at = $2
		WHERE id = $1 AND publish_state IS NULL`, id, at))
	return ok, errors.Wrap(err, "failed to ask to publish feedback")
}

// UnaskFeedbackPublish takes back a request to publish that the giver never received, so the
// receiver can ask again. A decided request is left as it is.
func (s *SQLStore) UnaskFeedbackPublish(id string) error {
	_, err := s.db.Exec(`UPDATE rr_feedback SET publish_state = NULL, publish_asked_at = NULL
		WHERE id = $1 AND publish_state = 'asked'`, id)
	return errors.Wrap(err, "failed to take back the request to publish feedback")
}

// DecideFeedbackPublish moves asked feedback to published when agree, or else to declined, at at.
// It reports whether this call decided: of agreements at the same time, one wins (research R8).
func (s *SQLStore) DecideFeedbackPublish(id string, agree bool, at int64) (bool, error) {
	state := FeedbackPublishDeclined
	if agree {
		state = FeedbackPublishPublished
	}
	ok, err := claimed(s.db.Exec(`UPDATE rr_feedback SET publish_state = $2, publish_decided_at = $3
		WHERE id = $1 AND publish_state = 'asked'`, id, state, at))
	return ok, errors.Wrap(err, "failed to decide on publishing feedback")
}

// SetFeedbackRecognition links published feedback to the recognition made from it.
func (s *SQLStore) SetFeedbackRecognition(id, recognitionID string) error {
	_, err := s.db.Exec(`UPDATE rr_feedback SET recognition_id = $2
		WHERE id = $1 AND publish_state = 'published' AND recognition_id IS NULL`, id, recognitionID)
	return errors.Wrap(err, "failed to link feedback to its recognition")
}

// RevertFeedbackPublish puts feedback published without a recognition back to asked, so the giver
// can agree again after the recognition failed (research R8).
func (s *SQLStore) RevertFeedbackPublish(id string) error {
	_, err := s.db.Exec(`UPDATE rr_feedback SET publish_state = 'asked', publish_decided_at = NULL
		WHERE id = $1 AND publish_state = 'published' AND recognition_id IS NULL`, id)
	return errors.Wrap(err, "failed to undo publishing feedback")
}
