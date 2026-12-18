package main

import "github.com/larkox/mattermost-plugin-badges/server/sqlstore"

// AuditStore holds the append-only audit log and the balance adjustment of 019
// (specs/019-audit-adjustment/data-model.md). Other writes add their audit lines in their own
// transaction (research R3).
type AuditStore interface {
	// ListAuditLines returns the team's audit lines, newest first.
	ListAuditLines(teamID string, filter sqlstore.AuditFilter, before *sqlstore.AuditCursor, limit int) ([]*sqlstore.AuditLine, error)
	// AdjustPoints stores a balance adjustment with its ledger and audit lines. It returns the
	// earlier adjustment and false for a request key the admin already used in the team.
	AdjustPoints(req sqlstore.AdjustmentRequest) (*sqlstore.Adjustment, bool, error)
}

func (s *sqlStoreAdapter) ListAuditLines(teamID string, filter sqlstore.AuditFilter, before *sqlstore.AuditCursor, limit int) ([]*sqlstore.AuditLine, error) {
	return s.sql.ListAuditLines(teamID, filter, before, limit)
}

func (s *sqlStoreAdapter) AdjustPoints(req sqlstore.AdjustmentRequest) (*sqlstore.Adjustment, bool, error) {
	return s.sql.AdjustPoints(req)
}
