package sqlstore

import (
	"database/sql"
	stderrors "errors"
	"reflect"

	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
	"github.com/mattermost/mattermost/server/public/model"
	"github.com/pkg/errors"
)

var (
	ErrRewardNotFound  = errors.New("reward not found")
	ErrRewardNameTaken = errors.New("an active reward has the name")
	// ErrRewardImageNotFound: the item has no image, or is not the team's.
	ErrRewardImageNotFound = errors.New("reward image not found")
)

// RewardImage is a row in rr_reward_images.
type RewardImage struct {
	ContentType string `db:"content_type"`
	Data        []byte `db:"data"`
	UpdatedAt   int64  `db:"updated_at"`
}

// rewardActiveNameIndex keeps active reward names unique in a team, ignoring case.
const rewardActiveNameIndex = "idx_rr_rewards_team_active_lower_name"

// Reward is a row in rr_rewards (specs/018-reward-redemption/data-model.md). Nil Emoji, Stock,
// LimitCount, LimitPeriod and ImageUpdatedAt mean none, unlimited, no limit and no image.
type Reward struct {
	ID             string  `db:"id"`
	TeamID         string  `db:"team_id"`
	Name           string  `db:"name"`
	Description    string  `db:"description"`
	Emoji          *string `db:"emoji"`
	Price          int     `db:"price"`
	Stock          *int    `db:"stock"`
	LimitCount     *int    `db:"limit_count"`
	LimitPeriod    *string `db:"limit_period"`
	FulfillNote    string  `db:"fulfill_note"`
	Active         bool    `db:"active"`
	ImageUpdatedAt *int64  `db:"image_updated_at"`
	CreatedAt      int64   `db:"created_at"`
	UpdatedAt      int64   `db:"updated_at"`
}

// OptionalInt is a value that may be set to none.
type OptionalInt struct {
	Value *int
}

// RewardLimit is a per person limit; both nil means none.
type RewardLimit struct {
	Count  *int
	Period *string
}

// RewardPatch holds the fields to change; nil fields stay as they are. An empty Emoji is none.
type RewardPatch struct {
	Name        *string
	Description *string
	Emoji       *string
	Price       *int
	Stock       *OptionalInt
	Limit       *RewardLimit
	FulfillNote *string
	Active      *bool
}

const rewardColumns = `id, team_id, name, description, emoji, price, stock, limit_count, limit_period,
	fulfill_note, active, image_updated_at, created_at, updated_at`

// rewardWriteError turns a clash on the active name index into ErrRewardNameTaken.
func rewardWriteError(err error, msg string) error {
	var pqErr *pq.Error
	if stderrors.As(err, &pqErr) && pqErr.Code == "23505" && pqErr.Constraint == rewardActiveNameIndex {
		return ErrRewardNameTaken
	}
	return errors.Wrap(err, msg)
}

// CreateReward stores a new item and its audit line. It sets the ID when empty; the caller
// checks the fields. actorID is who added it (019 research R11).
func (s *SQLStore) CreateReward(r *Reward, actorID string) (*Reward, error) {
	created := *r
	if created.ID == "" {
		created.ID = model.NewId()
	}
	tx, err := s.db.Beginx()
	if err != nil {
		return nil, errors.Wrap(err, "failed to begin transaction")
	}
	defer func() { _ = tx.Rollback() }()
	_, err = tx.NamedExec(`INSERT INTO rr_rewards (`+rewardColumns+`)
		VALUES (:id, :team_id, :name, :description, :emoji, :price, :stock, :limit_count, :limit_period,
		        :fulfill_note, :active, :image_updated_at, :created_at, :updated_at)`, &created)
	if err != nil {
		return nil, rewardWriteError(err, "failed to insert reward")
	}
	err = addAuditLines(tx, rewardAuditLine(&created, actorID, AuditActionRewardCreated, map[string]any{
		"name": created.Name, "price": created.Price, "stock": optionalInt(created.Stock), "limit": rewardLimitValue(&created),
	}, created.CreatedAt))
	if err != nil {
		return nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, errors.Wrap(err, "failed to commit reward")
	}
	return &created, nil
}

// rewardAuditLine is an audit line about the item r.
func rewardAuditLine(r *Reward, actorID, action string, detail any, at int64) AuditLine {
	return AuditLine{
		TeamID: r.TeamID, ActorID: actorID, Category: AuditCategoryReward, Action: action,
		EntityType: "reward", EntityID: r.ID, Detail: detail, CreatedAt: at,
	}
}

// rewardLimitValue is the item's per person limit in an audit line, nil for none.
func rewardLimitValue(r *Reward) any {
	if r.LimitCount == nil || r.LimitPeriod == nil {
		return nil
	}
	return map[string]any{"count": *r.LimitCount, "period": *r.LimitPeriod}
}

func optionalString(p *string) any {
	if p == nil {
		return nil
	}
	return *p
}

// rewardChanges lists the item fields that differ, by their audit key.
func rewardChanges(from, to *Reward) map[string]auditChange {
	changes := map[string]auditChange{}
	add := func(key string, a, b any) {
		if !reflect.DeepEqual(a, b) {
			changes[key] = auditChange{a, b}
		}
	}
	add("name", from.Name, to.Name)
	add("description", from.Description, to.Description)
	add("emoji", optionalString(from.Emoji), optionalString(to.Emoji))
	add("price", from.Price, to.Price)
	add("stock", optionalInt(from.Stock), optionalInt(to.Stock))
	add("limit", rewardLimitValue(from), rewardLimitValue(to))
	add("fulfill_note", from.FulfillNote, to.FulfillNote)
	add("active", from.Active, to.Active)
	return changes
}

// rewardUpdateLine is the audit line of an update, or nil when nothing changed. A change of
// active alone is hiding or showing the item; with other changes it is one update line.
func rewardUpdateLine(from, to *Reward, actorID string, at int64) *AuditLine {
	changes := rewardChanges(from, to)
	if len(changes) == 0 {
		return nil
	}
	if _, ok := changes["active"]; ok && len(changes) == 1 {
		action := AuditActionRewardShown
		if !to.Active {
			action = AuditActionRewardHidden
		}
		line := rewardAuditLine(to, actorID, action, map[string]any{"name": to.Name}, at)
		return &line
	}
	line := rewardAuditLine(to, actorID, AuditActionRewardUpdated, map[string]any{"name": to.Name, "changes": changes}, at)
	return &line
}

// GetReward returns an item of the team, hidden or not.
func (s *SQLStore) GetReward(teamID, id string) (*Reward, error) {
	return getReward(s.db, teamID, id, false)
}

func getReward(q sqlx.Queryer, teamID, id string, lock bool) (*Reward, error) {
	query := `SELECT ` + rewardColumns + ` FROM rr_rewards WHERE id = $1 AND team_id = $2`
	if lock {
		query += ` FOR UPDATE`
	}
	var r Reward
	err := sqlx.Get(q, &r, query, id, teamID)
	if err == sql.ErrNoRows {
		return nil, ErrRewardNotFound
	}
	if err != nil {
		return nil, errors.Wrap(err, "failed to get reward")
	}
	return &r, nil
}

// UpdateReward changes the fields set in patch on an item of the team.
// It writes an audit line with the fields that changed; actorID is who changed them.
func (s *SQLStore) UpdateReward(teamID, id string, patch RewardPatch, at int64, actorID string) (*Reward, error) {
	tx, err := s.db.Beginx()
	if err != nil {
		return nil, errors.Wrap(err, "failed to begin transaction")
	}
	defer func() { _ = tx.Rollback() }()

	r, err := getReward(tx, teamID, id, true)
	if err != nil {
		return nil, err
	}
	before := *r
	applyRewardPatch(r, patch)
	r.UpdatedAt = at
	_, err = tx.NamedExec(`UPDATE rr_rewards SET name = :name, description = :description, emoji = :emoji,
		    price = :price, stock = :stock, limit_count = :limit_count, limit_period = :limit_period,
		    fulfill_note = :fulfill_note, active = :active, updated_at = :updated_at
		WHERE id = :id`, r)
	if err != nil {
		return nil, rewardWriteError(err, "failed to update reward")
	}
	if line := rewardUpdateLine(&before, r, actorID, at); line != nil {
		if err = addAuditLines(tx, *line); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, errors.Wrap(err, "failed to commit reward")
	}
	return r, nil
}

func applyRewardPatch(r *Reward, patch RewardPatch) {
	if patch.Name != nil {
		r.Name = *patch.Name
	}
	if patch.Description != nil {
		r.Description = *patch.Description
	}
	if patch.Emoji != nil {
		r.Emoji = nil
		if *patch.Emoji != "" {
			emoji := *patch.Emoji
			r.Emoji = &emoji
		}
	}
	if patch.Price != nil {
		r.Price = *patch.Price
	}
	if patch.Stock != nil {
		r.Stock = patch.Stock.Value
	}
	if patch.Limit != nil {
		r.LimitCount, r.LimitPeriod = patch.Limit.Count, patch.Limit.Period
	}
	if patch.FulfillNote != nil {
		r.FulfillNote = *patch.FulfillNote
	}
	if patch.Active != nil {
		r.Active = *patch.Active
	}
}

// ListRewards returns the team's items, active first, then by price and name. Hidden items are
// left out unless asked. It does not read the images.
func (s *SQLStore) ListRewards(teamID string, includeInactive bool) ([]*Reward, error) {
	query := `SELECT ` + rewardColumns + ` FROM rr_rewards WHERE team_id = $1`
	if !includeInactive {
		query += ` AND active`
	}
	query += ` ORDER BY active DESC, price, name, id`
	out := []*Reward{}
	if err := s.db.Select(&out, query, teamID); err != nil {
		return nil, errors.Wrap(err, "failed to list rewards")
	}
	return out, nil
}

// PutRewardImage stores or replaces the item's image and sets the item's image version to at.
// The caller checks the content. actorID is who set it.
func (s *SQLStore) PutRewardImage(teamID, id, contentType string, data []byte, at int64, actorID string) error {
	return s.changeRewardImage(teamID, id, func(tx *sqlx.Tx, r *Reward) error {
		if _, err := tx.Exec(`INSERT INTO rr_reward_images (reward_id, content_type, data, updated_at) VALUES ($1, $2, $3, $4)
			ON CONFLICT (reward_id) DO UPDATE SET content_type = EXCLUDED.content_type, data = EXCLUDED.data,
			    updated_at = EXCLUDED.updated_at`, id, contentType, data, at); err != nil {
			return errors.Wrap(err, "failed to save reward image")
		}
		if _, err := tx.Exec(`UPDATE rr_rewards SET image_updated_at = $2 WHERE id = $1`, id, at); err != nil {
			return errors.Wrap(err, "failed to set reward image version")
		}
		return addAuditLines(tx, rewardAuditLine(r, actorID, AuditActionRewardImageSet, map[string]any{"name": r.Name}, at))
	})
}

// DeleteRewardImage removes the item's image, if any. Removing an image writes an audit line at
// at; removing none changes nothing.
func (s *SQLStore) DeleteRewardImage(teamID, id string, at int64, actorID string) error {
	return s.changeRewardImage(teamID, id, func(tx *sqlx.Tx, r *Reward) error {
		res, err := tx.Exec(`DELETE FROM rr_reward_images WHERE reward_id = $1`, id)
		if err != nil {
			return errors.Wrap(err, "failed to delete reward image")
		}
		if _, err = tx.Exec(`UPDATE rr_rewards SET image_updated_at = NULL WHERE id = $1`, id); err != nil {
			return errors.Wrap(err, "failed to clear reward image version")
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return nil
		}
		return addAuditLines(tx, rewardAuditLine(r, actorID, AuditActionRewardImageRemoved, map[string]any{"name": r.Name}, at))
	})
}

// changeRewardImage locks the team's item and runs fn with it in the same transaction.
func (s *SQLStore) changeRewardImage(teamID, id string, fn func(tx *sqlx.Tx, r *Reward) error) error {
	tx, err := s.db.Beginx()
	if err != nil {
		return errors.Wrap(err, "failed to begin transaction")
	}
	defer func() { _ = tx.Rollback() }()
	r, err := getReward(tx, teamID, id, true)
	if err != nil {
		return err
	}
	if err := fn(tx, r); err != nil {
		return err
	}
	return errors.Wrap(tx.Commit(), "failed to commit reward image")
}

// GetRewardImage returns the image of the team's item.
func (s *SQLStore) GetRewardImage(teamID, id string) (*RewardImage, error) {
	var img RewardImage
	err := s.db.Get(&img, `SELECT i.content_type, i.data, i.updated_at FROM rr_reward_images i
		JOIN rr_rewards r ON r.id = i.reward_id WHERE i.reward_id = $1 AND r.team_id = $2`, id, teamID)
	if err == sql.ErrNoRows {
		return nil, ErrRewardImageNotFound
	}
	if err != nil {
		return nil, errors.Wrap(err, "failed to get reward image")
	}
	return &img, nil
}

// RewardManagerIDs lists the team's reward managers in user ID order. People who left stay on the
// list until an admin takes them off (specs/018-reward-redemption/research.md R8).
func (s *SQLStore) RewardManagerIDs(teamID string) ([]string, error) {
	return rewardManagerIDs(s.db, teamID)
}

func rewardManagerIDs(q sqlx.Queryer, teamID string) ([]string, error) {
	ids := []string{}
	if err := sqlx.Select(q, &ids, `SELECT user_id FROM rr_reward_managers WHERE team_id = $1 ORDER BY user_id`, teamID); err != nil {
		return nil, errors.Wrap(err, "failed to get reward managers")
	}
	return ids, nil
}

// replaceRewardManagers sets the team's reward managers to ids, each once.
func replaceRewardManagers(tx sqlx.Execer, teamID string, ids []string) error {
	if _, err := tx.Exec(`DELETE FROM rr_reward_managers WHERE team_id = $1`, teamID); err != nil {
		return errors.Wrap(err, "failed to clear reward managers")
	}
	if _, err := tx.Exec(
		`INSERT INTO rr_reward_managers (team_id, user_id)
		 SELECT DISTINCT $1, user_id FROM unnest($2::varchar[]) AS user_id`,
		teamID, pq.Array(ids)); err != nil {
		return errors.Wrap(err, "failed to save reward managers")
	}
	return nil
}
