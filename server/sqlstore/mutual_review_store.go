package sqlstore

import (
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
