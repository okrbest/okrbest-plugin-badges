package main

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func testJob(kind string) NotificationJob {
	return NotificationJob{
		Kind:     kind,
		Schedule: Weekly{Weekday: time.Monday, Hour: 9},
		Run:      func(*Plugin, string, string) error { return nil },
	}
}

func TestValidateNotificationJobs(t *testing.T) {
	require.NoError(t, validateNotificationJobs(nil))
	require.NoError(t, validateNotificationJobs([]NotificationJob{testJob("weekly_summary"), testJob("k2")}))

	noSchedule := testJob("a")
	noSchedule.Schedule = nil
	noRun := testJob("b")
	noRun.Run = nil

	for name, jobs := range map[string][]NotificationJob{
		"empty kind":     {testJob("")},
		"upper case":     {testJob("Weekly")},
		"dash":           {testJob("weekly-summary")},
		"too long":       {testJob(strings.Repeat("a", 65))},
		"duplicate kind": {testJob("a"), testJob("a")},
		"no schedule":    {noSchedule},
		"no run":         {noRun},
	} {
		t.Run(name, func(t *testing.T) {
			require.Error(t, validateNotificationJobs(jobs))
		})
	}
	require.NoError(t, validateNotificationJobs([]NotificationJob{testJob(strings.Repeat("a", 64))}))
}

func TestShippedNotificationJobsAreValid(t *testing.T) {
	require.NoError(t, validateNotificationJobs(notificationJobs))
}
