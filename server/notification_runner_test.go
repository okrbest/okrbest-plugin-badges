package main

import (
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/stretchr/testify/require"

	"github.com/larkox/mattermost-plugin-badges/server/i18n"
	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

const ntDeletedTeam = "deletedteamaaaaaaaaaaaaaaa"

type runRecorder struct {
	mu    sync.Mutex
	calls []string
}

func (r *runRecorder) add(s string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.calls = append(r.calls, s)
}

func (r *runRecorder) list() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.calls...)
}

func newRunnerEnv(t *testing.T) *gateEnv {
	t.Helper()
	env := newGateEnv(t)
	env.api.On("GetTeams").Return([]*model.Team{
		{Id: rrTeam, Name: "team"},
		{Id: rrOtherTeamID, Name: "other"},
		{Id: ntDeletedTeam, Name: "gone", DeleteAt: 5},
	}, nil).Maybe()
	env.setTimezone(rrTeam, "Asia/Seoul")
	env.setTimezone(rrOtherTeamID, "America/New_York")
	return env
}

func recordingJob(kind string, rec *runRecorder, result func(teamID string) error) NotificationJob {
	return NotificationJob{
		Kind:     kind,
		Schedule: Weekly{Weekday: time.Monday, Hour: 9},
		Run: func(_ *Plugin, teamID, periodKey string) error {
			rec.add(kind + " " + teamID + " " + periodKey)
			if result != nil {
				return result(teamID)
			}
			return nil
		},
	}
}

func TestNotificationCycleRunsDueTeamsOnce(t *testing.T) {
	env := newRunnerEnv(t)
	rec := &runRecorder{}
	jobs := []NotificationJob{recordingJob("k", rec, nil)}

	// Monday 2026-12-07 09:00 in Seoul is Sunday 19:00 in New York, still week 49 there, whose
	// Monday 09:00 passed. Both teams are due, each in its own period.
	monday9Seoul := time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC)
	env.p.runNotificationCycle(jobs, monday9Seoul.Add(-time.Minute))
	require.Equal(t, []string{"k " + rrOtherTeamID + " 2026-W49"}, rec.list(), "Seoul is not due yet; the deleted team is skipped")

	env.p.runNotificationCycle(jobs, monday9Seoul)
	require.Equal(t, []string{"k " + rrOtherTeamID + " 2026-W49", "k " + rrTeam + " 2026-W50"}, rec.list(),
		"a finished period does not run again")

	env.p.runNotificationCycle(jobs, monday9Seoul.Add(5*time.Minute))
	require.Len(t, rec.list(), 2)
}

func TestNotificationCycleLeavesTurnedOffTeamsUnfinished(t *testing.T) {
	env := newRunnerEnv(t)
	rec := &runRecorder{}
	var mu sync.Mutex
	on := map[string]bool{rrOtherTeamID: true}
	var seenZones []string
	job := recordingJob("k", rec, nil)
	job.Schedule = WhenEnabled{
		Schedule: Weekly{Weekday: time.Monday, Hour: 9},
		Enabled: func(team *sqlstore.TeamRecognitionSettings) bool {
			mu.Lock()
			defer mu.Unlock()
			seenZones = append(seenZones, team.TeamID+" "+team.Timezone)
			return on[team.TeamID]
		},
	}
	at := time.Date(2026, 12, 7, 1, 0, 0, 0, time.UTC) // Monday 10:00 in Seoul

	env.p.runNotificationCycle([]NotificationJob{job}, at)
	require.Equal(t, []string{"k " + rrOtherTeamID + " 2026-W49"}, rec.list())
	require.Contains(t, seenZones, rrTeam+" Asia/Seoul", "the schedule gets the team's own settings")
	finished, err := env.p.store.NotificationRunFinished("k", rrTeam, "2026-W50")
	require.NoError(t, err)
	require.False(t, finished, "a turned-off team's period is not finished")

	mu.Lock()
	on[rrTeam] = true
	mu.Unlock()
	env.p.runNotificationCycle([]NotificationJob{job}, at.Add(5*time.Minute))
	require.Equal(t, "k "+rrTeam+" 2026-W50", rec.list()[1], "turning it on later in the period runs it")
}

func TestNotificationCycleRetriesAFailedRun(t *testing.T) {
	env := newRunnerEnv(t)
	rec := &runRecorder{}
	fail := true
	jobs := []NotificationJob{recordingJob("k", rec, func(teamID string) error {
		if teamID == rrTeam && fail {
			return errors.New("one message failed")
		}
		return nil
	})}
	at := time.Date(2026, 12, 7, 1, 0, 0, 0, time.UTC) // Monday 10:00 in Seoul

	env.p.runNotificationCycle(jobs, at)
	require.Len(t, rec.list(), 2, "the other team still runs (FR-013)")
	require.True(t, containsLog(env.loggedErrors(), "one message failed"))

	fail = false
	env.p.runNotificationCycle(jobs, at.Add(5*time.Minute))
	require.Equal(t, "k "+rrTeam+" 2026-W50", rec.list()[2], "the failed period runs again")
	env.p.runNotificationCycle(jobs, at.Add(10*time.Minute))
	require.Len(t, rec.list(), 3)
}

func TestNotificationCycleIsolatesPanics(t *testing.T) {
	env := newRunnerEnv(t)
	rec := &runRecorder{}
	jobs := []NotificationJob{
		{Kind: "bad", Schedule: Weekly{Weekday: time.Monday}, Run: func(*Plugin, string, string) error { panic("boom") }},
		recordingJob("good", rec, nil),
	}

	env.p.runNotificationCycle(jobs, time.Date(2026, 12, 7, 1, 0, 0, 0, time.UTC))
	require.Len(t, rec.list(), 2, "every team of the next job still runs")
	require.True(t, containsLog(env.loggedErrors(), "boom"))
}

func TestNotificationCycleSkipsTeamsWithABadTimeZone(t *testing.T) {
	env := newRunnerEnv(t)
	env.setTimezone(rrOtherTeamID, "Mars/Olympus")
	rec := &runRecorder{}

	env.p.runNotificationCycle([]NotificationJob{recordingJob("k", rec, nil)}, time.Date(2026, 12, 7, 1, 0, 0, 0, time.UTC))
	require.Equal(t, []string{"k " + rrTeam + " 2026-W50"}, rec.list())
	require.True(t, containsLog(env.loggedErrors(), "Mars/Olympus"))
}

func TestNotificationCycleSendsThroughTheGate(t *testing.T) {
	env := newRunnerEnv(t)
	job := NotificationJob{
		Kind:     "k",
		Schedule: Weekly{Weekday: time.Monday, Hour: 9},
		Run: func(p *Plugin, teamID, periodKey string) error {
			_, err := p.sendPeriodicNotification(PeriodicNotification{
				TeamID: teamID, UserID: rrMember, Kind: "k", PeriodKey: periodKey,
				Build: func(*model.User, i18n.Func) (*model.Post, error) { return &model.Post{Message: "weekly"}, nil },
			})
			return err
		},
	}
	at := time.Date(2026, 12, 7, 1, 0, 0, 0, time.UTC)
	env.setClock(at)

	env.p.runNotificationCycle([]NotificationJob{job}, at)
	require.Len(t, env.dmsTo(rrMember), 1, "only the member's team sends")
	require.Equal(t, "sent", env.notes.status(rrTeam, rrMember, "k", "2026-W50"))
}

func TestNotificationCycleDeletesOldRecords(t *testing.T) {
	env := newRunnerEnv(t)
	at := time.Date(2026, 12, 7, 1, 0, 0, 0, time.UTC)

	env.setClock(at.AddDate(0, 0, -121))
	_, err := env.send(rrTeam, rrMember, "old", "p0")
	require.NoError(t, err)
	env.setClock(at.AddDate(0, 0, -119))
	_, err = env.send(rrTeam, rrMember, "recent", "p1")
	require.NoError(t, err)

	env.p.runNotificationCycle(nil, at)
	require.Equal(t, "", env.notes.status(rrTeam, rrMember, "old", "p0"))
	require.Equal(t, "sent", env.notes.status(rrTeam, rrMember, "recent", "p1"))
}

func containsLog(logs []string, part string) bool {
	for _, l := range logs {
		if strings.Contains(l, part) {
			return true
		}
	}
	return false
}
