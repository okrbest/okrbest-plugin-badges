package sqlstore

import (
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/larkox/mattermost-plugin-badges/badgesmodel"
)

// Tests for nominations and winners (specs/023-award-programs/data-model.md).

func nominate(t *testing.T, s *SQLStore, cycleID, nominator, nominee string, at int64) {
	t.Helper()
	require.NoError(t, s.SaveNomination(Nomination{CycleID: cycleID, NominatorID: nominator, NomineeID: nominee, Reason: nominator + "의 추천 사유예요", UpdatedAt: at}))
}

func TestNominationIsOneEach(t *testing.T) {
	s := newTestStore(t)
	c := openAwardCycle(t, s, createAwardProgram(t, s, "t1", "이달의 동료"), time.Hour)
	other := openAwardCycle(t, s, createAwardProgram(t, s, "t1", "올해의 동료"), time.Hour)
	mine := func() Nomination {
		found, err := s.NominationsBy("u1", []string{c.ID, other.ID})
		require.NoError(t, err)
		require.Len(t, found, 1)
		return *found[c.ID]
	}
	nominate(t, s, c.ID, "u1", "u2", 30)
	nominate(t, s, c.ID, "u3", "u2", 31)
	require.Equal(t, Nomination{CycleID: c.ID, NominatorID: "u1", NomineeID: "u2", Reason: "u1의 추천 사유예요", CreatedAt: 30, UpdatedAt: 30}, mine())

	require.NoError(t, s.SaveNomination(Nomination{CycleID: c.ID, NominatorID: "u1", NomineeID: "u2", Reason: "고쳐 쓴 추천 사유예요", UpdatedAt: 40}))
	require.Equal(t, Nomination{CycleID: c.ID, NominatorID: "u1", NomineeID: "u2", Reason: "고쳐 쓴 추천 사유예요", CreatedAt: 30, UpdatedAt: 40}, mine())
	nominate(t, s, c.ID, "u1", "u3", 50)
	require.EqualValues(t, 50, mine().CreatedAt, "someone else is a new nomination")

	got, err := s.AwardCycle(c.ID)
	require.NoError(t, err)
	require.Equal(t, 2, got.Nominations)

	require.NoError(t, s.DeleteNomination(c.ID, "u1"))
	require.NoError(t, s.DeleteNomination(c.ID, "u1"), "nothing to withdraw is fine")
	found, err := s.NominationsBy("u1", []string{c.ID})
	require.NoError(t, err)
	require.Empty(t, found)
	found, err = s.NominationsBy("u3", nil)
	require.NoError(t, err)
	require.Empty(t, found)
}

func TestNominationsCloseOnTime(t *testing.T) {
	s := newTestStore(t)
	late := openAwardCycle(t, s, createAwardProgram(t, s, "t1", "이달의 동료"), time.Hour)
	nominate(t, s, late.ID, "u1", "u2", 30)
	_, err := s.db.Exec(`UPDATE rr_award_cycles SET nominate_until = (EXTRACT(EPOCH FROM clock_timestamp()) * 1000)::bigint WHERE id = $1`, late.ID)
	require.NoError(t, err)
	decided := openAwardCycle(t, s, createAwardProgram(t, s, "t1", "올해의 동료"), time.Hour)
	nominate(t, s, decided.ID, "u1", "u2", 30)
	_, err = s.db.Exec(`UPDATE rr_award_cycles SET status = 'no_award', decided_at = 5 WHERE id = $1`, decided.ID)
	require.NoError(t, err)
	for id, want := range map[string]error{late.ID: ErrAwardClosed, decided.ID: ErrAwardClosed, "nope": ErrAwardNotFound} {
		require.ErrorIs(t, s.SaveNomination(Nomination{CycleID: id, NominatorID: "u1", NomineeID: "u3", Reason: "늦은 추천 사유예요", UpdatedAt: 60}), want)
		require.ErrorIs(t, s.DeleteNomination(id, "u1"), want)
	}
	for _, id := range []string{late.ID, decided.ID} {
		found, err := s.NominationsBy("u1", []string{id})
		require.NoError(t, err)
		require.Equal(t, "u2", found[id].NomineeID)
	}
}

// endNominations moves the cycle past its last day.
func endNominations(t *testing.T, s *SQLStore, cycleID string) {
	t.Helper()
	_, err := s.db.Exec(`UPDATE rr_award_cycles SET nominate_until = 1 WHERE id = $1`, cycleID)
	require.NoError(t, err)
}

func TestAwardNominationsInOrder(t *testing.T) {
	s := newTestStore(t)
	c := openAwardCycle(t, s, createAwardProgram(t, s, "t1", "이달의 동료"), time.Hour)
	nominate(t, s, c.ID, "u1", "late", 50)
	nominate(t, s, c.ID, "u2", "early", 40)
	nominate(t, s, c.ID, "u3", "most", 70)
	nominate(t, s, c.ID, "u4", "most", 60)
	got, err := s.AwardNominations(c.ID)
	require.NoError(t, err)
	pairs := []string{}
	for _, n := range got {
		pairs = append(pairs, n.NomineeID+"<"+n.NominatorID)
	}
	require.Equal(t, []string{"most<u4", "most<u3", "early<u2", "late<u1"}, pairs, "most nominated first, then the first nominated")
	require.Equal(t, "u4의 추천 사유예요", got[0].Reason)
	got, err = s.AwardNominations("nope")
	require.NoError(t, err)
	require.Empty(t, got)
}

func TestDecideAwardCycle(t *testing.T) {
	s := newTestStore(t)
	c := openAwardCycle(t, s, createAwardProgram(t, s, "t1", "이달의 동료"), time.Hour)
	nominate(t, s, c.ID, "u1", "u2", 30)
	nominate(t, s, c.ID, "u2", "u3", 30)
	nominate(t, s, c.ID, "u4", "u5", 30)
	require.NoError(t, s.DeleteNomination(c.ID, "u4"))
	require.ErrorIs(t, s.DecideAwardCycle(c.ID, "boss", []string{"u2"}, 90), ErrAwardStillOpen)
	endNominations(t, s, c.ID)
	require.ErrorIs(t, s.DecideAwardCycle("nope", "boss", nil, 90), ErrAwardNotFound)
	for name, winners := range map[string][]string{
		"never nominated": {"u2", "u9"}, "withdrawn": {"u5"}, "twice": {"u2", "u2"}, "only a nominator": {"u1"},
	} {
		require.ErrorIs(t, s.DecideAwardCycle(c.ID, "boss", winners, 90), ErrAwardWinnersInvalid, name)
	}
	got, err := s.AwardCycle(c.ID)
	require.NoError(t, err)
	require.Equal(t, AwardOpen, got.Status)

	require.NoError(t, s.DecideAwardCycle(c.ID, "boss", []string{"u3", "u2"}, 90))
	got, err = s.AwardCycle(c.ID)
	require.NoError(t, err)
	require.Equal(t, AwardDecided, got.Status)
	require.Equal(t, "boss", *got.DecidedBy)
	require.EqualValues(t, 90, *got.DecidedAt)
	winners, err := s.AwardWinners([]string{c.ID, "nope"})
	require.NoError(t, err)
	require.Len(t, winners, 2)
	require.Equal(t, []string{"u2", "u3"}, []string{winners[0].UserID, winners[1].UserID})
	require.NotEqual(t, winners[0].RecognitionID, winners[1].RecognitionID)
	require.Len(t, winners[0].RecognitionID, 26)
	require.Nil(t, winners[0].PostedAt)
	require.ErrorIs(t, s.DecideAwardCycle(c.ID, "other", nil, 95), ErrAwardDecided)
}

func TestDecideAwardCycleWithoutWinners(t *testing.T) {
	s := newTestStore(t)
	c := openAwardCycle(t, s, createAwardProgram(t, s, "t1", "이달의 동료"), time.Hour)
	nominate(t, s, c.ID, "u1", "u2", 30)
	endNominations(t, s, c.ID)
	require.NoError(t, s.DecideAwardCycle(c.ID, "boss", nil, 90))
	got, err := s.AwardCycle(c.ID)
	require.NoError(t, err)
	require.Equal(t, AwardNoAward, got.Status)
	require.Equal(t, "boss", *got.DecidedBy)
	winners, err := s.AwardWinners([]string{c.ID})
	require.NoError(t, err)
	require.Empty(t, winners)
}

// Of several members deciding at the same moment one wins (FR-013, SC-003).
func TestDecideAwardCycleOnce(t *testing.T) {
	s := newTestStore(t)
	c := openAwardCycle(t, s, createAwardProgram(t, s, "t1", "이달의 동료"), time.Hour)
	nominate(t, s, c.ID, "u1", "u2", 30)
	nominate(t, s, c.ID, "u2", "u3", 30)
	endNominations(t, s, c.ID)
	var wg sync.WaitGroup
	var won, late atomic.Int32
	for i := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			switch err := s.DecideAwardCycle(c.ID, "boss", []string{[]string{"u2", "u3"}[i%2]}, 90); err {
			case nil:
				won.Add(1)
			case ErrAwardDecided:
				late.Add(1)
			}
		}()
	}
	wg.Wait()
	require.EqualValues(t, 1, won.Load())
	require.EqualValues(t, 7, late.Load())
	winners, err := s.AwardWinners([]string{c.ID})
	require.NoError(t, err)
	require.Len(t, winners, 1)
}

func TestCloseEmptyAwardCycle(t *testing.T) {
	s := newTestStore(t)
	c := openAwardCycle(t, s, createAwardProgram(t, s, "t1", "이달의 동료"), time.Hour)
	closed := func() bool {
		ok, err := s.CloseEmptyAwardCycle(c.ID, 90)
		require.NoError(t, err)
		return ok
	}
	require.False(t, closed(), "still taking nominations")
	nominate(t, s, c.ID, "u1", "u2", 30)
	endNominations(t, s, c.ID)
	require.False(t, closed(), "someone was nominated")
	_, err := s.db.Exec(`DELETE FROM rr_nominations`)
	require.NoError(t, err)
	require.True(t, closed())
	require.False(t, closed(), "already closed")
	got, err := s.AwardCycle(c.ID)
	require.NoError(t, err)
	require.Equal(t, AwardNoAward, got.Status)
	require.Nil(t, got.DecidedBy)
	require.EqualValues(t, 90, *got.DecidedAt)
}

func TestAwardNominationsAtScale(t *testing.T) {
	s := newTestStore(t)
	c := openAwardCycle(t, s, createAwardProgram(t, s, "t1", "이달의 동료"), time.Hour)
	_, err := s.db.Exec(`INSERT INTO rr_nominations (cycle_id, nominator_id, nominee_id, reason, created_at, updated_at)
		SELECT $1, 'n' || i, 'w' || (i % 50), repeat('가', 500), i, i FROM generate_series(1, 1000) i`, c.ID)
	require.NoError(t, err)
	start := time.Now()
	got, err := s.AwardNominations(c.ID)
	require.NoError(t, err)
	require.Len(t, got, 1000)
	require.Less(t, time.Since(start), 2*time.Second, fmt.Sprint("SC-007 ", time.Since(start)))
}

func TestAwardCardsToPost(t *testing.T) {
	s := newTestStore(t)
	c := openAwardCycle(t, s, createAwardProgram(t, s, "t1", "이달의 동료"), time.Hour)
	nominate(t, s, c.ID, "u1", "u2", 30)
	nominate(t, s, c.ID, "u2", "u3", 30)
	endNominations(t, s, c.ID)
	waiting := func(teamID string) int {
		cycles, err := s.UnpostedAwardCycles(teamID)
		require.NoError(t, err)
		for _, one := range cycles {
			require.Equal(t, c.ID, one.ID)
		}
		return len(cycles)
	}
	require.Zero(t, waiting("t1"))
	require.NoError(t, s.DecideAwardCycle(c.ID, "boss", []string{"u2", "u3"}, 90))
	require.Equal(t, 1, waiting("t1"), "once, with two cards to post")
	require.Zero(t, waiting("t2"))
	winners, err := s.AwardWinners([]string{c.ID})
	require.NoError(t, err)
	require.NoError(t, s.MarkAwardPosted(winners[0].RecognitionID, 95))
	require.NoError(t, s.MarkAwardPosted(winners[0].RecognitionID, 99))
	require.Equal(t, 1, waiting("t1"))
	require.NoError(t, s.MarkAwardPosted(winners[1].RecognitionID, 96))
	require.Zero(t, waiting("t1"))
	winners, err = s.AwardWinners([]string{c.ID})
	require.NoError(t, err)
	require.EqualValues(t, 95, *winners[0].PostedAt, "the first time stays")
}

func TestRecognitionBadgeGiven(t *testing.T) {
	s := newTestStore(t)
	given := func(recognitionID, userID string) bool {
		ok, err := s.RecognitionBadgeGiven(recognitionID, userID)
		require.NoError(t, err)
		return ok
	}
	_, err := s.db.Exec(`INSERT INTO badge_types (id, name, created_by) VALUES ('type', 't', 'a')`)
	require.NoError(t, err)
	require.NoError(t, s.InsertBadge(&badgesmodel.Badge{ID: "badge", Name: "b", Image: "star", ImageType: badgesmodel.ImageTypeEmoji, Multiple: true, Type: "type", CreatedBy: "a"}))
	_, err = s.GrantRecognitionBadge("badge", "u1", "bot", "r1", 5)
	require.NoError(t, err)
	require.True(t, given("r1", "u1"))
	require.False(t, given("r1", "u2"))
	require.False(t, given("r2", "u1"))
}

func TestFinishedAwardCycles(t *testing.T) {
	s := newTestStore(t)
	p := createAwardProgram(t, s, "t1", "이달의 동료")
	var boss string
	require.NoError(t, s.db.Get(&boss, `SELECT user_id FROM rr_award_committee WHERE program_id = $1 LIMIT 1`, p.ID))
	_, err := s.db.Exec(`INSERT INTO rr_award_cycles (id, program_id, team_id, name, description, badge_id, starts_on, ends_on, nominate_until, status, decided_at, created_at)
		SELECT 'c' || i, $1, 't1', '가', '', 'b1', DATE '2020-01-01' + i, DATE '2020-01-01' + i, 5,
			CASE WHEN i % 2 = 0 THEN 'decided' ELSE 'no_award' END, i, 1 FROM generate_series(1, 50) i`, p.ID)
	require.NoError(t, err)
	list := func(all bool, userID string) []string {
		cycles, err := s.FinishedAwardCycles("t1", all, userID, 20)
		require.NoError(t, err)
		require.Len(t, cycles, 20)
		return []string{cycles[0].ID, cycles[1].ID, cycles[19].ID}
	}
	require.Equal(t, []string{"c50", "c48", "c12"}, list(false, "u1"))
	require.Equal(t, []string{"c50", "c49", "c31"}, list(true, "u1"))
	require.Equal(t, []string{"c50", "c49", "c31"}, list(false, boss))
	none, err := s.FinishedAwardCycles("t2", true, boss, 20)
	require.NoError(t, err)
	require.Empty(t, none)

	// A winner's card is where it was posted, until it is gone.
	id := putRecognition(t, s, "t1", "bot", RecognitionPublic, 5, []string{"u1"}, nil, "사유")
	_, err = s.db.Exec(`INSERT INTO rr_award_winners (cycle_id, user_id, recognition_id) VALUES ('c50', 'u1', $1), ('c50', 'u2', 'cancelled')`, id)
	require.NoError(t, err)
	post := func() *string {
		winners, err := s.AwardWinners([]string{"c50"})
		require.NoError(t, err)
		require.Len(t, winners, 2)
		require.Nil(t, winners[1].PostID)
		return winners[0].PostID
	}
	require.Nil(t, post())
	require.NoError(t, s.SetRecognitionPost(id, "ch", "post1"))
	require.Equal(t, "post1", *post())
	require.NoError(t, s.MarkRecognitionPostMissing(id, 9))
	require.Nil(t, post())
}
