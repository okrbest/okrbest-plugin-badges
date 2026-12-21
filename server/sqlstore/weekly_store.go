package sqlstore

import (
	"github.com/pkg/errors"
)

// Queries for the weekly thanks time and the personal weekly summary
// (specs/014-weekly-thanks/research.md R4). Ranges are milliseconds, start included and end excluded.

// ThanksTimeStats are the numbers a thanks time post shows.
type ThanksTimeStats struct {
	Recognitions int
	Participants int
	TopValues    []string
}

// WeeklySummaryItem is one recognition in a personal weekly summary.
type WeeklySummaryItem struct {
	SenderID string `db:"sender_id"`
	// Award names the award the recognition is the card of, or is empty.
	Award       string `db:"award"`
	CosignCount int    `db:"cosign_count"`
	Message     string `db:"message"`
	CreatedAt   int64  `db:"created_at"`
}

// WeeklySummary is what one person received in a range.
type WeeklySummary struct {
	Count     int
	TopValues []string
	Recent    []WeeklySummaryItem
	// FeedbackCount is how much peer feedback they received (specs/025-peer-feedback FR-019).
	FeedbackCount int
}

// A public recognition counts while its card is in place.
const livePublicRecognition = `r.visibility = 'public' AND r.post_missing_at IS NULL`

// A recognition a recipient can still see: private ones, and public ones whose card is in place.
const visibleRecognition = `(r.visibility = 'private' OR r.post_missing_at IS NULL)`

// An award's card is a recognition by the bot, which no one sent (specs/023-award-programs FR-017).
const sentByAPerson = `NOT EXISTS (SELECT 1 FROM rr_award_winners w WHERE w.recognition_id = r.id)`

// ThanksTimeStats counts the team's public recognitions people made in the range, the people who sent
// them or cosigned a public recognition in the range, and the most named values.
func (s *SQLStore) ThanksTimeStats(teamID string, from, to int64) (*ThanksTimeStats, error) {
	inRange := `r.team_id = $1 AND r.created_at >= $2 AND r.created_at < $3 AND ` + livePublicRecognition + ` AND ` + sentByAPerson
	stats := &ThanksTimeStats{}
	if err := s.db.Get(&stats.Recognitions, `SELECT COUNT(*) FROM rr_recognitions r WHERE `+inRange,
		teamID, from, to); err != nil {
		return nil, errors.Wrap(err, "failed to count thanks time recognitions")
	}
	if err := s.db.Get(&stats.Participants,
		`SELECT COUNT(*) FROM (
		     SELECT r.sender_id AS user_id FROM rr_recognitions r WHERE `+inRange+`
		     UNION
		     SELECT c.user_id FROM rr_recognition_cosigns c
		     JOIN rr_recognitions r ON r.id = c.recognition_id
		     WHERE r.team_id = $1 AND c.created_at >= $2 AND c.created_at < $3 AND `+livePublicRecognition+`
		 ) p`, teamID, from, to); err != nil {
		return nil, errors.Wrap(err, "failed to count thanks time participants")
	}
	values, err := s.topValues(`FROM rr_recognitions r WHERE `+inRange, teamID, from, to)
	if err != nil {
		return nil, err
	}
	stats.TopValues = values
	return stats, nil
}

// WeeklySummaryRecipients lists, once each and sorted, the people who received a recognition of
// the team in the range that they can still see.
func (s *SQLStore) WeeklySummaryRecipients(teamID string, from, to int64) ([]string, error) {
	recipients := []string{}
	err := s.db.Select(&recipients,
		`SELECT DISTINCT rr.user_id FROM rr_recognitions r
		 JOIN rr_recognition_recipients rr ON rr.recognition_id = r.id
		 WHERE r.team_id = $1 AND r.created_at >= $2 AND r.created_at < $3 AND `+visibleRecognition+`
		 ORDER BY rr.user_id`, teamID, from, to)
	return recipients, errors.Wrap(err, "failed to list weekly summary recipients")
}

// WeeklyFeedbackReceivers lists, once each and sorted, the people who received peer feedback of
// the team in the range (specs/025-peer-feedback R14). It is kept apart from
// WeeklySummaryRecipients, which the leader nudge also reads.
func (s *SQLStore) WeeklyFeedbackReceivers(teamID string, from, to int64) ([]string, error) {
	receivers := []string{}
	err := s.db.Select(&receivers,
		`SELECT DISTINCT receiver_id FROM rr_feedback
		 WHERE team_id = $1 AND created_at >= $2 AND created_at < $3
		 ORDER BY 1`, teamID, from, to)
	return receivers, errors.Wrap(err, "failed to list weekly feedback receivers")
}

// WeeklySummaryFor sums up what the person received in the range: how many recognitions, the
// most named values, and the newest ones up to limit.
func (s *SQLStore) WeeklySummaryFor(teamID, userID string, from, to int64, limit int) (*WeeklySummary, error) {
	received := `FROM rr_recognitions r
		 JOIN rr_recognition_recipients rr ON rr.recognition_id = r.id AND rr.user_id = $4
		 WHERE r.team_id = $1 AND r.created_at >= $2 AND r.created_at < $3 AND ` + visibleRecognition
	summary := &WeeklySummary{Recent: []WeeklySummaryItem{}}
	if err := s.db.Get(&summary.Count, `SELECT COUNT(*) `+received, teamID, from, to, userID); err != nil {
		return nil, errors.Wrap(err, "failed to count received recognitions")
	}
	values, err := s.topValues(received, teamID, from, to, userID)
	if err != nil {
		return nil, err
	}
	summary.TopValues = values
	if err := s.db.Get(&summary.FeedbackCount, `SELECT COUNT(*) FROM rr_feedback
		 WHERE team_id = $1 AND created_at >= $2 AND created_at < $3 AND receiver_id = $4`, teamID, from, to, userID); err != nil {
		return nil, errors.Wrap(err, "failed to count received feedback")
	}
	if err := s.db.Select(&summary.Recent,
		`SELECT r.sender_id, r.message, r.created_at,
		        COALESCE((SELECT a.name FROM rr_award_winners w JOIN rr_award_cycles a ON a.id = w.cycle_id WHERE w.recognition_id = r.id), '') AS award,
		        (SELECT COUNT(*) FROM rr_recognition_cosigns c WHERE c.recognition_id = r.id) AS cosign_count `+
			received+` ORDER BY r.created_at DESC, r.id DESC LIMIT $5`,
		teamID, from, to, userID, limit); err != nil {
		return nil, errors.Wrap(err, "failed to list received recognitions")
	}
	return summary, nil
}

// topValues names the values most often given to the recognitions the from clause selects
// (aliased r), at most three: by count, then the team's order, then name. Inactive values count too.
func (s *SQLStore) topValues(fromClause string, args ...any) ([]string, error) {
	names := []string{}
	err := s.db.Select(&names,
		`SELECT v.name FROM rr_values v
		 JOIN (SELECT rv.value_id, COUNT(*) AS n FROM rr_recognition_values rv
		       WHERE rv.recognition_id IN (SELECT r.id `+fromClause+`)
		       GROUP BY rv.value_id) counted ON counted.value_id = v.id
		 ORDER BY counted.n DESC, v.sort_order, v.name
		 LIMIT 3`, args...)
	return names, errors.Wrap(err, "failed to list top values")
}
