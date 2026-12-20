package sqlstore

import (
	"testing"
	"time"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/stretchr/testify/require"
)

// putRecognition stores a recognition of the team made at the given time and returns its ID.
func putRecognition(t *testing.T, s *SQLStore, teamID, senderID, visibility string, at int64, recipients, values []string, message string) string {
	t.Helper()
	r := Recognition{
		ID: model.NewId(), TeamID: teamID, SenderID: senderID, Message: message, Visibility: visibility, CreatedAt: at,
	}
	require.NoError(t, s.CreateRecognition(r, recipients, values))
	return r.ID
}

func cosign(t *testing.T, s *SQLStore, recognitionID, userID string, at int64) {
	t.Helper()
	added, err := s.AddCosign(recognitionID, userID, at)
	require.NoError(t, err)
	require.True(t, added)
}

func TestThanksTimeStatsCountsPublicRecognitions(t *testing.T) {
	s := newTestStore(t)
	a := addValue(t, s, "team1", "Ownership")
	b := addValue(t, s, "team1", "Customer focus")
	const from, to = int64(1000), int64(2000)

	// Counted: public, card in place, made in [from, to). Several recipients are one recognition.
	r1 := putRecognition(t, s, "team1", "s1", RecognitionPublic, from, []string{"u1", "u2"}, []string{a.ID}, "m")
	r2 := putRecognition(t, s, "team1", "s2", RecognitionPublic, 1500, []string{"u3"}, []string{a.ID, b.ID}, "m")
	putRecognition(t, s, "team1", "s1", RecognitionPublic, 1999, []string{"u4"}, nil, "m")

	// Not counted.
	private := putRecognition(t, s, "team1", "p1", RecognitionPrivate, 1500, []string{"u1"}, []string{b.ID}, "m")
	missing := putRecognition(t, s, "team1", "m1", RecognitionPublic, 1500, []string{"u1"}, []string{b.ID}, "m")
	require.NoError(t, s.MarkRecognitionPostMissing(missing, 1600))
	putRecognition(t, s, "team1", "late", RecognitionPublic, to, []string{"u1"}, []string{b.ID}, "m")
	older := putRecognition(t, s, "team1", "early", RecognitionPublic, from-1, []string{"u1"}, []string{b.ID}, "m")
	putRecognition(t, s, "team2", "other", RecognitionPublic, 1500, []string{"u1"}, nil, "m")

	cosign(t, s, r1, "s2", 1100)      // also a sender: one person
	cosign(t, s, r2, "c1", 1700)      // new participant
	cosign(t, s, older, "c2", 1200)   // cosigned in range on an older card: participates
	cosign(t, s, r1, "c3", to)        // after the range
	cosign(t, s, private, "c4", 1200) // private recognitions are not counted
	cosign(t, s, missing, "c5", 1200) // nor ones whose card is gone

	got, err := s.ThanksTimeStats("team1", from, to)
	require.NoError(t, err)
	require.Equal(t, 3, got.Recognitions)
	require.Equal(t, 4, got.Participants, "s1, s2, c1, c2")
	require.Equal(t, []string{"Ownership", "Customer focus"}, got.TopValues)
}

func TestThanksTimeStatsEmpty(t *testing.T) {
	s := newTestStore(t)

	got, err := s.ThanksTimeStats("team1", 0, 100)
	require.NoError(t, err)
	require.Equal(t, &ThanksTimeStats{TopValues: []string{}}, got)
}

func TestTopValuesOrderAndLimit(t *testing.T) {
	s := newTestStore(t)
	first := addValue(t, s, "team1", "Zeal")    // sort order 1
	second := addValue(t, s, "team1", "Aim")    // sort order 2
	third := addValue(t, s, "team1", "Bravery") // sort order 3
	fourth := addValue(t, s, "team1", "Care")   // sort order 4
	off := false
	_, err := s.UpdateCompanyValue("team1", fourth.ID, CompanyValuePatch{Active: &off}, "u1", 20)
	require.NoError(t, err)

	put := func(values ...string) {
		id := putRecognition(t, s, "team1", "s1", RecognitionPublic, 10, []string{"u1"}, nil, "m")
		for _, v := range values {
			_, err := s.db.Exec(`INSERT INTO rr_recognition_values (recognition_id, value_id) VALUES ($1, $2)`, id, v)
			require.NoError(t, err)
		}
	}
	// Care (inactive now) is named twice; the other three once each.
	put(fourth.ID, third.ID)
	put(fourth.ID, second.ID)
	put(first.ID)

	stats, err := s.ThanksTimeStats("team1", 0, 100)
	require.NoError(t, err)
	require.Equal(t, []string{"Care", "Zeal", "Aim"}, stats.TopValues, "count, then sort order; inactive values count")

	summary, err := s.WeeklySummaryFor("team1", "u1", 0, 100, 5)
	require.NoError(t, err)
	require.Equal(t, []string{"Care", "Zeal", "Aim"}, summary.TopValues)
}

func TestWeeklySummaryRecipients(t *testing.T) {
	s := newTestStore(t)
	const from, to = int64(1000), int64(2000)

	putRecognition(t, s, "team1", "s1", RecognitionPublic, from, []string{"u1", "u2"}, nil, "m")
	putRecognition(t, s, "team1", "s2", RecognitionPrivate, 1500, []string{"u3", "u1"}, nil, "m")
	missing := putRecognition(t, s, "team1", "s1", RecognitionPublic, 1500, []string{"u4"}, nil, "m")
	require.NoError(t, s.MarkRecognitionPostMissing(missing, 1600))
	putRecognition(t, s, "team1", "s1", RecognitionPublic, to, []string{"u5"}, nil, "m")
	putRecognition(t, s, "team1", "s1", RecognitionPublic, from-1, []string{"u6"}, nil, "m")
	putRecognition(t, s, "team2", "s1", RecognitionPublic, 1500, []string{"u7"}, nil, "m")

	got, err := s.WeeklySummaryRecipients("team1", from, to)
	require.NoError(t, err)
	require.Equal(t, []string{"u1", "u2", "u3"}, got)

	none, err := s.WeeklySummaryRecipients("team1", 5000, 6000)
	require.NoError(t, err)
	require.Equal(t, []string{}, none)
}

func TestWeeklySummaryFor(t *testing.T) {
	s := newTestStore(t)
	a := addValue(t, s, "team1", "Ownership")
	b := addValue(t, s, "team1", "Customer focus")
	const from, to = int64(1000), int64(2000)

	ids := make([]string, 7)
	for i := range ids {
		values := []string{b.ID}
		if i%2 == 0 {
			values = []string{a.ID}
		}
		ids[i] = putRecognition(t, s, "team1", "s"+string(rune('0'+i)), RecognitionPublic, from+int64(i*100), []string{"u1", "u2"}, values, "message "+string(rune('0'+i)))
	}
	cosign(t, s, ids[6], "c1", 1900)
	cosign(t, s, ids[6], "c2", 2500) // cosigns count whenever they were made
	private := putRecognition(t, s, "team1", "p1", RecognitionPrivate, 1650, []string{"u1"}, nil, "a private note")
	missing := putRecognition(t, s, "team1", "m1", RecognitionPublic, 1660, []string{"u1"}, []string{a.ID}, "m")
	require.NoError(t, s.MarkRecognitionPostMissing(missing, 1700))
	putRecognition(t, s, "team1", "s1", RecognitionPublic, to, []string{"u1"}, nil, "m")
	putRecognition(t, s, "team2", "s1", RecognitionPublic, 1500, []string{"u1"}, nil, "m")
	putRecognition(t, s, "team1", "s1", RecognitionPublic, 1500, []string{"u3"}, nil, "m")

	got, err := s.WeeklySummaryFor("team1", "u1", from, to, 5)
	require.NoError(t, err)
	require.Equal(t, 8, got.Count, "seven public and one private")
	require.Equal(t, []string{"Ownership", "Customer focus"}, got.TopValues)
	require.Equal(t, []WeeklySummaryItem{
		{SenderID: "p1", CosignCount: 0, Message: "a private note", CreatedAt: 1650},
		{SenderID: "s6", CosignCount: 2, Message: "message 6", CreatedAt: 1600},
		{SenderID: "s5", CosignCount: 0, Message: "message 5", CreatedAt: 1500},
		{SenderID: "s4", CosignCount: 0, Message: "message 4", CreatedAt: 1400},
		{SenderID: "s3", CosignCount: 0, Message: "message 3", CreatedAt: 1300},
	}, got.Recent, "newest first, private included")
	require.NotEmpty(t, private)

	nobody, err := s.WeeklySummaryFor("team1", "u9", from, to, 5)
	require.NoError(t, err)
	require.Equal(t, &WeeklySummary{TopValues: []string{}, Recent: []WeeklySummaryItem{}}, nobody)
}

// An award's card is a recognition by the bot: it is not something a person sent (specs/023-award-programs FR-017).
func TestAwardCardsInWeeklyNumbers(t *testing.T) {
	s := newTestStore(t)
	a := addValue(t, s, "team1", "Ownership")
	c := openAwardCycle(t, s, createAwardProgram(t, s, "team1", "이달의 동료"), time.Hour)
	putRecognition(t, s, "team1", "s1", RecognitionPublic, 1100, []string{"u1"}, []string{a.ID}, "m")
	award := putRecognition(t, s, "team1", "bot", RecognitionPublic, 1200, []string{"u1"}, nil, "사유")
	_, err := s.db.Exec(`INSERT INTO rr_award_winners (cycle_id, user_id, recognition_id) VALUES ($1, 'u1', $2)`, c.ID, award)
	require.NoError(t, err)
	cosign(t, s, award, "c1", 1300)

	stats, err := s.ThanksTimeStats("team1", 1000, 2000)
	require.NoError(t, err)
	require.Equal(t, 1, stats.Recognitions)
	require.Equal(t, 2, stats.Participants, "s1 and c1, not the bot")

	summary, err := s.WeeklySummaryFor("team1", "u1", 1000, 2000, 5)
	require.NoError(t, err)
	require.Equal(t, 2, summary.Count)
	require.Equal(t, []string{"이달의 동료", ""}, []string{summary.Recent[0].Award, summary.Recent[1].Award})

	for id, want := range map[string]string{award: "이달의 동료", "nope": ""} {
		name, err := s.RecognitionAward(id)
		require.NoError(t, err)
		require.Equal(t, want, name)
	}
}
