package main

import (
	"fmt"
	"sync"
	"time"

	"github.com/mattermost/mattermost/server/public/pluginapi/cluster"
)

// notificationRetention is how long notification records and runs are kept (research R9).
const notificationRetention = 120 * 24 * time.Hour

// notificationRunnerInterval is how often the runner wakes up, on the clock's 5-minute marks, so that
// a notification goes out within 10 minutes of its team time (SC-004, research R4).
const notificationRunnerInterval = 5 * time.Minute

// notificationRunner holds the scheduled job of this plugin instance. The plugin has one instance
// per server; the cluster job makes only one server run a cycle at a time (FR-011).
var notificationRunner struct {
	sync.Mutex
	job *cluster.Job
}

// startNotificationRunner checks the kinds and schedules the cycle. A malformed kind fails the
// activation. A scheduling failure is logged and leaves the rest of the plugin working (FR-018).
func (p *Plugin) startNotificationRunner(jobs []NotificationJob) error {
	if err := validateNotificationJobs(jobs); err != nil {
		return err
	}
	job, err := cluster.Schedule(p.API, "rr_notification_runner",
		cluster.MakeWaitForRoundedInterval(notificationRunnerInterval),
		func() { p.runNotificationCycle(jobs, notificationNow()) })
	if err != nil {
		p.API.LogError("Failed to schedule notifications; scheduled notifications are off until the next activation", "error", err.Error())
		return nil
	}

	notificationRunner.Lock()
	defer notificationRunner.Unlock()
	if notificationRunner.job != nil {
		_ = notificationRunner.job.Close()
	}
	notificationRunner.job = job
	return nil
}

// stopNotificationRunner stops the scheduled job, waiting for a running cycle to end.
func (p *Plugin) stopNotificationRunner() {
	notificationRunner.Lock()
	defer notificationRunner.Unlock()
	if notificationRunner.job != nil {
		_ = notificationRunner.job.Close()
		notificationRunner.job = nil
	}
}

// notificationCycle is what one cycle did, for the log line and for the status an operator
// reads (specs/033-operations). It names no team and no person.
type notificationCycle struct {
	// At is when the cycle started, in ms.
	At int64 `json:"last_cycle_at"`
	// Millis is how long it took.
	Millis int64 `json:"last_cycle_ms"`
	// Ran counts the job runs that went through, Failed the ones that did not.
	Ran    int `json:"last_ran"`
	Failed int `json:"last_failed"`
}

// lastCycle is the last cycle this server ran. In a cluster each server has its own.
var lastCycle struct {
	sync.Mutex
	cycle notificationCycle
}

func lastNotificationCycle() notificationCycle {
	lastCycle.Lock()
	defer lastCycle.Unlock()
	return lastCycle.cycle
}

// jobOutcome is how a job's turn in a team ended.
type jobOutcome int

const (
	jobNotDue jobOutcome = iota
	jobRan
	jobFailed
)

// runNotificationCycle runs every job in every team where its period is due and not yet finished,
// then deletes old records (FR-009 to FR-013, research R4). An error or panic in one team or job
// is logged and does not stop the others. A cycle that ran or failed something sums it up in one
// line; one with nothing to do writes nothing, since it comes every five minutes.
func (p *Plugin) runNotificationCycle(jobs []NotificationJob, now time.Time) {
	started := time.Now()
	cycle := notificationCycle{At: now.UnixMilli()}
	if len(jobs) > 0 {
		teams, appErr := p.API.GetTeams()
		if appErr != nil {
			p.API.LogError("Failed to list teams for scheduled notifications", "error", appErr.Error())
			// Nothing can run this cycle: that is a failure, not a quiet one.
			cycle.Failed++
		}
		for _, job := range jobs {
			for _, team := range teams {
				if team.DeleteAt != 0 {
					continue
				}
				switch p.runNotificationJob(job, team.Id, now) {
				case jobRan:
					cycle.Ran++
				case jobFailed:
					cycle.Failed++
				case jobNotDue:
				}
			}
		}
	}

	if err := p.store.DeleteNotificationRecordsBefore(now.Add(-notificationRetention).UnixMilli()); err != nil {
		p.API.LogError("Failed to delete old scheduled notification records", "error", err.Error())
	}
	p.cleanCelebrationPosts(now)

	cycle.Millis = time.Since(started).Milliseconds()
	lastCycle.Lock()
	lastCycle.cycle = cycle
	lastCycle.Unlock()
	if cycle.Ran > 0 || cycle.Failed > 0 {
		p.API.LogInfo("Scheduled notification cycle finished", "ran", cycle.Ran, "failed", cycle.Failed, "ms", cycle.Millis)
	}
}

func (p *Plugin) runNotificationJob(job NotificationJob, teamID string, now time.Time) (outcome jobOutcome) {
	defer func() {
		if r := recover(); r != nil {
			p.API.LogError("Scheduled notification job panicked", "kind", job.Kind, "team_id", teamID, "panic", fmt.Sprint(r))
			outcome = jobFailed
		}
	}()

	settings, err := p.store.GetTeamRecognitionSettings(teamID)
	if err != nil {
		p.API.LogError("Skipped scheduled notifications for a team", "kind", job.Kind, "team_id", teamID, "error", err.Error())
		return jobFailed
	}
	loc, err := settingsLocation(settings)
	if err != nil {
		p.API.LogError("Skipped scheduled notifications for a team", "kind", job.Kind, "team_id", teamID, "error", err.Error())
		return jobFailed
	}
	periodKey, due := job.Schedule.Due(settings, now.In(loc))
	if !due {
		return jobNotDue
	}
	done, err := p.store.NotificationRunFinished(job.Kind, teamID, periodKey)
	if err != nil {
		p.API.LogError("Failed to check a scheduled notification run", "kind", job.Kind, "team_id", teamID, "error", err.Error())
		return jobFailed
	}
	if done {
		return jobNotDue
	}
	if err := job.Run(p, teamID, periodKey); err != nil {
		p.API.LogError("Scheduled notification job failed; the next cycle tries again", "kind", job.Kind, "team_id", teamID, "error", err.Error())
		return jobFailed
	}
	if err := p.store.FinishNotificationRun(job.Kind, teamID, periodKey, now.UnixMilli()); err != nil {
		p.API.LogError("Failed to record a scheduled notification run", "kind", job.Kind, "team_id", teamID, "error", err.Error())
	}
	return jobRan
}
