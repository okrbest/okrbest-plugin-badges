package sqlstore

import (
	"testing"
	"time"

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

	got, err := s.AnalyticsCounts(analyticsQuery("a", "b", "c", "d", "e", "f", "bot"))
	require.NoError(t, err)
	require.Equal(t, 0, got.Recognitions)
	require.Equal(t, []string{"e"}, got.ParticipantIDs, "a cosign in the range on a live card counts, whenever the card was made")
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
