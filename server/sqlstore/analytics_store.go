package sqlstore

import (
	"encoding/json"
	"sort"
	"sync"
	"sync/atomic"
	"time"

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
	// TotalsOnly leaves Flows, Values, NoValue and Weeks uncounted: the range before the one on
	// screen is only compared by its totals.
	TotalsOnly bool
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

// A range is read in pieces of analyticsPiece, at most analyticsReaders of them at a time, and the pieces
// are put together (specs/029-performance). The time to count grows with the recognitions in the
// range; pieces keep each read small and let a year be read side by side. A recognition belongs
// to the piece it was sent in and a cosign to the piece it was made in, so the sum is what one
// read gives.
const (
	analyticsPiece   = int64(31 * 24 * time.Hour / time.Millisecond)
	analyticsReaders = 4
)

// analyticsRead counts one piece in one statement. Every table is read by the range: the rows
// under a recognition carry its team and time (migration 000019), so nothing is looked up one
// recognition at a time, and a small unit over a long range costs no more than the team does.
// The arguments are $1 team, $2 from, $3 to, $4 members and $5 scoped.
//
//   - counted: the range's recognitions that analytics count, with whether a member sent each.
//   - pairs: each of them with one of its recipients, with whether that recipient is a member.
//   - scoped: the recognitions that count: all of counted, or when scoped the ones a member sent
//     or received.
//   - counted_pairs: the pairs that count: all, or when scoped the ones with a member as sender
//     or recipient (their recognition is then in scoped).
//
// Members are matched by a join, which stays fast for thousands of them.
const analyticsRead = `WITH members AS MATERIALIZED (
	    SELECT DISTINCT m AS id FROM unnest($4::text[]) m
	), counted AS MATERIALIZED (
	    SELECT r.id, r.sender_id, r.created_at, (m.id IS NOT NULL) AS sender_in
	    FROM rr_recognitions r
	    LEFT JOIN members m ON m.id = r.sender_id
	    WHERE r.team_id = $1 AND r.created_at >= $2 AND r.created_at < $3 AND ` + visibleRecognition + ` AND ` + sentByAPerson + `
	), pairs AS MATERIALIZED (
	    SELECT c.id, c.sender_in, rr.user_id, rr.relation, rr.same_unit, rr.sender_unit_id, rr.recipient_unit_id,
	           (m.id IS NOT NULL) AS recipient_in
	    FROM rr_recognition_recipients rr
	    JOIN counted c ON c.id = rr.recognition_id
	    LEFT JOIN members m ON m.id = rr.user_id
	    WHERE rr.team_id = $1 AND rr.recognized_at >= $2 AND rr.recognized_at < $3
	), scoped AS MATERIALIZED (
	    SELECT c.id, c.created_at FROM counted c
	    WHERE NOT $5 OR c.sender_in OR c.id IN (SELECT p.id FROM pairs p WHERE p.recipient_in)
	), counted_pairs AS MATERIALIZED (
	    SELECT * FROM pairs p WHERE NOT $5 OR p.sender_in OR p.recipient_in
	)
	SELECT (SELECT COUNT(*) FROM scoped) AS recognitions,
	       ARRAY(SELECT DISTINCT p.user_id::text FROM pairs p WHERE p.recipient_in) AS recipient_ids,
	       -- A cosign counts when it was made in the range on a public card still in place, as in
	       -- the weekly thanks time (specs/014-weekly-thanks). The cosign row says the card is
	       -- public; the few cards that are gone are left out.
	       ARRAY(SELECT c.sender_id::text FROM counted c WHERE c.sender_in
	             UNION
	             SELECT p.user_id::text FROM pairs p WHERE p.recipient_in
	             UNION
	             SELECT co.user_id::text FROM rr_recognition_cosigns co
	             JOIN members m ON m.id = co.user_id
	             WHERE co.team_id = $1 AND co.created_at >= $2 AND co.created_at < $3 AND co.visibility = 'public'
	               AND NOT EXISTS (SELECT 1 FROM rr_recognitions r WHERE r.id = co.recognition_id AND r.post_missing_at IS NOT NULL)
	            ) AS participant_ids,
	       COUNT(*) FILTER (WHERE p.relation = 'up') AS up,
	       COUNT(*) FILTER (WHERE p.relation = 'down') AS down,
	       COUNT(*) FILTER (WHERE p.relation = 'peer') AS peer,
	       COUNT(*) FILTER (WHERE p.relation = 'unknown') AS unknown,
	       COUNT(*) FILTER (WHERE p.same_unit) AS same_unit,
	       COUNT(*) FILTER (WHERE NOT p.same_unit) AS cross_unit,
	       COUNT(*) FILTER (WHERE p.same_unit IS NULL) AS unknown_unit`

// analyticsDetails are the columns a range on screen adds to analyticsRead; $6 is the week starts.
const analyticsDetails = `,
	       (SELECT COALESCE(json_agg(json_build_object('sender_unit_id', f.sender_unit_id, 'recipient_unit_id', f.recipient_unit_id, 'count', f.n)), '[]')
	        FROM (SELECT cp.sender_unit_id, cp.recipient_unit_id, COUNT(*) AS n FROM counted_pairs cp
	              WHERE cp.sender_unit_id IS NOT NULL AND cp.recipient_unit_id IS NOT NULL
	              GROUP BY cp.sender_unit_id, cp.recipient_unit_id) f) AS flows,
	       (SELECT COALESCE(json_agg(json_build_object('id', n.value_id, 'count', n.n)), '[]')
	        FROM (SELECT rv.value_id, COUNT(*) AS n FROM rr_recognition_values rv
	              JOIN scoped s ON s.id = rv.recognition_id
	              WHERE rv.team_id = $1 AND rv.recognized_at >= $2 AND rv.recognized_at < $3
	              GROUP BY rv.value_id) n) AS named_values,
	       (SELECT COUNT(*) FROM scoped) - (SELECT COUNT(DISTINCT rv.recognition_id) FROM rr_recognition_values rv
	              JOIN scoped s ON s.id = rv.recognition_id
	              WHERE rv.team_id = $1 AND rv.recognized_at >= $2 AND rv.recognized_at < $3) AS no_value,
	       (SELECT COALESCE(json_agg(json_build_object('week', w.week, 'count', w.n)), '[]')
	        FROM (SELECT width_bucket(s.created_at, $6::bigint[]) AS week, COUNT(*) AS n FROM scoped s GROUP BY 1) w) AS weeks`

// AnalyticsCounts counts the team's recognitions in the range.
func (s *SQLStore) AnalyticsCounts(q AnalyticsQuery) (*AnalyticsCounts, error) {
	return s.analyticsCounts(q, analyticsPiece)
}

// analyticsSpan is one piece of a range, [from, to) in ms.
type analyticsSpan struct{ from, to int64 }

// analyticsSpans cuts [from, to) into pieces of at most piece ms.
func analyticsSpans(from, to, piece int64) []analyticsSpan {
	if piece < 1 || to <= from || to-from <= piece {
		return []analyticsSpan{{from, to}}
	}
	spans := []analyticsSpan{}
	for at := from; at < to; {
		end := to
		if to-at > piece {
			end = at + piece
		}
		spans = append(spans, analyticsSpan{at, end})
		at = end
	}
	return spans
}

// analyticsReading are the readers every analytics request shares: however many people open a
// long range at once, no more than analyticsReaders pieces are read side by side, and the host's
// database connections are left for everything else.
var analyticsReading = make(chan struct{}, analyticsReaders)

// readPieces runs read for the pieces 0..n-1, each holding one of the readers, and returns their
// errors by piece. After a piece fails, the pieces not yet started are left alone.
func readPieces(readers chan struct{}, n int, read func(i int) error) []error {
	errs := make([]error, n)
	var failed atomic.Bool
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		readers <- struct{}{}
		if failed.Load() {
			<-readers
			break
		}
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			if errs[i] = read(i); errs[i] != nil {
				failed.Store(true)
			}
			<-readers
		}(i)
	}
	wg.Wait()
	return errs
}

// analyticsCounts reads the range in pieces of piece ms, a few at a time, and adds them up.
func (s *SQLStore) analyticsCounts(q AnalyticsQuery, piece int64) (*AnalyticsCounts, error) {
	spans := analyticsSpans(q.From, q.To, piece)
	parts := make([]*analyticsPart, len(spans))
	for _, err := range readPieces(analyticsReading, len(spans), func(i int) (err error) {
		parts[i], err = s.analyticsPartOf(q, spans[i])
		return err
	}) {
		if err != nil {
			return nil, err
		}
	}

	counts := &AnalyticsCounts{}
	participants, recipients := map[string]bool{}, map[string]bool{}
	flows, named := map[[2]string]int{}, map[string]int{}
	weeks := make([]int, len(q.WeekStarts))
	for _, part := range parts {
		counts.Recognitions += part.Recognitions
		for _, id := range part.ParticipantIDs {
			participants[id] = true
		}
		for _, id := range part.RecipientIDs {
			recipients[id] = true
		}
		counts.Relations.Up += part.Up
		counts.Relations.Down += part.Down
		counts.Relations.Peer += part.Peer
		counts.Relations.Unknown += part.Unknown
		counts.SameUnit += part.Same
		counts.CrossUnit += part.Cross
		counts.UnknownUnit += part.UnknownUnit
		counts.NoValue += part.NoValue
		for _, f := range part.flows {
			flows[[2]string{f.SenderUnitID, f.RecipientUnitID}] += f.Count
		}
		for _, v := range part.values {
			named[v.ID] += v.Count
		}
		for _, w := range part.weeks {
			if w.Week >= 1 && w.Week <= len(weeks) {
				weeks[w.Week-1] += w.Count
			}
		}
	}
	counts.ParticipantIDs, counts.RecipientIDs = sortedKeys(participants), sortedKeys(recipients)
	if q.TotalsOnly {
		return counts, nil
	}
	counts.Weeks = weeks
	counts.Flows = make([]AnalyticsFlow, 0, len(flows))
	for units, n := range flows {
		counts.Flows = append(counts.Flows, AnalyticsFlow{SenderUnitID: units[0], RecipientUnitID: units[1], Count: n})
	}
	sort.Slice(counts.Flows, func(a, b int) bool {
		x, y := counts.Flows[a], counts.Flows[b]
		if x.Count != y.Count {
			return x.Count > y.Count
		}
		if x.SenderUnitID != y.SenderUnitID {
			return x.SenderUnitID < y.SenderUnitID
		}
		return x.RecipientUnitID < y.RecipientUnitID
	})
	var err error
	counts.Values, err = s.analyticsValuesOf(named)
	return counts, err
}

func sortedKeys(set map[string]bool) []string {
	keys := make([]string, 0, len(set))
	for key := range set {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

// analyticsValuesOf names the counted values, most named first; equal counts keep the order the
// values are shown in.
func (s *SQLStore) analyticsValuesOf(named map[string]int) ([]AnalyticsValue, error) {
	values := []AnalyticsValue{}
	if len(named) == 0 {
		return values, nil
	}
	ids := make([]string, 0, len(named))
	for id := range named {
		ids = append(ids, id)
	}
	if err := s.db.Select(&values,
		`SELECT v.id, v.name, 0 AS count FROM rr_values v WHERE v.id = ANY($1) ORDER BY v.sort_order, v.name, v.id`, pq.Array(ids)); err != nil {
		return nil, errors.Wrap(err, "failed to name values for analytics")
	}
	for i := range values {
		values[i].Count = named[values[i].ID]
	}
	sort.SliceStable(values, func(a, b int) bool { return values[a].Count > values[b].Count })
	return values, nil
}

// analyticsPart is what one piece of the range counted.
type analyticsPart struct {
	Recognitions   int            `db:"recognitions"`
	RecipientIDs   pq.StringArray `db:"recipient_ids"`
	ParticipantIDs pq.StringArray `db:"participant_ids"`
	AnalyticsRelations
	Same        int    `db:"same_unit"`
	Cross       int    `db:"cross_unit"`
	UnknownUnit int    `db:"unknown_unit"`
	Flows       []byte `db:"flows"`
	Values      []byte `db:"named_values"`
	NoValue     int    `db:"no_value"`
	Weeks       []byte `db:"weeks"`

	flows []struct {
		SenderUnitID    string `json:"sender_unit_id"`
		RecipientUnitID string `json:"recipient_unit_id"`
		Count           int    `json:"count"`
	}
	values []struct {
		ID    string `json:"id"`
		Count int    `json:"count"`
	}
	weeks []struct {
		Week  int `json:"week"`
		Count int `json:"count"`
	}
}

func (s *SQLStore) analyticsPartOf(q AnalyticsQuery, span analyticsSpan) (*analyticsPart, error) {
	members := q.Members
	if members == nil {
		members = []string{}
	}
	args := []any{q.TeamID, span.from, span.to, pq.Array(members), q.Scoped}
	query := analyticsRead
	if !q.TotalsOnly {
		// width_bucket needs a threshold; without weeks every bucket falls outside and is dropped.
		starts := q.WeekStarts
		if len(starts) == 0 {
			starts = []int64{0}
		}
		query += analyticsDetails
		args = append(args, pq.Array(starts))
	}
	part := &analyticsPart{}
	if err := s.db.Get(part, query+` FROM counted_pairs p`, args...); err != nil {
		return nil, errors.Wrap(err, "failed to count recognitions for analytics")
	}
	if q.TotalsOnly {
		return part, nil
	}
	if err := json.Unmarshal(part.Flows, &part.flows); err != nil {
		return nil, errors.Wrap(err, "failed to read unit flows for analytics")
	}
	if err := json.Unmarshal(part.Values, &part.values); err != nil {
		return nil, errors.Wrap(err, "failed to read values for analytics")
	}
	if err := json.Unmarshal(part.Weeks, &part.weeks); err != nil {
		return nil, errors.Wrap(err, "failed to read weeks for analytics")
	}
	return part, nil
}
