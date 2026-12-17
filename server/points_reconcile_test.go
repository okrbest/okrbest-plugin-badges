package main

import (
	"strings"
	"testing"
	"time"

	"github.com/pkg/errors"
	"github.com/stretchr/testify/require"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// mismatchStore answers the daily check with the people a test chose.
type mismatchStore struct {
	Store
	off   []string
	err   error
	teams []string
}

func (m *mismatchStore) PointMismatches(teamID string) ([]string, error) {
	m.teams = append(m.teams, teamID)
	return m.off, m.err
}

func newReconcileEnv(t *testing.T) (*flowEnv, *mismatchStore) {
	env := newFlowEnv(t, "ko")
	store := &mismatchStore{Store: env.store}
	env.p.store = store
	return env, store
}

// The daily check of balances against the ledger (specs/017-points-foundation/research.md R11).
func TestPointsReconcileJobIsRegistered(t *testing.T) {
	var job *NotificationJob
	for i := range notificationJobs {
		if notificationJobs[i].Kind == "points_reconcile" {
			job = &notificationJobs[i]
		}
	}
	require.NotNil(t, job)

	seoul, err := time.LoadLocation("Asia/Seoul")
	require.NoError(t, err)
	team := &sqlstore.TeamRecognitionSettings{TeamID: rrTeam, Timezone: "Asia/Seoul"}
	key, due := job.Schedule.Due(team, time.Date(2026, 12, 17, 3, 0, 0, 0, seoul))
	require.True(t, due)
	require.Equal(t, "2026-12-17", key)
	_, due = job.Schedule.Due(team, time.Date(2026, 12, 17, 2, 55, 0, 0, seoul))
	require.False(t, due)

	points := sqlstore.DefaultPointSettings()
	team.Points = &points
	_, due = job.Schedule.Due(team, time.Date(2026, 12, 17, 3, 0, 0, 0, seoul))
	require.True(t, due, "a team with points off still has its ledger checked")
}

func TestPointsReconcileWarnsWithPeopleOnly(t *testing.T) {
	env, store := newReconcileEnv(t)
	store.off = []string{"user_a", "user_b"}

	require.NoError(t, env.p.reconcilePoints(rrTeam), "a mismatch finishes the day")
	require.Equal(t, []string{rrTeam}, store.teams)
	warnings := env.loggedWarnings()
	require.Len(t, warnings, 1)
	require.Contains(t, warnings[0], "Point balances do not match the ledger")
	require.Contains(t, warnings[0], rrTeam)
	require.Contains(t, warnings[0], "count 2")
	require.Contains(t, warnings[0], "user_a")
	require.Contains(t, warnings[0], "user_b")
	require.False(t, strings.Contains(warnings[0], "balance "), "no balance value is logged")
}

func TestPointsReconcileIsQuietWhenTheLedgerMatches(t *testing.T) {
	env, _ := newReconcileEnv(t)
	require.NoError(t, env.p.reconcilePoints(rrTeam))
	require.Empty(t, env.loggedWarnings())
	require.Empty(t, env.loggedErrors())
}

func TestPointsReconcileReadFailureIsRetried(t *testing.T) {
	env, store := newReconcileEnv(t)
	store.err = errors.New("database is down")
	require.ErrorContains(t, env.p.reconcilePoints(rrTeam), "database is down")
}
