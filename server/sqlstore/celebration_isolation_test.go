package sqlstore

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// recognitionMeasures are what the recognition counts, the weekly thanks time, the personal weekly
// summary and the leader nudge read (016 FR-012, SC-008).
type recognitionMeasures struct {
	Thanks     *ThanksTimeStats
	Recipients []string
	Summary    *WeeklySummary
	Nudge      []NudgeMember
	Received   int
	All        int
}

func measureRecognitions(t *testing.T, s *SQLStore) recognitionMeasures {
	t.Helper()
	const from, to = int64(1000), int64(5000)
	var m recognitionMeasures
	var err error
	m.Thanks, err = s.ThanksTimeStats("team1", from, to)
	require.NoError(t, err)
	m.Recipients, err = s.WeeklySummaryRecipients("team1", from, to)
	require.NoError(t, err)
	m.Summary, err = s.WeeklySummaryFor("team1", "minji", from, to, 5)
	require.NoError(t, err)
	m.Nudge, err = s.NudgeMembers("team1")
	require.NoError(t, err)
	received, err := s.ListRecognitionPage(RecognitionPageFilter{TeamID: "team1", Tab: RecognitionTabReceived, UserID: "minji", Limit: 50})
	require.NoError(t, err)
	m.Received = len(received)
	all, err := s.ListRecognitionPage(RecognitionPageFilter{TeamID: "team1", Tab: RecognitionTabAll, Limit: 50})
	require.NoError(t, err)
	m.All = len(all)
	return m
}

func TestCelebrationsLeaveRecognitionCountsAlone(t *testing.T) {
	s := newTestStore(t)
	createCoreMemberTables(t, s)
	no := false
	for _, u := range []string{"minji", "junho"} {
		addCoreUser(t, s, u, u, 0)
		addTeamMember(t, s, "team1", u, &no, 500, 0)
	}
	v := addValue(t, s, "team1", "Ownership")
	id := putRecognition(t, s, "team1", "junho", RecognitionPublic, 2000, []string{"minji"}, []string{v.ID}, "thanks")
	require.NoError(t, s.SetRecognitionPost(id, "channel1", "card1"))
	before := measureRecognitions(t, s)
	require.Equal(t, 1, before.Thanks.Recognitions)
	require.Equal(t, 1, before.Received)

	// Dates, a posted card for each kind and a failed one change nothing that is counted.
	birth, day, hire := 12, 17, "2023-12-17"
	require.NoError(t, s.SaveCelebrationProfile(CelebrationProfile{TeamID: "team1", UserID: "minji", BirthMonth: &birth, BirthDay: &day, HireDate: &hire, UpdatedBy: "junho", UpdatedAt: 1500}))
	require.NoError(t, s.SaveCelebrationProfile(CelebrationProfile{TeamID: "team1", UserID: "junho", HireDate: &hire, UpdatedBy: "junho", UpdatedAt: 1500}))
	for i, key := range []CelebrationPostKey{
		{TeamID: "team1", UserID: "minji", Kind: "birthday", Year: 2026},
		{TeamID: "team1", UserID: "minji", Kind: "anniversary", Year: 2026},
		{TeamID: "team1", UserID: "junho", Kind: "anniversary", Year: 2026},
	} {
		claimed, err := s.ClaimCelebrationPost(key, "2026-12-17", 3000)
		require.NoError(t, err)
		require.True(t, claimed)
		if i < 2 {
			require.NoError(t, s.MarkCelebrationPosted(key, "post"+key.Kind))
		}
	}

	require.Equal(t, before, measureRecognitions(t, s))
}
