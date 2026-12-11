package main

import (
	"testing"
	"time"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestNotificationRunnerRejectsInvalidKinds(t *testing.T) {
	env := newRunnerEnv(t)

	err := env.p.startNotificationRunner([]NotificationJob{testJob("Bad-Kind")})
	require.Error(t, err, "activation fails on a malformed kind")
	env.api.AssertNotCalled(t, "KVSetWithOptions", mock.Anything, mock.Anything, mock.Anything)
	require.NoError(t, env.p.OnDeactivate(), "stopping without a runner is harmless")
}

func TestNotificationRunnerRunsACycleAndStops(t *testing.T) {
	env := newRunnerEnv(t)
	env.api.On("KVSetWithOptions", mock.Anything, mock.Anything, mock.Anything).Return(true, nil).Maybe()
	env.api.On("KVGet", mock.Anything).Return(nil, nil).Maybe()
	env.api.On("KVDelete", mock.Anything).Return(nil).Maybe()

	// An old record shows that a cycle ran: the cycle deletes it.
	now := time.Date(2026, 12, 7, 1, 0, 0, 0, time.UTC)
	env.setClock(now.AddDate(0, 0, -200))
	_, err := env.send(rrTeam, rrMember, "old", "p0")
	require.NoError(t, err)
	env.setClock(now)

	require.NoError(t, env.p.startNotificationRunner(nil))
	require.Eventually(t, func() bool { return env.notes.count() == 0 }, 5*time.Second, 10*time.Millisecond)
	require.NoError(t, env.p.OnDeactivate())

	env.api.AssertCalled(t, "KVSetWithOptions", "cron_rr_notification_runner", mock.Anything, model.PluginKVSetOptions{})
}
