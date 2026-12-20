package sqlstore

import (
	"testing"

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
