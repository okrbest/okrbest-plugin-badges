package sqlstore

import (
	"errors"
	"fmt"
	"math"
	"math/rand"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/stretchr/testify/require"
)

// Admin analytics counts (specs/026-admin-analytics/data-model.md, research R3, R4).

func analyticsQuery(members ...string) AnalyticsQuery {
	return AnalyticsQuery{TeamID: "team1", From: 1000, To: 2000, Members: members, WeekStarts: []int64{1000}}
}

func TestAnalyticsCountsRecognitionsAndPeople(t *testing.T) {
	s := newTestStore(t)
	putRecognition(t, s, "team1", "a", RecognitionPublic, 1000, []string{"b", "c"}, nil, "m")
	putRecognition(t, s, "team1", "b", RecognitionPrivate, 1999, []string{"a"}, nil, "m")
	left := putRecognition(t, s, "team1", "gone", RecognitionPublic, 1500, []string{"gone2"}, nil, "m")
	cosign(t, s, left, "d", 1600)
	putRecognition(t, s, "team1", "e", RecognitionPublic, 999, []string{"f"}, nil, "before")
	putRecognition(t, s, "team1", "e", RecognitionPublic, 2000, []string{"f"}, nil, "after")
	putRecognition(t, s, "team2", "e", RecognitionPublic, 1500, []string{"f"}, nil, "other team")

	got, err := s.AnalyticsCounts(analyticsQuery("a", "b", "c", "d", "e", "f"))
	require.NoError(t, err)
	require.Equal(t, 3, got.Recognitions, "people who left still count as recognitions")
	require.Equal(t, []string{"a", "b", "c", "d"}, got.ParticipantIDs, "senders, recipients and cosigners among the members, once each")
	require.Equal(t, []string{"a", "b", "c"}, got.RecipientIDs)
}

func TestAnalyticsSkipsAwardCardsAndDeletedCards(t *testing.T) {
	s := newTestStore(t)
	c := openAwardCycle(t, s, createAwardProgram(t, s, "team1", "이달의 동료"), time.Hour)
	award := putRecognition(t, s, "team1", "bot", RecognitionPublic, 1200, []string{"a"}, nil, "사유")
	_, err := s.db.Exec(`INSERT INTO rr_award_winners (cycle_id, user_id, recognition_id) VALUES ($1, 'a', $2)`, c.ID, award)
	require.NoError(t, err)
	deleted := putRecognition(t, s, "team1", "b", RecognitionPublic, 1300, []string{"c"}, nil, "m")
	_, err = s.db.Exec(`UPDATE rr_recognitions SET post_missing_at = 1400 WHERE id = $1`, deleted)
	require.NoError(t, err)
	cosign(t, s, deleted, "d", 1500)
	old := putRecognition(t, s, "team1", "x", RecognitionPublic, 500, []string{"y"}, nil, "m")
	cosign(t, s, old, "e", 1500)
	cosign(t, s, old, "f", 2000)
	cosign(t, s, award, "g", 1500)

	got, err := s.AnalyticsCounts(analyticsQuery("a", "b", "c", "d", "e", "f", "g", "bot"))
	require.NoError(t, err)
	require.Equal(t, 0, got.Recognitions)
	require.Equal(t, []string{"e", "g"}, got.ParticipantIDs,
		"a cosign in the range on a live card counts, whenever the card was made and also on an award card, as in the weekly thanks time")
	require.Empty(t, got.RecipientIDs)
}

func TestAnalyticsScopedCountsOnlyWhatTheMembersTookPartIn(t *testing.T) {
	s := newTestStore(t)
	putRecognition(t, s, "team1", "a", RecognitionPublic, 1100, []string{"x"}, nil, "sent by a member")
	putRecognition(t, s, "team1", "x", RecognitionPublic, 1200, []string{"y", "b"}, nil, "received by a member")
	outside := putRecognition(t, s, "team1", "x", RecognitionPublic, 1300, []string{"y"}, nil, "outside")
	cosign(t, s, outside, "b", 1400)
	cosign(t, s, outside, "z", 1400)

	q := analyticsQuery("a", "b")
	q.Scoped = true
	got, err := s.AnalyticsCounts(q)
	require.NoError(t, err)
	require.Equal(t, 2, got.Recognitions)
	require.Equal(t, []string{"a", "b"}, got.ParticipantIDs)
	require.Equal(t, []string{"b"}, got.RecipientIDs)

	q.Members = nil
	got, err = s.AnalyticsCounts(q)
	require.NoError(t, err)
	require.Equal(t, 0, got.Recognitions, "no members, nothing in scope")
	require.Empty(t, got.ParticipantIDs)
}

func TestAnalyticsCountsValues(t *testing.T) {
	s := newTestStore(t)
	a := addValue(t, s, "team1", "Ownership")
	b := addValue(t, s, "team1", "Bias for action")
	unused := addValue(t, s, "team1", "Unused")
	for i := 0; i < 5; i++ {
		putRecognition(t, s, "team1", "a", RecognitionPublic, 1100, []string{"b"}, []string{a.ID}, "m")
	}
	putRecognition(t, s, "team1", "a", RecognitionPrivate, 1100, []string{"b"}, []string{a.ID, b.ID}, "m")
	putRecognition(t, s, "team1", "a", RecognitionPublic, 1100, []string{"b"}, []string{a.ID, b.ID}, "m")
	for i := 0; i < 3; i++ {
		putRecognition(t, s, "team1", "a", RecognitionPublic, 1100, []string{"b", "c"}, nil, "m")
	}
	putRecognition(t, s, "team1", "a", RecognitionPublic, 900, []string{"b"}, []string{b.ID}, "before")
	_, err := s.db.Exec(`UPDATE rr_values SET active = false WHERE id = $1`, b.ID)
	require.NoError(t, err)

	got, err := s.AnalyticsCounts(analyticsQuery("a", "b", "c"))
	require.NoError(t, err)
	require.Equal(t, []AnalyticsValue{{ID: a.ID, Name: "Ownership", Count: 7}, {ID: b.ID, Name: "Bias for action", Count: 2}}, got.Values,
		"most named first; a value no longer in use still counts; one never named is left out")
	require.Equal(t, 3, got.NoValue)
	require.NotContains(t, got.Values, AnalyticsValue{ID: unused.ID, Name: "Unused"})
}

func orgRecord(relation string, same *bool, senderUnit, recipientUnit string) RecipientOrg {
	rec := RecipientOrg{Relation: relation, SameUnit: same}
	if senderUnit != "" {
		rec.SenderUnitID = &senderUnit
	}
	if recipientUnit != "" {
		rec.RecipientUnitID = &recipientUnit
	}
	return rec
}

func putRecognitionWithOrg(t *testing.T, s *SQLStore, senderID string, at int64, org map[string]RecipientOrg) string {
	t.Helper()
	recipients := make([]string, 0, len(org))
	for id := range org {
		recipients = append(recipients, id)
	}
	r := Recognition{ID: model.NewId(), TeamID: "team1", SenderID: senderID, Message: "m", Visibility: RecognitionPublic, CreatedAt: at, RecipientOrg: org}
	require.NoError(t, s.CreateRecognition(r, recipients, nil))
	return r.ID
}

func TestAnalyticsCountsRelationsAndUnits(t *testing.T) {
	s := newTestStore(t)
	yes, no := true, false
	putRecognitionWithOrg(t, s, "a", 1100, map[string]RecipientOrg{
		"b": orgRecord(RelationPeer, &yes, "dev", "dev"),
		"c": orgRecord(RelationUp, &no, "dev", "design"),
	})
	putRecognitionWithOrg(t, s, "a", 1200, map[string]RecipientOrg{"c": orgRecord(RelationUp, &no, "dev", "design")})
	putRecognitionWithOrg(t, s, "b", 1300, map[string]RecipientOrg{"a": orgRecord(RelationDown, &yes, "dev", "dev")})
	putRecognitionWithOrg(t, s, "c", 1400, map[string]RecipientOrg{"a": orgRecord(RelationUnknown, nil, "design", "")})
	putRecognition(t, s, "team1", "a", RecognitionPublic, 1500, []string{"b"}, nil, "no org record")
	putRecognitionWithOrg(t, s, "a", 900, map[string]RecipientOrg{"b": orgRecord(RelationPeer, &yes, "dev", "dev")})

	got, err := s.AnalyticsCounts(analyticsQuery("a", "b", "c"))
	require.NoError(t, err)
	require.Equal(t, AnalyticsRelations{Up: 2, Down: 1, Peer: 1, Unknown: 2}, got.Relations, "one for each recipient")
	require.Equal(t, 2, got.SameUnit)
	require.Equal(t, 2, got.CrossUnit)
	require.Equal(t, 2, got.UnknownUnit)
	require.Equal(t, []AnalyticsFlow{
		{SenderUnitID: "dev", RecipientUnitID: "design", Count: 2},
		{SenderUnitID: "dev", RecipientUnitID: "dev", Count: 2},
	}, got.Flows, "pairs with both units, most first and then by unit")
}

func TestAnalyticsScopedCountsPairsOfTheMembers(t *testing.T) {
	s := newTestStore(t)
	no := false
	putRecognitionWithOrg(t, s, "x", 1100, map[string]RecipientOrg{
		"a": orgRecord(RelationPeer, &no, "ops", "dev"),
		"y": orgRecord(RelationUp, &no, "ops", "sales"),
	})

	q := analyticsQuery("a")
	q.Scoped = true
	got, err := s.AnalyticsCounts(q)
	require.NoError(t, err)
	require.Equal(t, 1, got.Recognitions)
	require.Equal(t, AnalyticsRelations{Peer: 1}, got.Relations, "only the pair a member is in")
	require.Equal(t, []AnalyticsFlow{{SenderUnitID: "ops", RecipientUnitID: "dev", Count: 1}}, got.Flows)
}

func TestAnalyticsCountsWeeks(t *testing.T) {
	s := newTestStore(t)
	for _, at := range []int64{1000, 1099, 1100, 1300, 1999} {
		putRecognition(t, s, "team1", "a", RecognitionPublic, at, []string{"b"}, nil, "m")
	}
	putRecognition(t, s, "team1", "a", RecognitionPublic, 999, []string{"b"}, nil, "before")
	putRecognition(t, s, "team1", "a", RecognitionPublic, 2000, []string{"b"}, nil, "after")

	q := analyticsQuery("a", "b")
	q.WeekStarts = []int64{1000, 1100, 1200, 1300}
	got, err := s.AnalyticsCounts(q)
	require.NoError(t, err)
	require.Equal(t, []int{2, 1, 0, 2}, got.Weeks, "a week starts at its boundary; an empty week is 0")
	require.Equal(t, 5, got.Recognitions)
}

// The range before the one on screen: the same totals, without the details (specs/029-performance).
func TestAnalyticsTotalsOnlyKeepsTheTotals(t *testing.T) {
	s := newTestStore(t)
	v := addValue(t, s, "team1", "Ownership")
	first := putRecognition(t, s, "team1", "a", RecognitionPublic, 1000, []string{"b", "c"}, []string{v.ID}, "m")
	putRecognition(t, s, "team1", "b", RecognitionPrivate, 1500, []string{"a"}, nil, "m")
	putRecognition(t, s, "team1", "x", RecognitionPublic, 1700, []string{"y"}, nil, "others")
	cosign(t, s, first, "d", 1600)
	_, err := s.db.Exec(`UPDATE rr_recognition_recipients SET relation = 'peer', same_unit = true, sender_unit_id = 'u1', recipient_unit_id = 'u1'
		WHERE recognition_id = $1`, first)
	require.NoError(t, err)

	for _, scoped := range []bool{false, true} {
		q := analyticsQuery("a", "b", "c", "d")
		q.Scoped, q.WeekStarts = scoped, []int64{1000}
		full, err := s.AnalyticsCounts(q)
		require.NoError(t, err)
		q.TotalsOnly = true
		got, err := s.AnalyticsCounts(q)
		require.NoError(t, err)

		require.Equal(t, 3-map[bool]int{false: 0, true: 1}[scoped], full.Recognitions, "scoped=%v", scoped)
		require.Equal(t, 2, full.Relations.Peer)
		require.NotEmpty(t, full.Values)
		require.NotEmpty(t, full.Flows)
		want := *full
		want.Flows, want.Values, want.NoValue, want.Weeks = nil, nil, 0, nil
		require.Equal(t, &want, got, "scoped=%v", scoped)
	}
}

// A long range is read in pieces and put together; the result is what one read gives
// (specs/029-performance).
func TestAnalyticsReadInPiecesMatchesOneRead(t *testing.T) {
	s := newTestStore(t)
	rng := rand.New(rand.NewSource(29)) //nolint:gosec // test data
	people := make([]string, 14)
	for i := range people {
		people[i] = fmt.Sprintf("p%02d", i)
	}
	values := []string{}
	for _, name := range []string{"Aa", "Bb", "Cc"} {
		values = append(values, addValue(t, s, "team1", name).ID)
	}
	units := []string{"dev", "design", "sales"}
	relations := []string{RelationUp, RelationDown, RelationPeer, RelationUnknown}
	for i := 0; i < 160; i++ {
		at := int64(900 + rng.Intn(1300))
		org := map[string]RecipientOrg{}
		for n := 1 + rng.Intn(2); len(org) < n; {
			sender, recipient := units[rng.Intn(len(units))], units[rng.Intn(len(units))]
			same := sender == recipient
			org[people[rng.Intn(len(people))]] = RecipientOrg{
				Relation: relations[rng.Intn(len(relations))], SameUnit: &same, SenderUnitID: &sender, RecipientUnitID: &recipient,
			}
		}
		id := putRecognitionWithOrg(t, s, people[rng.Intn(len(people))], at, org)
		for n := rng.Intn(3); n > 0; n-- {
			_, err := s.db.Exec(`INSERT INTO rr_recognition_values (recognition_id, value_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`,
				id, values[rng.Intn(len(values))])
			require.NoError(t, err)
		}
		// A cosign comes later than its recognition, often in another piece or after the range.
		for n := rng.Intn(3); n > 0; n-- {
			_, err := s.AddCosign(id, people[rng.Intn(len(people))], at+int64(rng.Intn(600)))
			require.NoError(t, err)
		}
		if rng.Intn(12) == 0 {
			_, err := s.db.Exec(`UPDATE rr_recognitions SET post_missing_at = 1 WHERE id = $1`, id)
			require.NoError(t, err)
		}
	}

	for _, q := range []AnalyticsQuery{
		{TeamID: "team1", From: 1000, To: 2000, Members: people, WeekStarts: []int64{1000, 1300, 1600, 1900}},
		{TeamID: "team1", From: 1000, To: 2000, Members: people[:4], Scoped: true, WeekStarts: []int64{1000, 1500}},
		{TeamID: "team1", From: 1000, To: 2000, Members: people[:9], Scoped: true, TotalsOnly: true},
		{TeamID: "team1", From: 950, To: 2150, Members: people[3:]},
	} {
		whole, err := s.analyticsCounts(q, math.MaxInt64)
		require.NoError(t, err)
		require.Greater(t, whole.Recognitions, 20, "the data exercises the counts")
		for _, piece := range []int64{1000, 250, 97, 13} {
			got, err := s.analyticsCounts(q, piece)
			require.NoError(t, err)
			require.Equal(t, whole, got, "pieces of %d, scoped=%v", piece, q.Scoped)
		}
	}
}

// Every request shares the same few readers, so many people opening a long range at once do
// not take a connection each per piece (review of 029).
func TestAnalyticsPiecesShareTheReaders(t *testing.T) {
	readers := make(chan struct{}, 3)
	var running, most, done int32
	var wg sync.WaitGroup
	for request := 0; request < 6; request++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs := readPieces(readers, 5, func(int) error {
				now := atomic.AddInt32(&running, 1)
				for {
					seen := atomic.LoadInt32(&most)
					if now <= seen || atomic.CompareAndSwapInt32(&most, seen, now) {
						break
					}
				}
				time.Sleep(2 * time.Millisecond)
				atomic.AddInt32(&running, -1)
				atomic.AddInt32(&done, 1)
				return nil
			})
			for _, err := range errs {
				require.NoError(t, err)
			}
		}()
	}
	wg.Wait()
	require.Equal(t, int32(30), done, "every piece of every request is read")
	require.LessOrEqual(t, most, int32(3), "never more at once than there are readers")
	require.Equal(t, int32(3), most, "and they do read side by side")
}

// After a piece fails, the pieces not yet started are left alone.
func TestAnalyticsPiecesStopAfterAFailure(t *testing.T) {
	var started int32
	errs := readPieces(make(chan struct{}, 1), 8, func(i int) error {
		atomic.AddInt32(&started, 1)
		if i == 1 {
			return errors.New("boom")
		}
		return nil
	})
	require.Error(t, errs[1])
	require.Equal(t, int32(2), started)
}

func TestAnalyticsSpansCoverTheRangeOnce(t *testing.T) {
	require.Equal(t, []analyticsSpan{{10, 20}}, analyticsSpans(10, 20, 10))
	require.Equal(t, []analyticsSpan{{10, 20}, {20, 21}}, analyticsSpans(10, 21, 10))
	require.Equal(t, []analyticsSpan{{5, 5}}, analyticsSpans(5, 5, 10), "an empty range is one empty piece")
	require.Equal(t, []analyticsSpan{{9, 5}}, analyticsSpans(9, 5, 10))
	far := analyticsSpans(math.MaxInt64-25, math.MaxInt64, 10)
	require.Equal(t, []analyticsSpan{{math.MaxInt64 - 25, math.MaxInt64 - 15}, {math.MaxInt64 - 15, math.MaxInt64 - 5}, {math.MaxInt64 - 5, math.MaxInt64}}, far,
		"the end of time does not wrap around")
}
