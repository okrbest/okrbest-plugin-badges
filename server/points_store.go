package main

import "github.com/larkox/mattermost-plugin-badges/server/sqlstore"

// PointsStore holds the thanks point reads of 017 (specs/017-points-foundation/data-model.md).
// Writes go through CreateRecognition, CancelRecognition and DeleteRecognition, which keep the
// ledger and balances in the same transaction as the recognition (research R1, R3).
type PointsStore interface {
	// PointsSummary returns the person's balance and what they gave from monthStart on.
	PointsSummary(teamID, userID string, monthStart int64) (*sqlstore.PointsSummary, error)
	// ListPointEntries returns the person's ledger lines in the team, newest first.
	ListPointEntries(teamID, userID string, before *sqlstore.PointCursor, limit int) ([]*sqlstore.PointEntry, error)
	// PointMismatches returns the people whose balance differs from their ledger lines.
	PointMismatches(teamID string) ([]string, error)
}

func (s *sqlStoreAdapter) PointsSummary(teamID, userID string, monthStart int64) (*sqlstore.PointsSummary, error) {
	return s.sql.PointsSummary(teamID, userID, monthStart)
}

func (s *sqlStoreAdapter) ListPointEntries(teamID, userID string, before *sqlstore.PointCursor, limit int) ([]*sqlstore.PointEntry, error) {
	return s.sql.ListPointEntries(teamID, userID, before, limit)
}

func (s *sqlStoreAdapter) PointMismatches(teamID string) ([]string, error) {
	return s.sql.PointMismatches(teamID)
}
