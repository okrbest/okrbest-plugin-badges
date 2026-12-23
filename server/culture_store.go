package main

import (
	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// CultureStore counts the team's public recognitions for the dashboard plugin (specs/028-culture-signals).
type CultureStore interface {
	CultureStats(teamID string, from, to int64) (*sqlstore.CultureStats, error)
	CultureRecognitions(teamID string, from, to int64) (int, error)
}

func (s *sqlStoreAdapter) CultureStats(teamID string, from, to int64) (*sqlstore.CultureStats, error) {
	return s.sql.CultureStats(teamID, from, to)
}

func (s *sqlStoreAdapter) CultureRecognitions(teamID string, from, to int64) (int, error) {
	return s.sql.CultureRecognitions(teamID, from, to)
}
