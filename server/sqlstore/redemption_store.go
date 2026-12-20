package sqlstore

import (
	"database/sql"
	stderrors "errors"
	"fmt"
	"strings"

	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
	"github.com/mattermost/mattermost/server/public/model"
	"github.com/pkg/errors"
)

// Redemption statuses (specs/018-reward-redemption/data-model.md).
const (
	RedemptionRequested = "requested"
	RedemptionApproved  = "approved"
	RedemptionFulfilled = "fulfilled"
	RedemptionRejected  = "rejected"
	RedemptionCancelled = "cancelled" //nolint:misspell // the stored status value in data-model.md
)

const redemptionRequestKeyConstraint = "rr_redemptions_request_key_key"

var (
	ErrRedemptionNotFound = errors.New("redemption not found")
	// ErrRedemptionDecided: the request is no longer in a state the change starts from.
	ErrRedemptionDecided = errors.New("redemption already decided")
	// ErrRedemptionOwnRequest: no one approves, rejects or fulfills their own request.
	ErrRedemptionOwnRequest = errors.New("redemption is the actor's own")
	// ErrRedemptionNotRequester: only the requester cancels.
	ErrRedemptionNotRequester = errors.New("only the requester cancels a redemption")
	ErrRewardSoldOut          = errors.New("reward sold out")
	ErrRewardLimitReached     = errors.New("reward limit reached for the period")
)

// NotEnoughPointsError says the person cannot spend the price now. Redeemable is what they can.
type NotEnoughPointsError struct {
	Redeemable int
}

func (e *NotEnoughPointsError) Error() string { return "not enough redeemable points" }

// PriceChangedError says the item costs Price now, not what the screen showed.
type PriceChangedError struct {
	Price int
}

func (e *PriceChangedError) Error() string { return "reward price changed" }

// Redemption is a row in rr_redemptions.
type Redemption struct {
	ID           string  `db:"id"`
	TeamID       string  `db:"team_id"`
	UserID       string  `db:"user_id"`
	RewardID     string  `db:"reward_id"`
	RewardName   string  `db:"reward_name"`
	Price        int     `db:"price"`
	Status       string  `db:"status"`
	RequestKey   string  `db:"request_key"`
	RequestedAt  int64   `db:"requested_at"`
	DecidedBy    *string `db:"decided_by"`
	DecidedAt    *int64  `db:"decided_at"`
	DecisionNote *string `db:"decision_note"`
	FulfilledBy  *string `db:"fulfilled_by"`
	FulfilledAt  *int64  `db:"fulfilled_at"`
	FulfillMemo  *string `db:"fulfill_memo"`
	CancelledAt  *int64  `db:"cancelled_at"` //nolint:misspell // column name in migration 000011
	// KRWRecorded says the delivery kept what a point was worth then, and FulfilledKRWValue is
	// that value, nil when the team had none (specs/020-krw-settlement/data-model.md).
	FulfilledKRWValue *int `db:"fulfilled_krw_value"`
	KRWRecorded       bool `db:"krw_recorded"`
}

const redemptionColumns = `id, team_id, user_id, reward_id, reward_name, price, status, request_key, requested_at,
	decided_by, decided_at, decision_note, fulfilled_by, fulfilled_at, fulfill_memo, cancelled_at, fulfilled_krw_value, krw_recorded` //nolint:misspell // column name in migration 000011

// RedemptionRequest asks for an item. PeriodStarts maps a limit period to its start in the team's
// time zone; RecentWindow is how long received points wait before they can be spent (research R2).
type RedemptionRequest struct {
	TeamID        string
	UserID        string
	RewardID      string
	ExpectedPrice int
	RequestKey    string
	PeriodStarts  map[string]int64
	RecentWindow  int64
}

// RedeemablePoints is a balance less the points received in the recent window.
type RedeemablePoints struct {
	Balance       int
	PendingRecent int
	Redeemable    int
}

// RequestRedemption stores a request and takes its price and one of its stock. It returns the
// request made earlier with the same key, and false, instead of making another (research R5).
// Locks: the item row, then the person's balance row (research R3).
func (s *SQLStore) RequestRedemption(req RedemptionRequest) (*Redemption, bool, error) {
	if existing, err := redemptionByKey(s.db, req.TeamID, req.UserID, req.RequestKey); err != nil || existing != nil {
		return existing, false, err
	}

	tx, err := s.db.Beginx()
	if err != nil {
		return nil, false, errors.Wrap(err, "failed to begin transaction")
	}
	defer func() { _ = tx.Rollback() }()

	reward, err := getReward(tx, req.TeamID, req.RewardID, true)
	if err != nil {
		return nil, false, err
	}
	// A request with the same key may have been made while this one waited on the item row.
	if existing, keyErr := redemptionByKey(tx, req.TeamID, req.UserID, req.RequestKey); keyErr != nil || existing != nil {
		return existing, false, keyErr
	}
	if err = checkRedemptionOf(tx, reward, req); err != nil {
		return nil, false, err
	}

	// The balance row exists after this; its updated_at is a placeholder until the line below.
	if err = lockPointBalances(tx, req.TeamID, []string{req.UserID}, 0); err != nil {
		return nil, false, err
	}
	now, err := dbNowMillis(tx)
	if err != nil {
		return nil, false, err
	}
	points, err := redeemablePoints(tx, req.TeamID, req.UserID, now-req.RecentWindow)
	if err != nil {
		return nil, false, err
	}
	if points.Redeemable < reward.Price {
		return nil, false, &NotEnoughPointsError{Redeemable: points.Redeemable}
	}

	r := &Redemption{
		ID: model.NewId(), TeamID: req.TeamID, UserID: req.UserID, RewardID: reward.ID,
		RewardName: reward.Name, Price: reward.Price, Status: RedemptionRequested,
		RequestKey: req.RequestKey, RequestedAt: now,
	}
	if _, err = tx.NamedExec(`INSERT INTO rr_redemptions (`+redemptionColumns+`)
		VALUES (:id, :team_id, :user_id, :reward_id, :reward_name, :price, :status, :request_key, :requested_at,
		        :decided_by, :decided_at, :decision_note, :fulfilled_by, :fulfilled_at, :fulfill_memo,
		        :cancelled_at, :fulfilled_krw_value, :krw_recorded)`, r); err != nil { //nolint:misspell // column name in migration 000011
		var pqErr *pq.Error
		if stderrors.As(err, &pqErr) && pqErr.Code == "23505" && pqErr.Constraint == redemptionRequestKeyConstraint {
			_ = tx.Rollback()
			existing, keyErr := redemptionByKey(s.db, req.TeamID, req.UserID, req.RequestKey)
			return existing, false, keyErr
		}
		return nil, false, errors.Wrap(err, "failed to insert redemption")
	}
	if reward.Stock != nil {
		if _, err = tx.Exec(`UPDATE rr_rewards SET stock = stock - 1 WHERE id = $1`, reward.ID); err != nil {
			return nil, false, errors.Wrap(err, "failed to take reward stock")
		}
	}
	if err = addPointLine(tx, req.TeamID, req.UserID, PointKindRedemption, -reward.Price, pointRefRedemption, r.ID, req.UserID, "", now); err != nil {
		return nil, false, err
	}
	if err = addAuditLines(tx, redemptionAuditLine(r, req.UserID, AuditActionRedemptionRequested, nil, now)); err != nil {
		return nil, false, err
	}
	if err = tx.Commit(); err != nil {
		return nil, false, errors.Wrap(err, "failed to commit redemption")
	}
	return r, true, nil
}

// checkRedemptionOf checks a locked item: shown, at the price the person saw, in stock and under
// the person's limit for the period. Rejected and canceled requests do not count (research R7).
func checkRedemptionOf(tx *sqlx.Tx, reward *Reward, req RedemptionRequest) error {
	if !reward.Active {
		return ErrRewardNotFound
	}
	if reward.Price != req.ExpectedPrice {
		return &PriceChangedError{Price: reward.Price}
	}
	if reward.Stock != nil && *reward.Stock <= 0 {
		return ErrRewardSoldOut
	}
	if reward.LimitCount == nil || reward.LimitPeriod == nil {
		return nil
	}
	start, ok := req.PeriodStarts[*reward.LimitPeriod]
	if !ok {
		return fmt.Errorf("no start for the limit period %q", *reward.LimitPeriod)
	}
	var n int
	if err := tx.Get(&n, `SELECT count(*) FROM rr_redemptions
		WHERE team_id = $1 AND reward_id = $2 AND user_id = $3
		  AND status IN ('requested', 'approved', 'fulfilled') AND requested_at >= $4`,
		req.TeamID, reward.ID, req.UserID, start); err != nil {
		return errors.Wrap(err, "failed to count redemptions in the period")
	}
	if n >= *reward.LimitCount {
		return ErrRewardLimitReached
	}
	return nil
}

// RedemptionByKey returns the person's request sent with key, or nil if there is none.
func (s *SQLStore) RedemptionByKey(teamID, userID, key string) (*Redemption, error) {
	return redemptionByKey(s.db, teamID, userID, key)
}

func redemptionByKey(q sqlx.Queryer, teamID, userID, key string) (*Redemption, error) {
	var r Redemption
	err := sqlx.Get(q, &r, `SELECT `+redemptionColumns+` FROM rr_redemptions
		WHERE team_id = $1 AND user_id = $2 AND request_key = $3`, teamID, userID, key)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, errors.Wrap(err, "failed to get redemption by key")
	}
	return &r, nil
}

// redeemablePoints reads the balance and the points received after recentSince.
func redeemablePoints(q sqlx.Queryer, teamID, userID string, recentSince int64) (*RedeemablePoints, error) {
	var p RedeemablePoints
	err := sqlx.Get(q, &p.Balance,
		`SELECT COALESCE((SELECT balance FROM rr_point_balances WHERE team_id = $1 AND user_id = $2), 0)`, teamID, userID)
	if err != nil {
		return nil, errors.Wrap(err, "failed to get point balance")
	}
	err = sqlx.Get(q, &p.PendingRecent, `SELECT COALESCE(SUM(rc.points), 0) FROM rr_recognition_recipients rc
		JOIN rr_recognitions r ON r.id = rc.recognition_id
		WHERE r.team_id = $1 AND rc.user_id = $2 AND r.created_at > $3`, teamID, userID, recentSince)
	if err != nil {
		return nil, errors.Wrap(err, "failed to sum recent points")
	}
	p.Redeemable = max(p.Balance-p.PendingRecent, 0)
	return &p, nil
}

// RedeemablePoints reads what the person can spend now, by the database clock, without locking.
func (s *SQLStore) RedeemablePoints(teamID, userID string, recentWindow int64) (*RedeemablePoints, error) {
	var now int64
	if err := s.db.Get(&now, `SELECT (extract(epoch FROM clock_timestamp()) * 1000)::BIGINT`); err != nil {
		return nil, errors.Wrap(err, "failed to read the database clock")
	}
	return redeemablePoints(s.db, teamID, userID, now-recentWindow)
}

// GetRedemption returns a request of the team.
func (s *SQLStore) GetRedemption(teamID, id string) (*Redemption, error) {
	var r Redemption
	err := s.db.Get(&r, `SELECT `+redemptionColumns+` FROM rr_redemptions WHERE id = $1 AND team_id = $2`, id, teamID)
	if err == sql.ErrNoRows {
		return nil, ErrRedemptionNotFound
	}
	if err != nil {
		return nil, errors.Wrap(err, "failed to get redemption")
	}
	return &r, nil
}

// ListMyRedemptions returns the person's requests in the team, newest first, starting after
// before when it is set.
func (s *SQLStore) ListMyRedemptions(teamID, userID string, before *RecognitionCursor, limit int) ([]*Redemption, error) {
	query := `SELECT ` + redemptionColumns + ` FROM rr_redemptions WHERE team_id = $1 AND user_id = $2`
	args := []any{teamID, userID}
	if before != nil {
		query += ` AND (requested_at < $3 OR (requested_at = $3 AND id < $4))`
		args = append(args, before.CreatedAt, before.ID)
	}
	query += fmt.Sprintf(` ORDER BY requested_at DESC, id DESC LIMIT %d`, limit)
	out := []*Redemption{}
	if err := s.db.Select(&out, query, args...); err != nil {
		return nil, errors.Wrap(err, "failed to list redemptions")
	}
	return out, nil
}

// MyRedemptionPeriodCounts counts, for each item with a limit, the person's requests that count
// toward it in the item's current period (research R7). Items with none are left out.
func (s *SQLStore) MyRedemptionPeriodCounts(teamID, userID string, periodStarts map[string]int64) (map[string]int, error) {
	var rows []struct {
		RewardID string `db:"reward_id"`
		Count    int    `db:"n"`
	}
	err := s.db.Select(&rows, `SELECT d.reward_id, count(*) AS n FROM rr_redemptions d
		JOIN rr_rewards w ON w.id = d.reward_id AND w.team_id = d.team_id
		WHERE d.team_id = $1 AND d.user_id = $2 AND w.limit_period IS NOT NULL
		  AND d.status IN ('requested', 'approved', 'fulfilled')
		  AND d.requested_at >= CASE w.limit_period WHEN 'month' THEN $3::BIGINT WHEN 'quarter' THEN $4::BIGINT ELSE $5::BIGINT END
		GROUP BY d.reward_id`,
		teamID, userID, periodStarts["month"], periodStarts["quarter"], periodStarts["year"])
	if err != nil {
		return nil, errors.Wrap(err, "failed to count redemptions in the period")
	}
	counts := make(map[string]int, len(rows))
	for _, r := range rows {
		counts[r.RewardID] = r.Count
	}
	return counts, nil
}

// OpenRedemptionCount counts the person's requests not yet over: requested or approved.
func (s *SQLStore) OpenRedemptionCount(teamID, userID string) (int, error) {
	var n int
	err := s.db.Get(&n, `SELECT count(*) FROM rr_redemptions
		WHERE team_id = $1 AND user_id = $2 AND status IN ('requested', 'approved')`, teamID, userID)
	return n, errors.Wrap(err, "failed to count open redemptions")
}

// RedemptionChange moves a request to To: approved, fulfilled, rejected or canceled. Note is the
// approval or fulfillment note, or the reason of a rejection.
type RedemptionChange struct {
	TeamID  string
	ID      string
	ActorID string
	To      string
	Note    *string
}

// redemptionFrom lists the states each change starts from (research R4).
var redemptionFrom = map[string][]string{
	RedemptionApproved:  {RedemptionRequested},
	RedemptionFulfilled: {RedemptionApproved},
	RedemptionRejected:  {RedemptionRequested, RedemptionApproved},
	RedemptionCancelled: {RedemptionRequested},
}

// redemptionActions maps a status a request moves to onto its audit action.
var redemptionActions = map[string]string{
	RedemptionApproved:  AuditActionRedemptionApproved,
	RedemptionRejected:  AuditActionRedemptionRejected,
	RedemptionFulfilled: AuditActionRedemptionFulfilled,
	RedemptionCancelled: AuditActionRedemptionCancelled,
}

// redemptionAuditLine is the audit line of a step of request r. The subject is the requester.
// The note goes under "reason" for a decline and "note" for an approval or a delivery, and is
// left out when there is none (019 data-model.md). A delivery also says what a point was worth, if
// the team had set it (020 data-model.md).
func redemptionAuditLine(r *Redemption, actorID, action string, note *string, at int64) AuditLine {
	detail := map[string]any{"reward_name": r.RewardName, "price": r.Price}
	if note != nil {
		switch action {
		case AuditActionRedemptionRejected:
			detail["reason"] = *note
		case AuditActionRedemptionApproved, AuditActionRedemptionFulfilled:
			detail["note"] = *note
		}
	}
	if action == AuditActionRedemptionFulfilled && r.FulfilledKRWValue != nil {
		detail["won_per_point"] = *r.FulfilledKRWValue
	}
	return AuditLine{
		TeamID: r.TeamID, ActorID: actorID, SubjectID: r.UserID, Category: AuditCategoryRedemption, Action: action,
		EntityType: "redemption", EntityID: r.ID, Detail: detail, CreatedAt: at,
	}
}

// ChangeRedemption moves a request on. Rejecting and canceling give the price back and put one
// back in stock. Locks: the request row; for a refund then the item row and the requester's
// balance row (research R3).
func (s *SQLStore) ChangeRedemption(c RedemptionChange) (*Redemption, error) {
	from, ok := redemptionFrom[c.To]
	if !ok {
		return nil, fmt.Errorf("no change to %q", c.To)
	}
	tx, err := s.db.Beginx()
	if err != nil {
		return nil, errors.Wrap(err, "failed to begin transaction")
	}
	defer func() { _ = tx.Rollback() }()

	var r Redemption
	err = tx.Get(&r, `SELECT `+redemptionColumns+` FROM rr_redemptions WHERE id = $1 AND team_id = $2 FOR UPDATE`, c.ID, c.TeamID)
	if err == sql.ErrNoRows {
		return nil, ErrRedemptionNotFound
	}
	if err != nil {
		return nil, errors.Wrap(err, "failed to lock redemption")
	}
	if c.To == RedemptionCancelled && c.ActorID != r.UserID {
		return nil, ErrRedemptionNotRequester
	}
	if c.To != RedemptionCancelled && c.ActorID == r.UserID {
		return nil, ErrRedemptionOwnRequest
	}
	allowed := false
	for _, f := range from {
		allowed = allowed || r.Status == f
	}
	if !allowed {
		return nil, ErrRedemptionDecided
	}

	refund := c.To == RedemptionRejected || c.To == RedemptionCancelled
	if refund {
		if _, err = tx.Exec(`SELECT id FROM rr_rewards WHERE id = $1 FOR UPDATE`, r.RewardID); err != nil {
			return nil, errors.Wrap(err, "failed to lock reward")
		}
		if err = lockPointBalances(tx, r.TeamID, []string{r.UserID}, 0); err != nil {
			return nil, err
		}
	}
	now, err := dbNowMillis(tx)
	if err != nil {
		return nil, err
	}
	actor := c.ActorID
	switch c.To {
	case RedemptionApproved, RedemptionRejected:
		r.DecidedBy, r.DecidedAt, r.DecisionNote = &actor, &now, c.Note
	case RedemptionFulfilled:
		r.FulfilledBy, r.FulfilledAt, r.FulfillMemo = &actor, &now, c.Note
		// What a point is worth now stays with the delivery, whatever the setting becomes.
		if r.FulfilledKRWValue, err = pointKRWValue(tx, r.TeamID); err != nil {
			return nil, err
		}
		r.KRWRecorded = true
	case RedemptionCancelled:
		r.CancelledAt = &now
	}
	r.Status = c.To
	//nolint:misspell // cancelled_at is the column name in migration 000011
	if _, err = tx.NamedExec(`UPDATE rr_redemptions SET status = :status, decided_by = :decided_by,
		decided_at = :decided_at, decision_note = :decision_note, fulfilled_by = :fulfilled_by,
		fulfilled_at = :fulfilled_at, fulfill_memo = :fulfill_memo, cancelled_at = :cancelled_at,
		fulfilled_krw_value = :fulfilled_krw_value, krw_recorded = :krw_recorded
		WHERE id = :id`, &r); err != nil {
		return nil, errors.Wrap(err, "failed to change redemption")
	}
	if err = addAuditLines(tx, redemptionAuditLine(&r, c.ActorID, redemptionActions[c.To], c.Note, now)); err != nil {
		return nil, err
	}
	if refund {
		if _, err = tx.Exec(`UPDATE rr_rewards SET stock = LEAST(stock + 1, 1000000) WHERE id = $1 AND stock IS NOT NULL`, r.RewardID); err != nil {
			return nil, errors.Wrap(err, "failed to put reward stock back")
		}
		if err = addPointLine(tx, r.TeamID, r.UserID, PointKindRedemptionRefund, r.Price, pointRefRedemption, r.ID, c.ActorID, "", now); err != nil {
			return nil, err
		}
	}
	if err = tx.Commit(); err != nil {
		return nil, errors.Wrap(err, "failed to commit redemption change")
	}
	return &r, nil
}

// pointKRWValue is what a point is worth in won in the team now, nil when it is not set.
func pointKRWValue(q sqlx.Queryer, teamID string) (*int, error) {
	var value *int
	err := sqlx.Get(q, &value, `SELECT points_krw_value FROM rr_team_settings WHERE team_id = $1`, teamID)
	if err != nil && err != sql.ErrNoRows {
		return nil, errors.Wrap(err, "failed to get the won value of a point")
	}
	return value, nil
}

// Views of the requests tab (contracts/api.md).
const (
	RedemptionViewOpen     = "open"
	RedemptionViewApproved = "approved"
	RedemptionViewClosed   = "closed"
)

// RedemptionListItem is a request with how many times its requester got the same item.
type RedemptionListItem struct {
	Redemption
	FulfilledCount int `db:"fulfilled_count"`
}

// ListRedemptions lists the team's requests of a view: waiting or approved ones oldest first,
// closed ones newest first, starting after the cursor when it is set.
func (s *SQLStore) ListRedemptions(teamID, view string, after *RecognitionCursor, limit int) ([]*RedemptionListItem, error) {
	var statuses, order, cmp string
	switch view {
	case RedemptionViewOpen:
		statuses, order, cmp = `'requested'`, `ASC`, `>`
	case RedemptionViewApproved:
		statuses, order, cmp = `'approved'`, `ASC`, `>`
	case RedemptionViewClosed:
		statuses, order, cmp = `'fulfilled', 'rejected', 'cancelled'`, `DESC`, `<` //nolint:misspell // stored status value
	default:
		return nil, fmt.Errorf("unknown redemption view %q", view)
	}
	columns := "d." + strings.ReplaceAll(redemptionColumns, ", ", ", d.")
	query := `SELECT ` + columns + `,
		(SELECT count(*) FROM rr_redemptions f WHERE f.team_id = d.team_id AND f.user_id = d.user_id
		   AND f.reward_id = d.reward_id AND f.status = 'fulfilled') AS fulfilled_count
		FROM rr_redemptions d WHERE d.team_id = $1 AND d.status IN (` + statuses + `)`
	args := []any{teamID}
	if after != nil {
		query += ` AND (d.requested_at ` + cmp + ` $2 OR (d.requested_at = $2 AND d.id ` + cmp + ` $3))`
		args = append(args, after.CreatedAt, after.ID)
	}
	query += fmt.Sprintf(` ORDER BY d.requested_at %s, d.id %s LIMIT %d`, order, order, limit)
	out := []*RedemptionListItem{}
	if err := s.db.Select(&out, query, args...); err != nil {
		return nil, errors.Wrap(err, "failed to list redemptions")
	}
	return out, nil
}
