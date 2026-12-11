package main

import (
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// Event notifications do not go through the scheduled notification gate (FR-017, SC-005).
// The flow's store has no notification records: a gate call would panic on the nil store,
// and the gate's setting read is not mocked, so either would fail the test.
func TestRecognitionDMsBypassTheNotificationGate(t *testing.T) {
	env, f, req := publicSendEnv(t)

	require.Nil(t, env.p.sendRecognition(req))
	require.Len(t, f.postsIn("dm-"+sdSora), 1, "a recipient outside the channel gets the DM as before")
	env.api.AssertNotCalled(t, "GetPreferencesForUser", mock.Anything)
}
