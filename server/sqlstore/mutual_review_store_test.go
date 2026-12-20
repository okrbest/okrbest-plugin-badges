package sqlstore

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// Tests for the mutual review list (specs/021-abuse-review).

func TestMutualReviewMigrationRoundTrip(t *testing.T) {
	s := newTestStore(t)
	down, err := Assets.ReadFile("migrations/000014_mutual_reviews.down.sql")
	require.NoError(t, err)
	up, err := Assets.ReadFile("migrations/000014_mutual_reviews.up.sql")
	require.NoError(t, err)
	table := func() (n int) {
		require.NoError(t, s.db.Get(&n, `SELECT count(*) FROM information_schema.tables
			WHERE table_schema = current_schema() AND table_name = 'rr_mutual_reviews'`))
		return n
	}
	audit := func(id, category, action string) error {
		_, err := s.db.Exec(`INSERT INTO rr_audit_log (id, team_id, category, action, entity_type, entity_id, created_at)
			VALUES ($1, 'team1', $2, $3, 'x', 'x', 1)`, id, category, action)
		return err
	}
	require.Equal(t, 1, table())
	require.NoError(t, audit("n1", "review", "mutual_reviewed"))
	require.Error(t, audit("n2", "reviews", "mutual_reviewed"), "unknown category")
	require.Error(t, audit("n3", "review", "mutual_unreviewed"), "unknown action")

	_, err = s.db.Exec(string(down))
	require.NoError(t, err, "down works with review lines")
	require.Equal(t, 0, table())
	require.Error(t, audit("n4", "review", "points_adjusted"))
	require.Error(t, audit("n5", "settings", "mutual_reviewed"))
	old := append([]string{"settlement_manager_added", "settlement_manager_removed"}, auditActions012...)
	for i, action := range old {
		require.NoError(t, audit(fmt.Sprintf("d%d", i), "settings", action), action)
	}

	_, err = s.db.Exec(string(up))
	require.NoError(t, err)
	require.Equal(t, 1, table())
	for i, action := range old {
		require.NoError(t, audit(fmt.Sprintf("u%d", i), "settings", action), action)
	}
	for i, category := range []string{"adjustment", "settings", "reward", "redemption", "recognition", "review"} {
		require.NoError(t, audit(fmt.Sprintf("c%d", i), category, "points_adjusted"), category)
	}
}

func TestMutualReviewTableRules(t *testing.T) {
	s := newTestStore(t)
	add := func(a, b string) error {
		_, err := s.db.Exec(`INSERT INTO rr_mutual_reviews (team_id, user_a, user_b, through_at) VALUES ('t1', $1, $2, 1)`, a, b)
		return err
	}
	require.NoError(t, add("1a", "a1"))
	require.Error(t, add("1a", "a1"), "one row for a pair")
	require.Error(t, add("b", "a"), "the smaller ID comes first")
	require.Error(t, add("a", "a"))
}

func TestAuditLinesFindBothPeopleOfAReview(t *testing.T) {
	s := newTestStore(t)
	tx, err := s.db.Beginx()
	require.NoError(t, err)
	require.NoError(t, addAuditLines(tx,
		AuditLine{TeamID: "t1", ActorID: "admin", SubjectID: "u1", Category: AuditCategoryReview,
			Action: AuditActionMutualReviewed, EntityType: "user", EntityID: "u2", CreatedAt: 2},
		AuditLine{TeamID: "t1", ActorID: "admin", SubjectID: "u3", Category: AuditCategoryAdjustment,
			Action: AuditActionPointsAdjusted, EntityType: "adjustment", EntityID: "u2", CreatedAt: 1},
	))
	require.NoError(t, tx.Commit())
	require.True(t, IsAuditCategory(AuditCategoryReview))

	for _, person := range []string{"u1", "u2"} {
		lines, err := s.ListAuditLines("t1", AuditFilter{UserID: person}, nil, 50)
		require.NoError(t, err)
		require.Len(t, lines, 1, person)
		require.Equal(t, AuditActionMutualReviewed, lines[0].Action)
	}
}

// exchange writes a recognition from sender to each recipient, at a time, straight into the tables.
type exchange struct {
	id, team, sender string
	to               []string
	points           int
	private          bool
	at               int64
}

func addExchanges(t *testing.T, s *SQLStore, list ...exchange) {
	t.Helper()
	for _, e := range list {
		team, visibility := e.team, RecognitionPublic
		if team == "" {
			team = "t1"
		}
		if e.private {
			visibility = RecognitionPrivate
		}
		_, err := s.db.Exec(`INSERT INTO rr_recognitions (id, team_id, sender_id, message, visibility, created_at)
			VALUES ($1, $2, $3, 'thanks', $4, $5)`, e.id, team, e.sender, visibility, e.at)
		require.NoError(t, err)
		for _, to := range e.to {
			_, err = s.db.Exec(`INSERT INTO rr_recognition_recipients (recognition_id, user_id, points) VALUES ($1, $2, $3)`, e.id, to, e.points)
			require.NoError(t, err)
		}
	}
}

// swaps makes ab exchanges from a to b and ba from b to a, 10P each, one a millisecond from at.
func swaps(prefix, a, b string, ab, ba int, at int64) []exchange {
	out := []exchange{}
	for i := 0; i < ab+ba; i++ {
		e := exchange{id: fmt.Sprintf("%s%02d", prefix, i), sender: a, to: []string{b}, points: 10, at: at + int64(i)}
		if i >= ab {
			e.sender, e.to = b, []string{a}
		}
		out = append(out, e)
	}
	return out
}

func mutualPairs(t *testing.T, s *SQLStore, since int64) []MutualPair {
	t.Helper()
	list, err := s.ListMutualPairs("t1", since, nil, 50)
	require.NoError(t, err)
	out := []MutualPair{}
	for _, p := range list {
		out = append(out, *p)
	}
	return out
}

func TestMutualPairsMeetTheCriteria(t *testing.T) {
	s := newTestStore(t)
	addExchanges(t, s, swaps("a", "u2", "u1", 3, 2, 1000)...) // the bigger ID sends more
	addExchanges(t, s, swaps("b", "v1", "v2", 5, 1, 2000)...) // one way
	addExchanges(t, s, swaps("c", "w1", "w2", 2, 2, 3000)...) // four
	addExchanges(t, s, swaps("d", "x1", "x2", 2, 3, 4000)...)

	require.Equal(t, []MutualPair{
		{UserA: "x1", UserB: "x2", CountAB: 2, PointsAB: 20, CountBA: 3, PointsBA: 30, LastAt: 4004},
		{UserA: "u1", UserB: "u2", CountAB: 2, PointsAB: 20, CountBA: 3, PointsBA: 30, LastAt: 1004},
	}, mutualPairs(t, s, 0))
}

func TestMutualPairsCountOnlyPublicRecognitionsWithPoints(t *testing.T) {
	s := newTestStore(t)
	addExchanges(t, s, swaps("a", "u1", "u2", 2, 2, 1000)...)
	addExchanges(t, s,
		exchange{id: "private", sender: "u1", to: []string{"u2"}, points: 30, private: true, at: 2000},
		exchange{id: "nopoints", sender: "u1", to: []string{"u2"}, at: 2001},
		exchange{id: "elsewhere", team: "t2", sender: "u1", to: []string{"u2"}, points: 30, at: 2002},
		exchange{id: "other", sender: "u1", to: []string{"u3"}, points: 30, at: 2003},
	)
	require.Empty(t, mutualPairs(t, s, 0))

	addExchanges(t, s, exchange{id: "group", sender: "u1", to: []string{"u3", "u2", "u4"}, points: 5, at: 3000})
	require.Equal(t, []MutualPair{{UserA: "u1", UserB: "u2", CountAB: 3, PointsAB: 25, CountBA: 2, PointsBA: 20, LastAt: 3000}},
		mutualPairs(t, s, 0), "a recognition for several people counts once for each of them")
}

func TestMutualPairsFollowCancelAndHide(t *testing.T) {
	s := newTestStore(t)
	addExchanges(t, s, swaps("a", "u1", "u2", 3, 2, 1000)...)
	require.NoError(t, s.MarkRecognitionPostMissing("a00", 9999))
	require.Len(t, mutualPairs(t, s, 0), 1, "a hidden card keeps its points, so it counts")

	require.NoError(t, s.CancelRecognition("a01", 0))
	require.Empty(t, mutualPairs(t, s, 0), "a canceled recognition is gone")
}

func TestMutualPairsWindow(t *testing.T) {
	s := newTestStore(t)
	addExchanges(t, s, swaps("a", "u1", "u2", 3, 2, 1000)...)
	require.Len(t, mutualPairs(t, s, 1000), 1, "the start is inside")
	require.Empty(t, mutualPairs(t, s, 1001))
}

func TestMutualPairsCountAfterTheReview(t *testing.T) {
	s := newTestStore(t)
	addExchanges(t, s, swaps("a", "u1", "u2", 3, 2, 1000)...)
	_, err := s.db.Exec(`INSERT INTO rr_mutual_reviews (team_id, user_a, user_b, through_at) VALUES ('t1', 'u1', 'u2', 1004), ('t2', 'u1', 'u2', 9999)`)
	require.NoError(t, err)
	require.Empty(t, mutualPairs(t, s, 0))

	addExchanges(t, s, swaps("b", "u1", "u2", 2, 2, 2000)...)
	require.Empty(t, mutualPairs(t, s, 0), "four since the review")
	addExchanges(t, s, exchange{id: "b99", sender: "u1", to: []string{"u2"}, points: 1, at: 3000})
	require.Equal(t, []MutualPair{{UserA: "u1", UserB: "u2", CountAB: 3, PointsAB: 21, CountBA: 2, PointsBA: 20, LastAt: 3000}},
		mutualPairs(t, s, 0))
}

func TestMutualPairsPages(t *testing.T) {
	s := newTestStore(t)
	for i := range 5 { // all end at the same time
		addExchanges(t, s, swaps(fmt.Sprintf("p%d", i), fmt.Sprintf("a%d", i/2), fmt.Sprintf("b%d", i), 3, 2, 1000)...)
	}
	addExchanges(t, s, swaps("q", "z1", "z2", 3, 2, 500)...)
	seen := []string{}
	var after *MutualCursor
	for {
		page, err := s.ListMutualPairs("t1", 0, after, 2)
		require.NoError(t, err)
		if len(page) == 0 {
			break
		}
		for _, p := range page {
			seen = append(seen, p.UserA+p.UserB)
		}
		last := page[len(page)-1]
		after = &MutualCursor{LastAt: last.LastAt, UserA: last.UserA, UserB: last.UserB}
	}
	require.Equal(t, []string{"a0b0", "a0b1", "a1b2", "a1b3", "a2b4", "z1z2"}, seen)
}

func TestMutualRecognitions(t *testing.T) {
	s := newTestStore(t)
	addExchanges(t, s, swaps("a", "u1", "u2", 3, 2, 1000)...)
	addExchanges(t, s,
		exchange{id: "private", sender: "u1", to: []string{"u2"}, points: 30, private: true, at: 1001},
		exchange{id: "other", sender: "u1", to: []string{"u3"}, points: 30, at: 1002},
		exchange{id: "later", sender: "u2", to: []string{"u1", "u3"}, points: 7, at: 2000},
	)
	read := func(since, through int64, before *RecognitionCursor, limit int) []MutualRecognition {
		list, err := s.ListMutualRecognitions("t1", "u1", "u2", since, through, before, limit)
		require.NoError(t, err)
		out := []MutualRecognition{}
		for _, r := range list {
			out = append(out, *r)
		}
		return out
	}
	first := read(0, 1004, nil, 2)
	require.Equal(t, []MutualRecognition{
		{ID: "a04", SenderID: "u2", RecipientID: "u1", Points: 10, CreatedAt: 1004},
		{ID: "a03", SenderID: "u2", RecipientID: "u1", Points: 10, CreatedAt: 1003},
	}, first, "what was counted up to the row the admin sees")
	rest := read(0, 1004, &RecognitionCursor{CreatedAt: 1003, ID: "a03"}, 10)
	require.Len(t, rest, 3)
	require.Equal(t, MutualRecognition{ID: "a02", SenderID: "u1", RecipientID: "u2", Points: 10, CreatedAt: 1002}, rest[0])
	require.Equal(t, "later", read(0, 2000, nil, 1)[0].ID)
	require.Len(t, read(1001, 1004, nil, 10), 4, "inside the window only")

	_, err := s.db.Exec(`INSERT INTO rr_mutual_reviews (team_id, user_a, user_b, through_at) VALUES ('t1', 'u1', 'u2', 1003)`)
	require.NoError(t, err)
	require.Len(t, read(0, 2000, nil, 10), 2, "after the review only")
}

// SC-004: 1,000 people and 10,000 recognitions in the window.
func TestMutualPairsAreFastEnough(t *testing.T) {
	s := newTestStore(t)
	_, err := s.db.Exec(`INSERT INTO rr_recognitions (id, team_id, sender_id, message, visibility, created_at)
		SELECT 'r' || i, 't1', 'u' || (i % 1000), 'thanks', 'public', i FROM generate_series(1, 10000) i`)
	require.NoError(t, err)
	_, err = s.db.Exec(`INSERT INTO rr_recognition_recipients (recognition_id, user_id, points)
		SELECT 'r' || i, 'u' || ((i % 1000 + 1 + (i / 1000) * 37) % 1000), 10 FROM generate_series(1, 10000) i`)
	require.NoError(t, err)
	addExchanges(t, s, swaps("a", "u1x", "u2x", 3, 2, 20000)...)
	start := time.Now()
	require.Len(t, mutualPairs(t, s, 0), 1)
	require.Less(t, time.Since(start), 2*time.Second)
}

func reviewOf(through int64) MutualReviewRequest {
	return MutualReviewRequest{TeamID: "t1", UserA: "u1", UserB: "u2", ActorID: "admin", ThroughAt: through}
}

func reviewLines(t *testing.T, s *SQLStore) []*AuditLine {
	t.Helper()
	lines, err := s.ListAuditLines("t1", AuditFilter{Category: AuditCategoryReview}, nil, 50)
	require.NoError(t, err)
	return lines
}

func reviewedThrough(t *testing.T, s *SQLStore) []int64 {
	t.Helper()
	var at []int64
	require.NoError(t, s.db.Select(&at, `SELECT through_at FROM rr_mutual_reviews WHERE team_id = 't1'`))
	return at
}

func TestReviewTakesThePairOffTheList(t *testing.T) {
	s := newTestStore(t)
	addExchanges(t, s, swaps("a", "u1", "u2", 3, 2, 1000)...)
	req := reviewOf(1004)
	req.Note = "same project"
	require.NoError(t, s.ReviewMutualPair(req))
	require.Empty(t, mutualPairs(t, s, 0))

	lines := reviewLines(t, s)
	require.Len(t, lines, 1)
	l := lines[0]
	require.Equal(t, []string{"admin", "u1", "user", "u2", AuditActionMutualReviewed},
		[]string{l.ActorID, l.SubjectID, l.EntityType, l.EntityID, l.Action})
	require.JSONEq(t, `{"count_ab": 3, "points_ab": 30, "count_ba": 2, "points_ba": 20, "through_at": 1004, "note": "same project"}`,
		string(l.Detail.(json.RawMessage)))
	require.Positive(t, l.CreatedAt)

	addExchanges(t, s, swaps("b", "u1", "u2", 2, 2, 2000)...)
	require.Empty(t, mutualPairs(t, s, 0), "four more")
	addExchanges(t, s, exchange{id: "b99", sender: "u1", to: []string{"u2"}, points: 10, at: 3000})
	require.Len(t, mutualPairs(t, s, 0), 1, "five more")
	require.NoError(t, s.ReviewMutualPair(reviewOf(3000)))
	lines = reviewLines(t, s)
	require.Len(t, lines, 2)
	require.NotContains(t, string(lines[0].Detail.(json.RawMessage)), "note", "no note, no key")
}

func TestReviewCoversOnlyWhatTheAdminSaw(t *testing.T) {
	s := newTestStore(t)
	addExchanges(t, s, swaps("a", "u1", "u2", 3, 2, 1000)...)
	addExchanges(t, s, swaps("b", "u1", "u2", 3, 2, 2000)...) // arrived after the list was read
	require.NoError(t, s.ReviewMutualPair(reviewOf(1004)))
	require.Equal(t, []int64{1004}, reviewedThrough(t, s))
	require.Equal(t, []MutualPair{{UserA: "u1", UserB: "u2", CountAB: 3, PointsAB: 30, CountBA: 2, PointsBA: 20, LastAt: 2004}},
		mutualPairs(t, s, 0))

	require.NoError(t, s.ReviewMutualPair(reviewOf(1<<60)))
	require.Equal(t, []int64{2004}, reviewedThrough(t, s), "a time in the future reviews no future recognition")
}

func TestReviewRefusesWhatIsNotListed(t *testing.T) {
	s := newTestStore(t)
	addExchanges(t, s, swaps("a", "u1", "u2", 3, 2, 1000)...)

	late := reviewOf(1004)
	late.Since = 1001
	for name, req := range map[string]MutualReviewRequest{"too few so far": reviewOf(1003), "left the window": late} {
		require.ErrorIs(t, s.ReviewMutualPair(req), ErrMutualNotListed, name)
		require.ErrorIs(t, s.CheckMutualPair("t1", "u1", "u2", req.Since, req.ThroughAt), ErrMutualNotListed, name)
	}
	require.Empty(t, reviewedThrough(t, s), "a refusal leaves no row")

	require.NoError(t, s.CheckMutualPair("t1", "u1", "u2", 0, 1004))
	require.NoError(t, s.ReviewMutualPair(reviewOf(1004)))
	require.ErrorIs(t, s.ReviewMutualPair(reviewOf(1004)), ErrMutualAlreadyReviewed)
	require.ErrorIs(t, s.CheckMutualPair("t1", "u1", "u2", 0, 1004), ErrMutualAlreadyReviewed)
	addExchanges(t, s, exchange{id: "b1", sender: "u1", to: []string{"u2"}, points: 10, at: 2000})
	require.ErrorIs(t, s.ReviewMutualPair(reviewOf(2000)), ErrMutualNotListed)
	require.Equal(t, []int64{1004}, reviewedThrough(t, s))
	require.Len(t, reviewLines(t, s), 1)
}

func TestReviewsAtTheSameTimeLeaveOneLine(t *testing.T) {
	s := newTestStore(t)
	addExchanges(t, s, swaps("a", "u1", "u2", 3, 2, 1000)...)
	errs := make(chan error, 8)
	for i := range 8 {
		go func() {
			req := reviewOf(1004)
			req.ActorID = fmt.Sprintf("admin%d", i)
			errs <- s.ReviewMutualPair(req)
		}()
	}
	done := 0
	for range 8 {
		if err := <-errs; err == nil {
			done++
		} else {
			require.ErrorIs(t, err, ErrMutualAlreadyReviewed)
		}
	}
	require.Equal(t, 1, done)
	require.Len(t, reviewLines(t, s), 1)
}

func TestReviewIsUndoneWhenTheAuditLineFails(t *testing.T) {
	s := newTestStore(t)
	addExchanges(t, s, swaps("a", "u1", "u2", 3, 2, 1000)...)
	failAuditWrites(t, s)
	require.Error(t, s.ReviewMutualPair(reviewOf(1004)))
	require.Empty(t, reviewedThrough(t, s))
	require.Len(t, mutualPairs(t, s, 0), 1)
}
