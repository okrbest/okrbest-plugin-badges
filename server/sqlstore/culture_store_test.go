package sqlstore

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// Culture stats for the dashboard (specs/028-culture-signals/contracts/api.md).

func TestCultureStatsCountPublicRecognitionsPeopleSent(t *testing.T) {
	s := newTestStore(t)
	a := addValue(t, s, "team1", "Ownership")
	b := addValue(t, s, "team1", "Bias for action")
	c := addValue(t, s, "team1", "Care")
	d := addValue(t, s, "team1", "Dive deep")
	putRecognition(t, s, "team1", "u1", RecognitionPublic, 1000, []string{"u2", "u3"}, []string{a.ID, b.ID}, "m")
	putRecognition(t, s, "team1", "u2", RecognitionPublic, 1500, []string{"u1"}, []string{a.ID}, "m")
	putRecognition(t, s, "team1", "u1", RecognitionPublic, 1999, []string{"u4"}, []string{a.ID, c.ID, d.ID}, "m")
	putRecognition(t, s, "team1", "u9", RecognitionPrivate, 1500, []string{"u8"}, []string{b.ID}, "a private thank-you")
	putRecognition(t, s, "team1", "u9", RecognitionPublic, 999, []string{"u8"}, []string{b.ID}, "before")
	putRecognition(t, s, "team1", "u9", RecognitionPublic, 2000, []string{"u8"}, []string{b.ID}, "after")
	putRecognition(t, s, "team2", "u9", RecognitionPublic, 1500, []string{"u8"}, nil, "other team")
	deleted := putRecognition(t, s, "team1", "u7", RecognitionPublic, 1500, []string{"u6"}, []string{b.ID}, "m")
	_, err := s.db.Exec(`UPDATE rr_recognitions SET post_missing_at = 1600 WHERE id = $1`, deleted)
	require.NoError(t, err)
	cycle := openAwardCycle(t, s, createAwardProgram(t, s, "team1", "이달의 동료"), time.Hour)
	award := putRecognition(t, s, "team1", "bot", RecognitionPublic, 1500, []string{"u5"}, nil, "사유")
	_, err = s.db.Exec(`INSERT INTO rr_award_winners (cycle_id, user_id, recognition_id) VALUES ($1, 'u5', $2)`, cycle.ID, award)
	require.NoError(t, err)

	got, err := s.CultureStats("team1", 1000, 2000)
	require.NoError(t, err)
	require.Equal(t, &CultureStats{
		Recognitions: 3, Givers: 2, Receivers: 4, Participants: 4,
		TopValues: []CultureValue{{ID: a.ID, Name: "Ownership", Count: 3}, {ID: b.ID, Name: "Bias for action", Count: 1}, {ID: c.ID, Name: "Care", Count: 1}},
	}, got, "public recognitions people sent whose card is in place; three values, most named first and then in the values' order")

	none, err := s.CultureStats("team1", 5000, 6000)
	require.NoError(t, err)
	require.Equal(t, &CultureStats{TopValues: []CultureValue{}}, none)
}

// The range before the one shown is only counted (specs/029-performance).
func TestCultureRecognitionsCountsWhatTheStatsCount(t *testing.T) {
	s := newTestStore(t)
	putRecognition(t, s, "team1", "u1", RecognitionPublic, 1000, []string{"u2", "u3"}, nil, "m")
	putRecognition(t, s, "team1", "u2", RecognitionPublic, 1999, []string{"u1"}, nil, "m")
	putRecognition(t, s, "team1", "u9", RecognitionPrivate, 1500, []string{"u8"}, nil, "a private thank-you")
	putRecognition(t, s, "team1", "u9", RecognitionPublic, 2000, []string{"u8"}, nil, "after")
	putRecognition(t, s, "team2", "u9", RecognitionPublic, 1500, []string{"u8"}, nil, "other team")
	deleted := putRecognition(t, s, "team1", "u7", RecognitionPublic, 1500, []string{"u6"}, nil, "m")
	_, err := s.db.Exec(`UPDATE rr_recognitions SET post_missing_at = 1600 WHERE id = $1`, deleted)
	require.NoError(t, err)
	cycle := openAwardCycle(t, s, createAwardProgram(t, s, "team1", "이달의 동료"), time.Hour)
	award := putRecognition(t, s, "team1", "bot", RecognitionPublic, 1500, []string{"u5"}, nil, "사유")
	_, err = s.db.Exec(`INSERT INTO rr_award_winners (cycle_id, user_id, recognition_id) VALUES ($1, 'u5', $2)`, cycle.ID, award)
	require.NoError(t, err)

	got, err := s.CultureRecognitions("team1", 1000, 2000)
	require.NoError(t, err)
	require.Equal(t, 2, got)
	stats, err := s.CultureStats("team1", 1000, 2000)
	require.NoError(t, err)
	require.Equal(t, stats.Recognitions, got)
	none, err := s.CultureRecognitions("team1", 5000, 6000)
	require.NoError(t, err)
	require.Zero(t, none)
}
