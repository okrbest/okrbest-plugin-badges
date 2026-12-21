package sqlstore

import (
	"database/sql"
	"fmt"
	"sort"

	"github.com/jmoiron/sqlx"
	"github.com/mattermost/mattermost/server/public/model"
	"github.com/pkg/errors"
)

// Ledger kinds and reference types (specs/017-points-foundation/data-model.md,
// specs/018-reward-redemption/data-model.md, specs/019-audit-adjustment/data-model.md,
// specs/022-departed-points/data-model.md).
const (
	PointKindRecognition        = "recognition"
	PointKindRecognitionCancel  = "recognition_cancel"
	PointKindRedemption         = "redemption"
	PointKindRedemptionRefund   = "redemption_refund"
	PointKindAdjustment         = "adjustment"
	PointKindDepartedSettlement = "departed_settlement"
	PointKindAwardBonus         = "award_bonus"
	pointRefRecognition         = "recognition"
	pointRefRedemption          = "redemption"
	pointRefAdjustment          = "adjustment"
	pointRefDepartedSettlement  = "departed_settlement"
	pointRefAward               = "award"
)

// PointsLimit is what CreateRecognition checks points against: the sender's allowance from
// MonthStart (Unix milliseconds, the team's month start) and the most one person may get.
type PointsLimit struct {
	MonthStart      int64
	Allowance       int
	PerRecipientMax int
}

// PointsAllowanceError says a recognition needs more points than the sender has left this month.
// Remaining is never negative.
type PointsAllowanceError struct {
	Remaining int
}

func (e *PointsAllowanceError) Error() string {
	return "points exceed the monthly allowance"
}

// ErrPointsOverMax says a recognition gives one person more than the team allows.
var ErrPointsOverMax = errors.New("points exceed the per recipient maximum")

// ErrEditWindowClosed says the points of a recognition are no longer too new to spend, so they
// cannot be taken back (018 research R2).
var ErrEditWindowClosed = errors.New("recognition edit window closed")

// lockPointBalances makes sure each person has a balance row and locks the rows in user ID order,
// so that two transactions touching the same people never wait on each other in a circle
// (research R1).
func lockPointBalances(tx *sqlx.Tx, teamID string, userIDs []string, at int64) error {
	ids := uniqueSorted(userIDs)
	for _, id := range ids {
		if _, err := tx.Exec(
			`INSERT INTO rr_point_balances (team_id, user_id, balance, updated_at) VALUES ($1, $2, 0, $3)
			 ON CONFLICT (team_id, user_id) DO NOTHING`, teamID, id, at); err != nil {
			return errors.Wrap(err, "failed to create point balance")
		}
	}
	query, args, err := sqlx.In(
		`SELECT user_id FROM rr_point_balances WHERE team_id = ? AND user_id IN (?) ORDER BY user_id FOR UPDATE`, teamID, ids)
	if err != nil {
		return errors.Wrap(err, "failed to build point balance lock")
	}
	var locked []string
	if err := tx.Select(&locked, tx.Rebind(query), args...); err != nil {
		return errors.Wrap(err, "failed to lock point balances")
	}
	return nil
}

func uniqueSorted(ids []string) []string {
	seen := make(map[string]bool, len(ids))
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		if !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	sort.Strings(out)
	return out
}

// pointsUsed is what the sender gave in the team from monthStart on, in recognitions that still
// exist (research R2).
func pointsUsed(q sqlx.Queryer, teamID, senderID string, monthStart int64) (int, error) {
	var used int
	err := sqlx.Get(q, &used,
		`SELECT COALESCE(SUM(rr.points), 0) FROM rr_recognition_recipients rr
		 JOIN rr_recognitions r ON r.id = rr.recognition_id
		 WHERE r.team_id = $1 AND r.sender_id = $2 AND r.created_at >= $3`, teamID, senderID, monthStart)
	return used, errors.Wrap(err, "failed to count points used")
}

// checkPoints locks the sender and recipients and checks the recognition's points against the
// limit. It must run before the recognition is stored.
func checkPoints(tx *sqlx.Tx, r *Recognition, recipientIDs []string) error {
	if r.Points < 0 {
		return errors.New("points must not be negative")
	}
	if r.Points == 0 {
		return nil
	}
	if r.PointsLimit == nil {
		return errors.New("points need a limit")
	}
	limit := r.PointsLimit
	if r.Points > limit.PerRecipientMax {
		return ErrPointsOverMax
	}
	if err := lockPointBalances(tx, r.TeamID, append([]string{r.SenderID}, recipientIDs...), r.CreatedAt); err != nil {
		return err
	}
	used, err := pointsUsed(tx, r.TeamID, r.SenderID, limit.MonthStart)
	if err != nil {
		return err
	}
	remaining := limit.Allowance - used
	if remaining < 0 {
		remaining = 0
	}
	if r.Points*len(uniqueSorted(recipientIDs)) > remaining {
		return &PointsAllowanceError{Remaining: remaining}
	}
	return nil
}

// addPointLine adds a ledger line about refType refID and changes the person's balance by delta.
// The idempotency key is <kind>:<refID>:<userID>, so a line whose key is already used changes
// nothing (017 research R4). The balance row must be locked. An empty memo is stored as NULL;
// an adjustment keeps its reason there (019 research R4).
func addPointLine(tx *sqlx.Tx, teamID, userID, kind string, delta int, refType, refID, actorID, memo string, at int64) error {
	key := fmt.Sprintf("%s:%s:%s", kind, refID, userID)
	res, err := tx.Exec(
		`INSERT INTO rr_point_ledger (id, team_id, user_id, kind, delta, ref_type, ref_id, actor_id, memo, idempotency_key, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NULLIF($9, ''), $10, $11)
		 ON CONFLICT (idempotency_key) DO NOTHING`,
		model.NewId(), teamID, userID, kind, delta, refType, refID, actorID, memo, key, at)
	if err != nil {
		return errors.Wrap(err, "failed to add point ledger line")
	}
	n, err := res.RowsAffected()
	if err != nil {
		return errors.Wrap(err, "failed to check point ledger line")
	}
	if n == 0 {
		return nil
	}
	_, err = tx.Exec(
		`UPDATE rr_point_balances SET balance = balance + $3, updated_at = $4 WHERE team_id = $1 AND user_id = $2`,
		teamID, userID, delta, at)
	return errors.Wrap(err, "failed to update point balance")
}

// dbNowMillis reads the database clock now (clock_timestamp, not the transaction start), so a
// check made after waiting on a lock sees the time after the wait (018 research R2).
func dbNowMillis(tx *sqlx.Tx) (int64, error) {
	var now int64
	err := tx.Get(&now, `SELECT (extract(epoch FROM clock_timestamp()) * 1000)::BIGINT`)
	return now, errors.Wrap(err, "failed to read the database clock")
}

// refundRecognitionPoints gives back the points of a recognition about to be deleted: a
// recognition_cancel line and a lower balance for each recipient who got points (research R3).
// It locks the recognition row and the balances in the same order as CreateRecognition. It
// returns false when the recognition does not exist.
//
// With a window above 0 it then reads the database clock and refuses with ErrEditWindowClosed,
// changing nothing, once created_at + window <= now: exactly when RedeemablePoints stops holding
// the points back, so a refund can never take points that were already spent (018 research R2).
func refundRecognitionPoints(tx *sqlx.Tx, recognitionID string, window, at int64) (bool, error) {
	var r struct {
		TeamID    string `db:"team_id"`
		SenderID  string `db:"sender_id"`
		CreatedAt int64  `db:"created_at"`
	}
	err := tx.Get(&r, `SELECT team_id, sender_id, created_at FROM rr_recognitions WHERE id = $1 FOR UPDATE`, recognitionID)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, errors.Wrap(err, "failed to lock recognition")
	}
	var recipients []struct {
		UserID string `db:"user_id"`
		Points int    `db:"points"`
	}
	if err := tx.Select(&recipients,
		`SELECT user_id, points FROM rr_recognition_recipients WHERE recognition_id = $1 AND points > 0 ORDER BY user_id`,
		recognitionID); err != nil {
		return false, errors.Wrap(err, "failed to get recognition points")
	}
	if len(recipients) == 0 {
		return true, nil
	}
	ids := []string{r.SenderID}
	for _, rc := range recipients {
		ids = append(ids, rc.UserID)
	}
	if err := lockPointBalances(tx, r.TeamID, ids, at); err != nil {
		return false, err
	}
	if window > 0 {
		now, err := dbNowMillis(tx)
		if err != nil {
			return false, err
		}
		if r.CreatedAt+window <= now {
			return false, ErrEditWindowClosed
		}
	}
	for _, rc := range recipients {
		if err := addPointLine(tx, r.TeamID, rc.UserID, PointKindRecognitionCancel, -rc.Points, pointRefRecognition, recognitionID, r.SenderID, "", at); err != nil {
			return false, err
		}
	}
	return true, nil
}

// PointsSummary is a person's balance in a team and the points they gave from the month start.
type PointsSummary struct {
	Balance int
	Used    int
}

// PointsSummary returns the person's balance in the team and what they gave from monthStart
// (Unix milliseconds) on, in recognitions that still exist.
func (s *SQLStore) PointsSummary(teamID, userID string, monthStart int64) (*PointsSummary, error) {
	var out PointsSummary
	err := s.db.Get(&out.Balance,
		`SELECT COALESCE((SELECT balance FROM rr_point_balances WHERE team_id = $1 AND user_id = $2), 0)`, teamID, userID)
	if err != nil {
		return nil, errors.Wrap(err, "failed to get point balance")
	}
	if out.Used, err = pointsUsed(s.db, teamID, userID, monthStart); err != nil {
		return nil, err
	}
	return &out, nil
}

// PointEntry is one ledger line that changed a person's balance.
type PointEntry struct {
	ID      string  `db:"id"`
	Kind    string  `db:"kind"`
	Delta   int     `db:"delta"`
	ActorID *string `db:"actor_id"`
	// RecognitionID is set on lines about a recognition, RewardName on lines about a redemption
	// (the name stored with the request).
	RecognitionID *string `db:"ref_id"`
	RewardName    *string `db:"reward_name"`
	// AwardName names the award of an award bonus line (specs/024-award-voting research R10).
	AwardName *string `db:"award_name"`
	// Private is set on lines about a thank-you message (a private recognition), and on lines
	// of a canceled recognition, whose kind is gone with it (019 FR-004). Memo is the line's
	// note: the reason on an adjustment.
	Private   bool   `db:"private"`
	Memo      string `db:"memo"`
	CreatedAt int64  `db:"created_at"`
}

// PointCursor is where a page of ledger lines ends: the last line's time and ID.
type PointCursor struct {
	CreatedAt int64
	ID        string
}

// ListPointEntries returns the person's ledger lines in the team, newest first, starting after
// before when it is set (specs/017-points-foundation research R10).
func (s *SQLStore) ListPointEntries(teamID, userID string, before *PointCursor, limit int) ([]*PointEntry, error) {
	query := `SELECT l.id, l.kind, l.delta, l.actor_id, l.created_at,
		CASE WHEN l.ref_type = '` + pointRefRecognition + `' THEN l.ref_id END AS ref_id, d.reward_name,
		(l.ref_type = '` + pointRefRecognition + `' AND COALESCE(r.visibility <> '` + RecognitionPublic + `', TRUE)) AS private,
		COALESCE(l.memo, '') AS memo, ac.name AS award_name
		FROM rr_point_ledger l
		LEFT JOIN rr_redemptions d ON l.ref_type = '` + pointRefRedemption + `' AND d.id = l.ref_id
		LEFT JOIN rr_award_winners aw ON l.ref_type = '` + pointRefAward + `' AND aw.recognition_id = l.ref_id
		LEFT JOIN rr_award_cycles ac ON ac.id = aw.cycle_id
		LEFT JOIN rr_recognitions r ON l.ref_type = '` + pointRefRecognition + `' AND r.id = l.ref_id
		WHERE l.team_id = $1 AND l.user_id = $2`
	args := []any{teamID, userID}
	if before != nil {
		query += ` AND (l.created_at < $3 OR (l.created_at = $3 AND l.id < $4))`
		args = append(args, before.CreatedAt, before.ID)
	}
	query += fmt.Sprintf(` ORDER BY l.created_at DESC, l.id DESC LIMIT %d`, limit)
	out := []*PointEntry{}
	if err := s.db.Select(&out, query, args...); err != nil {
		return nil, errors.Wrap(err, "failed to list point entries")
	}
	return out, nil
}

// PointMismatches returns, sorted, the people in the team whose balance is not the sum of their
// ledger lines. It reads only; it fixes nothing (specs/017-points-foundation/research.md R11).
func (s *SQLStore) PointMismatches(teamID string) ([]string, error) {
	off := []string{}
	err := s.db.Select(&off, `
		SELECT COALESCE(b.user_id, l.user_id) AS user_id
		FROM (SELECT user_id, balance FROM rr_point_balances WHERE team_id = $1) b
		FULL OUTER JOIN (SELECT user_id, SUM(delta) AS total FROM rr_point_ledger WHERE team_id = $1 GROUP BY user_id) l
			ON l.user_id = b.user_id
		WHERE COALESCE(b.balance, 0) <> COALESCE(l.total, 0)
		ORDER BY 1`, teamID)
	return off, errors.Wrap(err, "failed to compare point balances with the ledger")
}
