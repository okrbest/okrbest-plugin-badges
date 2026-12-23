package main

import (
	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// AnalyticsStore counts recognitions for the admin analytics (specs/026-admin-analytics). It only reads.
type AnalyticsStore interface {
	AnalyticsCounts(q sqlstore.AnalyticsQuery) (*sqlstore.AnalyticsCounts, error)
}

func (s *sqlStoreAdapter) AnalyticsCounts(q sqlstore.AnalyticsQuery) (*sqlstore.AnalyticsCounts, error) {
	return s.sql.AnalyticsCounts(q)
}
