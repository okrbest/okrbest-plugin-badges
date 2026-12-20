package sqlstore

import (
	"github.com/jmoiron/sqlx"
	"github.com/mattermost/mattermost/server/public/model"
	"github.com/pkg/errors"
)

// DepartedBalance is what someone who left still has (specs/022-departed-points/data-model.md).
// LeftAt is 0 when the host does not know when they left. OpenRequests are their requests not yet
// over, whose points are already out of the balance.
type DepartedBalance struct {
	UserID       string `db:"user_id"`
	Balance      int    `db:"balance"`
	LeftAt       int64  `db:"left_at"`
	OpenRequests int    `db:"open_requests"`
}

// DepartedCursor is where a page of people who left ends.
type DepartedCursor struct {
	LeftAt int64
	UserID string
}

// departedHost joins the host's account u and membership m of the person userID in the team
// teamID, both SQL expressions. departedWhere then says the person left: the account is off or
// gone, or they are not in the team. Nothing is stored, so someone who comes back is simply not
// departed any more, and the host tables are only read (research R1).
func departedHost(teamID, userID string) string {
	return ` LEFT JOIN users u ON u.id = ` + userID + `
		LEFT JOIN teammembers m ON m.teamid = ` + teamID + ` AND m.userid = ` + userID + ` `
}

const departedWhere = `(u.id IS NULL OR COALESCE(u.deleteat, 0) <> 0 OR m.userid IS NULL OR COALESCE(m.deleteat, 0) <> 0)`

// ListDeparted lists the people who left the team with points, the latest to leave first, starting
// after a cursor when it is set.
func (s *SQLStore) ListDeparted(teamID string, after *DepartedCursor, limit int) ([]*DepartedBalance, error) {
	query := `SELECT d.*, (SELECT count(*) FROM rr_redemptions r
			WHERE r.team_id = $1 AND r.user_id = d.user_id AND r.status IN ('requested', 'approved')) AS open_requests
		FROM (
			SELECT b.user_id, b.balance,
				CASE WHEN COALESCE(u.deleteat, 0) <> 0 THEN u.deleteat ELSE COALESCE(m.deleteat, 0) END AS left_at
			FROM rr_point_balances b` + departedHost("b.team_id", "b.user_id") + `
			WHERE b.team_id = $1 AND b.balance > 0 AND ` + departedWhere + `
		) d`
	args := []any{teamID, limit}
	if after != nil {
		query += ` WHERE (d.left_at, d.user_id) < ($3, $4)`
		args = append(args, after.LeftAt, after.UserID)
	}
	query += ` ORDER BY d.left_at DESC, d.user_id DESC LIMIT $2`
	list := []*DepartedBalance{}
	if err := s.db.Select(&list, query, args...); err != nil {
		return nil, errors.Wrap(err, "failed to list departed balances")
	}
	return list, nil
}

// IsDeparted says whether the person's account is off or gone, or they are not in the team.
func (s *SQLStore) IsDeparted(teamID, userID string) (bool, error) {
	return isDeparted(s.db, teamID, userID)
}

func isDeparted(q sqlx.Queryer, teamID, userID string) (bool, error) {
	var departed bool
	err := sqlx.Get(q, &departed, `SELECT `+departedWhere+` FROM (SELECT $1::text AS team_id, $2::text AS user_id) p`+
		departedHost("p.team_id", "p.user_id"), teamID, userID)
	return departed, errors.Wrap(err, "failed to check whether a person left")
}

// Outcomes of a settlement: the company paid for the points, or closed them without paying.
const (
	DepartedPaid    = "paid"
	DepartedNotPaid = "none"
)

var (
	// ErrDepartedReturned: the person is in the team.
	ErrDepartedReturned = errors.New("person has not left the team")
	// ErrDepartedChanged: the balance is not what the admin saw, or there is nothing left.
	ErrDepartedChanged = errors.New("departed balance changed")
	// ErrDepartedRecent: some points are so new that their sender may still take them back.
	ErrDepartedRecent = errors.New("departed balance has recent points")
)

// DepartedSettlementRequest closes the whole balance of someone who left. Points is the balance
// the admin saw. RecentWindow is how long a sender may take points back (018 research R2).
type DepartedSettlementRequest struct {
	TeamID       string
	UserID       string
	ActorID      string
	Outcome      string
	Points       int
	Note         string
	RecentWindow int64
}

// departedDetail is the audit detail of a settlement (data-model.md).
type departedDetail struct {
	Outcome     string `json:"outcome"`
	Points      int    `json:"points"`
	WonPerPoint *int   `json:"won_per_point,omitempty"`
	Note        string `json:"note,omitempty"`
}

// SettleDeparted stores a settlement, a ledger line that takes the balance to 0 and an audit line,
// together (research R3). The balance row is locked first, so of two admins one finds nothing
// left and gets ErrDepartedChanged. The note is only in the audit line: the person can read their
// own ledger when they come back (research R8).
func (s *SQLStore) SettleDeparted(req DepartedSettlementRequest) error {
	tx, err := s.db.Beginx()
	if err != nil {
		return errors.Wrap(err, "failed to begin transaction")
	}
	defer func() { _ = tx.Rollback() }()

	if err = lockPointBalances(tx, req.TeamID, []string{req.UserID}, 0); err != nil {
		return err
	}
	departed, err := isDeparted(tx, req.TeamID, req.UserID)
	if err != nil {
		return err
	}
	if !departed {
		return ErrDepartedReturned
	}
	now, err := dbNowMillis(tx)
	if err != nil {
		return err
	}
	points, err := redeemablePoints(tx, req.TeamID, req.UserID, now-req.RecentWindow)
	if err != nil {
		return err
	}
	if points.Balance <= 0 || points.Balance != req.Points {
		return ErrDepartedChanged
	}
	if points.PendingRecent > 0 {
		return ErrDepartedRecent
	}
	won, err := pointKRWValue(tx, req.TeamID)
	if err != nil {
		return err
	}

	id := model.NewId()
	if _, err = tx.Exec(`INSERT INTO rr_departed_settlements (id, team_id, user_id, outcome, points, krw_value, actor_id, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`, id, req.TeamID, req.UserID, req.Outcome, points.Balance, won, req.ActorID, now); err != nil {
		return errors.Wrap(err, "failed to add a departed settlement")
	}
	if err = addPointLine(tx, req.TeamID, req.UserID, PointKindDepartedSettlement, -points.Balance,
		pointRefDepartedSettlement, id, req.ActorID, "", now); err != nil {
		return err
	}
	if err = addAuditLines(tx, AuditLine{
		TeamID: req.TeamID, ActorID: req.ActorID, SubjectID: req.UserID,
		Category: AuditCategoryDeparture, Action: AuditActionDepartedSettled,
		EntityType: pointRefDepartedSettlement, EntityID: id,
		Detail:    departedDetail{Outcome: req.Outcome, Points: points.Balance, WonPerPoint: won, Note: req.Note},
		CreatedAt: now,
	}); err != nil {
		return err
	}
	return errors.Wrap(tx.Commit(), "failed to commit a departed settlement")
}
