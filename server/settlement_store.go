package main

import "github.com/larkox/mattermost-plugin-badges/server/sqlstore"

// SettlementStore reads what a team owes and paid, and who may see it
// (specs/020-krw-settlement/data-model.md).
type SettlementStore interface {
	// SettlementManagerIDs lists the team's settlement managers, who may have left (research R4).
	SettlementManagerIDs(teamID string) ([]string, error)
	// GetSettlement reads the totals and the first limit payouts from start on and before end.
	GetSettlement(teamID string, start, end int64, limit int) (*sqlstore.Settlement, error)
	// ListPayouts lists the same payouts, newest first; a limit of 0 lists them all.
	ListPayouts(teamID string, start, end int64, before *sqlstore.PayoutCursor, limit int) ([]*sqlstore.Payout, error)
}

func (s *sqlStoreAdapter) SettlementManagerIDs(teamID string) ([]string, error) {
	return s.sql.SettlementManagerIDs(teamID)
}

func (s *sqlStoreAdapter) GetSettlement(teamID string, start, end int64, limit int) (*sqlstore.Settlement, error) {
	return s.sql.GetSettlement(teamID, start, end, limit)
}

func (s *sqlStoreAdapter) ListPayouts(teamID string, start, end int64, before *sqlstore.PayoutCursor, limit int) ([]*sqlstore.Payout, error) {
	return s.sql.ListPayouts(teamID, start, end, before, limit)
}
