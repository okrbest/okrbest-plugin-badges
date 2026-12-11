package main

import (
	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// NotificationStore holds the records of scheduled notifications (013).
type NotificationStore interface {
	NotificationDecided(key sqlstore.NotificationKey) (bool, error)
	ClaimNotification(c sqlstore.NotificationClaim) (sqlstore.ClaimResult, error)
	MarkNotificationSent(key sqlstore.NotificationKey, now int64) error
	DeleteNotificationClaim(key sqlstore.NotificationKey) error
	NotificationRunFinished(kind, teamID, periodKey string) (bool, error)
	FinishNotificationRun(kind, teamID, periodKey string, now int64) error
	DeleteNotificationRecordsBefore(cutoff int64) error
}

func (s *sqlStoreAdapter) NotificationDecided(key sqlstore.NotificationKey) (bool, error) {
	return s.sql.NotificationDecided(key)
}

func (s *sqlStoreAdapter) ClaimNotification(c sqlstore.NotificationClaim) (sqlstore.ClaimResult, error) {
	return s.sql.ClaimNotification(c)
}

func (s *sqlStoreAdapter) MarkNotificationSent(key sqlstore.NotificationKey, now int64) error {
	return s.sql.MarkNotificationSent(key, now)
}

func (s *sqlStoreAdapter) DeleteNotificationClaim(key sqlstore.NotificationKey) error {
	return s.sql.DeleteNotificationClaim(key)
}

func (s *sqlStoreAdapter) NotificationRunFinished(kind, teamID, periodKey string) (bool, error) {
	return s.sql.NotificationRunFinished(kind, teamID, periodKey)
}

func (s *sqlStoreAdapter) FinishNotificationRun(kind, teamID, periodKey string, now int64) error {
	return s.sql.FinishNotificationRun(kind, teamID, periodKey, now)
}

func (s *sqlStoreAdapter) DeleteNotificationRecordsBefore(cutoff int64) error {
	return s.sql.DeleteNotificationRecordsBefore(cutoff)
}
