package sqlstore

import (
	"database/sql"
	"encoding/json"
	stderrors "errors"

	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
	"github.com/mattermost/mattermost/server/public/model"
	"github.com/pkg/errors"
)

// ErrAdjustmentExceedsRedeemable says a lowering takes more than the person can spend now.
var ErrAdjustmentExceedsRedeemable = errors.New("adjustment exceeds redeemable points")

const auditRequestKeyConstraint = "uq_rr_audit_log_request"

// AdjustmentRequest raises (Delta > 0) or lowers (Delta < 0) a person's points. RecentWindow is
// how long received points wait before they can be taken (018 research R2). The handler checks
// the amount, the reason and the request key before this.
type AdjustmentRequest struct {
	TeamID       string
	UserID       string
	ActorID      string
	Delta        int
	Reason       string
	RequestKey   string
	RecentWindow int64
}

// Adjustment is a stored adjustment: its audit line ID and ledger line ID, who did it to whom,
// and the balance it left.
type Adjustment struct {
	ID           string
	LineID       string
	TeamID       string
	UserID       string
	ActorID      string
	Delta        int
	Reason       string
	BalanceAfter int
	CreatedAt    int64
}

type adjustmentDetail struct {
	Delta        int    `json:"delta"`
	Reason       string `json:"reason"`
	BalanceAfter int    `json:"balance_after"`
}

// AdjustPoints stores an adjustment: a ledger line, the new balance and an audit line, together
// (research R4). It returns the adjustment made earlier with the same key by the same admin in
// the team, and false, instead of making another. Locks: the person's balance row only.
func (s *SQLStore) AdjustPoints(req AdjustmentRequest) (*Adjustment, bool, error) {
	tx, err := s.db.Beginx()
	if err != nil {
		return nil, false, errors.Wrap(err, "failed to begin transaction")
	}
	defer func() { _ = tx.Rollback() }()

	if err = lockPointBalances(tx, req.TeamID, []string{req.UserID}, 0); err != nil {
		return nil, false, err
	}
	// Read after the lock: a request with the same key for the same person waited on it.
	if existing, keyErr := adjustmentByKey(tx, req.TeamID, req.ActorID, req.RequestKey); keyErr != nil || existing != nil {
		return existing, false, keyErr
	}
	now, err := dbNowMillis(tx)
	if err != nil {
		return nil, false, err
	}
	points, err := redeemablePoints(tx, req.TeamID, req.UserID, now-req.RecentWindow)
	if err != nil {
		return nil, false, err
	}
	if req.Delta < 0 && -req.Delta > points.Redeemable {
		return nil, false, ErrAdjustmentExceedsRedeemable
	}

	a := &Adjustment{
		ID: model.NewId(), TeamID: req.TeamID, UserID: req.UserID, ActorID: req.ActorID,
		Delta: req.Delta, Reason: req.Reason, BalanceAfter: points.Balance + req.Delta, CreatedAt: now,
	}
	if err = addPointLine(tx, req.TeamID, req.UserID, PointKindAdjustment, req.Delta, pointRefAdjustment, a.ID, req.ActorID, req.Reason, now); err != nil {
		return nil, false, err
	}
	if err = tx.Get(&a.LineID, `SELECT id FROM rr_point_ledger WHERE idempotency_key = $1`,
		PointKindAdjustment+":"+a.ID+":"+req.UserID); err != nil {
		return nil, false, errors.Wrap(err, "failed to read the adjustment ledger line")
	}
	err = addAuditLines(tx, AuditLine{
		ID: a.ID, TeamID: req.TeamID, ActorID: req.ActorID, SubjectID: req.UserID,
		Category: AuditCategoryAdjustment, Action: AuditActionPointsAdjusted,
		EntityType: pointRefAdjustment, EntityID: a.ID,
		Detail:     adjustmentDetail{Delta: a.Delta, Reason: a.Reason, BalanceAfter: a.BalanceAfter},
		RequestKey: req.RequestKey, CreatedAt: now,
	})
	if err != nil {
		// The same key used at once for another person: the other request won.
		var pqErr *pq.Error
		if stderrors.As(err, &pqErr) && pqErr.Code == "23505" && pqErr.Constraint == auditRequestKeyConstraint {
			_ = tx.Rollback()
			existing, keyErr := adjustmentByKey(s.db, req.TeamID, req.ActorID, req.RequestKey)
			return existing, false, keyErr
		}
		return nil, false, err
	}
	if err = tx.Commit(); err != nil {
		return nil, false, errors.Wrap(err, "failed to commit adjustment")
	}
	return a, true, nil
}

func adjustmentByKey(q sqlx.Queryer, teamID, actorID, key string) (*Adjustment, error) {
	var row struct {
		ID        string `db:"id"`
		LineID    string `db:"line_id"`
		UserID    string `db:"subject_id"`
		Detail    []byte `db:"detail"`
		CreatedAt int64  `db:"created_at"`
	}
	err := sqlx.Get(q, &row, `SELECT a.id, COALESCE(l.id, '') AS line_id, COALESCE(a.subject_id, '') AS subject_id,
			a.detail, a.created_at
		FROM rr_audit_log a
		LEFT JOIN rr_point_ledger l ON l.idempotency_key = '`+PointKindAdjustment+`:' || a.id || ':' || a.subject_id
		WHERE a.team_id = $1 AND a.actor_id = $2 AND a.request_key = $3`, teamID, actorID, key)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, errors.Wrap(err, "failed to get adjustment by key")
	}
	var d adjustmentDetail
	if err = json.Unmarshal(row.Detail, &d); err != nil {
		return nil, errors.Wrap(err, "failed to read adjustment detail")
	}
	return &Adjustment{
		ID: row.ID, LineID: row.LineID, TeamID: teamID, UserID: row.UserID, ActorID: actorID,
		Delta: d.Delta, Reason: d.Reason, BalanceAfter: d.BalanceAfter, CreatedAt: row.CreatedAt,
	}, nil
}
