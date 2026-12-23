package sqlstore

import "github.com/pkg/errors"

// Culture stats are what the dashboard plugin shows every team member (specs/028-culture-signals):
// counts of the team's public recognitions. Thank-you messages are private and are not counted,
// so nothing here tells that one was sent.

// cultureTopValues is how many values the stats name.
const cultureTopValues = 3

// CultureValue is a company value and the recognitions it was named in.
type CultureValue struct {
	ID    string `db:"id"`
	Name  string `db:"name"`
	Count int    `db:"count"`
}

// CultureStats are the counts of one range. No person is named.
type CultureStats struct {
	Recognitions int `db:"recognitions"`
	Givers       int `db:"givers"`
	Receivers    int `db:"receivers"`
	// Participants sent or received, counted once.
	Participants int `db:"participants"`
	TopValues    []CultureValue
}

// culturedRecognition picks what the stats count: the team's public recognitions in [$2, $3)
// that a person sent and whose card is in place, as in the weekly thanks time (014).
const culturedRecognition = `r.team_id = $1 AND r.created_at >= $2 AND r.created_at < $3 AND ` +
	livePublicRecognition + ` AND ` + sentByAPerson

// CultureStats counts the team's public recognitions in the range, in ms.
func (s *SQLStore) CultureStats(teamID string, from, to int64) (*CultureStats, error) {
	stats := &CultureStats{TopValues: []CultureValue{}}
	received := `SELECT rr.user_id FROM rr_recognition_recipients rr
		 JOIN rr_recognitions r ON r.id = rr.recognition_id WHERE ` + culturedRecognition
	sent := `SELECT r.sender_id AS user_id FROM rr_recognitions r WHERE ` + culturedRecognition
	if err := s.db.Get(stats,
		`SELECT (SELECT COUNT(*) FROM rr_recognitions r WHERE `+culturedRecognition+`) AS recognitions,
		        (SELECT COUNT(DISTINCT user_id) FROM (`+sent+`) g) AS givers,
		        (SELECT COUNT(DISTINCT user_id) FROM (`+received+`) v) AS receivers,
		        (SELECT COUNT(DISTINCT user_id) FROM (`+sent+` UNION ALL `+received+`) p) AS participants`,
		teamID, from, to); err != nil {
		return nil, errors.Wrap(err, "failed to count culture stats")
	}
	err := s.db.Select(&stats.TopValues,
		`SELECT v.id, v.name, counted.n AS count FROM rr_values v
		 JOIN (SELECT rv.value_id, COUNT(*) AS n FROM rr_recognition_values rv
		       JOIN rr_recognitions r ON r.id = rv.recognition_id
		       WHERE `+culturedRecognition+`
		       GROUP BY rv.value_id) counted ON counted.value_id = v.id
		 ORDER BY counted.n DESC, v.sort_order, v.name, v.id
		 LIMIT $4`, teamID, from, to, cultureTopValues)
	return stats, errors.Wrap(err, "failed to list culture top values")
}
