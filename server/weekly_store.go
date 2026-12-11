package main

import (
	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// WeeklyStore answers the weekly thanks time and personal weekly summary queries (014).
type WeeklyStore interface {
	ThanksTimeStats(teamID string, from, to int64) (*sqlstore.ThanksTimeStats, error)
	WeeklySummaryRecipients(teamID string, from, to int64) ([]string, error)
	WeeklySummaryFor(teamID, userID string, from, to int64, limit int) (*sqlstore.WeeklySummary, error)
}

func (s *sqlStoreAdapter) ThanksTimeStats(teamID string, from, to int64) (*sqlstore.ThanksTimeStats, error) {
	return s.sql.ThanksTimeStats(teamID, from, to)
}

func (s *sqlStoreAdapter) WeeklySummaryRecipients(teamID string, from, to int64) ([]string, error) {
	return s.sql.WeeklySummaryRecipients(teamID, from, to)
}

func (s *sqlStoreAdapter) WeeklySummaryFor(teamID, userID string, from, to int64, limit int) (*sqlstore.WeeklySummary, error) {
	return s.sql.WeeklySummaryFor(teamID, userID, from, to, limit)
}
