package main

import "github.com/larkox/mattermost-plugin-badges/server/sqlstore"

// DepartedStore reads the points of people who left (specs/022-departed-points/data-model.md).
type DepartedStore interface {
	ListDeparted(teamID string, after *sqlstore.DepartedCursor, limit int) ([]*sqlstore.DepartedBalance, error)
	IsDeparted(teamID, userID string) (bool, error)
}

func (s *sqlStoreAdapter) ListDeparted(teamID string, after *sqlstore.DepartedCursor, limit int) ([]*sqlstore.DepartedBalance, error) {
	return s.sql.ListDeparted(teamID, after, limit)
}

func (s *sqlStoreAdapter) IsDeparted(teamID, userID string) (bool, error) {
	return s.sql.IsDeparted(teamID, userID)
}
