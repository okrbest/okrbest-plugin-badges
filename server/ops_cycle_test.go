package main

import (
	"errors"
	"testing"
	"time"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/stretchr/testify/require"
)

// A cycle that did something says so in one line, and nothing more often than that
// (specs/033-operations FR-006).
func TestNotificationCycleSumsUpWhatItDid(t *testing.T) {
	env := newRunnerEnv(t)
	rec := &runRecorder{}
	jobs := []NotificationJob{
		recordingJob("good", rec, nil),
		recordingJob("bad", rec, func(teamID string) error {
			if teamID == rrTeam {
				return errors.New("no")
			}
			return nil
		}),
	}
	monday9Seoul := time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC)

	// Both teams are due for both kinds: three runs go through, one fails.
	env.p.runNotificationCycle(jobs, monday9Seoul)
	infos := env.loggedInfos()
	require.Len(t, infos, 1)
	require.Contains(t, infos[0], "Scheduled notification cycle finished ran 3 failed 1 ms ")

	// The line names no team, no person and no kind.
	require.NotContains(t, infos[0], rrTeam)
	require.NotContains(t, infos[0], "good")

	last := lastNotificationCycle()
	require.Equal(t, monday9Seoul.UnixMilli(), last.At)
	require.Equal(t, 3, last.Ran)
	require.Equal(t, 1, last.Failed)
	require.GreaterOrEqual(t, last.Millis, int64(0))
}

func TestNotificationCycleIsQuietWhenNothingIsDue(t *testing.T) {
	env := newRunnerEnv(t)
	rec := &runRecorder{}
	jobs := []NotificationJob{recordingJob("k", rec, nil)}
	wednesday := time.Date(2026, 12, 9, 3, 0, 0, 0, time.UTC)

	env.p.runNotificationCycle(jobs, wednesday)
	env.p.runNotificationCycle(jobs, wednesday.Add(5*time.Minute))
	require.NotEmpty(t, rec.list(), "the week's run is caught up once")
	require.Len(t, env.loggedInfos(), 1)

	env.p.runNotificationCycle(jobs, wednesday.Add(10*time.Minute))
	require.Len(t, env.loggedInfos(), 1, "a cycle with nothing to do writes nothing")

	// The node still remembers that the cycle ran.
	last := lastNotificationCycle()
	require.Equal(t, wednesday.Add(10*time.Minute).UnixMilli(), last.At)
	require.Zero(t, last.Ran)
	require.Zero(t, last.Failed)
}

func TestNotificationCycleCountsAPanicAsAFailure(t *testing.T) {
	env := newRunnerEnv(t)
	jobs := []NotificationJob{{
		Kind:     "boom",
		Schedule: Weekly{Weekday: time.Monday, Hour: 9},
		Run:      func(*Plugin, string, string) error { panic("x") },
	}}
	env.p.runNotificationCycle(jobs, time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC))
	infos := env.loggedInfos()
	require.Len(t, infos, 1)
	require.Contains(t, infos[0], "ran 0 failed 2")
}

// A cycle that could not even list the teams did not do its work: it counts as failed, so the
// status an operator reads does not look healthy.
func TestNotificationCycleCountsAnUnreadableTeamListAsAFailure(t *testing.T) {
	env := newGateEnv(t)
	env.api.On("GetTeams").Return(nil, model.NewAppError("GetTeams", "x", nil, "down", 500)).Maybe()
	rec := &runRecorder{}

	env.p.runNotificationCycle([]NotificationJob{recordingJob("k", rec, nil)}, time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC))
	require.Empty(t, rec.list())
	last := lastNotificationCycle()
	require.Equal(t, 1, last.Failed)
	infos := env.loggedInfos()
	require.Len(t, infos, 1)
	require.Contains(t, infos[0], "ran 0 failed 1")
}
