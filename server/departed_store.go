package main

import "github.com/larkox/mattermost-plugin-badges/server/sqlstore"

// DepartedStore reads and settles the points of people who left (specs/022-departed-points/data-model.md).
type DepartedStore interface {
	ListDeparted(teamID string, after *sqlstore.DepartedCursor, limit int) ([]*sqlstore.DepartedBalance, error)
	IsDeparted(teamID, userID string) (bool, error)
	DepartedOutstanding(teamID string) (int64, error)
	// SettleDeparted returns sqlstore.ErrDepartedReturned, ErrDepartedChanged or ErrDepartedRecent
	// when there is nothing it may settle.
	SettleDeparted(req sqlstore.DepartedSettlementRequest) error
}

func (s *sqlStoreAdapter) ListDeparted(teamID string, after *sqlstore.DepartedCursor, limit int) ([]*sqlstore.DepartedBalance, error) {
	return s.sql.ListDeparted(teamID, after, limit)
}

func (s *sqlStoreAdapter) IsDeparted(teamID, userID string) (bool, error) {
	return s.sql.IsDeparted(teamID, userID)
}

func (s *sqlStoreAdapter) SettleDeparted(req sqlstore.DepartedSettlementRequest) error {
	return s.sql.SettleDeparted(req)
}

func (s *sqlStoreAdapter) DepartedOutstanding(teamID string) (int64, error) {
	return s.sql.DepartedOutstanding(teamID)
}
