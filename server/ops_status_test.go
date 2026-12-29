package main

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

func (s *fakeStore) SchemaState() (sqlstore.SchemaState, error) { return s.schemaState() }

func (s *fakeStore) NotificationRunsByKind(since int64) ([]sqlstore.JobRuns, error) {
	return s.runsByKind(since)
}

const opsStatusPath = "/ops/status"

// What an operator reads after an upload (specs/033-operations FR-007, spec-docs/operations.md).
func TestOpsStatusTellsTheVersionTheSchemaAndTheJobs(t *testing.T) {
	env := newRecognitionEnv(t)
	var asked int64
	env.store.schemaState = func() (sqlstore.SchemaState, error) {
		return sqlstore.SchemaState{Applied: 19, Latest: "000019_range_reads", Expected: 19, ExpectedLatest: "000019_range_reads"}, nil
	}
	env.store.runsByKind = func(since int64) ([]sqlstore.JobRuns, error) {
		asked = since
		return []sqlstore.JobRuns{{Kind: "weekly_summary", LastFinishedAt: 1700, Recent: 2}}, nil
	}

	before := time.Now()
	rec := env.do(http.MethodGet, opsStatusPath, rrSysadmin, nil)
	require.Equal(t, http.StatusOK, rec.Code)
	body := decodeJSON(t, rec)

	require.Equal(t, manifest.Version, body["version"])
	require.Equal(t, map[string]any{
		"applied": float64(19), "latest": "000019_range_reads", "expected": float64(19), "expected_latest": "000019_range_reads", "current": true,
	}, body["schema"])

	// Every kind the release schedules is listed, in the order they run; one that never finished
	// has no time.
	jobs := body["jobs"].([]any)
	require.Len(t, jobs, len(notificationJobs))
	kinds := map[string]map[string]any{}
	for i, j := range jobs {
		job := j.(map[string]any)
		require.Equal(t, notificationJobs[i].Kind, job["kind"])
		kinds[job["kind"].(string)] = job
	}
	require.Equal(t, map[string]any{"kind": "weekly_summary", "last_finished_at": float64(1700), "recent": float64(2)}, kinds["weekly_summary"])
	require.Equal(t, map[string]any{"kind": "awards", "last_finished_at": float64(0), "recent": float64(0)}, kinds["awards"])

	// "Recent" is the last seven days.
	week := (7 * 24 * time.Hour).Milliseconds()
	require.InDelta(t, before.UnixMilli()-week, asked, 5000)

	node := body["node"].(map[string]any)
	for _, key := range []string{"scheduled", "last_cycle_at", "last_cycle_ms", "last_ran", "last_failed"} {
		require.Contains(t, node, key)
	}

	// Nothing about a team or a person.
	require.NotContains(t, rec.Body.String(), rrTeam)
	require.NotContains(t, rec.Body.String(), "user")
}

func TestOpsStatusSaysWhenTheSchemaIsNotTheReleases(t *testing.T) {
	env := newRecognitionEnv(t)
	env.store.schemaState = func() (sqlstore.SchemaState, error) {
		return sqlstore.SchemaState{Applied: 18, Latest: "000018_feedback", Expected: 19, ExpectedLatest: "000019_range_reads"}, nil
	}
	env.store.runsByKind = func(int64) ([]sqlstore.JobRuns, error) { return nil, nil }

	body := decodeJSON(t, env.do(http.MethodGet, opsStatusPath, rrSysadmin, nil))
	require.Equal(t, false, body["schema"].(map[string]any)["current"])
}

func TestOpsStatusIsForSystemAdminsOnly(t *testing.T) {
	env := newRecognitionEnv(t)
	env.store.schemaState = func() (sqlstore.SchemaState, error) { return sqlstore.SchemaState{}, nil }
	env.store.runsByKind = func(int64) ([]sqlstore.JobRuns, error) { return nil, nil }

	for _, who := range []string{rrAdmin, rrMember, rrOutsider} {
		rec := env.do(http.MethodGet, opsStatusPath, who, nil)
		require.Equal(t, http.StatusForbidden, rec.Code, who)
		require.Equal(t, rrErrForbidden, decodeJSON(t, rec)["id"])
	}
}
