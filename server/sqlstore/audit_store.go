package sqlstore

import (
	"encoding/json"
	"fmt"

	"github.com/jmoiron/sqlx"
	"github.com/mattermost/mattermost/server/public/model"
	"github.com/pkg/errors"
)

// Audit categories and actions (specs/019-audit-adjustment/data-model.md).
const (
	AuditCategoryAdjustment  = "adjustment"
	AuditCategorySettings    = "settings"
	AuditCategoryReward      = "reward"
	AuditCategoryRedemption  = "redemption"
	AuditCategoryRecognition = "recognition"
	AuditCategoryReview      = "review"
	AuditCategoryDeparture   = "departure"
	AuditCategoryAward       = "award"

	AuditActionPointsAdjusted           = "points_adjusted"
	AuditActionPointsSettingsChanged    = "points_settings_changed"
	AuditActionRewardManagerAdded       = "reward_manager_added"
	AuditActionRewardManagerRemoved     = "reward_manager_removed"
	AuditActionSettlementManagerAdded   = "settlement_manager_added"
	AuditActionSettlementManagerRemoved = "settlement_manager_removed"
	AuditActionRewardCreated            = "reward_created"
	AuditActionRewardUpdated            = "reward_updated"
	AuditActionRewardHidden             = "reward_hidden"
	AuditActionRewardShown              = "reward_shown"
	AuditActionRewardImageSet           = "reward_image_set"
	AuditActionRewardImageRemoved       = "reward_image_removed"
	AuditActionRedemptionRequested      = "redemption_requested"
	AuditActionRedemptionApproved       = "redemption_approved"
	AuditActionRedemptionRejected       = "redemption_rejected"
	AuditActionRedemptionFulfilled      = "redemption_fulfilled"
	AuditActionRedemptionCancelled      = "redemption_cancelled" //nolint:misspell // value in migration 000012
	AuditActionRecognitionHidden        = "recognition_hidden"
	AuditActionMutualReviewed           = "mutual_reviewed"
	AuditActionDepartedSettled          = "departed_settled"
	AuditActionAwardBonusPaid           = "award_bonus_paid"
)

// IsAuditCategory says whether c is one of the audit categories.
func IsAuditCategory(c string) bool {
	switch c {
	case AuditCategoryAdjustment, AuditCategorySettings, AuditCategoryReward, AuditCategoryRedemption, AuditCategoryRecognition,
		AuditCategoryReview, AuditCategoryDeparture, AuditCategoryAward:
		return true
	}
	return false
}

// AuditLine is one line of the append-only audit log. An empty ActorID or SubjectID is stored as
// NULL: the actor is unknown or the system, or the line is about no one in particular.
//
// When writing, Detail may be any value that marshals to a JSON object (nil means {}). When
// reading, Detail is the stored JSON as json.RawMessage.
type AuditLine struct {
	ID         string
	TeamID     string
	ActorID    string
	SubjectID  string
	Category   string
	Action     string
	EntityType string
	EntityID   string
	Detail     any
	RequestKey string
	CreatedAt  int64
}

// AuditFilter narrows the audit log: by category, and by a person who is the actor or the subject.
// A review line is about two people: the subject and the entity (specs/021-abuse-review research R5).
// Empty fields do not narrow.
type AuditFilter struct {
	Category string
	UserID   string
}

// AuditCursor is where a page of audit lines ends: the last line's time and ID.
type AuditCursor struct {
	CreatedAt int64
	ID        string
}

// addAuditLines writes the lines in the caller's transaction, so a change and its audit lines are
// kept or rolled back together (research R3). Lines without an ID get one.
func addAuditLines(tx *sqlx.Tx, lines ...AuditLine) error {
	for i := range lines {
		l := &lines[i]
		if l.ID == "" {
			l.ID = model.NewId()
		}
		detail := []byte("{}")
		if l.Detail != nil {
			b, err := json.Marshal(l.Detail)
			if err != nil {
				return errors.Wrap(err, "failed to encode audit detail")
			}
			detail = b
		}
		if _, err := tx.Exec(
			`INSERT INTO rr_audit_log (id, team_id, actor_id, subject_id, category, action, entity_type, entity_id,
				detail, request_key, created_at)
			 VALUES ($1, $2, NULLIF($3, ''), NULLIF($4, ''), $5, $6, $7, $8, $9, NULLIF($10, ''), $11)`,
			l.ID, l.TeamID, l.ActorID, l.SubjectID, l.Category, l.Action, l.EntityType, l.EntityID,
			string(detail), l.RequestKey, l.CreatedAt); err != nil {
			return errors.Wrap(err, "failed to add audit line")
		}
	}
	return nil
}

type auditRow struct {
	ID         string `db:"id"`
	TeamID     string `db:"team_id"`
	ActorID    string `db:"actor_id"`
	SubjectID  string `db:"subject_id"`
	Category   string `db:"category"`
	Action     string `db:"action"`
	EntityType string `db:"entity_type"`
	EntityID   string `db:"entity_id"`
	Detail     []byte `db:"detail"`
	RequestKey string `db:"request_key"`
	CreatedAt  int64  `db:"created_at"`
}

const auditColumns = `id, team_id, COALESCE(actor_id, '') AS actor_id, COALESCE(subject_id, '') AS subject_id,
	category, action, entity_type, entity_id, detail, COALESCE(request_key, '') AS request_key, created_at`

func (r *auditRow) line() *AuditLine {
	return &AuditLine{
		ID: r.ID, TeamID: r.TeamID, ActorID: r.ActorID, SubjectID: r.SubjectID, Category: r.Category,
		Action: r.Action, EntityType: r.EntityType, EntityID: r.EntityID, Detail: json.RawMessage(r.Detail),
		RequestKey: r.RequestKey, CreatedAt: r.CreatedAt,
	}
}

// ListAuditLines returns the team's audit lines, newest first, starting after before when it is
// set (research R9).
func (s *SQLStore) ListAuditLines(teamID string, filter AuditFilter, before *AuditCursor, limit int) ([]*AuditLine, error) {
	query := `SELECT ` + auditColumns + ` FROM rr_audit_log WHERE team_id = $1`
	args := []any{teamID}
	if filter.Category != "" {
		args = append(args, filter.Category)
		query += fmt.Sprintf(` AND category = $%d`, len(args))
	}
	if filter.UserID != "" {
		args = append(args, filter.UserID)
		query += fmt.Sprintf(` AND (actor_id = $%d OR subject_id = $%d
			OR (category = '`+AuditCategoryReview+`' AND entity_id = $%d))`, len(args), len(args), len(args))
	}
	if before != nil {
		args = append(args, before.CreatedAt, before.ID)
		query += fmt.Sprintf(` AND (created_at < $%d OR (created_at = $%d AND id < $%d))`, len(args)-1, len(args)-1, len(args))
	}
	query += fmt.Sprintf(` ORDER BY created_at DESC, id DESC LIMIT %d`, limit)
	var rows []auditRow
	if err := s.db.Select(&rows, query, args...); err != nil {
		return nil, errors.Wrap(err, "failed to list audit lines")
	}
	out := make([]*AuditLine, 0, len(rows))
	for i := range rows {
		out = append(out, rows[i].line())
	}
	return out, nil
}
