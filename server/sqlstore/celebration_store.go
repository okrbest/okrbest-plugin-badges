package sqlstore

import (
	"database/sql"

	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
	"github.com/pkg/errors"
)

// CelebrationProfile is a team member's birthday and hire date (specs/016-celebrations/data-model.md).
// BirthMonth and BirthDay are both set or both nil. HireDate is YYYY-MM-DD.
type CelebrationProfile struct {
	TeamID     string  `db:"team_id"`
	UserID     string  `db:"user_id"`
	BirthMonth *int    `db:"birth_month"`
	BirthDay   *int    `db:"birth_day"`
	HireDate   *string `db:"hire_date"`
	UpdatedBy  string  `db:"updated_by"`
	UpdatedAt  int64   `db:"updated_at"`
}

const celebrationProfileColumns = `team_id, user_id, birth_month, birth_day,
	to_char(hire_date, 'YYYY-MM-DD') AS hire_date, updated_by, updated_at`

// CelebrationProfiles lists the team's profiles by user ID, including people who left the team.
func (s *SQLStore) CelebrationProfiles(teamID string) ([]CelebrationProfile, error) {
	profiles := []CelebrationProfile{}
	err := s.db.Select(&profiles,
		`SELECT `+celebrationProfileColumns+` FROM rr_celebration_profiles WHERE team_id = $1 ORDER BY user_id`, teamID)
	return profiles, errors.Wrap(err, "failed to list celebration profiles")
}

// CelebrationProfile returns one person's profile in the team, or nil when there is none.
func (s *SQLStore) CelebrationProfile(teamID, userID string) (*CelebrationProfile, error) {
	var p CelebrationProfile
	err := s.db.Get(&p,
		`SELECT `+celebrationProfileColumns+` FROM rr_celebration_profiles WHERE team_id = $1 AND user_id = $2`, teamID, userID)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, errors.Wrap(err, "failed to get a celebration profile")
	}
	return &p, nil
}

// SaveCelebrationProfile stores the profile, replacing the person's saved one. A profile with no
// birthday and no hire date deletes the row.
func (s *SQLStore) SaveCelebrationProfile(p CelebrationProfile) error {
	return saveCelebrationProfile(s.db, p)
}

func saveCelebrationProfile(db sqlx.Execer, p CelebrationProfile) error {
	if p.BirthMonth == nil && p.BirthDay == nil && p.HireDate == nil {
		_, err := db.Exec(`DELETE FROM rr_celebration_profiles WHERE team_id = $1 AND user_id = $2`, p.TeamID, p.UserID)
		return errors.Wrap(err, "failed to delete a celebration profile")
	}
	_, err := db.Exec(
		`INSERT INTO rr_celebration_profiles (team_id, user_id, birth_month, birth_day, hire_date, updated_by, updated_at)
		 VALUES ($1, $2, $3, $4, $5::date, $6, $7)
		 ON CONFLICT (team_id, user_id) DO UPDATE SET
		     birth_month = EXCLUDED.birth_month,
		     birth_day = EXCLUDED.birth_day,
		     hire_date = EXCLUDED.hire_date,
		     updated_by = EXCLUDED.updated_by,
		     updated_at = EXCLUDED.updated_at`,
		p.TeamID, p.UserID, p.BirthMonth, p.BirthDay, p.HireDate, p.UpdatedBy, p.UpdatedAt)
	return errors.Wrap(err, "failed to save a celebration profile")
}

// DeleteCelebrationProfile deletes one person's profile in the team, if there is one.
func (s *SQLStore) DeleteCelebrationProfile(teamID, userID string) error {
	_, err := s.db.Exec(`DELETE FROM rr_celebration_profiles WHERE team_id = $1 AND user_id = $2`, teamID, userID)
	return errors.Wrap(err, "failed to delete a celebration profile")
}

// CelebrationPerson is a team member who can be celebrated, with their own celebration settings.
type CelebrationPerson struct {
	UserID   string `db:"user_id"`
	Username string `db:"username"`
	// BirthdayOn is true only when the person turned birthday cards on.
	BirthdayOn bool `db:"birthday_on"`
	// AnniversaryOn is true unless the person turned anniversary cards off.
	AnniversaryOn bool `db:"anniversary_on"`
}

// CelebrationPeople lists the team's active members who are not guests, bots or deactivated users,
// ordered by username, with their settings in the preference category. It only reads the host tables.
func (s *SQLStore) CelebrationPeople(teamID, preferenceCategory string) ([]CelebrationPerson, error) {
	people := []CelebrationPerson{}
	err := s.db.Select(&people,
		`SELECT tm.userid AS user_id, u.username,
		        COALESCE(pb.value = 'on', false) AS birthday_on,
		        COALESCE(pa.value <> 'off', true) AS anniversary_on
		 FROM teammembers tm
		 JOIN users u ON u.id = tm.userid
		 LEFT JOIN preferences pb ON pb.userid = tm.userid AND pb.category = $2 AND pb.name = 'celebrate_birthday'
		 LEFT JOIN preferences pa ON pa.userid = tm.userid AND pa.category = $2 AND pa.name = 'celebrate_anniversary'
		 WHERE tm.teamid = $1 AND tm.deleteat = 0 AND u.deleteat = 0
		   AND NOT COALESCE(tm.schemeguest, false)
		   AND NOT EXISTS (SELECT 1 FROM bots b WHERE b.userid = tm.userid)
		 ORDER BY u.username, tm.userid`, teamID, preferenceCategory)
	return people, errors.Wrap(err, "failed to list the team's members for celebrations")
}

// CelebrationPostKey names one card: a person's birthday or anniversary in a team in a year.
type CelebrationPostKey struct {
	TeamID string `db:"team_id"`
	UserID string `db:"user_id"`
	Kind   string `db:"kind"`
	Year   int    `db:"year"`
}

// ClaimCelebrationPost records that the card is about to be posted for the celebrated date
// (YYYY-MM-DD). It returns false when the card was already claimed or posted that year, so that
// overlapping cycles post it once (research R2).
func (s *SQLStore) ClaimCelebrationPost(key CelebrationPostKey, date string, now int64) (bool, error) {
	res, err := s.db.Exec(
		`INSERT INTO rr_celebration_posts (team_id, user_id, kind, year, status, celebration_date, created_at)
		 VALUES ($1, $2, $3, $4, 'pending', $5::date, $6)
		 ON CONFLICT (team_id, user_id, kind, year) DO NOTHING`,
		key.TeamID, key.UserID, key.Kind, key.Year, date, now)
	if err != nil {
		return false, errors.Wrap(err, "failed to claim a celebration card")
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, errors.Wrap(err, "failed to claim a celebration card")
	}
	return n == 1, nil
}

// MarkCelebrationPosted records the claimed card's post.
func (s *SQLStore) MarkCelebrationPosted(key CelebrationPostKey, postID string) error {
	_, err := s.db.Exec(
		`UPDATE rr_celebration_posts SET status = 'posted', post_id = $5
		 WHERE team_id = $1 AND user_id = $2 AND kind = $3 AND year = $4`,
		key.TeamID, key.UserID, key.Kind, key.Year, postID)
	return errors.Wrap(err, "failed to record a celebration card")
}

// ReleaseCelebrationPost drops a claim whose post failed, so that the next cycle tries again.
// A posted card is left alone.
func (s *SQLStore) ReleaseCelebrationPost(key CelebrationPostKey) error {
	_, err := s.db.Exec(
		`DELETE FROM rr_celebration_posts
		 WHERE team_id = $1 AND user_id = $2 AND kind = $3 AND year = $4 AND status = 'pending'`,
		key.TeamID, key.UserID, key.Kind, key.Year)
	return errors.Wrap(err, "failed to release a celebration card")
}

// PendingCelebrationPostsBetween lists claims made from `from` up to `to` (ms) that were never
// posted nor released: a post that may or may not have gone out.
func (s *SQLStore) PendingCelebrationPostsBetween(from, to int64) ([]CelebrationPostKey, error) {
	keys := []CelebrationPostKey{}
	err := s.db.Select(&keys,
		`SELECT team_id, user_id, kind, year FROM rr_celebration_posts
		 WHERE status = 'pending' AND created_at >= $1 AND created_at < $2
		 ORDER BY team_id, user_id, kind, year`, from, to)
	return keys, errors.Wrap(err, "failed to list pending celebration cards")
}

// DeleteCelebrationPostsBefore deletes card records made before cutoff (ms).
// CelebrationPostKeysFor lists the team's cards recorded, posted or pending, in the years from
// fromYear to toYear: the cards the coming runs will not post again (FR-006).
func (s *SQLStore) CelebrationPostKeysFor(teamID string, fromYear, toYear int) ([]CelebrationPostKey, error) {
	keys := []CelebrationPostKey{}
	err := s.db.Select(&keys,
		`SELECT team_id, user_id, kind, year FROM rr_celebration_posts
		 WHERE team_id = $1 AND year BETWEEN $2 AND $3`, teamID, fromYear, toYear)
	return keys, errors.Wrap(err, "failed to list the team's celebration cards")
}

func (s *SQLStore) DeleteCelebrationPostsBefore(cutoff int64) error {
	_, err := s.db.Exec(`DELETE FROM rr_celebration_posts WHERE created_at < $1`, cutoff)
	return errors.Wrap(err, "failed to delete old celebration cards")
}

// CelebrationManagerIDs returns the team's HR managers, sorted. They may name people who have
// since left the team; callers check membership.
func (s *SQLStore) CelebrationManagerIDs(teamID string) ([]string, error) {
	ids := []string{}
	err := s.db.Select(&ids, `SELECT user_id FROM rr_celebration_managers WHERE team_id = $1 ORDER BY user_id`, teamID)
	if err != nil {
		return nil, errors.Wrap(err, "failed to get celebration managers")
	}
	return ids, nil
}

// replaceCelebrationManagers sets the team's HR managers to ids, each once.
func replaceCelebrationManagers(tx sqlx.Execer, teamID string, ids []string) error {
	if _, err := tx.Exec(`DELETE FROM rr_celebration_managers WHERE team_id = $1`, teamID); err != nil {
		return errors.Wrap(err, "failed to clear celebration managers")
	}
	if _, err := tx.Exec(
		`INSERT INTO rr_celebration_managers (team_id, user_id)
		 SELECT DISTINCT $1, user_id FROM unnest($2::varchar[]) AS user_id`,
		teamID, pq.Array(ids)); err != nil {
		return errors.Wrap(err, "failed to save celebration managers")
	}
	return nil
}

// CelebrationCSVUser is a person an import file names. Member is true for an active member of the
// team who is not a guest or a bot, the same people CelebrationPeople lists.
type CelebrationCSVUser struct {
	UserID   string `db:"user_id"`
	Username string `db:"username"`
	Email    string `db:"email"`
	Member   bool   `db:"member"`
}

// CelebrationCSVUsers finds people by lowercase usernames and emails in one query. Usernames and
// emails come back lowercase.
func (s *SQLStore) CelebrationCSVUsers(teamID string, usernames, emails []string) ([]CelebrationCSVUser, error) {
	users := []CelebrationCSVUser{}
	if len(usernames)+len(emails) == 0 {
		return users, nil
	}
	err := s.db.Select(&users,
		`SELECT u.id AS user_id, lower(u.username) AS username, lower(u.email) AS email,
		        (tm.userid IS NOT NULL AND u.deleteat = 0
		         AND NOT COALESCE(tm.schemeguest, false)
		         AND NOT EXISTS (SELECT 1 FROM bots b WHERE b.userid = u.id)) AS member
		 FROM users u
		 LEFT JOIN teammembers tm ON tm.userid = u.id AND tm.teamid = $1 AND tm.deleteat = 0
		 WHERE lower(u.username) = ANY($2::varchar[]) OR lower(u.email) = ANY($3::varchar[])
		 ORDER BY u.id`,
		teamID, pq.Array(usernames), pq.Array(emails))
	return users, errors.Wrap(err, "failed to look up the people of a celebration import")
}

// SaveCelebrationProfiles saves an import in one transaction: all of it or none.
func (s *SQLStore) SaveCelebrationProfiles(profiles []CelebrationProfile) (retErr error) {
	if len(profiles) == 0 {
		return nil
	}
	tx, err := s.db.Beginx()
	if err != nil {
		return errors.Wrap(err, "failed to begin transaction")
	}
	defer func() {
		if retErr != nil {
			_ = tx.Rollback()
		}
	}()
	for _, p := range profiles {
		if err := saveCelebrationProfile(tx, p); err != nil {
			return err
		}
	}
	return errors.Wrap(tx.Commit(), "failed to commit transaction")
}
