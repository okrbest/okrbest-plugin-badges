package main

import (
	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// memAnalytics is the analytics part of the fake store: the team's members and the counts a test
// sets for each range, keyed by its start.
type memAnalytics struct {
	members []sqlstore.NudgeMember
	counts  map[int64]*sqlstore.AnalyticsCounts
	queries []sqlstore.AnalyticsQuery
	err     error
}

func (m *memRecognitionStore) NudgeMembers(_ string) ([]sqlstore.NudgeMember, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]sqlstore.NudgeMember{}, m.analytics.members...), nil
}

func (m *memRecognitionStore) AnalyticsCounts(q sqlstore.AnalyticsQuery) (*sqlstore.AnalyticsCounts, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.analytics.queries = append(m.analytics.queries, q)
	if m.analytics.err != nil {
		return nil, m.analytics.err
	}
	if c, ok := m.analytics.counts[q.From]; ok {
		out := *c
		return &out, nil
	}
	return &sqlstore.AnalyticsCounts{ParticipantIDs: []string{}, RecipientIDs: []string{}}, nil
}
