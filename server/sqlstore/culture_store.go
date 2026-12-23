package sqlstore

import (
	"encoding/json"

	"github.com/pkg/errors"
)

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

// CultureStats counts the team's public recognitions in the range, in ms. Everything is read by
// the range, in one statement: the rows under a recognition carry its team and time
// (specs/029-performance).
func (s *SQLStore) CultureStats(teamID string, from, to int64) (*CultureStats, error) {
	stats := &CultureStats{TopValues: []CultureValue{}}
	var row struct {
		CultureStats
		Values []byte `db:"named_values"`
	}
	if err := s.db.Get(&row,
		`WITH counted AS MATERIALIZED (
		     SELECT r.id, r.sender_id FROM rr_recognitions r WHERE `+culturedRecognition+`
		 ), received AS MATERIALIZED (
		     SELECT rr.user_id FROM rr_recognition_recipients rr
		     JOIN counted c ON c.id = rr.recognition_id
		     WHERE rr.team_id = $1 AND rr.recognized_at >= $2 AND rr.recognized_at < $3
		 )
		 SELECT (SELECT COUNT(*) FROM counted) AS recognitions,
		        (SELECT COUNT(DISTINCT sender_id) FROM counted) AS givers,
		        (SELECT COUNT(DISTINCT user_id) FROM received) AS receivers,
		        (SELECT COUNT(*) FROM (SELECT sender_id FROM counted UNION SELECT user_id FROM received) p) AS participants,
		        (SELECT COALESCE(json_agg(json_build_object('id', top.id, 'name', top.name, 'count', top.n) ORDER BY top.rank), '[]')
		         FROM (SELECT v.id, v.name, named.n, ROW_NUMBER() OVER (ORDER BY named.n DESC, v.sort_order, v.name, v.id) AS rank
		               FROM (SELECT rv.value_id, COUNT(*) AS n FROM rr_recognition_values rv
		                     JOIN counted c ON c.id = rv.recognition_id
		                     WHERE rv.team_id = $1 AND rv.recognized_at >= $2 AND rv.recognized_at < $3
		                     GROUP BY rv.value_id) named
		               JOIN rr_values v ON v.id = named.value_id
		               ORDER BY rank LIMIT $4) top) AS named_values`,
		teamID, from, to, cultureTopValues); err != nil {
		return nil, errors.Wrap(err, "failed to count culture stats")
	}
	stats.Recognitions, stats.Givers, stats.Receivers, stats.Participants = row.Recognitions, row.Givers, row.Receivers, row.Participants
	values := []struct {
		ID    string `json:"id"`
		Name  string `json:"name"`
		Count int    `json:"count"`
	}{}
	if err := json.Unmarshal(row.Values, &values); err != nil {
		return nil, errors.Wrap(err, "failed to list culture top values")
	}
	for _, v := range values {
		stats.TopValues = append(stats.TopValues, CultureValue{ID: v.ID, Name: v.Name, Count: v.Count})
	}
	return stats, nil
}

// CultureRecognitions only counts the recognitions CultureStats counts, for the range before the
// one shown.
func (s *SQLStore) CultureRecognitions(teamID string, from, to int64) (int, error) {
	var n int
	err := s.db.Get(&n, `SELECT COUNT(*) FROM rr_recognitions r WHERE `+culturedRecognition, teamID, from, to)
	return n, errors.Wrap(err, "failed to count culture recognitions")
}
