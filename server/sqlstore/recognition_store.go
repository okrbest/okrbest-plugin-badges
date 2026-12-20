package sqlstore

import (
	"database/sql"
	"slices"
	"strings"

	"github.com/jmoiron/sqlx"
	"github.com/mattermost/mattermost/server/public/model"
	"github.com/pkg/errors"
)

// DefaultRecognitionTimezone is the time zone of a team that has not chosen one.
const DefaultRecognitionTimezone = "Asia/Seoul"

// TeamRecognitionSettings is a team's row in rr_team_settings.
// See specs/007-recognition-foundation/data-model.md.
type TeamRecognitionSettings struct {
	TeamID               string  `db:"team_id"`
	RecognitionChannelID *string `db:"recognition_channel_id"`
	Timezone             string  `db:"timezone"`
	UpdatedBy            string  `db:"updated_by"`
	UpdatedAt            int64   `db:"updated_at"`
	// Weekly holds the weekly thanks time and summary settings (specs/014-weekly-thanks/data-model.md).
	// Reads always fill it. A save with nil leaves the saved values alone.
	Weekly *WeeklySettings `db:"-"`
	// CelebrationManagerIDs replaces the team's HR managers when saved through
	// SaveTeamRecognitionSettingsWithLeaders; nil keeps them. Reads leave it nil
	// (specs/016-celebrations/data-model.md CelebrationManager).
	CelebrationManagerIDs *[]string `db:"-"`
	// RewardManagerIDs replaces the team's reward managers in the same way; nil keeps them
	// (specs/018-reward-redemption/data-model.md RewardManager).
	RewardManagerIDs *[]string `db:"-"`
	// SettlementManagerIDs replaces the team's settlement managers in the same way; nil keeps them
	// (specs/020-krw-settlement/data-model.md SettlementManager).
	SettlementManagerIDs *[]string `db:"-"`
	// Points holds the team's point settings (specs/017-points-foundation/data-model.md
	// PointSettings). Reads always fill it. A save with nil leaves the saved values alone.
	Points *PointSettings `db:"-"`
}

// PointSettings are a team's thanks point settings. KRWValue is shown for reference only.
type PointSettings struct {
	Enabled          bool `db:"points_enabled"`
	MonthlyAllowance int  `db:"points_monthly_allowance"`
	PerRecipientMax  int  `db:"points_per_recipient_max"`
	KRWValue         *int `db:"points_krw_value"`
	ShowOnCard       bool `db:"points_show_on_card"`
}

// DefaultPointSettings are the settings of a team that has not changed them: points off,
// 100 points a month, at most 30 a person, shown on cards.
func DefaultPointSettings() PointSettings {
	return PointSettings{MonthlyAllowance: 100, PerRecipientMax: 30, ShowOnCard: true}
}

// WeeklySettings are a team's weekly thanks time and personal weekly summary settings.
// Times are minutes of the day in the team's time zone; Weekday counts from Sunday (0).
type WeeklySettings struct {
	ThanksTimeEnabled     bool `db:"thanks_time_enabled"`
	ThanksTimeWeekday     int  `db:"thanks_time_weekday"`
	ThanksTimeStartMinute int  `db:"thanks_time_start_minute"`
	ThanksTimeEndMinute   int  `db:"thanks_time_end_minute"`
	WeeklySummaryEnabled  bool `db:"weekly_summary_enabled"`
	// LeaderNudgeEnabled turns the biweekly leader nudge on (specs/015-leader-nudge/data-model.md).
	LeaderNudgeEnabled bool `db:"leader_nudge_enabled"`
	// CelebrationsEnabled turns the birthday and work anniversary cards on, and AnniversaryYears
	// picks the anniversaries they mark (specs/016-celebrations/data-model.md).
	CelebrationsEnabled bool   `db:"celebrations_enabled"`
	AnniversaryYears    string `db:"anniversary_years"`
}

// The anniversaries a team marks: 1, 3, 5, 10 and every 5 years after that, or every year.
const (
	AnniversaryYearsDefault = "default"
	AnniversaryYearsEvery   = "every"
)

// DefaultWeeklySettings are the settings of a team that has not changed them: thanks time on
// Fridays 15:00 to 18:00, the weekly summary, the leader nudge and celebrations on, with the default
// anniversaries.
func DefaultWeeklySettings() WeeklySettings {
	return WeeklySettings{
		ThanksTimeEnabled: true, ThanksTimeWeekday: 5, ThanksTimeStartMinute: 900, ThanksTimeEndMinute: 1080,
		WeeklySummaryEnabled: true, LeaderNudgeEnabled: true,
		CelebrationsEnabled: true, AnniversaryYears: AnniversaryYearsDefault,
	}
}

func defaultTeamRecognitionSettings(teamID string) *TeamRecognitionSettings {
	weekly := DefaultWeeklySettings()
	points := DefaultPointSettings()
	return &TeamRecognitionSettings{TeamID: teamID, Timezone: DefaultRecognitionTimezone, Weekly: &weekly, Points: &points}
}

type teamRecognitionSettingsRow struct {
	TeamRecognitionSettings
	WeeklySettings
	PointSettings
}

// GetTeamRecognitionSettings returns the team's settings, or the defaults when the team
// has none saved.
func (s *SQLStore) GetTeamRecognitionSettings(teamID string) (*TeamRecognitionSettings, error) {
	var row teamRecognitionSettingsRow
	err := s.db.Get(&row,
		`SELECT team_id, recognition_channel_id, timezone, updated_by, updated_at,
		        thanks_time_enabled, thanks_time_weekday, thanks_time_start_minute, thanks_time_end_minute,
		        weekly_summary_enabled, leader_nudge_enabled, celebrations_enabled, anniversary_years,
		        points_enabled, points_monthly_allowance, points_per_recipient_max, points_krw_value, points_show_on_card
		 FROM rr_team_settings WHERE team_id = $1`, teamID)
	if err == sql.ErrNoRows {
		return defaultTeamRecognitionSettings(teamID), nil
	}
	if err != nil {
		return nil, errors.Wrap(err, "failed to get team recognition settings")
	}
	settings := row.TeamRecognitionSettings
	weekly := row.WeeklySettings
	settings.Weekly = &weekly
	points := row.PointSettings
	settings.Points = &points
	return &settings, nil
}

// SaveTeamRecognitionSettings stores the team's settings, replacing any saved before. Weekly
// and point settings are replaced only when given.
func (s *SQLStore) SaveTeamRecognitionSettings(settings *TeamRecognitionSettings) (retErr error) {
	tx, err := s.db.Beginx()
	if err != nil {
		return errors.Wrap(err, "failed to begin transaction")
	}
	defer func() {
		if retErr != nil {
			_ = tx.Rollback()
		}
	}()
	before, err := lockSettingsBefore(tx, settings)
	if err != nil {
		return err
	}
	if err = saveTeamRecognitionSettings(tx, settings); err != nil {
		return err
	}
	if err = addSettingsAudit(tx, settings, before); err != nil {
		return err
	}
	return errors.Wrap(tx.Commit(), "failed to commit transaction")
}

// settingsBefore is what a settings save compares with for its audit lines (019 research R10).
type settingsBefore struct {
	points             PointSettings
	rewardManagers     []string
	settlementManagers []string
}

// lockSettingsBefore locks the team's settings row and reads its point settings, and the managers
// next replaces. A team that has not saved settings yet has the defaults.
func lockSettingsBefore(tx *sqlx.Tx, next *TeamRecognitionSettings) (*settingsBefore, error) {
	b := &settingsBefore{points: DefaultPointSettings()}
	// Read into its own value: sqlx fills pointer fields before it knows there is no row.
	var row PointSettings
	err := tx.Get(&row, `SELECT points_enabled, points_monthly_allowance, points_per_recipient_max,
			points_krw_value, points_show_on_card
		FROM rr_team_settings WHERE team_id = $1 FOR UPDATE`, next.TeamID)
	switch {
	case err == nil:
		b.points = row
	case err != sql.ErrNoRows:
		return nil, errors.Wrap(err, "failed to lock team settings")
	}
	if next.RewardManagerIDs != nil {
		if b.rewardManagers, err = rewardManagerIDs(tx, next.TeamID); err != nil {
			return nil, err
		}
	}
	if next.SettlementManagerIDs != nil {
		if b.settlementManagers, err = settlementManagerIDs(tx, next.TeamID); err != nil {
			return nil, err
		}
	}
	return b, nil
}

// auditChange is one changed value in an audit line: what it was and what it became.
type auditChange struct {
	From any `json:"from"`
	To   any `json:"to"`
}

func optionalInt(p *int) any {
	if p == nil {
		return nil
	}
	return *p
}

// pointSettingsChanges lists the point settings that differ, by their audit key.
func pointSettingsChanges(from, to PointSettings) map[string]auditChange {
	changes := map[string]auditChange{}
	if from.Enabled != to.Enabled {
		changes["enabled"] = auditChange{from.Enabled, to.Enabled}
	}
	if from.MonthlyAllowance != to.MonthlyAllowance {
		changes["monthly_allowance"] = auditChange{from.MonthlyAllowance, to.MonthlyAllowance}
	}
	if from.PerRecipientMax != to.PerRecipientMax {
		changes["per_recipient_max"] = auditChange{from.PerRecipientMax, to.PerRecipientMax}
	}
	if optionalInt(from.KRWValue) != optionalInt(to.KRWValue) {
		changes["won_per_point"] = auditChange{optionalInt(from.KRWValue), optionalInt(to.KRWValue)}
	}
	if from.ShowOnCard != to.ShowOnCard {
		changes["show_on_card"] = auditChange{from.ShowOnCard, to.ShowOnCard}
	}
	return changes
}

// addSettingsAudit writes one line for the point settings that changed and one line for each
// reward or settlement manager added or removed. Parts left out of the request are not compared (FR-014).
func addSettingsAudit(tx *sqlx.Tx, settings *TeamRecognitionSettings, before *settingsBefore) error {
	var lines []AuditLine
	line := func(action, subject string, detail any) AuditLine {
		return AuditLine{
			TeamID: settings.TeamID, ActorID: settings.UpdatedBy, SubjectID: subject,
			Category: AuditCategorySettings, Action: action, EntityType: "team_settings", EntityID: settings.TeamID,
			Detail: detail, CreatedAt: settings.UpdatedAt,
		}
	}
	if settings.Points != nil {
		if changes := pointSettingsChanges(before.points, *settings.Points); len(changes) > 0 {
			lines = append(lines, line(AuditActionPointsSettingsChanged, "", map[string]any{"changes": changes}))
		}
	}
	managers := func(was []string, next *[]string, added, removed string) {
		if next == nil {
			return
		}
		now := uniqueSorted(*next)
		for _, id := range now {
			if !slices.Contains(was, id) {
				lines = append(lines, line(added, id, nil))
			}
		}
		for _, id := range was {
			if !slices.Contains(now, id) {
				lines = append(lines, line(removed, id, nil))
			}
		}
	}
	managers(before.rewardManagers, settings.RewardManagerIDs, AuditActionRewardManagerAdded, AuditActionRewardManagerRemoved)
	managers(before.settlementManagers, settings.SettlementManagerIDs, AuditActionSettlementManagerAdded, AuditActionSettlementManagerRemoved)
	return addAuditLines(tx, lines...)
}

func saveTeamRecognitionSettings(db sqlx.Execer, settings *TeamRecognitionSettings) error {
	if err := saveTeamBaseAndWeeklySettings(db, settings); err != nil {
		return err
	}
	if settings.Points == nil {
		return nil
	}
	p := settings.Points
	_, err := db.Exec(
		`UPDATE rr_team_settings SET points_enabled = $2, points_monthly_allowance = $3,
		     points_per_recipient_max = $4, points_krw_value = $5, points_show_on_card = $6
		 WHERE team_id = $1`,
		settings.TeamID, p.Enabled, p.MonthlyAllowance, p.PerRecipientMax, p.KRWValue, p.ShowOnCard,
	)
	return errors.Wrap(err, "failed to save team point settings")
}

func saveTeamBaseAndWeeklySettings(db sqlx.Execer, settings *TeamRecognitionSettings) error {
	if settings.Weekly == nil {
		_, err := db.Exec(
			`INSERT INTO rr_team_settings (team_id, recognition_channel_id, timezone, updated_by, updated_at)
			 VALUES ($1, $2, $3, $4, $5)
			 ON CONFLICT (team_id) DO UPDATE SET
			     recognition_channel_id = EXCLUDED.recognition_channel_id,
			     timezone = EXCLUDED.timezone,
			     updated_by = EXCLUDED.updated_by,
			     updated_at = EXCLUDED.updated_at`,
			settings.TeamID, settings.RecognitionChannelID, settings.Timezone, settings.UpdatedBy, settings.UpdatedAt,
		)
		return errors.Wrap(err, "failed to save team recognition settings")
	}
	w := settings.Weekly
	_, err := db.Exec(
		`INSERT INTO rr_team_settings (team_id, recognition_channel_id, timezone, updated_by, updated_at,
		     thanks_time_enabled, thanks_time_weekday, thanks_time_start_minute, thanks_time_end_minute,
		     weekly_summary_enabled, leader_nudge_enabled, celebrations_enabled, anniversary_years)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		 ON CONFLICT (team_id) DO UPDATE SET
		     recognition_channel_id = EXCLUDED.recognition_channel_id,
		     timezone = EXCLUDED.timezone,
		     updated_by = EXCLUDED.updated_by,
		     updated_at = EXCLUDED.updated_at,
		     thanks_time_enabled = EXCLUDED.thanks_time_enabled,
		     thanks_time_weekday = EXCLUDED.thanks_time_weekday,
		     thanks_time_start_minute = EXCLUDED.thanks_time_start_minute,
		     thanks_time_end_minute = EXCLUDED.thanks_time_end_minute,
		     weekly_summary_enabled = EXCLUDED.weekly_summary_enabled,
		     leader_nudge_enabled = EXCLUDED.leader_nudge_enabled,
		     celebrations_enabled = EXCLUDED.celebrations_enabled,
		     anniversary_years = EXCLUDED.anniversary_years`,
		settings.TeamID, settings.RecognitionChannelID, settings.Timezone, settings.UpdatedBy, settings.UpdatedAt,
		w.ThanksTimeEnabled, w.ThanksTimeWeekday, w.ThanksTimeStartMinute, w.ThanksTimeEndMinute, w.WeeklySummaryEnabled,
		w.LeaderNudgeEnabled, w.CelebrationsEnabled, w.AnniversaryYears,
	)
	return errors.Wrap(err, "failed to save team recognition settings")
}

// Limits on a team's company values (FR-011).
const (
	MaxActiveCompanyValues = 20
	MaxTotalCompanyValues  = 100
)

var (
	ErrValueNotFound      = errors.New("company value not found")
	ErrActiveValueLimit   = errors.New("too many active company values")
	ErrTotalValueLimit    = errors.New("too many company values")
	ErrValueOrderMismatch = errors.New("company value order does not list the team's values")
)

// ValueNameTakenError reports that the team already has a value with the name.
type ValueNameTakenError struct {
	Existing *CompanyValue
}

func (e *ValueNameTakenError) Error() string {
	return "company value name is taken"
}

// CompanyValue is a row in rr_values. See specs/007-recognition-foundation/data-model.md.
type CompanyValue struct {
	ID          string `db:"id" json:"id"`
	TeamID      string `db:"team_id" json:"team_id"`
	Name        string `db:"name" json:"name"`
	Description string `db:"description" json:"description"`
	Emoji       string `db:"emoji" json:"emoji"`
	SortOrder   int    `db:"sort_order" json:"sort_order"`
	Active      bool   `db:"active" json:"active"`
	CreatedBy   string `db:"created_by" json:"created_by"`
	CreatedAt   int64  `db:"created_at" json:"created_at"`
	UpdatedBy   string `db:"updated_by" json:"updated_by"`
	UpdatedAt   int64  `db:"updated_at" json:"updated_at"`
}

// CompanyValuePatch holds the fields to change; nil fields stay as they are.
type CompanyValuePatch struct {
	Name        *string
	Description *string
	Emoji       *string
	Active      *bool
}

const companyValueColumns = `id, team_id, name, description, emoji, sort_order, active, created_by, created_at, updated_by, updated_at`

// ListCompanyValues returns the team's values in order, only active ones unless asked.
func (s *SQLStore) ListCompanyValues(teamID string, includeInactive bool) ([]*CompanyValue, error) {
	query := `SELECT ` + companyValueColumns + ` FROM rr_values WHERE team_id = $1`
	if !includeInactive {
		query += ` AND active`
	}
	query += ` ORDER BY sort_order, created_at, id`
	values := []*CompanyValue{}
	if err := s.db.Select(&values, query, teamID); err != nil {
		return nil, errors.Wrap(err, "failed to list company values")
	}
	return values, nil
}

// GetCompanyValue returns one value by ID, or ErrValueNotFound.
func (s *SQLStore) GetCompanyValue(id string) (*CompanyValue, error) {
	var v CompanyValue
	err := s.db.Get(&v, `SELECT `+companyValueColumns+` FROM rr_values WHERE id = $1`, id)
	if err == sql.ErrNoRows {
		return nil, ErrValueNotFound
	}
	if err != nil {
		return nil, errors.Wrap(err, "failed to get company value")
	}
	return &v, nil
}

// lockTeamValues serializes changes to a team's values for the rest of the transaction by
// locking its settings row, creating a default row first if the team has none (research R6).
func lockTeamValues(tx *sqlx.Tx, teamID string) error {
	if _, err := tx.Exec(
		`INSERT INTO rr_team_settings (team_id, recognition_channel_id, timezone, updated_by, updated_at)
		 VALUES ($1, NULL, $2, '', 0) ON CONFLICT (team_id) DO NOTHING`,
		teamID, DefaultRecognitionTimezone,
	); err != nil {
		return errors.Wrap(err, "failed to create team recognition settings")
	}
	if _, err := tx.Exec(`SELECT team_id FROM rr_team_settings WHERE team_id = $1 FOR UPDATE`, teamID); err != nil {
		return errors.Wrap(err, "failed to lock team recognition settings")
	}
	return nil
}

// valueNamed returns the team's value whose name matches, ignoring case and outer spaces,
// other than exceptID.
func valueNamed(tx *sqlx.Tx, teamID, name, exceptID string) (*CompanyValue, error) {
	var v CompanyValue
	err := tx.Get(&v,
		`SELECT `+companyValueColumns+` FROM rr_values
		 WHERE team_id = $1 AND lower(btrim(name)) = lower(btrim($2)) AND id <> $3`,
		teamID, name, exceptID)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, errors.Wrap(err, "failed to look up company value name")
	}
	return &v, nil
}

func countValues(tx *sqlx.Tx, teamID string) (active, total int, err error) {
	row := struct {
		Active int `db:"active"`
		Total  int `db:"total"`
	}{}
	err = tx.Get(&row, `SELECT COUNT(*) FILTER (WHERE active) AS active, COUNT(*) AS total FROM rr_values WHERE team_id = $1`, teamID)
	if err != nil {
		return 0, 0, errors.Wrap(err, "failed to count company values")
	}
	return row.Active, row.Total, nil
}

func (s *SQLStore) inTeamTx(teamID string, fn func(tx *sqlx.Tx) error) (retErr error) {
	tx, err := s.db.Beginx()
	if err != nil {
		return errors.Wrap(err, "failed to begin transaction")
	}
	defer func() {
		if retErr != nil {
			_ = tx.Rollback()
		}
	}()
	if err := lockTeamValues(tx, teamID); err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		return err
	}
	return errors.Wrap(tx.Commit(), "failed to commit transaction")
}

// AddCompanyValue adds an active value at the end of the team's list. It trims the name and
// sets ID, SortOrder, Active and the update fields; the caller sets the rest.
func (s *SQLStore) AddCompanyValue(v *CompanyValue) (*CompanyValue, error) {
	added := *v
	added.Name = strings.TrimSpace(v.Name)
	added.Active = true
	if added.ID == "" {
		added.ID = model.NewId()
	}
	added.UpdatedBy = added.CreatedBy
	added.UpdatedAt = added.CreatedAt

	err := s.inTeamTx(added.TeamID, func(tx *sqlx.Tx) error {
		existing, err := valueNamed(tx, added.TeamID, added.Name, "")
		if err != nil {
			return err
		}
		if existing != nil {
			return &ValueNameTakenError{Existing: existing}
		}
		active, total, err := countValues(tx, added.TeamID)
		if err != nil {
			return err
		}
		if total >= MaxTotalCompanyValues {
			return ErrTotalValueLimit
		}
		if active >= MaxActiveCompanyValues {
			return ErrActiveValueLimit
		}
		if err := tx.Get(&added.SortOrder, `SELECT COALESCE(MAX(sort_order) + 1, 0) FROM rr_values WHERE team_id = $1`, added.TeamID); err != nil {
			return errors.Wrap(err, "failed to find the next sort order")
		}
		_, err = tx.NamedExec(
			`INSERT INTO rr_values (`+companyValueColumns+`)
			 VALUES (:id, :team_id, :name, :description, :emoji, :sort_order, :active, :created_by, :created_at, :updated_by, :updated_at)`,
			&added)
		return errors.Wrap(err, "failed to insert company value")
	})
	if err != nil {
		return nil, err
	}
	return &added, nil
}

// UpdateCompanyValue changes the fields set in patch on a value of the team.
func (s *SQLStore) UpdateCompanyValue(teamID, id string, patch CompanyValuePatch, updatedBy string, updatedAt int64) (*CompanyValue, error) {
	var out CompanyValue
	err := s.inTeamTx(teamID, func(tx *sqlx.Tx) error {
		err := tx.Get(&out, `SELECT `+companyValueColumns+` FROM rr_values WHERE id = $1 AND team_id = $2`, id, teamID)
		if err == sql.ErrNoRows {
			return ErrValueNotFound
		}
		if err != nil {
			return errors.Wrap(err, "failed to get company value")
		}
		if patch.Name != nil {
			name := strings.TrimSpace(*patch.Name)
			existing, err := valueNamed(tx, teamID, name, id)
			if err != nil {
				return err
			}
			if existing != nil {
				return &ValueNameTakenError{Existing: existing}
			}
			out.Name = name
		}
		if patch.Description != nil {
			out.Description = *patch.Description
		}
		if patch.Emoji != nil {
			out.Emoji = *patch.Emoji
		}
		if patch.Active != nil {
			if *patch.Active && !out.Active {
				active, _, err := countValues(tx, teamID)
				if err != nil {
					return err
				}
				if active >= MaxActiveCompanyValues {
					return ErrActiveValueLimit
				}
			}
			out.Active = *patch.Active
		}
		out.UpdatedBy = updatedBy
		out.UpdatedAt = updatedAt
		_, err = tx.NamedExec(
			`UPDATE rr_values SET name = :name, description = :description, emoji = :emoji, active = :active,
			     updated_by = :updated_by, updated_at = :updated_at
			 WHERE id = :id`,
			&out)
		return errors.Wrap(err, "failed to update company value")
	})
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// ReorderCompanyValues numbers the team's values from 0 in the order of ids, which must list
// every value of the team exactly once (research R7).
func (s *SQLStore) ReorderCompanyValues(teamID string, ids []string) error {
	return s.inTeamTx(teamID, func(tx *sqlx.Tx) error {
		current := []string{}
		if err := tx.Select(&current, `SELECT id FROM rr_values WHERE team_id = $1`, teamID); err != nil {
			return errors.Wrap(err, "failed to list company value ids")
		}
		if len(current) != len(ids) {
			return ErrValueOrderMismatch
		}
		known := make(map[string]bool, len(current))
		for _, id := range current {
			known[id] = true
		}
		for _, id := range ids {
			if !known[id] {
				return ErrValueOrderMismatch
			}
			delete(known, id)
		}
		for i, id := range ids {
			if _, err := tx.Exec(`UPDATE rr_values SET sort_order = $1 WHERE id = $2`, i, id); err != nil {
				return errors.Wrap(err, "failed to save company value order")
			}
		}
		return nil
	})
}

// Visibility of a recognition.
const (
	RecognitionPublic  = "public"
	RecognitionPrivate = "private"
)

var (
	ErrRecognitionNotFound = errors.New("recognition not found")
	ErrValueNotUsable      = errors.New("company value cannot be used")
)

// ValueNotUsableError names the value that is not an active value of the recognition's team.
type ValueNotUsableError struct {
	ValueID string
}

func (e *ValueNotUsableError) Error() string {
	return "company value cannot be used: " + e.ValueID
}

// Is lets errors.Is match ErrValueNotUsable.
func (e *ValueNotUsableError) Is(target error) bool {
	return target == ErrValueNotUsable
}

// Recognition is a row in rr_recognitions with its recipients and values.
// See specs/008-recognition-send/data-model.md.
type Recognition struct {
	ID           string  `db:"id"`
	TeamID       string  `db:"team_id"`
	SenderID     string  `db:"sender_id"`
	Message      string  `db:"message"`
	Visibility   string  `db:"visibility"`
	ChannelID    *string `db:"channel_id"`
	PostID       *string `db:"post_id"`
	SourcePostID *string `db:"source_post_id"`
	CreatedAt    int64   `db:"created_at"`
	// BadgeID is the badge given with a public recognition (specs/009-recognition-cards).
	BadgeID *string `db:"badge_id"`
	// PostMissingAt is set when the card was deleted after the edit window.
	PostMissingAt *int64   `db:"post_missing_at"`
	RecipientIDs  []string `db:"-"`
	ValueIDs      []string `db:"-"`
	// RecipientOrg holds each recipient's org record for CreateRecognition. A recipient
	// without one is stored as unknown (specs/012-org-adapter/data-model.md).
	RecipientOrg map[string]RecipientOrg `db:"-"`
	// Points is what each recipient gets (specs/017-points-foundation/data-model.md
	// rr_recognition_recipients.points). CreateRecognition needs PointsLimit when it is above 0.
	Points      int          `db:"-"`
	PointsLimit *PointsLimit `db:"-"`
}

// CreateRecognition stores the recognition with its recipients and values in one transaction.
// Every value must be an active value of the recognition's team, checked under a share lock so
// that it cannot be switched off before the transaction ends (research R8).
func (s *SQLStore) CreateRecognition(r Recognition, recipientIDs, valueIDs []string) (retErr error) {
	tx, err := s.db.Beginx()
	if err != nil {
		return errors.Wrap(err, "failed to begin transaction")
	}
	defer func() {
		if retErr != nil {
			_ = tx.Rollback()
		}
	}()

	for _, valueID := range valueIDs {
		if err := checkUsableValue(tx, r.TeamID, valueID); err != nil {
			return err
		}
	}
	if err := checkPoints(tx, &r, recipientIDs); err != nil {
		return err
	}

	if _, err := tx.NamedExec(
		`INSERT INTO rr_recognitions (id, team_id, sender_id, message, visibility, channel_id, post_id, source_post_id, created_at, badge_id)
		 VALUES (:id, :team_id, :sender_id, :message, :visibility, :channel_id, :post_id, :source_post_id, :created_at, :badge_id)`,
		&r); err != nil {
		return errors.Wrap(err, "failed to insert recognition")
	}
	for _, userID := range recipientIDs {
		org, ok := r.RecipientOrg[userID]
		if !ok || org.Relation == "" {
			org.Relation = RelationUnknown
		}
		if _, err := tx.Exec(
			`INSERT INTO rr_recognition_recipients (recognition_id, user_id, relation, same_unit, sender_unit_id, recipient_unit_id, points)
			 VALUES ($1, $2, $3, $4, $5, $6, $7)`,
			r.ID, userID, org.Relation, org.SameUnit, org.SenderUnitID, org.RecipientUnitID, r.Points); err != nil {
			return errors.Wrap(err, "failed to insert recognition recipient")
		}
		if r.Points > 0 {
			if err := addPointLine(tx, r.TeamID, userID, PointKindRecognition, r.Points, pointRefRecognition, r.ID, r.SenderID, "", r.CreatedAt); err != nil {
				return err
			}
		}
	}
	for _, valueID := range valueIDs {
		if _, err := tx.Exec(`INSERT INTO rr_recognition_values (recognition_id, value_id) VALUES ($1, $2)`, r.ID, valueID); err != nil {
			return errors.Wrap(err, "failed to insert recognition value")
		}
	}
	return errors.Wrap(tx.Commit(), "failed to commit transaction")
}

// SetRecognitionPost records where a public recognition was posted.
func (s *SQLStore) SetRecognitionPost(id, channelID, postID string) error {
	res, err := s.db.Exec(`UPDATE rr_recognitions SET channel_id = $1, post_id = $2 WHERE id = $3`, channelID, postID, id)
	if err != nil {
		return errors.Wrap(err, "failed to set recognition post")
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return ErrRecognitionNotFound
	}
	return nil
}

// DeleteRecognition removes a recognition with its recipients and values, giving back its points
// in the same transaction. It undoes a recognition whose post could not be made (FR-021,
// specs/017-points-foundation research R3). A window above 0 refuses with ErrEditWindowClosed
// once the points could have been spent.
func (s *SQLStore) DeleteRecognition(id string, window int64) (retErr error) {
	tx, err := s.db.Beginx()
	if err != nil {
		return errors.Wrap(err, "failed to begin transaction")
	}
	defer func() {
		if retErr != nil {
			_ = tx.Rollback()
		}
	}()

	if _, err := refundRecognitionPoints(tx, id, window, model.GetMillis()); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM rr_recognitions WHERE id = $1`, id); err != nil {
		return errors.Wrap(err, "failed to delete recognition")
	}
	return errors.Wrap(tx.Commit(), "failed to commit transaction")
}

// GetRecognition returns a recognition with its recipient and value IDs, or ErrRecognitionNotFound.
func (s *SQLStore) GetRecognition(id string) (*Recognition, error) {
	var r Recognition
	err := s.db.Get(&r,
		`SELECT id, team_id, sender_id, message, visibility, channel_id, post_id, source_post_id, created_at,
		        badge_id, post_missing_at
		 FROM rr_recognitions WHERE id = $1`, id)
	if err == sql.ErrNoRows {
		return nil, ErrRecognitionNotFound
	}
	if err != nil {
		return nil, errors.Wrap(err, "failed to get recognition")
	}
	r.RecipientIDs = []string{}
	if err := s.db.Select(&r.RecipientIDs,
		`SELECT user_id FROM rr_recognition_recipients WHERE recognition_id = $1 ORDER BY user_id`, id); err != nil {
		return nil, errors.Wrap(err, "failed to get recognition recipients")
	}
	if err := s.db.Get(&r.Points,
		`SELECT COALESCE(MAX(points), 0) FROM rr_recognition_recipients WHERE recognition_id = $1`, id); err != nil {
		return nil, errors.Wrap(err, "failed to get recognition points")
	}
	r.ValueIDs = []string{}
	if err := s.db.Select(&r.ValueIDs,
		`SELECT value_id FROM rr_recognition_values WHERE recognition_id = $1 ORDER BY value_id`, id); err != nil {
		return nil, errors.Wrap(err, "failed to get recognition values")
	}
	return &r, nil
}
