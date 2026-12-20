package sqlstore

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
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
