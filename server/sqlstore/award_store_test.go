package sqlstore

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/stretchr/testify/require"
)

// Tests for award programs (specs/023-award-programs/data-model.md).

var awardTables = []string{"rr_award_programs", "rr_award_committee", "rr_award_cycles", "rr_nominations", "rr_award_winners"}

func TestAwardMigrationRoundTrip(t *testing.T) {
	s := newTestStore(t)
	down, err := Assets.ReadFile("migrations/000016_awards.down.sql")
	require.NoError(t, err)
	up, err := Assets.ReadFile("migrations/000016_awards.up.sql")
	require.NoError(t, err)
	tables := func() (n int) {
		for _, name := range awardTables {
			var one int
			require.NoError(t, s.db.Get(&one, `SELECT count(*) FROM information_schema.tables
				WHERE table_schema = current_schema() AND table_name = $1`, name))
			n += one
		}
		return n
	}
	require.Equal(t, 5, tables())
	_, err = s.db.Exec(string(up))
	require.NoError(t, err, "up can run twice")
	_, err = s.db.Exec(string(down))
	require.NoError(t, err)
	require.Equal(t, 0, tables())
	_, err = s.db.Exec(string(up))
	require.NoError(t, err)
	require.Equal(t, 5, tables())
}

func TestAwardTableRules(t *testing.T) {
	s := newTestStore(t)
	program := func(id, name, cadence, start, end string, opened int) error {
		_, err := s.db.Exec(`INSERT INTO rr_award_programs
			(id, team_id, name, description, cadence, start_on, end_on, opened, badge_id, active, created_by, created_at, updated_by, updated_at)
			VALUES ($1, 't1', $2, '', $3, $4::date, $5::date, $6, 'b1', TRUE, 'a', 1, 'a', 1)`, id, name, cadence, start, end, opened)
		return err
	}
	require.NoError(t, program("p1", "이달의 동료", "monthly", "2027-01-01", "2027-01-10", 0))
	require.NoError(t, program("p2", "가", "quarterly", "2027-01-01", "2027-01-01", 0))
	require.NoError(t, program("p3", "가", "once", "2027-01-01", "2027-01-01", 1))
	require.Error(t, program("p4", "", "monthly", "2027-01-01", "2027-01-10", 0), "no name")
	require.Error(t, program("p5", "가", "weekly", "2027-01-01", "2027-01-10", 0), "unknown cadence")
	require.Error(t, program("p6", "가", "monthly", "2027-01-10", "2027-01-01", 0), "ends before it starts")
	require.Error(t, program("p7", "가", "monthly", "2027-01-01", "2027-01-10", -1), "negative count")

	cycle := func(id, program, start, status string, decidedAt any) error {
		_, err := s.db.Exec(`INSERT INTO rr_award_cycles
			(id, program_id, team_id, name, description, badge_id, starts_on, ends_on, nominate_until, status, decided_at, created_at)
			VALUES ($1, $2, 't1', '가', '', 'b1', $3::date, '2027-12-31', 5, $4, $5, 1)`, id, program, start, status, decidedAt)
		return err
	}
	require.NoError(t, cycle("c1", "p1", "2027-01-01", "open", nil))
	require.NoError(t, cycle("c2", "p1", "2027-02-01", "decided", 9))
	require.NoError(t, cycle("c3", "p1", "2027-03-01", "no_award", 9))
	require.Error(t, cycle("c4", "p1", "2027-01-01", "open", nil), "one cycle per start")
	require.Error(t, cycle("c5", "nope", "2027-01-01", "open", nil), "unknown program")
	require.Error(t, cycle("c6", "p1", "2027-04-01", "closed", 9), "unknown status")
	require.Error(t, cycle("c7", "p1", "2027-05-01", "open", 9), "open but decided")
	require.Error(t, cycle("c8", "p1", "2027-06-01", "decided", nil), "decided at no time")

	nominate := func(cycle, nominator, nominee, reason string) error {
		_, err := s.db.Exec(`INSERT INTO rr_nominations (cycle_id, nominator_id, nominee_id, reason, created_at, updated_at)
			VALUES ($1, $2, $3, $4, 1, 1)`, cycle, nominator, nominee, reason)
		return err
	}
	require.NoError(t, nominate("c1", "u1", "u2", "고마워요"))
	require.Error(t, nominate("c1", "u1", "u3", "고마워요"), "one each")
	require.Error(t, nominate("c1", "u4", "u4", "고마워요"), "oneself")
	require.Error(t, nominate("nope", "u1", "u2", "고마워요"))

	winner := func(cycle, user, recognition string) error {
		_, err := s.db.Exec(`INSERT INTO rr_award_winners (cycle_id, user_id, recognition_id) VALUES ($1, $2, $3)`, cycle, user, recognition)
		return err
	}
	require.NoError(t, winner("c2", "u2", "r1"))
	require.Error(t, winner("c2", "u2", "r2"), "once in a cycle")
	require.Error(t, winner("c2", "u3", "r1"), "a card of their own")
}

func newAwardProgram(teamID, name string) AwardProgram {
	return AwardProgram{
		ID: model.NewId(), TeamID: teamID, Name: name, Description: "서로 도운 동료", Cadence: AwardMonthly,
		StartOn: "2027-01-01", EndOn: "2027-01-10", ScopeUnitID: model.NewPointer("unit1"), BadgeID: "b1", Active: true,
		CreatedBy: "admin", CreatedAt: 10, UpdatedBy: "admin", UpdatedAt: 10, CommitteeIDs: []string{"c1", "c2"},
	}
}

func createAwardProgram(t *testing.T, s *SQLStore, teamID, name string) AwardProgram {
	t.Helper()
	p := newAwardProgram(teamID, name)
	require.NoError(t, s.CreateAwardProgram(p))
	return p
}

// openAwardCycle opens the program's first cycle; nominations end until ms from now.
func openAwardCycle(t *testing.T, s *SQLStore, p AwardProgram, until time.Duration) *AwardCycle {
	t.Helper()
	opened, err := s.OpenAwardCycle(p, AwardCycleDates{
		StartsOn: p.StartOn, EndsOn: p.EndOn, NominateUntil: time.Now().Add(until).UnixMilli(), Opened: p.Opened + 1,
	}, 20)
	require.NoError(t, err)
	require.True(t, opened)
	cycles, err := s.OpenAwardCycles(p.TeamID)
	require.NoError(t, err)
	for _, c := range cycles {
		if c.ProgramID == p.ID {
			return c
		}
	}
	t.Fatal("the cycle is not listed")
	return nil
}

func TestAwardProgramSaves(t *testing.T) {
	s := newTestStore(t)
	p := createAwardProgram(t, s, "t1", "이달의 동료")
	other := createAwardProgram(t, s, "t2", "다른 팀")

	got, err := s.AwardProgram("t1", p.ID)
	require.NoError(t, err)
	require.Equal(t, &p, got)
	_, err = s.AwardProgram("t1", other.ID)
	require.ErrorIs(t, err, ErrAwardNotFound, "another team's program")

	p.Name, p.ScopeUnitID, p.CommitteeIDs = "분기의 동료", nil, []string{"c3"}
	p.Cadence, p.StartOn, p.EndOn, p.UpdatedBy, p.UpdatedAt = AwardQuarterly, "2027-02-01", "2027-02-05", "admin2", 11
	require.NoError(t, s.UpdateAwardProgram(p, 0))
	got, err = s.AwardProgram("t1", p.ID)
	require.NoError(t, err)
	require.Equal(t, &p, got)

	require.ErrorIs(t, s.UpdateAwardProgram(p, 3), ErrAwardChanged, "a cycle opened meanwhile")
	stray := p
	stray.TeamID = "t2"
	require.ErrorIs(t, s.UpdateAwardProgram(stray, 0), ErrAwardNotFound)

	require.ErrorIs(t, s.EndAwardProgram("t2", p.ID, "admin", 12), ErrAwardNotFound)
	require.NoError(t, s.EndAwardProgram("t1", p.ID, "admin", 12))
	require.NoError(t, s.EndAwardProgram("t1", p.ID, "admin", 13), "ending twice is fine")
	require.ErrorIs(t, s.UpdateAwardProgram(p, 0), ErrAwardEnded)
	list, err := s.AwardPrograms("t1")
	require.NoError(t, err)
	require.Len(t, list, 1)
	require.False(t, list[0].Active)
	require.Equal(t, int64(12), list[0].UpdatedAt)
	require.Equal(t, []string{"c3"}, list[0].CommitteeIDs)
	none, err := s.AwardPrograms("t3")
	require.NoError(t, err)
	require.Empty(t, none)
}

func TestOpenAwardCycleOnce(t *testing.T) {
	s := newTestStore(t)
	p := createAwardProgram(t, s, "t1", "이달의 동료")
	dates := AwardCycleDates{StartsOn: "2027-02-01", EndsOn: "2027-02-10", NominateUntil: 500, Opened: 2}

	var wg sync.WaitGroup
	var opened atomic.Int32
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if ok, err := s.OpenAwardCycle(p, dates, 20); err == nil && ok {
				opened.Add(1)
			}
		}()
	}
	wg.Wait()
	require.EqualValues(t, 1, opened.Load(), "opened by one of eight")
	cycles, err := s.OpenAwardCycles("t1")
	require.NoError(t, err)
	require.Len(t, cycles, 1)
	c := cycles[0]
	require.Equal(t, AwardCycle{
		ID: c.ID, ProgramID: p.ID, TeamID: "t1", Name: p.Name, Description: p.Description, ScopeUnitID: p.ScopeUnitID, BadgeID: "b1",
		StartsOn: "2027-02-01", EndsOn: "2027-02-10", NominateUntil: 500, Status: AwardOpen, CreatedAt: 20,
	}, *c)
	got, err := s.AwardProgram("t1", p.ID)
	require.NoError(t, err)
	require.Equal(t, 2, got.Opened)

	// The cycle keeps what it copied.
	got.Name = "새 이름"
	require.NoError(t, s.UpdateAwardProgram(*got, 2))
	c, err = s.AwardCycle(c.ID)
	require.NoError(t, err)
	require.Equal(t, "이달의 동료", c.Name)
	_, err = s.AwardCycle("nope")
	require.ErrorIs(t, err, ErrAwardNotFound)

	// The program's current values are the ones copied, not the caller's older ones; a schedule
	// the caller did not know opens nothing.
	next := AwardCycleDates{StartsOn: "2027-03-01", EndsOn: "2027-03-10", NominateUntil: 900, Opened: 3}
	stale := p
	stale.Opened = 2
	ok, err := s.OpenAwardCycle(stale, next, 30)
	require.NoError(t, err)
	require.True(t, ok)
	cycles, err = s.OpenAwardCycles("t1")
	require.NoError(t, err)
	require.Len(t, cycles, 2)
	require.Equal(t, "새 이름", cycles[1].Name)
	got.Opened, got.StartOn, got.EndOn = 0, "2027-05-01", "2027-05-03"
	require.NoError(t, s.UpdateAwardProgram(*got, 3))
	stale.Opened = 0
	ok, err = s.OpenAwardCycle(stale, AwardCycleDates{StartsOn: "2027-04-01", EndsOn: "2027-04-10", NominateUntil: 900, Opened: 4}, 30)
	require.NoError(t, err)
	require.False(t, ok, "the schedule changed")
	require.NoError(t, s.EndAwardProgram("t1", p.ID, "admin", 12))
	ok, err = s.OpenAwardCycle(*got, next, 30)
	require.NoError(t, err)
	require.False(t, ok, "the program ended")
}

func TestAwardCycleSteps(t *testing.T) {
	s := newTestStore(t)
	c := openAwardCycle(t, s, createAwardProgram(t, s, "t1", "가"), time.Hour)
	for _, step := range []string{AwardStepAnnounced, AwardStepReminded, AwardStepNotified} {
		ok, err := s.ClaimAwardStep(c.ID, step, 50)
		require.NoError(t, err)
		require.True(t, ok, step)
		ok, err = s.ClaimAwardStep(c.ID, step, 51)
		require.NoError(t, err)
		require.False(t, ok, "%s is claimed once", step)
	}
	require.NoError(t, s.ReleaseAwardStep(c.ID, AwardStepReminded))
	got, err := s.AwardCycle(c.ID)
	require.NoError(t, err)
	require.Equal(t, int64(50), *got.AnnouncedAt)
	require.Nil(t, got.RemindedAt)
	require.Equal(t, int64(50), *got.NotifiedAt)
	_, err = s.ClaimAwardStep(c.ID, "status", 50)
	require.Error(t, err, "not a step")
	require.Error(t, s.ReleaseAwardStep(c.ID, "decided_at"))
}

// The admin's list has every open cycle and the last finished one of each program.
func TestAwardProgramCycles(t *testing.T) {
	s := newTestStore(t)
	p := createAwardProgram(t, s, "t1", "가")
	q := createAwardProgram(t, s, "t1", "나")
	other := createAwardProgram(t, s, "t2", "다")
	add := func(program AwardProgram, start, status string) {
		_, err := s.db.Exec(`INSERT INTO rr_award_cycles
			(id, program_id, team_id, name, description, badge_id, starts_on, ends_on, nominate_until, status, decided_at, created_at)
			VALUES ($1, $2, $3, '가', '', 'b1', $4::date, $4::date, 5, $5::text, CASE WHEN $5::text = 'open' THEN NULL ELSE 9 END, 1)`,
			model.NewId(), program.ID, program.TeamID, start, status)
		require.NoError(t, err)
	}
	add(p, "2027-01-01", AwardDecided)
	add(p, "2027-02-01", AwardNoAward)
	add(p, "2027-03-01", AwardOpen)
	add(p, "2027-04-01", AwardOpen)
	add(q, "2027-01-01", AwardDecided)
	add(other, "2027-01-01", AwardOpen)
	cycles, err := s.AwardProgramCycles("t1")
	require.NoError(t, err)
	got := []string{}
	for _, c := range cycles {
		name := map[string]string{p.ID: "p", q.ID: "q"}[c.ProgramID]
		got = append(got, name+" "+c.StartsOn+" "+c.Status)
	}
	require.ElementsMatch(t, []string{"p 2027-02-01 no_award", "p 2027-03-01 open", "p 2027-04-01 open", "q 2027-01-01 decided"}, got)
}

// An ended program keeps a committee for its open cycle (review T018).
func TestChangeAwardCommittee(t *testing.T) {
	s := newTestStore(t)
	p := createAwardProgram(t, s, "t1", "이달의 동료")
	require.ErrorIs(t, s.ChangeAwardCommittee("t1", p.ID, []string{"c9"}, "admin", 20), ErrAwardEnded, "no open cycle")
	c := openAwardCycle(t, s, p, -time.Hour)
	require.NoError(t, s.EndAwardProgram("t1", p.ID, "admin", 12))
	require.ErrorIs(t, s.ChangeAwardCommittee("t2", p.ID, []string{"c9"}, "admin", 20), ErrAwardNotFound)
	require.NoError(t, s.ChangeAwardCommittee("t1", p.ID, []string{"c9", "c8"}, "admin2", 21))
	got, err := s.AwardProgram("t1", p.ID)
	require.NoError(t, err)
	require.ElementsMatch(t, []string{"c9", "c8"}, got.CommitteeIDs)
	require.False(t, got.Active)
	require.Equal(t, "admin2", got.UpdatedBy)
	require.Equal(t, p.Name, got.Name)

	closed, err := s.CloseEmptyAwardCycle(c.ID, 30)
	require.NoError(t, err)
	require.True(t, closed)
	require.ErrorIs(t, s.ChangeAwardCommittee("t1", p.ID, []string{"c7"}, "admin", 31), ErrAwardEnded, "the cycle is over")
}
