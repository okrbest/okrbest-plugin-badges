package sqlstore

import (
	"encoding/json"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Tests for award votes and bonus points (specs/024-award-voting/data-model.md).

func TestAwardVoteMigrationRoundTrip(t *testing.T) {
	s := newTestStore(t)
	down, err := Assets.ReadFile("migrations/000017_award_votes.down.sql")
	require.NoError(t, err)
	up, err := Assets.ReadFile("migrations/000017_award_votes.up.sql")
	require.NoError(t, err)
	columns := func() (n int) {
		require.NoError(t, s.db.Get(&n, `SELECT count(*) FROM information_schema.columns
			WHERE table_schema = current_schema() AND (table_name, column_name) IN (
				('rr_award_programs', 'selection'), ('rr_award_programs', 'vote_days'), ('rr_award_programs', 'bonus_points'),
				('rr_award_cycles', 'selection'), ('rr_award_cycles', 'bonus_points'), ('rr_award_cycles', 'vote_until'),
				('rr_award_cycles', 'vote_announced_at'), ('rr_award_winners', 'bonus_points'),
				('rr_award_votes', 'cycle_id'))`))
		return n
	}
	require.Equal(t, 9, columns())
	_, err = s.db.Exec(string(up))
	require.NoError(t, err, "up can run twice")
	_, err = s.db.Exec(string(down))
	require.NoError(t, err)
	require.Equal(t, 0, columns())
	_, err = s.db.Exec(string(up))
	require.NoError(t, err)
	require.Equal(t, 9, columns())
}

func TestAwardVoteTableRules(t *testing.T) {
	s := newTestStore(t)
	// A program saved before 024 keeps the committee and no bonus (FR-001).
	_, err := s.db.Exec(`INSERT INTO rr_award_programs
		(id, team_id, name, description, cadence, start_on, end_on, opened, badge_id, active, created_by, created_at, updated_by, updated_at)
		VALUES ('p1', 't1', '가', '', 'monthly', '2027-01-01', '2027-01-10', 0, 'b1', TRUE, 'a', 1, 'a', 1)`)
	require.NoError(t, err)
	var p struct {
		Selection string `db:"selection"`
		VoteDays  int    `db:"vote_days"`
		Bonus     int    `db:"bonus_points"`
	}
	require.NoError(t, s.db.Get(&p, `SELECT selection, vote_days, bonus_points FROM rr_award_programs WHERE id = 'p1'`))
	require.Equal(t, "committee", p.Selection)
	require.Equal(t, 3, p.VoteDays)
	require.Equal(t, 0, p.Bonus)
	set := func(column string, value any) error {
		_, err := s.db.Exec(`UPDATE rr_award_programs SET `+column+` = $1 WHERE id = 'p1'`, value)
		return err
	}
	require.NoError(t, set("selection", "vote"))
	require.Error(t, set("selection", "jury"))
	require.NoError(t, set("vote_days", 14))
	require.Error(t, set("vote_days", 0))
	require.Error(t, set("vote_days", 15))
	require.NoError(t, set("bonus_points", 10000))
	require.Error(t, set("bonus_points", 10001))
	require.Error(t, set("bonus_points", -1))

	cycle := func(id, start, selection string, voteUntil any, bonus int) error {
		_, err := s.db.Exec(`INSERT INTO rr_award_cycles
			(id, program_id, team_id, name, description, badge_id, starts_on, ends_on, nominate_until, created_at,
			 selection, vote_until, bonus_points)
			VALUES ($1, 'p1', 't1', '가', '', 'b1', $2::date, $2::date, 5, 1, $3, $4, $5)`, id, start, selection, voteUntil, bonus)
		return err
	}
	require.NoError(t, cycle("c1", "2027-01-01", "committee", nil, 0))
	require.NoError(t, cycle("c2", "2027-02-01", "vote", 9, 50))
	require.Error(t, cycle("c3", "2027-03-01", "vote", nil, 0), "a vote needs its end")
	require.Error(t, cycle("c4", "2027-04-01", "committee", 9, 0), "no vote end without a vote")
	require.Error(t, cycle("c5", "2027-05-01", "vote", 5, 0), "the vote ends after the nominations")
	require.Error(t, cycle("c6", "2027-06-01", "vote", 9, 10001), "bonus too big")

	vote := func(cycle, voter, nominee string) error {
		_, err := s.db.Exec(`INSERT INTO rr_award_votes (cycle_id, voter_id, nominee_id, created_at, updated_at)
			VALUES ($1, $2, $3, 1, 1)`, cycle, voter, nominee)
		return err
	}
	require.NoError(t, vote("c2", "u1", "u2"))
	require.Error(t, vote("c2", "u1", "u3"), "one vote each")
	require.Error(t, vote("c2", "u4", "u4"), "oneself")

	_, err = s.db.Exec(`INSERT INTO rr_award_winners (cycle_id, user_id, recognition_id) VALUES ('c2', 'u2', 'r1')`)
	require.NoError(t, err)
	var bonus int
	require.NoError(t, s.db.Get(&bonus, `SELECT bonus_points FROM rr_award_winners WHERE recognition_id = 'r1'`))
	require.Equal(t, 0, bonus)

	line := func(id, kind string) error {
		_, err := s.db.Exec(`INSERT INTO rr_point_ledger (id, team_id, user_id, kind, delta, idempotency_key, created_at)
			VALUES ($1, 't1', 'someone', $2, 1, $1, 1)`, id, kind)
		return err
	}
	require.NoError(t, line("k1", PointKindAwardBonus))
	audit := func(id, category, action string) error {
		_, err := s.db.Exec(`INSERT INTO rr_audit_log (id, team_id, category, action, entity_type, entity_id, created_at)
			VALUES ($1, 't1', $2, $3, 'x', 'x', 1)`, id, category, action)
		return err
	}
	require.True(t, IsAuditCategory(AuditCategoryAward))
	require.NoError(t, audit("a1", AuditCategoryAward, AuditActionAwardBonusPaid))
	require.Error(t, audit("a2", "awards", AuditActionAwardBonusPaid))
	require.Error(t, audit("a3", AuditCategoryAward, "award_bonus_taken"))
}

func TestAwardProgramVoteValues(t *testing.T) {
	s := newTestStore(t)
	p := newAwardProgram("t1", "투표 시상")
	p.VoteDays, p.BonusPoints = model.NewPointer(5), 50
	require.NoError(t, s.CreateAwardProgram(p))
	got, err := s.AwardProgram("t1", p.ID)
	require.NoError(t, err)
	require.Equal(t, &p, got)

	// The cycle copies the vote and the bonus when it opens (research R1).
	opened, err := s.OpenAwardCycle(p, AwardCycleDates{StartsOn: p.StartOn, EndsOn: p.EndOn, NominateUntil: 100, VoteUntil: model.NewPointer[int64](200), Opened: 1}, 20)
	require.NoError(t, err)
	require.True(t, opened)
	cycles, err := s.OpenAwardCycles("t1")
	require.NoError(t, err)
	require.Len(t, cycles, 1)
	c := cycles[0]
	require.Equal(t, int64(200), *c.VoteUntil)
	require.Equal(t, 50, c.BonusPoints)
	require.Nil(t, c.VoteAnnouncedAt)

	// Changing the program leaves the open cycle as it was (FR-004).
	p.VoteDays, p.BonusPoints, p.Opened, p.UpdatedAt = nil, 0, 1, 11
	require.NoError(t, s.UpdateAwardProgram(p, 1))
	got, err = s.AwardProgram("t1", p.ID)
	require.NoError(t, err)
	require.Nil(t, got.VoteDays)
	require.Equal(t, 0, got.BonusPoints)
	c, err = s.AwardCycle(c.ID)
	require.NoError(t, err)
	require.Equal(t, int64(200), *c.VoteUntil)
	require.Equal(t, 50, c.BonusPoints)

	// A committee program comes back to its saved vote length when it votes again.
	p.VoteDays = model.NewPointer(7)
	require.NoError(t, s.UpdateAwardProgram(p, 1))
	got, err = s.AwardProgram("t1", p.ID)
	require.NoError(t, err)
	require.Equal(t, 7, *got.VoteDays)
}

func TestOpenAwardCycleNeedsTheVoteItWasGiven(t *testing.T) {
	s := newTestStore(t)
	p := newAwardProgram("t1", "투표 시상")
	p.VoteDays = model.NewPointer(3)
	require.NoError(t, s.CreateAwardProgram(p))
	// A caller that read the program before it switched to voting computes no vote end: nothing opens.
	stale := p
	stale.VoteDays = nil
	opened, err := s.OpenAwardCycle(stale, AwardCycleDates{StartsOn: p.StartOn, EndsOn: p.EndOn, NominateUntil: 100, Opened: 1}, 20)
	require.NoError(t, err)
	require.False(t, opened)
	opened, err = s.OpenAwardCycle(p, AwardCycleDates{StartsOn: p.StartOn, EndsOn: p.EndOn, NominateUntil: 100, VoteUntil: model.NewPointer[int64](200), Opened: 1}, 20)
	require.NoError(t, err)
	require.True(t, opened)
}

func TestClaimVoteAnnouncement(t *testing.T) {
	s := newTestStore(t)
	c := openAwardCycle(t, s, createAwardProgram(t, s, "t1", "가"), time.Hour)
	ok, err := s.ClaimAwardStep(c.ID, AwardStepVoteAnnounced, 50)
	require.NoError(t, err)
	require.True(t, ok)
	ok, err = s.ClaimAwardStep(c.ID, AwardStepVoteAnnounced, 51)
	require.NoError(t, err)
	require.False(t, ok)
	got, err := s.AwardCycle(c.ID)
	require.NoError(t, err)
	require.Equal(t, int64(50), *got.VoteAnnouncedAt)
}

// openVote opens a voting cycle whose nominations ended and whose vote runs until ms from now.
func openVote(t *testing.T, s *SQLStore, teamID, name string, until time.Duration) *AwardCycle {
	t.Helper()
	p := newAwardProgram(teamID, name)
	p.VoteDays = model.NewPointer(3)
	require.NoError(t, s.CreateAwardProgram(p))
	opened, err := s.OpenAwardCycle(p, AwardCycleDates{
		StartsOn: p.StartOn, EndsOn: p.EndOn, NominateUntil: time.Now().Add(until / 2).UnixMilli(),
		VoteUntil: model.NewPointer(time.Now().Add(until).UnixMilli()), Opened: 1,
	}, 20)
	require.NoError(t, err)
	require.True(t, opened)
	cycles, err := s.OpenAwardCycles(teamID)
	require.NoError(t, err)
	for _, c := range cycles {
		if c.ProgramID == p.ID {
			return c
		}
	}
	t.Fatal("the cycle is not listed")
	return nil
}

func vote(s *SQLStore, cycleID, voter, nominee string, at int64) error {
	return s.SaveVote(AwardVote{CycleID: cycleID, VoterID: voter, NomineeID: nominee, UpdatedAt: at})
}

func TestVoteIsOneEach(t *testing.T) {
	s := newTestStore(t)
	c := openVote(t, s, "t1", "투표 시상", time.Hour)
	nominate(t, s, c.ID, "u1", "u2", 30)
	nominate(t, s, c.ID, "u2", "u3", 30)
	nominate(t, s, c.ID, "u4", "u3", 31)
	endNominations(t, s, c.ID)

	require.NoError(t, vote(s, c.ID, "u1", "u2", 40))
	require.NoError(t, vote(s, c.ID, "u5", "u3", 41))
	require.NoError(t, vote(s, c.ID, "u1", "u3", 42), "a vote can change")
	mine, err := s.VotesBy("u1", []string{c.ID})
	require.NoError(t, err)
	require.Equal(t, map[string]string{c.ID: "u3"}, mine)

	counts, err := s.AwardVoteCounts(c.ID)
	require.NoError(t, err)
	require.Equal(t, map[string]int{"u3": 2}, counts)
	voters, err := s.AwardVoters([]string{c.ID, "other"})
	require.NoError(t, err)
	require.Equal(t, map[string]int{c.ID: 2}, voters)

	candidates, err := s.AwardCandidates(c.ID)
	require.NoError(t, err)
	require.ElementsMatch(t, []string{"u2", "u3"}, candidates)

	require.NoError(t, s.DeleteVote(c.ID, "u1"))
	require.NoError(t, s.DeleteVote(c.ID, "u1"), "nothing to withdraw is fine")
	mine, err = s.VotesBy("u1", []string{c.ID})
	require.NoError(t, err)
	require.Empty(t, mine)
	counts, err = s.AwardVoteCounts(c.ID)
	require.NoError(t, err)
	require.Equal(t, map[string]int{"u3": 1}, counts)
}

func TestVoteOnlyForANomineeOtherThanOneself(t *testing.T) {
	s := newTestStore(t)
	c := openVote(t, s, "t1", "투표 시상", time.Hour)
	nominate(t, s, c.ID, "u1", "u2", 30)
	endNominations(t, s, c.ID)
	require.ErrorIs(t, vote(s, c.ID, "u1", "u9", 40), ErrAwardCandidateInvalid, "not nominated")
	require.ErrorIs(t, vote(s, c.ID, "u2", "u2", 40), ErrAwardCandidateInvalid, "oneself")
	counts, err := s.AwardVoteCounts(c.ID)
	require.NoError(t, err)
	require.Empty(t, counts)
}

// The vote is open from the end of nominations to vote_until, by the database's clock.
func TestVotesOnlyWhileVoting(t *testing.T) {
	s := newTestStore(t)
	early := openVote(t, s, "t1", "추천 중", time.Hour)
	nominate(t, s, early.ID, "u1", "u2", 30)
	late := openVote(t, s, "t1", "투표 끝", time.Hour)
	nominate(t, s, late.ID, "u1", "u2", 30)
	endNominations(t, s, late.ID)
	require.NoError(t, vote(s, late.ID, "u3", "u2", 40))
	_, err := s.db.Exec(`UPDATE rr_award_cycles SET vote_until = (EXTRACT(EPOCH FROM clock_timestamp()) * 1000)::bigint WHERE id = $1`, late.ID)
	require.NoError(t, err)
	committee := openAwardCycle(t, s, createAwardProgram(t, s, "t1", "위원 선정"), time.Hour)
	nominate(t, s, committee.ID, "u1", "u2", 30)
	endNominations(t, s, committee.ID)
	decided := openVote(t, s, "t1", "결정됨", time.Hour)
	nominate(t, s, decided.ID, "u1", "u2", 30)
	endNominations(t, s, decided.ID)
	_, err = s.db.Exec(`UPDATE rr_award_cycles SET status = 'no_award', decided_at = 5 WHERE id = $1`, decided.ID)
	require.NoError(t, err)

	for id, want := range map[string]error{early.ID: ErrAwardNotVoting, late.ID: ErrAwardNotVoting, committee.ID: ErrAwardNotVoting, decided.ID: ErrAwardNotVoting, "nope": ErrAwardNotFound} {
		require.ErrorIs(t, vote(s, id, "u3", "u2", 60), want)
		require.ErrorIs(t, s.DeleteVote(id, "u3"), want)
	}
	mine, err := s.VotesBy("u3", []string{late.ID})
	require.NoError(t, err)
	require.Equal(t, "u2", mine[late.ID], "a vote stays after the vote ended")
}

// One person's concurrent votes leave one vote (SC-003).
func TestConcurrentVotesLeaveOne(t *testing.T) {
	s := newTestStore(t)
	c := openVote(t, s, "t1", "투표 시상", time.Hour)
	for _, nominee := range []string{"u2", "u3", "u4"} {
		nominate(t, s, c.ID, "n-"+nominee, nominee, 30)
	}
	endNominations(t, s, c.ID)
	var wg sync.WaitGroup
	for i := range 12 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			assert.NoError(t, vote(s, c.ID, "u1", []string{"u2", "u3", "u4"}[i%3], int64(40+i)))
		}()
	}
	wg.Wait()
	voters, err := s.AwardVoters([]string{c.ID})
	require.NoError(t, err)
	require.Equal(t, 1, voters[c.ID])
	var rows int
	require.NoError(t, s.db.Get(&rows, `SELECT count(*) FROM rr_award_votes WHERE cycle_id = $1`, c.ID))
	require.Equal(t, 1, rows)
}

// pointsOn turns the team's points on or off.
func pointsOn(t *testing.T, s *SQLStore, teamID string, on bool) {
	t.Helper()
	points := DefaultPointSettings()
	points.Enabled = on
	require.NoError(t, s.SaveTeamRecognitionSettings(&TeamRecognitionSettings{TeamID: teamID, Timezone: "UTC", UpdatedBy: "a1", UpdatedAt: 1, Points: &points}))
}

// bonusCycle is a committee cycle with a bonus whose nominations ended: u2 and u3 are nominated.
func bonusCycle(t *testing.T, s *SQLStore, bonus int) *AwardCycle {
	t.Helper()
	p := newAwardProgram("t1", "이달의 동료")
	p.BonusPoints = bonus
	require.NoError(t, s.CreateAwardProgram(p))
	c := openAwardCycle(t, s, p, time.Hour)
	nominate(t, s, c.ID, "u1", "u2", 30)
	nominate(t, s, c.ID, "u2", "u3", 30)
	endNominations(t, s, c.ID)
	return c
}

func rowCount(t *testing.T, s *SQLStore, query string, args ...any) int {
	t.Helper()
	var n int
	require.NoError(t, s.db.Get(&n, query, args...))
	return n
}

// The committee decides once the vote ended, by the database's clock (research R2).
func TestDecideWaitsForTheVote(t *testing.T) {
	s := newTestStore(t)
	c := openVote(t, s, "t1", "투표 시상", time.Hour)
	nominate(t, s, c.ID, "u1", "u2", 30)
	endNominations(t, s, c.ID)
	require.ErrorIs(t, s.DecideAwardCycle(c.ID, "boss", []string{"u2"}, 90), ErrAwardStillOpen)
	closed, err := s.CloseEmptyAwardCycle(c.ID, 90)
	require.NoError(t, err)
	require.False(t, closed)
	_, err = s.db.Exec(`UPDATE rr_award_cycles SET vote_until = (EXTRACT(EPOCH FROM clock_timestamp()) * 1000)::bigint WHERE id = $1`, c.ID)
	require.NoError(t, err)
	require.NoError(t, s.DecideAwardCycle(c.ID, "boss", []string{"u2"}, 90))
}

func TestDecidePaysTheBonus(t *testing.T) {
	s := newTestStore(t)
	pointsOn(t, s, "t1", true)
	c := bonusCycle(t, s, 50)
	audits := rowCount(t, s, `SELECT count(*) FROM rr_audit_log`)
	require.NoError(t, s.DecideAwardCycle(c.ID, "boss", []string{"u3", "u2"}, 90))

	winners, err := s.AwardWinners([]string{c.ID})
	require.NoError(t, err)
	require.Len(t, winners, 2)
	for _, w := range winners {
		require.Equal(t, 50, w.BonusPoints)
		require.Equal(t, 50, balanceOf(t, s, "t1", w.UserID))
		var line struct {
			Kind    string `db:"kind"`
			Delta   int    `db:"delta"`
			RefType string `db:"ref_type"`
			RefID   string `db:"ref_id"`
			ActorID string `db:"actor_id"`
			Key     string `db:"idempotency_key"`
		}
		require.NoError(t, s.db.Get(&line, `SELECT kind, delta, ref_type, ref_id, actor_id, idempotency_key FROM rr_point_ledger WHERE user_id = $1`, w.UserID))
		require.Equal(t, PointKindAwardBonus, line.Kind)
		require.Equal(t, 50, line.Delta)
		require.Equal(t, "award", line.RefType)
		require.Equal(t, w.RecognitionID, line.RefID)
		require.Equal(t, "boss", line.ActorID)
		require.Equal(t, "award_bonus:"+w.RecognitionID+":"+w.UserID, line.Key)
	}
	lines, err := s.ListAuditLines("t1", AuditFilter{Category: AuditCategoryAward}, nil, 10)
	require.NoError(t, err)
	require.Len(t, lines, 2)
	require.Equal(t, audits+2, rowCount(t, s, `SELECT count(*) FROM rr_audit_log`))
	for _, l := range lines {
		require.Equal(t, AuditActionAwardBonusPaid, l.Action)
		require.Equal(t, "boss", l.ActorID)
		require.Contains(t, []string{"u2", "u3"}, l.SubjectID)
		require.Equal(t, "award_cycle", l.EntityType)
		require.Equal(t, c.ID, l.EntityID)
		require.JSONEq(t, `{"points": 50, "program": "이달의 동료"}`, string(l.Detail.(json.RawMessage)))
	}
	off, err := s.PointMismatches("t1")
	require.NoError(t, err)
	require.Empty(t, off, "the ledger adds up to the balances (SC-005)")
}

func TestDecidePaysNoBonusWithPointsOffOrNoBonus(t *testing.T) {
	for name, setup := range map[string]struct {
		points bool
		bonus  int
	}{"points off": {false, 50}, "no bonus": {true, 0}} {
		t.Run(name, func(t *testing.T) {
			s := newTestStore(t)
			pointsOn(t, s, "t1", setup.points)
			c := bonusCycle(t, s, setup.bonus)
			require.NoError(t, s.DecideAwardCycle(c.ID, "boss", []string{"u2"}, 90))
			winners, err := s.AwardWinners([]string{c.ID})
			require.NoError(t, err)
			require.Equal(t, 0, winners[0].BonusPoints)
			require.Zero(t, rowCount(t, s, `SELECT count(*) FROM rr_point_ledger`))
			require.Zero(t, rowCount(t, s, `SELECT count(*) FROM rr_audit_log WHERE category = 'award'`))
		})
	}
}

// Of concurrent decisions one pays, once (SC-003).
func TestConcurrentDecisionsPayOnce(t *testing.T) {
	s := newTestStore(t)
	pointsOn(t, s, "t1", true)
	c := bonusCycle(t, s, 50)
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			err := s.DecideAwardCycle(c.ID, "boss", []string{[]string{"u2", "u3"}[i%2]}, 90)
			assert.True(t, err == nil || err == ErrAwardDecided, err)
		}()
	}
	wg.Wait()
	require.Equal(t, 1, rowCount(t, s, `SELECT count(*) FROM rr_point_ledger WHERE kind = 'award_bonus'`))
	require.Equal(t, 50, rowCount(t, s, `SELECT COALESCE(sum(balance), 0) FROM rr_point_balances WHERE team_id = 't1'`))
	require.Equal(t, 1, rowCount(t, s, `SELECT count(*) FROM rr_audit_log WHERE category = 'award'`))
}

// When the audit line cannot be written, the decision is not kept either (FR-014).
func TestDecideKeepsNothingWhenTheAuditFails(t *testing.T) {
	s := newTestStore(t)
	pointsOn(t, s, "t1", true)
	c := bonusCycle(t, s, 50)
	failAuditWrites(t, s)
	require.Error(t, s.DecideAwardCycle(c.ID, "boss", []string{"u2"}, 90))
	got, err := s.AwardCycle(c.ID)
	require.NoError(t, err)
	require.Equal(t, AwardOpen, got.Status)
	require.Zero(t, rowCount(t, s, `SELECT count(*) FROM rr_award_winners`))
	require.Zero(t, rowCount(t, s, `SELECT count(*) FROM rr_point_ledger`))
	require.Zero(t, rowCount(t, s, `SELECT COALESCE(sum(balance), 0) FROM rr_point_balances`))
}

// A cycle of 1,000 nominations and 1,000 votes is read for the committee within 2 seconds (SC-007).
func TestAwardVotesAtScale(t *testing.T) {
	s := newTestStore(t)
	c := openVote(t, s, "t1", "투표 시상", time.Hour)
	_, err := s.db.Exec(`INSERT INTO rr_nominations (cycle_id, nominator_id, nominee_id, reason, created_at, updated_at)
		SELECT $1, 'n' || i, 'w' || (i % 50), repeat('가', 500), i, i FROM generate_series(1, 1000) i`, c.ID)
	require.NoError(t, err)
	_, err = s.db.Exec(`INSERT INTO rr_award_votes (cycle_id, voter_id, nominee_id, created_at, updated_at)
		SELECT $1, 'v' || i, 'w' || (i % 50), i, i FROM generate_series(1, 1000) i`, c.ID)
	require.NoError(t, err)
	start := time.Now()
	nominations, err := s.AwardNominations(c.ID)
	require.NoError(t, err)
	counts, err := s.AwardVoteCounts(c.ID)
	require.NoError(t, err)
	require.Len(t, nominations, 1000)
	require.Len(t, counts, 50)
	require.Equal(t, 20, counts["w0"])
	require.Less(t, time.Since(start), 2*time.Second, fmt.Sprint("SC-007 ", time.Since(start)))
}

// decidedBonus decides u2 on a 50P cycle and makes the card's recognition, as the card would.
func decidedBonus(t *testing.T, s *SQLStore) *AwardWinner {
	t.Helper()
	pointsOn(t, s, "t1", true)
	c := bonusCycle(t, s, 50)
	require.NoError(t, s.DecideAwardCycle(c.ID, "boss", []string{"u2"}, 90))
	winners, err := s.AwardWinners([]string{c.ID})
	require.NoError(t, err)
	r := Recognition{ID: winners[0].RecognitionID, TeamID: "t1", SenderID: "bot", Message: "m", Visibility: RecognitionPublic, CreatedAt: model.GetMillis()}
	require.NoError(t, s.CreateRecognition(r, []string{"u2"}, nil))
	return winners[0]
}

// The history names the award through the winner (research R10). No card link, no sender.
func TestAwardBonusInTheHistory(t *testing.T) {
	s := newTestStore(t)
	decidedBonus(t, s)
	entries, err := s.ListPointEntries("t1", "u2", nil, 10)
	require.NoError(t, err)
	require.Len(t, entries, 1)
	require.Equal(t, PointKindAwardBonus, entries[0].Kind)
	require.Equal(t, 50, entries[0].Delta)
	require.Equal(t, "이달의 동료", *entries[0].AwardName)
	require.Nil(t, entries[0].RecognitionID)
	require.Nil(t, entries[0].RewardName)
	require.False(t, entries[0].Private)
}

// Taking the card back in its first 15 minutes leaves the bonus (FR-019).
func TestAwardBonusStaysAfterTheCardIsCanceled(t *testing.T) {
	s := newTestStore(t)
	w := decidedBonus(t, s)
	require.NoError(t, s.CancelRecognition(w.RecognitionID, recentWindow))
	require.Equal(t, 50, balanceOf(t, s, "t1", "u2"))
	entries, err := s.ListPointEntries("t1", "u2", nil, 10)
	require.NoError(t, err)
	require.Len(t, entries, 1)
	require.Equal(t, "이달의 동료", *entries[0].AwardName)
}

// The bonus is no one's spending, can be spent at once and is not a mutual pair (spec edge cases).
func TestAwardBonusStaysOutOfLimitsAndReviews(t *testing.T) {
	s := newTestStore(t)
	decidedBonus(t, s)
	for _, who := range []string{"boss", "bot"} {
		summary, err := s.PointsSummary("t1", who, 0)
		require.NoError(t, err)
		require.Zero(t, summary.Used, who)
	}
	points, err := s.RedeemablePoints("t1", "u2", recentWindow)
	require.NoError(t, err)
	require.Equal(t, 50, points.Redeemable)
	pairs, err := s.ListMutualPairs("t1", 0, nil, 10)
	require.NoError(t, err)
	require.Empty(t, pairs)
}

// The committee's counts wait for the vote's end by the database's clock, the same clock that
// takes the votes (SC-004; review finding 1).
func TestEndedAwardVoteCountsWaitForTheDatabaseClock(t *testing.T) {
	s := newTestStore(t)
	c := openVote(t, s, "t1", "투표 시상", time.Hour)
	nominate(t, s, c.ID, "u1", "u2", 30)
	endNominations(t, s, c.ID)
	require.NoError(t, vote(s, c.ID, "u3", "u2", 41))
	counts, err := s.EndedAwardVoteCounts(c.ID)
	require.NoError(t, err)
	require.Nil(t, counts, "not while the vote is open")
	_, err = s.db.Exec(`UPDATE rr_award_cycles SET vote_until = (EXTRACT(EPOCH FROM clock_timestamp()) * 1000)::bigint WHERE id = $1`, c.ID)
	require.NoError(t, err)
	counts, err = s.EndedAwardVoteCounts(c.ID)
	require.NoError(t, err)
	require.Equal(t, map[string]int{"u2": 1}, counts)
}
