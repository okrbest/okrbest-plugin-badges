package sqlstore

import (
	"github.com/lib/pq"
	"github.com/pkg/errors"
)

// NotificationKey names one period of one kind of scheduled notification for one person in one team.
// See specs/013-notification-foundation/data-model.md.
type NotificationKey struct {
	TeamID    string
	UserID    string
	Kind      string
	PeriodKey string
}

// ClaimResult is what ClaimNotification decided.
type ClaimResult string

const (
	// ClaimPending means the caller may send the notification and must then mark it sent or release it.
	ClaimPending ClaimResult = "pending"
	// ClaimDuplicate means the period was already decided. Nothing changed.
	ClaimDuplicate ClaimResult = "duplicate"
	// ClaimSkippedOff means the person turned the kind off. The skip is recorded.
	ClaimSkippedOff ClaimResult = "skipped_off"
	// ClaimSkippedCap means the person reached today's cap. The skip is recorded.
	ClaimSkippedCap ClaimResult = "skipped_cap"
)

// NotificationClaim is the input of ClaimNotification.
type NotificationClaim struct {
	Key NotificationKey
	// Off is the person's setting for the kind, read before the claim.
	Off bool
	// DayStart and DayEnd bound today in the sending team's time zone, in ms: [DayStart, DayEnd).
	DayStart int64
	DayEnd   int64
	// DailyCap is the most scheduled notifications a person gets in a day, across teams.
	DailyCap int
	Now      int64
	// Uncapped skips the cap for this notification (specs/015-leader-nudge/data-model.md).
	Uncapped bool
	// UncountedKinds are the kinds left out of today's count.
	UncountedKinds []string
}

// ClaimNotification decides one scheduled notification under a per-person lock, so that the cap
// and the duplicate check hold across teams and servers (research R1, R2).
func (s *SQLStore) ClaimNotification(c NotificationClaim) (result ClaimResult, retErr error) {
	tx, err := s.db.Beginx()
	if err != nil {
		return "", errors.Wrap(err, "failed to begin transaction")
	}
	defer func() {
		if retErr != nil {
			_ = tx.Rollback()
		}
	}()

	if _, err := tx.Exec(`SELECT pg_advisory_xact_lock(hashtext($1))`, "rr_notification:"+c.Key.UserID); err != nil {
		return "", errors.Wrap(err, "failed to lock the person's notifications")
	}

	var exists bool
	if err := tx.Get(&exists,
		`SELECT EXISTS (SELECT 1 FROM rr_notification_log
		 WHERE team_id = $1 AND user_id = $2 AND kind = $3 AND period_key = $4)`,
		c.Key.TeamID, c.Key.UserID, c.Key.Kind, c.Key.PeriodKey); err != nil {
		return "", errors.Wrap(err, "failed to check the notification record")
	}
	if exists {
		return ClaimDuplicate, errors.Wrap(tx.Commit(), "failed to commit transaction")
	}

	result = ClaimPending
	if c.Off {
		result = ClaimSkippedOff
	} else if !c.Uncapped {
		// An empty array, never NULL, so that "<> ALL" keeps every row when nothing is left out.
		uncounted := append([]string{}, c.UncountedKinds...)
		var today int
		if err := tx.Get(&today,
			`SELECT COUNT(*) FROM rr_notification_log
			 WHERE user_id = $1 AND status IN ('sent', 'pending') AND created_at >= $2 AND created_at < $3
			   AND kind <> ALL($4)`,
			c.Key.UserID, c.DayStart, c.DayEnd, pq.Array(uncounted)); err != nil {
			return "", errors.Wrap(err, "failed to count today's notifications")
		}
		if today >= c.DailyCap {
			result = ClaimSkippedCap
		}
	}

	if _, err := tx.Exec(
		`INSERT INTO rr_notification_log (team_id, user_id, kind, period_key, status, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $6)`,
		c.Key.TeamID, c.Key.UserID, c.Key.Kind, c.Key.PeriodKey, string(result), c.Now); err != nil {
		return "", errors.Wrap(err, "failed to record the notification")
	}
	return result, errors.Wrap(tx.Commit(), "failed to commit transaction")
}

// NotificationDecided reports whether the period already has a record. The gate checks it before
// its reads so that a rerun of a period is cheap; ClaimNotification still decides under the lock.
func (s *SQLStore) NotificationDecided(key NotificationKey) (bool, error) {
	var exists bool
	err := s.db.Get(&exists,
		`SELECT EXISTS (SELECT 1 FROM rr_notification_log
		 WHERE team_id = $1 AND user_id = $2 AND kind = $3 AND period_key = $4)`,
		key.TeamID, key.UserID, key.Kind, key.PeriodKey)
	return exists, errors.Wrap(err, "failed to check the notification record")
}

// MarkNotificationSent records that the claimed notification went out.
func (s *SQLStore) MarkNotificationSent(key NotificationKey, now int64) error {
	_, err := s.db.Exec(
		`UPDATE rr_notification_log SET status = 'sent', updated_at = $5
		 WHERE team_id = $1 AND user_id = $2 AND kind = $3 AND period_key = $4 AND status = 'pending'`,
		key.TeamID, key.UserID, key.Kind, key.PeriodKey, now)
	return errors.Wrap(err, "failed to mark the notification sent")
}

// DeleteNotificationClaim releases a pending claim whose message did not go out, so that a later
// run can try again (FR-006). Finished records stay.
func (s *SQLStore) DeleteNotificationClaim(key NotificationKey) error {
	_, err := s.db.Exec(
		`DELETE FROM rr_notification_log
		 WHERE team_id = $1 AND user_id = $2 AND kind = $3 AND period_key = $4 AND status = 'pending'`,
		key.TeamID, key.UserID, key.Kind, key.PeriodKey)
	return errors.Wrap(err, "failed to release the notification claim")
}

// NotificationRunFinished reports whether the job of the kind already finished the period in the team.
func (s *SQLStore) NotificationRunFinished(kind, teamID, periodKey string) (bool, error) {
	var done bool
	err := s.db.Get(&done,
		`SELECT EXISTS (SELECT 1 FROM rr_notification_runs WHERE kind = $1 AND team_id = $2 AND period_key = $3)`,
		kind, teamID, periodKey)
	return done, errors.Wrap(err, "failed to check the notification run")
}

// FinishNotificationRun records that the job of the kind finished the period in the team.
func (s *SQLStore) FinishNotificationRun(kind, teamID, periodKey string, now int64) error {
	_, err := s.db.Exec(
		`INSERT INTO rr_notification_runs (kind, team_id, period_key, finished_at) VALUES ($1, $2, $3, $4)
		 ON CONFLICT (kind, team_id, period_key) DO NOTHING`,
		kind, teamID, periodKey, now)
	return errors.Wrap(err, "failed to record the notification run")
}

// DeleteNotificationRecordsBefore removes records and runs older than cutoff, in ms (research R9).
func (s *SQLStore) DeleteNotificationRecordsBefore(cutoff int64) error {
	if _, err := s.db.Exec(`DELETE FROM rr_notification_log WHERE created_at < $1`, cutoff); err != nil {
		return errors.Wrap(err, "failed to delete old notification records")
	}
	_, err := s.db.Exec(`DELETE FROM rr_notification_runs WHERE finished_at < $1`, cutoff)
	return errors.Wrap(err, "failed to delete old notification runs")
}
