package sqlstore

import (
	"database/sql"

	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
	"github.com/pkg/errors"
)

// Nominations and winners of award cycles (specs/023-award-programs/data-model.md). No error here
// names a nomination's reason or people (FR-019).

// ErrAwardClosed: the cycle takes no more nominations.
var ErrAwardClosed = errors.New("nominations closed")

// Nomination is one person's nomination in a cycle. CreatedAt is when they chose the nominee.
type Nomination struct {
	CycleID     string `db:"cycle_id"`
	NominatorID string `db:"nominator_id"`
	NomineeID   string `db:"nominee_id"`
	Reason      string `db:"reason"`
	CreatedAt   int64  `db:"created_at"`
	UpdatedAt   int64  `db:"updated_at"`
}

const nominationColumns = `cycle_id, nominator_id, nominee_id, reason, created_at, updated_at`

// whileNominating runs change when the cycle takes nominations, by the database's clock. The
// shared lock keeps the committee's decision waiting until the change is in.
func (s *SQLStore) whileNominating(cycleID string, change func(tx *sqlx.Tx) error) error {
	tx, err := s.db.Beginx()
	if err != nil {
		return errors.Wrap(err, "failed to begin transaction")
	}
	defer func() { _ = tx.Rollback() }()
	var open bool
	err = tx.Get(&open, `SELECT status = 'open' AND (EXTRACT(EPOCH FROM clock_timestamp()) * 1000)::bigint < nominate_until
		FROM rr_award_cycles WHERE id = $1 FOR SHARE`, cycleID)
	switch {
	case err == sql.ErrNoRows:
		return ErrAwardNotFound
	case err != nil:
		return errors.Wrap(err, "failed to lock an award cycle")
	case !open:
		return ErrAwardClosed
	}
	if err = change(tx); err != nil {
		return err
	}
	return errors.Wrap(tx.Commit(), "failed to commit a nomination")
}

// SaveNomination sets the person's one nomination in the cycle, made at UpdatedAt. It returns
// ErrAwardClosed once nominations ended.
func (s *SQLStore) SaveNomination(n Nomination) error {
	return s.whileNominating(n.CycleID, func(tx *sqlx.Tx) error {
		_, err := tx.Exec(`INSERT INTO rr_nominations AS n (`+nominationColumns+`) VALUES ($1, $2, $3, $4, $5, $5)
			ON CONFLICT (cycle_id, nominator_id) DO UPDATE SET nominee_id = EXCLUDED.nominee_id, reason = EXCLUDED.reason,
				created_at = CASE WHEN n.nominee_id = EXCLUDED.nominee_id THEN n.created_at ELSE EXCLUDED.created_at END,
				updated_at = EXCLUDED.updated_at`, n.CycleID, n.NominatorID, n.NomineeID, n.Reason, n.UpdatedAt)
		return errors.Wrap(err, "failed to save a nomination")
	})
}

// DeleteNomination withdraws the person's nomination, if any. It returns ErrAwardClosed once
// nominations ended.
func (s *SQLStore) DeleteNomination(cycleID, nominatorID string) error {
	return s.whileNominating(cycleID, func(tx *sqlx.Tx) error {
		_, err := tx.Exec(`DELETE FROM rr_nominations WHERE cycle_id = $1 AND nominator_id = $2`, cycleID, nominatorID)
		return errors.Wrap(err, "failed to withdraw a nomination")
	})
}

// NominationsBy returns the person's own nominations in the cycles, by cycle.
func (s *SQLStore) NominationsBy(nominatorID string, cycleIDs []string) (map[string]*Nomination, error) {
	rows := []*Nomination{}
	if err := s.db.Select(&rows, `SELECT `+nominationColumns+` FROM rr_nominations
		WHERE nominator_id = $1 AND cycle_id = ANY($2)`, nominatorID, pq.Array(cycleIDs)); err != nil {
		return nil, errors.Wrap(err, "failed to list a person's nominations")
	}
	byCycle := make(map[string]*Nomination, len(rows))
	for _, n := range rows {
		byCycle[n.CycleID] = n
	}
	return byCycle, nil
}
