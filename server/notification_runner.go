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

// runNotificationCycle runs every job in every team where its period is due and not yet finished,
// then deletes old records (FR-009 to FR-013, research R4). An error or panic in one team or job
// is logged and does not stop the others.
func (p *Plugin) runNotificationCycle(jobs []NotificationJob, now time.Time) {
	if len(jobs) > 0 {
		teams, appErr := p.API.GetTeams()
		if appErr != nil {
			p.API.LogError("Failed to list teams for scheduled notifications", "error", appErr.Error())
		}
		for _, job := range jobs {
			for _, team := range teams {
				if team.DeleteAt != 0 {
					continue
				}
				p.runNotificationJob(job, team.Id, now)
			}
		}
	}

	if err := p.store.DeleteNotificationRecordsBefore(now.Add(-notificationRetention).UnixMilli()); err != nil {
		p.API.LogError("Failed to delete old scheduled notification records", "error", err.Error())
	}
	p.cleanCelebrationPosts(now)
}

func (p *Plugin) runNotificationJob(job NotificationJob, teamID string, now time.Time) {
	defer func() {
		if r := recover(); r != nil {
			p.API.LogError("Scheduled notification job panicked", "kind", job.Kind, "team_id", teamID, "panic", fmt.Sprint(r))
		}
	}()

	settings, err := p.store.GetTeamRecognitionSettings(teamID)
	if err != nil {
		p.API.LogError("Skipped scheduled notifications for a team", "kind", job.Kind, "team_id", teamID, "error", err.Error())
		return
	}
	loc, err := settingsLocation(settings)
	if err != nil {
		p.API.LogError("Skipped scheduled notifications for a team", "kind", job.Kind, "team_id", teamID, "error", err.Error())
		return
	}
	periodKey, due := job.Schedule.Due(settings, now.In(loc))
	if !due {
		return
	}
	done, err := p.store.NotificationRunFinished(job.Kind, teamID, periodKey)
	if err != nil {
		p.API.LogError("Failed to check a scheduled notification run", "kind", job.Kind, "team_id", teamID, "error", err.Error())
		return
	}
	if done {
		return
	}
	if err := job.Run(p, teamID, periodKey); err != nil {
		p.API.LogError("Scheduled notification job failed; the next cycle tries again", "kind", job.Kind, "team_id", teamID, "error", err.Error())
		return
	}
	if err := p.store.FinishNotificationRun(job.Kind, teamID, periodKey, now.UnixMilli()); err != nil {
		p.API.LogError("Failed to record a scheduled notification run", "kind", job.Kind, "team_id", teamID, "error", err.Error())
	}
}
