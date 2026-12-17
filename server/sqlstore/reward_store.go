package sqlstore

import (
	"database/sql"
	stderrors "errors"

	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
	"github.com/mattermost/mattermost/server/public/model"
	"github.com/pkg/errors"
)

var (
	ErrRewardNotFound  = errors.New("reward not found")
	ErrRewardNameTaken = errors.New("an active reward has the name")
)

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

// CreateReward stores a new item. It sets the ID when empty; the caller checks the fields.
func (s *SQLStore) CreateReward(r *Reward) (*Reward, error) {
	created := *r
	if created.ID == "" {
		created.ID = model.NewId()
	}
	_, err := s.db.NamedExec(`INSERT INTO rr_rewards (`+rewardColumns+`)
		VALUES (:id, :team_id, :name, :description, :emoji, :price, :stock, :limit_count, :limit_period,
		        :fulfill_note, :active, :image_updated_at, :created_at, :updated_at)`, &created)
	if err != nil {
		return nil, rewardWriteError(err, "failed to insert reward")
	}
	return &created, nil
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
func (s *SQLStore) UpdateReward(teamID, id string, patch RewardPatch, at int64) (*Reward, error) {
	tx, err := s.db.Beginx()
	if err != nil {
		return nil, errors.Wrap(err, "failed to begin transaction")
	}
	defer func() { _ = tx.Rollback() }()

	r, err := getReward(tx, teamID, id, true)
	if err != nil {
		return nil, err
	}
	applyRewardPatch(r, patch)
	r.UpdatedAt = at
	_, err = tx.NamedExec(`UPDATE rr_rewards SET name = :name, description = :description, emoji = :emoji,
		    price = :price, stock = :stock, limit_count = :limit_count, limit_period = :limit_period,
		    fulfill_note = :fulfill_note, active = :active, updated_at = :updated_at
		WHERE id = :id`, r)
	if err != nil {
		return nil, rewardWriteError(err, "failed to update reward")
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

// RewardManagerIDs lists the team's reward managers in user ID order. People who left stay on the
// list until an admin takes them off (specs/018-reward-redemption/research.md R8).
func (s *SQLStore) RewardManagerIDs(teamID string) ([]string, error) {
	ids := []string{}
	if err := s.db.Select(&ids, `SELECT user_id FROM rr_reward_managers WHERE team_id = $1 ORDER BY user_id`, teamID); err != nil {
		return nil, errors.Wrap(err, "failed to get reward managers")
	}
	return ids, nil
}
