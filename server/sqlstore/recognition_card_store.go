package sqlstore

import (
	"database/sql"

	"github.com/jmoiron/sqlx"
	"github.com/mattermost/mattermost/server/public/model"
	"github.com/pkg/errors"
)

// Store methods for recognition cards. See specs/009-recognition-cards/data-model.md.

// Kinds of posts a recognition makes (rr_recognition_posts.kind).
const (
	RecognitionPostCard        = "card"
	RecognitionPostReply       = "reply"
	RecognitionPostNoticeDM    = "notice_dm"
	RecognitionPostCosignDM    = "cosign_dm"
	RecognitionPostPrivateCard = "private_card"
	RecognitionPostSenderCopy  = "sender_copy"
	RecognitionPostBadgeNotice = "badge_notice"
)

// RecognitionPost is a post a recognition made, so that canceling it can take the post away.
type RecognitionPost struct {
	PostID        string  `db:"post_id"`
	RecognitionID string  `db:"recognition_id"`
	Kind          string  `db:"kind"`
	UserID        *string `db:"user_id"`
}

// CosignSummary is how many members cosigned a recognition and who did last.
type CosignSummary struct {
	Count        int
	LatestUserID string
}

func nullableString(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// MarkRecognitionPostMissing records that the card of a recognition was deleted after the edit
// window; the recognition is hidden from then on. The first time only, it writes a
// recognition_hidden audit line for each receiver (specs/019-audit-adjustment FR-012, FR-014).
func (s *SQLStore) MarkRecognitionPostMissing(id string, at int64) error {
	tx, err := s.db.Beginx()
	if err != nil {
		return errors.Wrap(err, "failed to begin marking recognition post missing")
	}
	defer func() { _ = tx.Rollback() }()

	var teamID string
	err = tx.Get(&teamID,
		`UPDATE rr_recognitions SET post_missing_at = $1 WHERE id = $2 AND post_missing_at IS NULL RETURNING team_id`,
		at, id)
	if errors.Is(err, sql.ErrNoRows) {
		var exists bool
		if err = tx.Get(&exists, `SELECT EXISTS (SELECT 1 FROM rr_recognitions WHERE id = $1)`, id); err != nil {
			return errors.Wrap(err, "failed to check recognition")
		}
		if !exists {
			return ErrRecognitionNotFound
		}
		return nil
	}
	if err != nil {
		return errors.Wrap(err, "failed to mark recognition post missing")
	}

	var receivers []string
	if err = tx.Select(&receivers,
		`SELECT user_id FROM rr_recognition_recipients WHERE recognition_id = $1 ORDER BY user_id`, id); err != nil {
		return errors.Wrap(err, "failed to read recognition receivers")
	}
	lines := make([]AuditLine, 0, len(receivers))
	for _, u := range receivers {
		lines = append(lines, AuditLine{
			TeamID:     teamID,
			SubjectID:  u,
			Category:   AuditCategoryRecognition,
			Action:     AuditActionRecognitionHidden,
			EntityType: "recognition",
			EntityID:   id,
			CreatedAt:  at,
		})
	}
	if err = addAuditLines(tx, lines...); err != nil {
		return err
	}
	return errors.Wrap(tx.Commit(), "failed to commit marking recognition post missing")
}

// AddRecognitionPost records a post the recognition made. userID is the receiver of a direct
// message, or empty.
func (s *SQLStore) AddRecognitionPost(recognitionID, postID, kind, userID string) error {
	_, err := s.db.Exec(
		`INSERT INTO rr_recognition_posts (post_id, recognition_id, kind, user_id) VALUES ($1, $2, $3, $4)`,
		postID, recognitionID, kind, nullableString(userID))
	return errors.Wrap(err, "failed to add recognition post")
}

// DeleteRecognitionPost forgets a post, for example one that was deleted.
func (s *SQLStore) DeleteRecognitionPost(postID string) error {
	_, err := s.db.Exec(`DELETE FROM rr_recognition_posts WHERE post_id = $1`, postID)
	return errors.Wrap(err, "failed to delete recognition post")
}

const recognitionPostColumns = `post_id, recognition_id, kind, user_id`

// ListRecognitionPosts returns every post the recognition made.
func (s *SQLStore) ListRecognitionPosts(recognitionID string) ([]*RecognitionPost, error) {
	posts := []*RecognitionPost{}
	err := s.db.Select(&posts,
		`SELECT `+recognitionPostColumns+` FROM rr_recognition_posts WHERE recognition_id = $1 ORDER BY kind, post_id`,
		recognitionID)
	return posts, errors.Wrap(err, "failed to list recognition posts")
}

func (s *SQLStore) getRecognitionPost(query string, args ...any) (*RecognitionPost, error) {
	var p RecognitionPost
	err := s.db.Get(&p, query, args...)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, errors.Wrap(err, "failed to get recognition post")
	}
	return &p, nil
}

// FindRecognitionPost returns the recognition's post of a kind for a user (empty for none), or
// nil when there is none.
func (s *SQLStore) FindRecognitionPost(recognitionID, kind, userID string) (*RecognitionPost, error) {
	return s.getRecognitionPost(
		`SELECT `+recognitionPostColumns+` FROM rr_recognition_posts
		 WHERE recognition_id = $1 AND kind = $2 AND user_id IS NOT DISTINCT FROM $3
		 ORDER BY post_id LIMIT 1`,
		recognitionID, kind, nullableString(userID))
}

// GetRecognitionPost returns the record of a post, or nil when no recognition made it.
func (s *SQLStore) GetRecognitionPost(postID string) (*RecognitionPost, error) {
	return s.getRecognitionPost(`SELECT `+recognitionPostColumns+` FROM rr_recognition_posts WHERE post_id = $1`, postID)
}

// AddCosign records that the user cosigned. It reports false when they already had.
func (s *SQLStore) AddCosign(recognitionID, userID string, at int64) (bool, error) {
	res, err := s.db.Exec(
		`INSERT INTO rr_recognition_cosigns (recognition_id, user_id, created_at)
		 SELECT id, $2, $3 FROM rr_recognitions WHERE id = $1
		 ON CONFLICT (recognition_id, user_id) DO NOTHING`,
		recognitionID, userID, at)
	if err != nil {
		return false, errors.Wrap(err, "failed to add cosign")
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, errors.Wrap(err, "failed to add cosign")
	}
	if n == 0 {
		var exists bool
		if err := s.db.Get(&exists, `SELECT EXISTS (SELECT 1 FROM rr_recognitions WHERE id = $1)`, recognitionID); err != nil {
			return false, errors.Wrap(err, "failed to check recognition")
		}
		if !exists {
			return false, ErrRecognitionNotFound
		}
	}
	return n > 0, nil
}

// RemoveCosign takes the user's cosign back. It reports false when there was none.
func (s *SQLStore) RemoveCosign(recognitionID, userID string) (bool, error) {
	res, err := s.db.Exec(`DELETE FROM rr_recognition_cosigns WHERE recognition_id = $1 AND user_id = $2`,
		recognitionID, userID)
	if err != nil {
		return false, errors.Wrap(err, "failed to remove cosign")
	}
	n, err := res.RowsAffected()
	return n > 0, errors.Wrap(err, "failed to remove cosign")
}

// HasCosigned reports whether the user cosigned the recognition.
func (s *SQLStore) HasCosigned(recognitionID, userID string) (bool, error) {
	var has bool
	err := s.db.Get(&has,
		`SELECT EXISTS (SELECT 1 FROM rr_recognition_cosigns WHERE recognition_id = $1 AND user_id = $2)`,
		recognitionID, userID)
	return has, errors.Wrap(err, "failed to check cosign")
}

// GetCosignSummary counts the cosigns and names the latest cosigner.
func (s *SQLStore) GetCosignSummary(recognitionID string) (*CosignSummary, error) {
	summary := &CosignSummary{}
	if err := s.db.Get(&summary.Count,
		`SELECT COUNT(*) FROM rr_recognition_cosigns WHERE recognition_id = $1`, recognitionID); err != nil {
		return nil, errors.Wrap(err, "failed to count cosigns")
	}
	if summary.Count == 0 {
		return summary, nil
	}
	if err := s.db.Get(&summary.LatestUserID,
		`SELECT user_id FROM rr_recognition_cosigns WHERE recognition_id = $1
		 ORDER BY created_at DESC, user_id LIMIT 1`, recognitionID); err != nil {
		return nil, errors.Wrap(err, "failed to get latest cosigner")
	}
	return summary, nil
}

// UpdateRecognitionContent replaces the message and values of a recognition in one transaction.
// Values already attached may stay even when switched off; a value added now must be an active
// value of the recognition's team (FR-011).
func (s *SQLStore) UpdateRecognitionContent(id, message string, valueIDs []string) (retErr error) {
	tx, err := s.db.Beginx()
	if err != nil {
		return errors.Wrap(err, "failed to begin transaction")
	}
	defer func() {
		if retErr != nil {
			_ = tx.Rollback()
		}
	}()

	var teamID string
	err = tx.Get(&teamID, `SELECT team_id FROM rr_recognitions WHERE id = $1 FOR UPDATE`, id)
	if err == sql.ErrNoRows {
		return ErrRecognitionNotFound
	}
	if err != nil {
		return errors.Wrap(err, "failed to lock recognition")
	}

	attached := []string{}
	if err := tx.Select(&attached, `SELECT value_id FROM rr_recognition_values WHERE recognition_id = $1`, id); err != nil {
		return errors.Wrap(err, "failed to get recognition values")
	}
	isAttached := map[string]bool{}
	for _, v := range attached {
		isAttached[v] = true
	}
	for _, valueID := range valueIDs {
		if isAttached[valueID] {
			continue
		}
		if err := checkUsableValue(tx, teamID, valueID); err != nil {
			return err
		}
	}

	if _, err := tx.Exec(`UPDATE rr_recognitions SET message = $1 WHERE id = $2`, message, id); err != nil {
		return errors.Wrap(err, "failed to update recognition message")
	}
	if _, err := tx.Exec(`DELETE FROM rr_recognition_values WHERE recognition_id = $1`, id); err != nil {
		return errors.Wrap(err, "failed to clear recognition values")
	}
	for _, valueID := range valueIDs {
		if _, err := tx.Exec(`INSERT INTO rr_recognition_values (recognition_id, value_id) VALUES ($1, $2)`, id, valueID); err != nil {
			return errors.Wrap(err, "failed to insert recognition value")
		}
	}
	return errors.Wrap(tx.Commit(), "failed to commit transaction")
}

// checkUsableValue checks under a share lock that the value is an active value of the team.
func checkUsableValue(tx *sqlx.Tx, teamID, valueID string) error {
	var usable bool
	err := tx.Get(&usable, `SELECT active FROM rr_values WHERE id = $1 AND team_id = $2 FOR SHARE`, valueID, teamID)
	if err == sql.ErrNoRows || (err == nil && !usable) {
		return &ValueNotUsableError{ValueID: valueID}
	}
	return errors.Wrap(err, "failed to check company value")
}

// CancelRecognition removes the recognition with the badges it gave, its cosigns and its post
// records, in one transaction (research R7). Badges given another way stay. The points it gave
// go back first, in the same transaction (specs/017-points-foundation research R3). A window
// above 0 refuses with ErrEditWindowClosed once the points could have been spent.
func (s *SQLStore) CancelRecognition(id string, window int64) (retErr error) {
	tx, err := s.db.Beginx()
	if err != nil {
		return errors.Wrap(err, "failed to begin transaction")
	}
	defer func() {
		if retErr != nil {
			_ = tx.Rollback()
		}
	}()

	found, err := refundRecognitionPoints(tx, id, window, model.GetMillis())
	if err != nil {
		return err
	}
	if !found {
		return ErrRecognitionNotFound
	}
	if _, err := tx.Exec(`DELETE FROM badge_ownership WHERE recognition_id = $1`, id); err != nil {
		return errors.Wrap(err, "failed to take back recognition badges")
	}
	res, err := tx.Exec(`DELETE FROM rr_recognitions WHERE id = $1`, id)
	if err != nil {
		return errors.Wrap(err, "failed to delete recognition")
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return ErrRecognitionNotFound
	}
	return errors.Wrap(tx.Commit(), "failed to commit transaction")
}
