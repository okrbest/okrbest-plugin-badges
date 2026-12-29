package sqlstore

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// What an operator reads after an upload (specs/033-operations FR-007).
func TestSchemaStateSaysWhatIsAppliedAndWhatTheReleaseExpects(t *testing.T) {
	s := newTestStore(t)
	names := upMigrations(t)

	state, err := s.SchemaState()
	require.NoError(t, err)
	require.Equal(t, SchemaState{Applied: len(names), Latest: names[len(names)-1], Expected: len(names), ExpectedLatest: names[len(names)-1]}, state)
	require.True(t, state.Current())

	// One migration short: an upload whose migrations did not all go through.
	_, err = s.db.Exec(`DELETE FROM badges_schema_migrations WHERE version = $1`, len(names))
	require.NoError(t, err)
	state, err = s.SchemaState()
	require.NoError(t, err)
	require.Equal(t, len(names)-1, state.Applied)
	require.Equal(t, names[len(names)-2], state.Latest)
	require.False(t, state.Current())

	// One too many: the database is ahead of this release.
	_, err = s.db.Exec(`INSERT INTO badges_schema_migrations (version, name) VALUES ($1, $2), (999, 'later')`, len(names), "range_reads")
	require.NoError(t, err)
	state, err = s.SchemaState()
	require.NoError(t, err)
	require.Equal(t, len(names)+1, state.Applied)
	require.False(t, state.Current())
}

func TestNotificationRunsByKindGivesTheLastRunAndTheRecentCount(t *testing.T) {
	s := newTestStore(t)
	const day = int64(24 * 60 * 60 * 1000)
	now := 100 * day
	for _, r := range []struct {
		kind, team, period string
		at                 int64
	}{
		{"weekly_summary", "team1", "w1", now - 20*day},
		{"weekly_summary", "team1", "w3", now - 6*day},
		{"weekly_summary", "team2", "w3", now - 5*day},
		{"awards", "team1", "d1", now - 30*day},
	} {
		require.NoError(t, s.FinishNotificationRun(r.kind, r.team, r.period, r.at))
	}

	runs, err := s.NotificationRunsByKind(now - 7*day)
	require.NoError(t, err)
	require.Equal(t, []JobRuns{
		{Kind: "awards", LastFinishedAt: now - 30*day, Recent: 0},
		{Kind: "weekly_summary", LastFinishedAt: now - 5*day, Recent: 2},
	}, runs)
}
