package sqlstore

import (
	"database/sql"

	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
	"github.com/pkg/errors"
)

// Votes of award cycles (specs/024-award-voting/data-model.md AwardVote). No error here names a
// voter or whom they voted for (FR-021).

var (
	// ErrAwardNotVoting: the cycle is not between the end of nominations and the end of its vote.
	ErrAwardNotVoting = errors.New("award vote not open")
	// ErrAwardCandidateInvalid: the nominee was not nominated in the cycle, or is the voter.
	ErrAwardCandidateInvalid = errors.New("invalid award candidate")
)

// AwardVote is one person's vote in a cycle. CreatedAt is when they first voted.
type AwardVote struct {
	CycleID   string `db:"cycle_id"`
	VoterID   string `db:"voter_id"`
	NomineeID string `db:"nominee_id"`
	CreatedAt int64  `db:"created_at"`
	UpdatedAt int64  `db:"updated_at"`
}

// whileVoting runs change when the cycle's vote is open, by the database's clock. The shared
// lock keeps the committee's decision waiting until the change is in (research R4).
func (s *SQLStore) whileVoting(cycleID string, change func(tx *sqlx.Tx) error) error {
	tx, err := s.db.Beginx()
	if err != nil {
		return errors.Wrap(err, "failed to begin transaction")
	}
	defer func() { _ = tx.Rollback() }()
	var open bool
	err = tx.Get(&open, `SELECT status = 'open' AND vote_until IS NOT NULL
			AND (EXTRACT(EPOCH FROM clock_timestamp()) * 1000)::bigint >= nominate_until
			AND (EXTRACT(EPOCH FROM clock_timestamp()) * 1000)::bigint < vote_until
		FROM rr_award_cycles WHERE id = $1 FOR SHARE`, cycleID)
	switch {
	case err == sql.ErrNoRows:
		return ErrAwardNotFound
	case err != nil:
		return errors.Wrap(err, "failed to lock an award cycle")
	case !open:
		return ErrAwardNotVoting
	}
	if err = change(tx); err != nil {
		return err
	}
	return errors.Wrap(tx.Commit(), "failed to commit a vote")
}

// SaveVote sets the person's one vote in the cycle, made at UpdatedAt. It returns
// ErrAwardNotVoting outside the vote and ErrAwardCandidateInvalid for someone not nominated in
// the cycle or for the voter.
func (s *SQLStore) SaveVote(v AwardVote) error {
	return s.whileVoting(v.CycleID, func(tx *sqlx.Tx) error {
		var nominated bool
		if err := tx.Get(&nominated, `SELECT EXISTS (SELECT 1 FROM rr_nominations WHERE cycle_id = $1 AND nominee_id = $2)`, v.CycleID, v.NomineeID); err != nil {
			return errors.Wrap(err, "failed to check a candidate")
		}
		if !nominated || v.NomineeID == v.VoterID {
			return ErrAwardCandidateInvalid
		}
		_, err := tx.Exec(`INSERT INTO rr_award_votes AS v (cycle_id, voter_id, nominee_id, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $4)
			ON CONFLICT (cycle_id, voter_id) DO UPDATE SET nominee_id = EXCLUDED.nominee_id, updated_at = EXCLUDED.updated_at`,
			v.CycleID, v.VoterID, v.NomineeID, v.UpdatedAt)
		return errors.Wrap(err, "failed to save a vote")
	})
}

// DeleteVote withdraws the person's vote, if any. It returns ErrAwardNotVoting outside the vote.
func (s *SQLStore) DeleteVote(cycleID, voterID string) error {
	return s.whileVoting(cycleID, func(tx *sqlx.Tx) error {
		_, err := tx.Exec(`DELETE FROM rr_award_votes WHERE cycle_id = $1 AND voter_id = $2`, cycleID, voterID)
		return errors.Wrap(err, "failed to withdraw a vote")
	})
}

// VotesBy returns whom the person voted for in the cycles, by cycle. It is the only read that
// ties a voter to a nominee, and it reads the person's own votes (research R6).
func (s *SQLStore) VotesBy(voterID string, cycleIDs []string) (map[string]string, error) {
	rows := []AwardVote{}
	if err := s.db.Select(&rows, `SELECT cycle_id, voter_id, nominee_id, created_at, updated_at FROM rr_award_votes
		WHERE voter_id = $1 AND cycle_id = ANY($2)`, voterID, pq.Array(cycleIDs)); err != nil {
		return nil, errors.Wrap(err, "failed to list a person's votes")
	}
	byCycle := make(map[string]string, len(rows))
	for _, v := range rows {
		byCycle[v.CycleID] = v.NomineeID
	}
	return byCycle, nil
}

// AwardCandidates returns the people nominated in the cycle, each once.
func (s *SQLStore) AwardCandidates(cycleID string) ([]string, error) {
	ids := []string{}
	err := s.db.Select(&ids, `SELECT DISTINCT nominee_id FROM rr_nominations WHERE cycle_id = $1 ORDER BY nominee_id`, cycleID)
	return ids, errors.Wrap(err, "failed to list candidates")
}

// AwardVoteCounts returns the cycle's votes by nominee; a nominee without votes is not in it.
func (s *SQLStore) AwardVoteCounts(cycleID string) (map[string]int, error) {
	rows := []struct {
		NomineeID string `db:"nominee_id"`
		Votes     int    `db:"votes"`
	}{}
	if err := s.db.Select(&rows, `SELECT nominee_id, count(*) AS votes FROM rr_award_votes WHERE cycle_id = $1 GROUP BY nominee_id`, cycleID); err != nil {
		return nil, errors.Wrap(err, "failed to count votes")
	}
	counts := make(map[string]int, len(rows))
	for _, r := range rows {
		counts[r.NomineeID] = r.Votes
	}
	return counts, nil
}

// EndedAwardVoteCounts is AwardVoteCounts once the vote ended by the database's clock, and nil
// before. The lock waits for a vote still being saved (SC-004).
func (s *SQLStore) EndedAwardVoteCounts(cycleID string) (map[string]int, error) {
	tx, err := s.db.Beginx()
	if err != nil {
		return nil, errors.Wrap(err, "failed to begin transaction")
	}
	defer func() { _ = tx.Rollback() }()
	var ended bool
	err = tx.Get(&ended, `SELECT vote_until IS NOT NULL AND (EXTRACT(EPOCH FROM clock_timestamp()) * 1000)::bigint >= vote_until
		FROM rr_award_cycles WHERE id = $1 FOR UPDATE`, cycleID)
	switch {
	case err == sql.ErrNoRows:
		return nil, ErrAwardNotFound
	case err != nil:
		return nil, errors.Wrap(err, "failed to lock an award cycle")
	case !ended:
		return nil, nil
	}
	rows := []struct {
		NomineeID string `db:"nominee_id"`
		Votes     int    `db:"votes"`
	}{}
	if err := tx.Select(&rows, `SELECT nominee_id, count(*) AS votes FROM rr_award_votes WHERE cycle_id = $1 GROUP BY nominee_id`, cycleID); err != nil {
		return nil, errors.Wrap(err, "failed to count votes")
	}
	counts := make(map[string]int, len(rows))
	for _, r := range rows {
		counts[r.NomineeID] = r.Votes
	}
	return counts, nil
}

// AwardVoters returns how many voted in each cycle; a cycle without votes is not in it.
func (s *SQLStore) AwardVoters(cycleIDs []string) (map[string]int, error) {
	rows := []struct {
		CycleID string `db:"cycle_id"`
		Voters  int    `db:"voters"`
	}{}
	if err := s.db.Select(&rows, `SELECT cycle_id, count(*) AS voters FROM rr_award_votes WHERE cycle_id = ANY($1) GROUP BY cycle_id`, pq.Array(cycleIDs)); err != nil {
		return nil, errors.Wrap(err, "failed to count voters")
	}
	voters := make(map[string]int, len(rows))
	for _, r := range rows {
		voters[r.CycleID] = r.Voters
	}
	return voters, nil
}
