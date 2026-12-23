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
	// Relations, SameUnit, CrossUnit and UnknownUnit count pairs of a recognition and one of its
	// recipients, by the org record saved when it was sent (specs/012-org-adapter).
	Relations   AnalyticsRelations
	SameUnit    int
	CrossUnit   int
	UnknownUnit int
	// Flows are the pairs whose two units are both known, by unit pair, most first.
	Flows []AnalyticsFlow
	// Values are the recognitions each value was named in, most first. NoValue named none.
	Values  []AnalyticsValue
	NoValue int
	// Weeks are the recognitions of each week of WeekStarts.
	Weeks []int
}

// AnalyticsRelations counts pairs by the sender's relation to the recipient.
type AnalyticsRelations struct {
	Up      int `db:"up"`
	Down    int `db:"down"`
	Peer    int `db:"peer"`
	Unknown int `db:"unknown"`
}

// AnalyticsFlow counts the pairs sent from one unit to another, or within one.
type AnalyticsFlow struct {
	SenderUnitID    string `db:"sender_unit_id"`
	RecipientUnitID string `db:"recipient_unit_id"`
	Count           int    `db:"count"`
}

// AnalyticsValue counts the recognitions a company value was named in.
type AnalyticsValue struct {
	ID    string `db:"id"`
	Name  string `db:"name"`
	Count int    `db:"count"`
}

// analyticsScope opens every analytics query. When scoped, scope_ids are the recognitions in the
// range a member sent or received, found from the members so that a small unit of a large team
// is counted fast. The arguments are $1 team, $2 from, $3 to, $4 members and $5 scoped.
const analyticsScope = `WITH scope_ids AS MATERIALIZED (
	    SELECT r.id FROM rr_recognitions r
	    WHERE $5 AND r.team_id = $1 AND r.created_at >= $2 AND r.created_at < $3 AND r.sender_id = ANY($4)
	    UNION
	    SELECT r.id FROM rr_recognition_recipients x
	    JOIN rr_recognitions r ON r.id = x.recognition_id
	    WHERE $5 AND x.user_id = ANY($4) AND r.team_id = $1 AND r.created_at >= $2 AND r.created_at < $3
	) `

// countedRecognition picks the recognitions analytics count, in a query that starts with analyticsScope.
const countedRecognition = `r.team_id = $1 AND r.created_at >= $2 AND r.created_at < $3 AND ` +
	visibleRecognition + ` AND ` + sentByAPerson + `
	AND (NOT $5 OR r.id IN (SELECT id FROM scope_ids))`

// AnalyticsCounts counts the team's recognitions in the range.
func (s *SQLStore) AnalyticsCounts(q AnalyticsQuery) (*AnalyticsCounts, error) {
	members := q.Members
	if members == nil {
		members = []string{}
	}
	args := []any{q.TeamID, q.From, q.To, pq.Array(members), q.Scoped}
	counts := &AnalyticsCounts{ParticipantIDs: []string{}, RecipientIDs: []string{}}
	if err := s.db.Get(&counts.Recognitions, analyticsScope+`SELECT COUNT(*) FROM rr_recognitions r WHERE `+countedRecognition, args...); err != nil {
		return nil, errors.Wrap(err, "failed to count recognitions for analytics")
	}
	received := `SELECT rr.user_id FROM rr_recognition_recipients rr
		 JOIN rr_recognitions r ON r.id = rr.recognition_id WHERE ` + countedRecognition
	if err := s.db.Select(&counts.RecipientIDs,
		analyticsScope+`SELECT DISTINCT p.user_id FROM (`+received+`) p WHERE p.user_id = ANY($4) ORDER BY 1`, args...); err != nil {
		return nil, errors.Wrap(err, "failed to list recipients for analytics")
	}
	// A cosign counts when it was made in the range on a card still in place, as in the weekly
	// thanks time (specs/014-weekly-thanks).
	if err := s.db.Select(&counts.ParticipantIDs,
		analyticsScope+`SELECT DISTINCT p.user_id FROM (
		     SELECT r.sender_id AS user_id FROM rr_recognitions r WHERE `+countedRecognition+`
		     UNION ALL `+received+`
		     UNION ALL
		     SELECT c.user_id FROM rr_recognition_cosigns c
		     JOIN rr_recognitions r ON r.id = c.recognition_id
		     WHERE r.team_id = $1 AND c.created_at >= $2 AND c.created_at < $3 AND `+livePublicRecognition+`
		 ) p WHERE p.user_id = ANY($4) ORDER BY 1`, args...); err != nil {
		return nil, errors.Wrap(err, "failed to list participants for analytics")
	}
	if err := s.analyticsPairs(counts, args); err != nil {
		return nil, err
	}
	if err := s.analyticsValues(counts, args); err != nil {
		return nil, err
	}
	if err := s.analyticsWeeks(counts, q.WeekStarts, args); err != nil {
		return nil, err
	}
	return counts, nil
}

// countedPair picks the pairs of counted recognitions: when scoped, the ones a member is in.
const countedPair = `FROM rr_recognition_recipients rr
	JOIN rr_recognitions r ON r.id = rr.recognition_id
	WHERE ` + countedRecognition + ` AND (NOT $5 OR r.sender_id = ANY($4) OR rr.user_id = ANY($4))`

func (s *SQLStore) analyticsPairs(counts *AnalyticsCounts, args []any) error {
	var row struct {
		AnalyticsRelations
		Same        int `db:"same_unit"`
		Cross       int `db:"cross_unit"`
		UnknownUnit int `db:"unknown_unit"`
	}
	if err := s.db.Get(&row,
		analyticsScope+`SELECT COUNT(*) FILTER (WHERE rr.relation = 'up') AS up,
		        COUNT(*) FILTER (WHERE rr.relation = 'down') AS down,
		        COUNT(*) FILTER (WHERE rr.relation = 'peer') AS peer,
		        COUNT(*) FILTER (WHERE rr.relation = 'unknown') AS unknown,
		        COUNT(*) FILTER (WHERE rr.same_unit) AS same_unit,
		        COUNT(*) FILTER (WHERE NOT rr.same_unit) AS cross_unit,
		        COUNT(*) FILTER (WHERE rr.same_unit IS NULL) AS unknown_unit `+countedPair, args...); err != nil {
		return errors.Wrap(err, "failed to count relations for analytics")
	}
	counts.Relations, counts.SameUnit, counts.CrossUnit, counts.UnknownUnit = row.AnalyticsRelations, row.Same, row.Cross, row.UnknownUnit
	counts.Flows = []AnalyticsFlow{}
	err := s.db.Select(&counts.Flows,
		analyticsScope+`SELECT rr.sender_unit_id, rr.recipient_unit_id, COUNT(*) AS count `+countedPair+`
		   AND rr.sender_unit_id IS NOT NULL AND rr.recipient_unit_id IS NOT NULL
		 GROUP BY rr.sender_unit_id, rr.recipient_unit_id
		 ORDER BY count DESC, rr.sender_unit_id, rr.recipient_unit_id`, args...)
	return errors.Wrap(err, "failed to count unit flows for analytics")
}

func (s *SQLStore) analyticsValues(counts *AnalyticsCounts, args []any) error {
	counts.Values = []AnalyticsValue{}
	if err := s.db.Select(&counts.Values,
		analyticsScope+`SELECT v.id, v.name, counted.n AS count FROM rr_values v
		 JOIN (SELECT rv.value_id, COUNT(*) AS n FROM rr_recognition_values rv
		       JOIN rr_recognitions r ON r.id = rv.recognition_id
		       WHERE `+countedRecognition+`
		       GROUP BY rv.value_id) counted ON counted.value_id = v.id
		 ORDER BY counted.n DESC, v.sort_order, v.name, v.id`, args...); err != nil {
		return errors.Wrap(err, "failed to count values for analytics")
	}
	err := s.db.Get(&counts.NoValue,
		analyticsScope+`SELECT COUNT(*) FROM rr_recognitions r WHERE `+countedRecognition+`
		   AND NOT EXISTS (SELECT 1 FROM rr_recognition_values rv WHERE rv.recognition_id = r.id)`, args...)
	return errors.Wrap(err, "failed to count recognitions without a value for analytics")
}

func (s *SQLStore) analyticsWeeks(counts *AnalyticsCounts, starts []int64, args []any) error {
	counts.Weeks = make([]int, len(starts))
	if len(starts) == 0 {
		return nil
	}
	rows := []struct {
		Week  int `db:"week"`
		Count int `db:"count"`
	}{}
	if err := s.db.Select(&rows,
		analyticsScope+`SELECT width_bucket(r.created_at, $6::bigint[]) AS week, COUNT(*) AS count
		 FROM rr_recognitions r WHERE `+countedRecognition+` GROUP BY 1`, append(append([]any{}, args...), pq.Array(starts))...); err != nil {
		return errors.Wrap(err, "failed to count weeks for analytics")
	}
	for _, row := range rows {
		if row.Week >= 1 && row.Week <= len(starts) {
			counts.Weeks[row.Week-1] = row.Count
		}
	}
	return nil
}
