package sqlstore

import (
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
