package main

import (
	"regexp"

	"github.com/pkg/errors"
)

// NotificationJob is one kind of scheduled notification: when it runs in a team and what it does.
// See specs/013-notification-foundation/contracts/notification.md.
type NotificationJob struct {
	// Kind is the kind's ID. For a personal notification it also names the person's setting,
	// notify_<Kind>, and must match the webapp list in webapp/src/notifications/kinds.ts. Channel
	// post jobs, such as the thanks time, are not in that list.
	Kind     string
	Schedule NotificationSchedule
	// Run sends the period's notifications in one team, each through sendPeriodicNotification.
	// A nil result finishes the period in the team. An error makes the next cycle run it again.
	Run func(p *Plugin, teamID, periodKey string) error
}

// notificationJobs lists the kinds of scheduled notifications (014 contracts/schedule.md).
var notificationJobs = []NotificationJob{
	thanksTimeJob("thanks_time_start", thanksTimeStart),
	thanksTimeJob("thanks_time_progress", thanksTimeProgress),
	thanksTimeJob("thanks_time_close", thanksTimeClose),
	weeklySummaryJob(),
	leaderNudgeJob(),
	celebrationsJob(),
	pointsReconcileJob(),
	awardsJob(),
	feedbackJob(),
}

// uncappedNotificationKinds are the kinds the daily cap does not hold back and that do not count
// toward it. Only the leader nudge, which leaders get for their role (specs/015-leader-nudge/contracts/schedule.md).
var uncappedNotificationKinds = []string{leaderNudgeKind}

func isUncappedNotificationKind(kind string) bool {
	for _, k := range uncappedNotificationKinds {
		if k == kind {
			return true
		}
	}
	return false
}

var notificationKindPattern = regexp.MustCompile(`^[a-z0-9_]{1,64}$`)

// validateNotificationJobs rejects kinds with a malformed or repeated ID, or with no schedule or job.
func validateNotificationJobs(jobs []NotificationJob) error {
	seen := map[string]bool{}
	for _, job := range jobs {
		if !notificationKindPattern.MatchString(job.Kind) {
			return errors.Errorf("notification kind %q must be 1-64 lower-case letters, digits or underscores", job.Kind)
		}
		if seen[job.Kind] {
			return errors.Errorf("notification kind %q is registered twice", job.Kind)
		}
		seen[job.Kind] = true
		if job.Schedule == nil || job.Run == nil {
			return errors.Errorf("notification kind %q needs a schedule and a job", job.Kind)
		}
	}
	return nil
}
