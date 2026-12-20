package sqlstore

import (
	"github.com/jmoiron/sqlx"
	"github.com/pkg/errors"
)

// Two people are on the review list when they sent each other this many public recognitions with
// points in the window, and each of them sent at least this many (specs/021-abuse-review FR-001).
const (
	mutualMinTotal   = 5
	mutualMinEachWay = 2
)

// MutualPair is two people who sent each other points. UserA is the smaller ID; AB is what A
// sent to B and BA what B sent to A. LastAt is the time of the last recognition counted.
type MutualPair struct {
	UserA    string `db:"user_a"`
	UserB    string `db:"user_b"`
	CountAB  int    `db:"count_ab"`
	PointsAB int    `db:"points_ab"`
	CountBA  int    `db:"count_ba"`
	PointsBA int    `db:"points_ba"`
	LastAt   int64  `db:"last_at"`
}

// MutualCursor is where a page of pairs ends.
type MutualCursor struct {
	LastAt int64
	UserA  string
	UserB  string
}

// MutualRecognition is one recognition counted for a pair. It has no message.
type MutualRecognition struct {
	ID          string `db:"id"`
	SenderID    string `db:"sender_id"`
	RecipientID string `db:"recipient_id"`
	Points      int    `db:"points"`
	CreatedAt   int64  `db:"created_at"`
}

// mutualSent lists what counts towards a pair in team $1 since $2: public recognitions with
// points, one line for each recipient, after the pair's last review. Thank-you messages never
// count, because a count would show who sent them (FR-002). A canceled recognition has no row; a
// hidden one keeps its points and its row (research R1).
const mutualSent = `
	SELECT s.* FROM (
		SELECT r.id, r.sender_id, c.user_id AS recipient_id, c.points, r.created_at,
			LEAST(r.sender_id COLLATE "C", c.user_id COLLATE "C") AS user_a,
			GREATEST(r.sender_id COLLATE "C", c.user_id COLLATE "C") AS user_b
		FROM rr_recognitions r
		JOIN rr_recognition_recipients c ON c.recognition_id = r.id
		WHERE r.team_id = $1 AND r.visibility = '` + RecognitionPublic + `' AND c.points > 0 AND r.created_at >= $2
	) s
	LEFT JOIN rr_mutual_reviews v ON v.team_id = $1 AND v.user_a = s.user_a AND v.user_b = s.user_b
	WHERE s.created_at > COALESCE(v.through_at, 0)`

const mutualPairColumns = `user_a, user_b,
	COUNT(*) FILTER (WHERE sender_id = user_a) AS count_ab,
	COALESCE(SUM(points) FILTER (WHERE sender_id = user_a), 0) AS points_ab,
	COUNT(*) FILTER (WHERE sender_id = user_b) AS count_ba,
	COALESCE(SUM(points) FILTER (WHERE sender_id = user_b), 0) AS points_ba,
	MAX(created_at) AS last_at`

// meetsCriteria says whether the pair belongs on the review list.
func (p *MutualPair) meetsCriteria() bool {
	return p.CountAB+p.CountBA >= mutualMinTotal && p.CountAB >= mutualMinEachWay && p.CountBA >= mutualMinEachWay
}

// ListMutualPairs returns the team's pairs that meet the criteria since a time, the most recent
// exchange first, starting after a cursor when it is set.
func (s *SQLStore) ListMutualPairs(teamID string, since int64, after *MutualCursor, limit int) ([]*MutualPair, error) {
	query := `SELECT * FROM (SELECT ` + mutualPairColumns + ` FROM (` + mutualSent + `) m GROUP BY user_a, user_b) p
		WHERE count_ab + count_ba >= $3 AND count_ab >= $4 AND count_ba >= $4`
	args := []any{teamID, since, mutualMinTotal, mutualMinEachWay, limit}
	if after != nil {
		query += ` AND (last_at < $6 OR (last_at = $6 AND (user_a, user_b) > ($7, $8)))`
		args = append(args, after.LastAt, after.UserA, after.UserB)
	}
	query += ` ORDER BY last_at DESC, user_a, user_b LIMIT $5`
	pairs := []*MutualPair{}
	if err := s.db.Select(&pairs, query, args...); err != nil {
		return nil, errors.Wrap(err, "failed to list mutual pairs")
	}
	return pairs, nil
}

// ListMutualRecognitions returns what was counted for a pair from since up to throughAt, newest
// first. UserA is the smaller ID.
func (s *SQLStore) ListMutualRecognitions(teamID, userA, userB string, since, throughAt int64, before *RecognitionCursor, limit int) ([]*MutualRecognition, error) {
	query := `SELECT id, sender_id, recipient_id, points, created_at FROM (` + mutualSent + `) m
		WHERE user_a = $3 AND user_b = $4 AND created_at <= $5`
	args := []any{teamID, since, userA, userB, throughAt, limit}
	if before != nil {
		query += ` AND (created_at < $7 OR (created_at = $7 AND id < $8))`
		args = append(args, before.CreatedAt, before.ID)
	}
	query += ` ORDER BY created_at DESC, id DESC LIMIT $6`
	list := []*MutualRecognition{}
	if err := s.db.Select(&list, query, args...); err != nil {
		return nil, errors.Wrap(err, "failed to list mutual recognitions")
	}
	return list, nil
}

var (
	// ErrMutualAlreadyReviewed: an admin already reviewed the pair up to that time.
	ErrMutualAlreadyReviewed = errors.New("mutual pair already reviewed")
	// ErrMutualNotListed: what is left to review up to that time does not meet the criteria.
	ErrMutualNotListed = errors.New("mutual pair does not meet the criteria")
)

// MutualReviewRequest is an admin's review of a pair: the recognitions counted since Since that
// the admin saw, the last of them at ThroughAt. UserA is the smaller ID.
type MutualReviewRequest struct {
	TeamID    string
	UserA     string
	UserB     string
	ActorID   string
	Note      string
	Since     int64
	ThroughAt int64
}

// mutualReviewDetail is the audit detail of a review (data-model.md).
type mutualReviewDetail struct {
	CountAB   int    `json:"count_ab"`
	PointsAB  int    `json:"points_ab"`
	CountBA   int    `json:"count_ba"`
	PointsBA  int    `json:"points_ba"`
	ThroughAt int64  `json:"through_at"`
	Note      string `json:"note,omitempty"`
}

// mutualPairThrough counts the pair up to throughAt. It returns ErrMutualAlreadyReviewed or
// ErrMutualNotListed when there is nothing to review.
func mutualPairThrough(q sqlx.Queryer, teamID, userA, userB string, since, throughAt int64) (*MutualPair, error) {
	var reviewed int64
	err := sqlx.Get(q, &reviewed, `SELECT COALESCE(MAX(through_at), 0) FROM rr_mutual_reviews
		WHERE team_id = $1 AND user_a = $2 AND user_b = $3`, teamID, userA, userB)
	if err != nil {
		return nil, errors.Wrap(err, "failed to read the last mutual review")
	}
	if reviewed >= throughAt {
		return nil, ErrMutualAlreadyReviewed
	}
	pairs := []*MutualPair{}
	err = sqlx.Select(q, &pairs, `SELECT `+mutualPairColumns+` FROM (`+mutualSent+`) m
		WHERE user_a = $3 AND user_b = $4 AND created_at <= $5 GROUP BY user_a, user_b`,
		teamID, since, userA, userB, throughAt)
	if err != nil {
		return nil, errors.Wrap(err, "failed to count a mutual pair")
	}
	if len(pairs) == 0 || !pairs[0].meetsCriteria() {
		return nil, ErrMutualNotListed
	}
	return pairs[0], nil
}

// CheckMutualPair says whether the pair is on the review list with what was sent up to throughAt.
func (s *SQLStore) CheckMutualPair(teamID, userA, userB string, since, throughAt int64) error {
	_, err := mutualPairThrough(s.db, teamID, userA, userB, since, throughAt)
	return err
}

// ReviewMutualPair marks what the admin saw as reviewed, with one audit line in the same
// transaction. The pair's row is locked before counting, so of two admins one gets
// ErrMutualAlreadyReviewed (research R4). The time kept is that of the last recognition counted,
// so a ThroughAt in the future reviews nothing that is yet to be sent.
func (s *SQLStore) ReviewMutualPair(req MutualReviewRequest) error {
	tx, err := s.db.Beginx()
	if err != nil {
		return errors.Wrap(err, "failed to begin transaction")
	}
	defer func() { _ = tx.Rollback() }()

	if _, err = tx.Exec(`INSERT INTO rr_mutual_reviews (team_id, user_a, user_b, through_at) VALUES ($1, $2, $3, 0)
		ON CONFLICT DO NOTHING`, req.TeamID, req.UserA, req.UserB); err != nil {
		return errors.Wrap(err, "failed to add a mutual review")
	}
	if _, err = tx.Exec(`SELECT 1 FROM rr_mutual_reviews WHERE team_id = $1 AND user_a = $2 AND user_b = $3 FOR UPDATE`,
		req.TeamID, req.UserA, req.UserB); err != nil {
		return errors.Wrap(err, "failed to lock a mutual review")
	}
	pair, err := mutualPairThrough(tx, req.TeamID, req.UserA, req.UserB, req.Since, req.ThroughAt)
	if err != nil {
		return err
	}
	if _, err = tx.Exec(`UPDATE rr_mutual_reviews SET through_at = $4 WHERE team_id = $1 AND user_a = $2 AND user_b = $3`,
		req.TeamID, req.UserA, req.UserB, pair.LastAt); err != nil {
		return errors.Wrap(err, "failed to store a mutual review")
	}
	now, err := dbNowMillis(tx)
	if err != nil {
		return err
	}
	if err = addAuditLines(tx, AuditLine{
		TeamID: req.TeamID, ActorID: req.ActorID, SubjectID: req.UserA,
		Category: AuditCategoryReview, Action: AuditActionMutualReviewed, EntityType: "user", EntityID: req.UserB,
		Detail: mutualReviewDetail{
			CountAB: pair.CountAB, PointsAB: pair.PointsAB, CountBA: pair.CountBA, PointsBA: pair.PointsBA,
			ThroughAt: pair.LastAt, Note: req.Note,
		},
		CreatedAt: now,
	}); err != nil {
		return err
	}
	return errors.Wrap(tx.Commit(), "failed to commit a mutual review")
}
