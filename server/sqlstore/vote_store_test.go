package sqlstore

import (
	"testing"
	"time"

	"github.com/mattermost/mattermost/server/public/model"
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
