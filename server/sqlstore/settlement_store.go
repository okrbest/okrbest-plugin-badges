package sqlstore

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
	"github.com/pkg/errors"
)

// SettlementCount is how many requests there are and what they cost together.
type SettlementCount struct {
	Count  int   `db:"count"`
	Points int64 `db:"points"`
}

// SettlementPaid sums up the deliveries of a month. KRWAmount adds up only the ones with a won
// value, and is nil when there is none: that is not the same as 0 won. UnknownCount are
// deliveries from before the value was kept, NoneCount those made while the team had no value.
type SettlementPaid struct {
	SettlementCount
	KRWAmount    *int64 `db:"krw_amount"`
	UnknownCount int    `db:"unknown_count"`
	NoneCount    int    `db:"none_count"`
}

// Payout is a delivered request, or points paid to someone who left (Departed), which has no
// RewardName and counts as delivered when an admin settled it. KRWValue is what a point was worth
// at delivery, nil when none was set (KRWRecorded) or when it is unknown (not KRWRecorded).
type Payout struct {
	ID          string `db:"id"`
	UserID      string `db:"user_id"`
	RewardName  string `db:"reward_name"`
	Price       int    `db:"price"`
	FulfilledBy string `db:"fulfilled_by"`
	FulfilledAt int64  `db:"fulfilled_at"`
	KRWRecorded bool   `db:"krw_recorded"`
	KRWValue    *int64 `db:"fulfilled_krw_value"`
	KRWAmount   *int64 `db:"krw_amount"`
	Departed    bool   `db:"departed"`
}

// payoutLines is everything team $1 paid: delivered requests and points paid to people who left
// (specs/022-departed-points/research.md R6). The month's sum, its list, its file and the first
// month all read it, so they count the same lines.
const payoutLines = `(
	SELECT id, user_id, reward_name, price, COALESCE(fulfilled_by, '') AS fulfilled_by, fulfilled_at,
		krw_recorded, fulfilled_krw_value, FALSE AS departed
	FROM rr_redemptions WHERE team_id = $1 AND status = 'fulfilled'
	UNION ALL
	SELECT id, user_id, '', points, actor_id, created_at, TRUE, krw_value, TRUE
	FROM rr_departed_settlements WHERE team_id = $1 AND outcome = 'paid'
) p`

// PayoutCursor is where a page of payouts ends.
type PayoutCursor struct {
	FulfilledAt int64
	ID          string
}

// Settlement is what a team owes and paid (specs/020-krw-settlement/data-model.md). KRWValue is
// what a point is worth now. FirstFulfilledAt is nil when nothing was ever delivered.
type Settlement struct {
	KRWValue         *int
	Outstanding      int64
	Requested        SettlementCount
	Approved         SettlementCount
	FirstFulfilledAt *int64
	Paid             SettlementPaid
	Payouts          []*Payout
}

// SettlementManagerIDs lists the team's settlement managers in user ID order. People who left
// stay on the list until an admin takes them off.
func (s *SQLStore) SettlementManagerIDs(teamID string) ([]string, error) {
	return settlementManagerIDs(s.db, teamID)
}

func settlementManagerIDs(q sqlx.Queryer, teamID string) ([]string, error) {
	ids := []string{}
	if err := sqlx.Select(q, &ids, `SELECT user_id FROM rr_settlement_managers WHERE team_id = $1 ORDER BY user_id`, teamID); err != nil {
		return nil, errors.Wrap(err, "failed to get settlement managers")
	}
	return ids, nil
}

// replaceSettlementManagers sets the team's settlement managers to ids, each once.
func replaceSettlementManagers(tx sqlx.Execer, teamID string, ids []string) error {
	if _, err := tx.Exec(`DELETE FROM rr_settlement_managers WHERE team_id = $1`, teamID); err != nil {
		return errors.Wrap(err, "failed to clear settlement managers")
	}
	if _, err := tx.Exec(
		`INSERT INTO rr_settlement_managers (team_id, user_id)
		 SELECT DISTINCT $1, user_id FROM unnest($2::varchar[]) AS user_id`,
		teamID, pq.Array(ids)); err != nil {
		return errors.Wrap(err, "failed to save settlement managers")
	}
	return nil
}

// DepartedOutstanding adds up the balances ListDeparted lists. It is the part of
// Settlement.Outstanding that belongs to people who left.
func (s *SQLStore) DepartedOutstanding(teamID string) (int64, error) {
	var sum int64
	err := s.db.Get(&sum, `SELECT COALESCE(SUM(b.balance), 0)::BIGINT FROM rr_point_balances b`+
		departedHost("b.team_id", "b.user_id")+`WHERE b.team_id = $1 AND b.balance > 0 AND `+departedWhere, teamID)
	return sum, errors.Wrap(err, "failed to add up departed balances")
}

// GetSettlement reads the balances, the open requests and the deliveries from start on and before
// end, with the first limit payouts, all at one moment so that they agree (research R7).
func (s *SQLStore) GetSettlement(teamID string, start, end int64, limit int) (*Settlement, error) {
	tx, err := s.db.BeginTxx(context.Background(), &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return nil, errors.Wrap(err, "failed to begin transaction")
	}
	defer func() { _ = tx.Rollback() }()

	out := &Settlement{}
	if out.KRWValue, err = pointKRWValue(tx, teamID); err != nil {
		return nil, err
	}
	if err = tx.Get(&out.Outstanding,
		`SELECT COALESCE(SUM(balance), 0)::BIGINT FROM rr_point_balances WHERE team_id = $1`, teamID); err != nil {
		return nil, errors.Wrap(err, "failed to add up balances")
	}
	for status, count := range map[string]*SettlementCount{RedemptionRequested: &out.Requested, RedemptionApproved: &out.Approved} {
		if err = tx.Get(count, `SELECT count(*) AS count, COALESCE(SUM(price), 0)::BIGINT AS points
			FROM rr_redemptions WHERE team_id = $1 AND status = $2`, teamID, status); err != nil {
			return nil, errors.Wrap(err, "failed to count open redemptions")
		}
	}
	if err = tx.Get(&out.FirstFulfilledAt,
		`SELECT MIN(fulfilled_at) FROM `+payoutLines, teamID); err != nil {
		return nil, errors.Wrap(err, "failed to get the first payout")
	}
	if err = tx.Get(&out.Paid, `SELECT count(*) AS count, COALESCE(SUM(price), 0)::BIGINT AS points,
			SUM(price::BIGINT * fulfilled_krw_value)::BIGINT AS krw_amount,
			count(*) FILTER (WHERE NOT krw_recorded) AS unknown_count,
			count(*) FILTER (WHERE krw_recorded AND fulfilled_krw_value IS NULL) AS none_count
		FROM `+payoutLines+` WHERE fulfilled_at >= $2 AND fulfilled_at < $3`, teamID, start, end); err != nil {
		return nil, errors.Wrap(err, "failed to add up payouts")
	}
	if out.Payouts, err = listPayouts(tx, teamID, start, end, nil, limit); err != nil {
		return nil, err
	}
	return out, nil
}

// ListPayouts lists the deliveries from start on and before end, newest first, starting after
// before when it is set. A limit of 0 lists them all, in one statement and so at one moment.
func (s *SQLStore) ListPayouts(teamID string, start, end int64, before *PayoutCursor, limit int) ([]*Payout, error) {
	return listPayouts(s.db, teamID, start, end, before, limit)
}

func listPayouts(q sqlx.Queryer, teamID string, start, end int64, before *PayoutCursor, limit int) ([]*Payout, error) {
	query := `SELECT p.*, price::BIGINT * fulfilled_krw_value AS krw_amount
		FROM ` + payoutLines + ` WHERE fulfilled_at >= $2 AND fulfilled_at < $3`
	args := []any{teamID, start, end}
	if before != nil {
		query += ` AND (fulfilled_at, id) < ($4, $5)`
		args = append(args, before.FulfilledAt, before.ID)
	}
	query += ` ORDER BY fulfilled_at DESC, id DESC`
	if limit > 0 {
		query += fmt.Sprintf(` LIMIT %d`, limit)
	}
	out := []*Payout{}
	if err := sqlx.Select(q, &out, query, args...); err != nil {
		return nil, errors.Wrap(err, "failed to list payouts")
	}
	return out, nil
}
