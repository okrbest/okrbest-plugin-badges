package sqlstore

import (
	"fmt"
	"math/rand"
	"sort"
	"testing"
	"time"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/stretchr/testify/require"
)

// The analytics numbers have to equal what the raw records say when counted another way
// (specs/026-admin-analytics SC-001). The recount below walks the records the test made, in Go,
// without the queries under test.

type rawPair struct {
	userID string
	org    RecipientOrg
}

type rawRecognition struct {
	id, team, sender, visibility string
	at                           int64
	pairs                        []rawPair
	values                       []string
	award, postMissing           bool
	cosigns                      map[string]int64
}

func recount(raw []rawRecognition, q AnalyticsQuery, valueNames map[string]string, valueOrder []string) *AnalyticsCounts {
	member := map[string]bool{}
	for _, id := range q.Members {
		member[id] = true
	}
	want := &AnalyticsCounts{ParticipantIDs: []string{}, RecipientIDs: []string{}, Flows: []AnalyticsFlow{}, Values: []AnalyticsValue{}, Weeks: make([]int, len(q.WeekStarts))}
	participants, recipients := map[string]bool{}, map[string]bool{}
	flows, values := map[[2]string]int{}, map[string]int{}
	for _, r := range raw {
		if r.team != q.TeamID {
			continue
		}
		for userID, at := range r.cosigns {
			if at >= q.From && at < q.To && r.visibility == RecognitionPublic && !r.postMissing && member[userID] {
				participants[userID] = true
			}
		}
		if r.at < q.From || r.at >= q.To || r.award || (r.visibility == RecognitionPublic && r.postMissing) {
			continue
		}
		touched := member[r.sender]
		for _, p := range r.pairs {
			touched = touched || member[p.userID]
		}
		if q.Scoped && !touched {
			continue
		}
		want.Recognitions++
		for i := len(q.WeekStarts) - 1; i >= 0; i-- {
			if r.at >= q.WeekStarts[i] {
				want.Weeks[i]++
				break
			}
		}
		if member[r.sender] {
			participants[r.sender] = true
		}
		if len(r.values) == 0 {
			want.NoValue++
		}
		for _, v := range r.values {
			values[v]++
		}
		for _, p := range r.pairs {
			if member[p.userID] {
				participants[p.userID], recipients[p.userID] = true, true
			}
			if q.Scoped && !member[r.sender] && !member[p.userID] {
				continue
			}
			switch p.org.Relation {
			case RelationUp:
				want.Relations.Up++
			case RelationDown:
				want.Relations.Down++
			case RelationPeer:
				want.Relations.Peer++
			default:
				want.Relations.Unknown++
			}
			switch {
			case p.org.SameUnit == nil:
				want.UnknownUnit++
			case *p.org.SameUnit:
				want.SameUnit++
			default:
				want.CrossUnit++
			}
			if p.org.SenderUnitID != nil && p.org.RecipientUnitID != nil {
				flows[[2]string{*p.org.SenderUnitID, *p.org.RecipientUnitID}]++
			}
		}
	}
	for id := range participants {
		want.ParticipantIDs = append(want.ParticipantIDs, id)
	}
	for id := range recipients {
		want.RecipientIDs = append(want.RecipientIDs, id)
	}
	sort.Strings(want.ParticipantIDs)
	sort.Strings(want.RecipientIDs)
	for k, n := range flows {
		want.Flows = append(want.Flows, AnalyticsFlow{SenderUnitID: k[0], RecipientUnitID: k[1], Count: n})
	}
	sort.Slice(want.Flows, func(i, j int) bool {
		a, b := want.Flows[i], want.Flows[j]
		if a.Count != b.Count {
			return a.Count > b.Count
		}
		if a.SenderUnitID != b.SenderUnitID {
			return a.SenderUnitID < b.SenderUnitID
		}
		return a.RecipientUnitID < b.RecipientUnitID
	})
	for i, id := range valueOrder {
		if values[id] > 0 {
			want.Values = append(want.Values, AnalyticsValue{ID: id, Name: valueNames[id], Count: values[id]})
		}
		_ = i
	}
	sort.SliceStable(want.Values, func(i, j int) bool { return want.Values[i].Count > want.Values[j].Count })
	return want
}

func TestAnalyticsMatchesARecountOfTheRecords(t *testing.T) {
	s := newTestStore(t)
	rng := rand.New(rand.NewSource(26)) //nolint:gosec // test data
	people := make([]string, 30)
	for i := range people {
		people[i] = fmt.Sprintf("p%02d", i)
	}
	units := []string{"dev", "design", "sales", "ops"}
	valueNames, valueOrder := map[string]string{}, []string{}
	for _, name := range []string{"Aa", "Bb", "Cc", "Dd"} {
		v := addValue(t, s, "team1", name)
		valueNames[v.ID] = name
		valueOrder = append(valueOrder, v.ID)
	}
	cycle := openAwardCycle(t, s, createAwardProgram(t, s, "team1", "시상"), time.Hour)
	relations := []string{RelationUp, RelationDown, RelationPeer, RelationUnknown}
	pick := func(list []string) string { return list[rng.Intn(len(list))] }

	raw := []rawRecognition{}
	for i := 0; i < 400; i++ {
		r := rawRecognition{id: model.NewId(), team: "team1", sender: pick(people), visibility: RecognitionPublic, at: int64(500 + rng.Intn(2000)), cosigns: map[string]int64{}}
		if rng.Intn(10) == 0 {
			r.team = "team2"
		}
		if rng.Intn(4) == 0 {
			r.visibility = RecognitionPrivate
		}
		org := map[string]RecipientOrg{}
		for n := 1 + rng.Intn(3); len(org) < n; {
			userID := pick(people)
			if userID == r.sender {
				continue
			}
			if _, dup := org[userID]; dup {
				continue
			}
			rec := RecipientOrg{Relation: pick(relations)}
			if rng.Intn(3) > 0 {
				from, to := pick(units), pick(units)
				same := from == to
				rec.SameUnit, rec.SenderUnitID, rec.RecipientUnitID = &same, &from, &to
			} else if rng.Intn(2) == 0 {
				from := pick(units)
				rec.SenderUnitID = &from
			}
			org[userID] = rec
			r.pairs = append(r.pairs, rawPair{userID: userID, org: rec})
		}
		recipients := []string{}
		for _, p := range r.pairs {
			recipients = append(recipients, p.userID)
		}
		for _, id := range valueOrder {
			if r.team == "team1" && rng.Intn(4) == 0 {
				r.values = append(r.values, id)
			}
		}
		require.NoError(t, s.CreateRecognition(Recognition{
			ID: r.id, TeamID: r.team, SenderID: r.sender, Message: "m", Visibility: r.visibility, CreatedAt: r.at, RecipientOrg: org,
		}, recipients, r.values))
		if r.visibility == RecognitionPublic {
			switch rng.Intn(12) {
			case 0:
				r.award = true
				_, err := s.db.Exec(`INSERT INTO rr_award_winners (cycle_id, user_id, recognition_id) VALUES ($1, $2, $3)`, cycle.ID, model.NewId(), r.id)
				require.NoError(t, err)
			case 1:
				r.postMissing = true
				_, err := s.db.Exec(`UPDATE rr_recognitions SET post_missing_at = 1 WHERE id = $1`, r.id)
				require.NoError(t, err)
			}
			for n := rng.Intn(3); n > 0; n-- {
				userID := pick(people)
				if _, dup := r.cosigns[userID]; dup {
					continue
				}
				r.cosigns[userID] = r.at + int64(rng.Intn(600))
				_, err := s.db.Exec(`INSERT INTO rr_recognition_cosigns (recognition_id, user_id, created_at) VALUES ($1, $2, $3)`, r.id, userID, r.cosigns[userID])
				require.NoError(t, err)
			}
		}
		raw = append(raw, r)
	}

	queries := []AnalyticsQuery{
		{TeamID: "team1", From: 1000, To: 2000, Members: people, WeekStarts: []int64{1000, 1250, 1500, 1750}},
		{TeamID: "team1", From: 1000, To: 2000, Members: people[:20], WeekStarts: []int64{1000}},
		{TeamID: "team1", From: 1000, To: 2000, Members: people[:7], Scoped: true, WeekStarts: []int64{1000, 1400}},
		{TeamID: "team1", From: 500, To: 1000, Members: people[10:13], Scoped: true, WeekStarts: []int64{500}},
		{TeamID: "team2", From: 0, To: 5000, Members: people, WeekStarts: []int64{0, 1000}},
		{TeamID: "team1", From: 1990, To: 1995, Members: people, WeekStarts: []int64{1990}},
	}
	for i, q := range queries {
		got, err := s.AnalyticsCounts(q)
		require.NoError(t, err)
		want := recount(raw, q, valueNames, valueOrder)
		require.Equal(t, want, got, "query %d", i)
	}
	first, err := s.AnalyticsCounts(queries[0])
	require.NoError(t, err)
	require.Greater(t, first.Recognitions, 50, "the data exercises the counts")
	require.NotEmpty(t, first.Flows)
	require.NotEmpty(t, first.Values)
}

// A team of 1,000 members and 50,000 recognitions is counted within two seconds (SC-006).
func TestAnalyticsCountsALargeTeamInTime(t *testing.T) {
	s := newTestStore(t)
	v := addValue(t, s, "team1", "Aa")
	for _, stmt := range []string{
		`INSERT INTO rr_recognitions (id, team_id, sender_id, message, visibility, created_at)
		 SELECT 'r' || g, 'team1', 'u' || (g % 1000), 'm', CASE WHEN g % 5 = 0 THEN 'private' ELSE 'public' END, 1000 + g
		 FROM generate_series(1, 50000) g`,
		`INSERT INTO rr_recognition_recipients (recognition_id, user_id, relation, same_unit, sender_unit_id, recipient_unit_id)
		 SELECT 'r' || g, 'u' || ((g * 7 + k) % 1000), (ARRAY['up','down','peer','unknown'])[1 + g % 4], g % 3 = 0, 'unit' || (g % 40), 'unit' || ((g + k) % 40)
		 FROM generate_series(1, 50000) g, generate_series(1, 2) k`,
		`INSERT INTO rr_recognition_cosigns (recognition_id, user_id, created_at)
		 SELECT 'r' || g, 'u' || ((g * 13) % 1000), 1000 + g FROM generate_series(1, 50000, 5) g WHERE g % 5 <> 0`,
	} {
		_, err := s.db.Exec(stmt)
		require.NoError(t, err)
	}
	_, err := s.db.Exec(`INSERT INTO rr_recognition_values (recognition_id, value_id) SELECT 'r' || g, $1 FROM generate_series(1, 50000, 2) g`, v.ID)
	require.NoError(t, err)
	_, err = s.db.Exec(`ANALYZE`)
	require.NoError(t, err)
	members := make([]string, 1000)
	for i := range members {
		members[i] = fmt.Sprintf("u%d", i)
	}
	weeks := []int64{}
	for at := int64(1000); at < 52000; at += 4000 {
		weeks = append(weeks, at)
	}

	for _, scoped := range []bool{false, true} {
		q := AnalyticsQuery{TeamID: "team1", From: 1000, To: 52000, Members: members, Scoped: scoped, WeekStarts: weeks}
		if scoped {
			q.Members = members[:50]
		}
		start := time.Now()
		got, err := s.AnalyticsCounts(q)
		took := time.Since(start)
		require.NoError(t, err)
		t.Logf("scoped=%v recognitions=%d participants=%d took=%s", scoped, got.Recognitions, len(got.ParticipantIDs), took)
		require.Less(t, took, 2*time.Second)
		if !scoped {
			require.Equal(t, 50000, got.Recognitions)
			require.Len(t, got.ParticipantIDs, 1000)
		}
	}
}
