package sqlstore

import (
	"database/sql"

	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
	"github.com/mattermost/mattermost/server/public/model"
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

var (
	// ErrAwardStillOpen: nominations have not ended, so there is nothing to decide yet.
	ErrAwardStillOpen = errors.New("nominations still open")
	// ErrAwardDecided: the cycle was decided before.
	ErrAwardDecided = errors.New("award cycle already decided")
	// ErrAwardWinnersInvalid: a winner is named twice or was not nominated.
	ErrAwardWinnersInvalid = errors.New("invalid award winners")
)

// AwardWinner is a winner of a cycle. RecognitionID is the card's recognition, chosen when the
// winner was decided; PostedAt is nil until the card is out.
type AwardWinner struct {
	CycleID       string `db:"cycle_id"`
	UserID        string `db:"user_id"`
	RecognitionID string `db:"recognition_id"`
	PostedAt      *int64 `db:"posted_at"`
	// PostID is the card's post, nil when it is not out or is gone.
	PostID *string `db:"post_id"`
	// BonusPoints is what the winner was paid when the cycle was decided (specs/024-award-voting).
	BonusPoints int `db:"bonus_points"`
}

// AwardNominations lists the cycle's nominations grouped by nominee: the most nominated first,
// then the one nominated first. Within a nominee the oldest comes first.
func (s *SQLStore) AwardNominations(cycleID string) ([]*Nomination, error) {
	nominations := []*Nomination{}
	err := s.db.Select(&nominations, `SELECT `+nominationColumns+` FROM rr_nominations WHERE cycle_id = $1
		WINDOW w AS (PARTITION BY nominee_id)
		ORDER BY count(*) OVER w DESC, min(created_at) OVER w, nominee_id, created_at, nominator_id`, cycleID)
	return nominations, errors.Wrap(err, "failed to list nominations")
}

// lockAwardCycle holds the cycle for a decision, waiting for nominations and votes being saved.
// It returns an error unless the cycle is open and its nominations ended, by the database's clock;
// with afterVote, its vote too (specs/024-award-voting research R2).
func lockAwardCycle(tx *sqlx.Tx, cycleID string, afterVote bool) error {
	var now struct {
		Status string `db:"status"`
		Ended  bool   `db:"ended"`
	}
	err := tx.Get(&now, `SELECT status, (EXTRACT(EPOCH FROM clock_timestamp()) * 1000)::bigint >=
			CASE WHEN $2 THEN COALESCE(vote_until, nominate_until) ELSE nominate_until END AS ended
		FROM rr_award_cycles WHERE id = $1 FOR UPDATE`, cycleID, afterVote)
	switch {
	case err == sql.ErrNoRows:
		return ErrAwardNotFound
	case err != nil:
		return errors.Wrap(err, "failed to lock an award cycle")
	case now.Status != AwardOpen:
		return ErrAwardDecided
	case !now.Ended:
		return ErrAwardStillOpen
	}
	return nil
}

// DecideAwardCycle ends the cycle with the winners, or without one when winnerIDs is empty, and
// pays each winner the cycle's bonus when the team has points (specs/024-award-voting research
// R7). Of several calls one succeeds; the others get ErrAwardDecided (research R13). The
// decision, the bonus and its audit lines are kept together or not at all.
func (s *SQLStore) DecideAwardCycle(cycleID, by string, winnerIDs []string, at int64) error {
	tx, err := s.db.Beginx()
	if err != nil {
		return errors.Wrap(err, "failed to begin transaction")
	}
	defer func() { _ = tx.Rollback() }()
	if err = lockAwardCycle(tx, cycleID, true); err != nil {
		return err
	}
	status := AwardNoAward
	if len(winnerIDs) > 0 {
		status = AwardDecided
		var nominated int
		if err = tx.Get(&nominated, `SELECT count(DISTINCT nominee_id) FROM rr_nominations WHERE cycle_id = $1 AND nominee_id = ANY($2)`,
			cycleID, pq.Array(winnerIDs)); err != nil {
			return errors.Wrap(err, "failed to check award winners")
		}
		if nominated != len(winnerIDs) {
			return ErrAwardWinnersInvalid
		}
	}
	recognitions := make(map[string]string, len(winnerIDs))
	for _, userID := range winnerIDs {
		recognitions[userID] = model.NewId()
		if _, err = tx.Exec(`INSERT INTO rr_award_winners (cycle_id, user_id, recognition_id) VALUES ($1, $2, $3)`,
			cycleID, userID, recognitions[userID]); err != nil {
			return errors.Wrap(err, "failed to add an award winner")
		}
	}
	if _, err = tx.Exec(`UPDATE rr_award_cycles SET status = $2, decided_by = $3, decided_at = $4 WHERE id = $1`, cycleID, status, by, at); err != nil {
		return errors.Wrap(err, "failed to decide an award cycle")
	}
	if err = payAwardBonus(tx, cycleID, by, recognitions, at); err != nil {
		return err
	}
	return errors.Wrap(tx.Commit(), "failed to commit an award decision")
}

// awardBonusDetail is the detail of an award_bonus_paid audit line (data-model.md 보너스 지급).
type awardBonusDetail struct {
	Points  int    `json:"points"`
	Program string `json:"program"`
}

// payAwardBonus pays the cycle's bonus to each winner, by recognition, when the team has points
// now: a ledger line, a higher balance, an audit line, and the amount on the winner's row. It
// runs in the decision's transaction, after the cycle row was locked.
func payAwardBonus(tx *sqlx.Tx, cycleID, by string, recognitions map[string]string, at int64) error {
	if len(recognitions) == 0 {
		return nil
	}
	var c struct {
		TeamID string `db:"team_id"`
		Name   string `db:"name"`
		Bonus  int    `db:"bonus_points"`
	}
	if err := tx.Get(&c, `SELECT team_id, name, bonus_points FROM rr_award_cycles WHERE id = $1`, cycleID); err != nil {
		return errors.Wrap(err, "failed to read an award bonus")
	}
	if c.Bonus <= 0 {
		return nil
	}
	var enabled bool
	if err := tx.Get(&enabled, `SELECT COALESCE((SELECT points_enabled FROM rr_team_settings WHERE team_id = $1 FOR SHARE), false)`, c.TeamID); err != nil {
		return errors.Wrap(err, "failed to read the point settings")
	}
	if !enabled {
		return nil
	}
	winners := make([]string, 0, len(recognitions))
	for userID := range recognitions {
		winners = append(winners, userID)
	}
	if err := lockPointBalances(tx, c.TeamID, winners, at); err != nil {
		return err
	}
	lines := make([]AuditLine, 0, len(winners))
	for _, userID := range uniqueSorted(winners) {
		recognitionID := recognitions[userID]
		if err := addPointLine(tx, c.TeamID, userID, PointKindAwardBonus, c.Bonus, pointRefAward, recognitionID, by, "", at); err != nil {
			return err
		}
		if _, err := tx.Exec(`UPDATE rr_award_winners SET bonus_points = $2 WHERE recognition_id = $1`, recognitionID, c.Bonus); err != nil {
			return errors.Wrap(err, "failed to record an award bonus")
		}
		lines = append(lines, AuditLine{
			TeamID: c.TeamID, ActorID: by, SubjectID: userID, Category: AuditCategoryAward, Action: AuditActionAwardBonusPaid,
			EntityType: "award_cycle", EntityID: cycleID, Detail: awardBonusDetail{Points: c.Bonus, Program: c.Name}, CreatedAt: at,
		})
	}
	return addAuditLines(tx, lines...)
}

// CloseEmptyAwardCycle ends a cycle no one was nominated in. It returns false when there is
// something to decide, or nothing left to close.
func (s *SQLStore) CloseEmptyAwardCycle(cycleID string, at int64) (bool, error) {
	tx, err := s.db.Beginx()
	if err != nil {
		return false, errors.Wrap(err, "failed to begin transaction")
	}
	defer func() { _ = tx.Rollback() }()
	err = lockAwardCycle(tx, cycleID, false)
	if err == ErrAwardDecided || err == ErrAwardStillOpen {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	res, err := tx.Exec(`UPDATE rr_award_cycles SET status = 'no_award', decided_at = $2
		WHERE id = $1 AND NOT EXISTS (SELECT 1 FROM rr_nominations WHERE cycle_id = $1)`, cycleID, at)
	if err != nil {
		return false, errors.Wrap(err, "failed to close an award cycle")
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, errors.Wrap(err, "failed to close an award cycle")
	}
	return n == 1, errors.Wrap(tx.Commit(), "failed to commit an award cycle")
}

// AwardWinners lists the winners of the cycles, by cycle and person.
func (s *SQLStore) AwardWinners(cycleIDs []string) ([]*AwardWinner, error) {
	winners := []*AwardWinner{}
	err := s.db.Select(&winners, `SELECT w.cycle_id, w.user_id, w.recognition_id, w.posted_at, r.post_id, w.bonus_points
		FROM rr_award_winners w LEFT JOIN rr_recognitions r ON r.id = w.recognition_id AND r.post_missing_at IS NULL
		WHERE w.cycle_id = ANY($1) ORDER BY w.cycle_id, w.user_id`, pq.Array(cycleIDs))
	return winners, errors.Wrap(err, "failed to list award winners")
}

// UnpostedAwardCycles lists the team's decided cycles with a winner whose card is not out yet.
func (s *SQLStore) UnpostedAwardCycles(teamID string) ([]*AwardCycle, error) {
	cycles := []*AwardCycle{}
	err := s.db.Select(&cycles, awardCycleSelect+`WHERE c.team_id = $1 AND c.status = 'decided'
		AND EXISTS (SELECT 1 FROM rr_award_winners w WHERE w.cycle_id = c.id AND w.posted_at IS NULL)
		ORDER BY c.decided_at, c.id`, teamID)
	return cycles, errors.Wrap(err, "failed to list award cards to post")
}

// MarkAwardPosted records that a winner's card is out. The first time stays.
func (s *SQLStore) MarkAwardPosted(recognitionID string, at int64) error {
	_, err := s.db.Exec(`UPDATE rr_award_winners SET posted_at = $2 WHERE recognition_id = $1 AND posted_at IS NULL`, recognitionID, at)
	return errors.Wrap(err, "failed to record an award card")
}

// RecognitionBadgeGiven reports whether the person got a badge with the recognition.
func (s *SQLStore) RecognitionBadgeGiven(recognitionID, userID string) (bool, error) {
	var given bool
	err := s.db.Get(&given, `SELECT EXISTS (SELECT 1 FROM badge_ownership WHERE recognition_id = $1 AND user_id = $2)`, recognitionID, userID)
	return given, errors.Wrap(err, "failed to check a recognition's badge")
}

// RecognitionAward names the award the recognition is the card of, or returns "".
func (s *SQLStore) RecognitionAward(recognitionID string) (string, error) {
	var name string
	err := s.db.Get(&name, `SELECT c.name FROM rr_award_winners w JOIN rr_award_cycles c ON c.id = w.cycle_id
		WHERE w.recognition_id = $1`, recognitionID)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return name, errors.Wrap(err, "failed to get the award of a recognition")
}

// RecognitionAwardBonus returns the bonus paid with the award the recognition is the card of, or 0.
func (s *SQLStore) RecognitionAwardBonus(recognitionID string) (int, error) {
	var bonus int
	err := s.db.Get(&bonus, `SELECT COALESCE(MAX(bonus_points), 0) FROM rr_award_winners WHERE recognition_id = $1`, recognitionID)
	return bonus, errors.Wrap(err, "failed to get the bonus of an award")
}

// FinishedAwardCycles lists the team's last finished cycles, newest first. Those that ended
// without a winner are only there with all, or when userID is on the program's committee.
func (s *SQLStore) FinishedAwardCycles(teamID string, all bool, userID string, limit int) ([]*AwardCycle, error) {
	cycles := []*AwardCycle{}
	err := s.db.Select(&cycles, awardCycleSelect+`WHERE c.team_id = $1 AND (c.status = 'decided' OR (c.status = 'no_award' AND ($2
			OR EXISTS (SELECT 1 FROM rr_award_committee m WHERE m.program_id = c.program_id AND m.user_id = $3))))
		ORDER BY c.decided_at DESC, c.id LIMIT $4`, teamID, all, userID, limit)
	return cycles, errors.Wrap(err, "failed to list finished award cycles")
}
