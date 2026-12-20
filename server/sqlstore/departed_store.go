package sqlstore

import (
	"github.com/jmoiron/sqlx"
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
