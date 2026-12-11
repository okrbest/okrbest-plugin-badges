package main

import (
	"fmt"
	"time"
)

// notificationRetention is how long notification records and runs are kept (research R9).
const notificationRetention = 120 * 24 * time.Hour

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
}

func (p *Plugin) runNotificationJob(job NotificationJob, teamID string, now time.Time) {
	defer func() {
		if r := recover(); r != nil {
			p.API.LogError("Scheduled notification job panicked", "kind", job.Kind, "team_id", teamID, "panic", fmt.Sprint(r))
		}
	}()

	loc, err := p.teamLocation(teamID)
	if err != nil {
		p.API.LogError("Skipped scheduled notifications for a team", "kind", job.Kind, "team_id", teamID, "error", err.Error())
		return
	}
	periodKey, due := job.Schedule.Due(now.In(loc))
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
