package sqlstore

import (
	"github.com/lib/pq"
	"github.com/pkg/errors"
)

// Admin analytics are counted from the recognition tables on every request; nothing is stored
// (specs/026-admin-analytics/research.md R1). The queries only read.

// AnalyticsQuery names what to count: the team's recognitions in [From, To) in ms. Members are
// the people whose taking part is reported. When Scoped, only recognitions a member sent or
// received count (research R3).
type AnalyticsQuery struct {
	TeamID   string
	From, To int64
	Members  []string
	Scoped   bool
	// WeekStarts are the starts of the weeks in the range in ms, the first one being From.
	WeekStarts []int64
}

// AnalyticsCounts are the counts of one range (data-model.md). The IDs are for counting by unit
// on the server and never leave it.
type AnalyticsCounts struct {
	Recognitions   int
	ParticipantIDs []string
	RecipientIDs   []string
}

// countedRecognition picks the recognitions analytics count. Its arguments are $1 team, $2 from,
// $3 to, $4 members and $5 scoped.
const countedRecognition = `r.team_id = $1 AND r.created_at >= $2 AND r.created_at < $3 AND ` +
	visibleRecognition + ` AND ` + sentByAPerson + `
	AND (NOT $5 OR r.sender_id = ANY($4) OR EXISTS (
	    SELECT 1 FROM rr_recognition_recipients x WHERE x.recognition_id = r.id AND x.user_id = ANY($4)))`

// AnalyticsCounts counts the team's recognitions in the range.
func (s *SQLStore) AnalyticsCounts(q AnalyticsQuery) (*AnalyticsCounts, error) {
	members := q.Members
	if members == nil {
		members = []string{}
	}
	args := []any{q.TeamID, q.From, q.To, pq.Array(members), q.Scoped}
	counts := &AnalyticsCounts{ParticipantIDs: []string{}, RecipientIDs: []string{}}
	if err := s.db.Get(&counts.Recognitions, `SELECT COUNT(*) FROM rr_recognitions r WHERE `+countedRecognition, args...); err != nil {
		return nil, errors.Wrap(err, "failed to count recognitions for analytics")
	}
	received := `SELECT rr.user_id FROM rr_recognition_recipients rr
		 JOIN rr_recognitions r ON r.id = rr.recognition_id WHERE ` + countedRecognition
	if err := s.db.Select(&counts.RecipientIDs,
		`SELECT DISTINCT p.user_id FROM (`+received+`) p WHERE p.user_id = ANY($4) ORDER BY 1`, args...); err != nil {
		return nil, errors.Wrap(err, "failed to list recipients for analytics")
	}
	// A cosign counts when it was made in the range on a card still in place, as in the weekly
	// thanks time (specs/014-weekly-thanks).
	if err := s.db.Select(&counts.ParticipantIDs,
		`SELECT DISTINCT p.user_id FROM (
		     SELECT r.sender_id AS user_id FROM rr_recognitions r WHERE `+countedRecognition+`
		     UNION ALL `+received+`
		     UNION ALL
		     SELECT c.user_id FROM rr_recognition_cosigns c
		     JOIN rr_recognitions r ON r.id = c.recognition_id
		     WHERE r.team_id = $1 AND c.created_at >= $2 AND c.created_at < $3 AND `+livePublicRecognition+`
		 ) p WHERE p.user_id = ANY($4) ORDER BY 1`, args...); err != nil {
		return nil, errors.Wrap(err, "failed to list participants for analytics")
	}
	return counts, nil
}
