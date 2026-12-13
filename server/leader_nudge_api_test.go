package main

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGetSettingsIncludesTheLeaderNudge(t *testing.T) {
	env := newRecognitionEnv(t)

	body := decodeJSON(t, env.do(http.MethodGet, "/settings?team_id="+rrTeam, rrMember, nil))
	require.Equal(t, map[string]any{"enabled": true}, body["leader_nudge"], "on until a team turns it off")
}

func TestPutSettingsSavesTheLeaderNudge(t *testing.T) {
	env := newRecognitionEnv(t)

	rec := env.putSettings(map[string]any{"leader_nudge": map[string]any{"enabled": false}})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Equal(t, map[string]any{"enabled": false}, decodeJSON(t, rec)["leader_nudge"])
	body := decodeJSON(t, env.do(http.MethodGet, "/settings?team_id="+rrTeam, rrAdmin, nil))
	require.Equal(t, map[string]any{"enabled": false}, body["leader_nudge"])
	require.Equal(t, defaultThanksTime, body["thanks_time"], "sending only the leader nudge keeps the thanks time")
	require.Equal(t, map[string]any{"enabled": true}, body["weekly_summary"], "and the weekly summary")
}

func TestPutSettingsKeepsTheLeaderNudgeWhenNotSent(t *testing.T) {
	env := newRecognitionEnv(t)
	require.Equal(t, http.StatusOK, env.putSettings(map[string]any{"leader_nudge": map[string]any{"enabled": false}}).Code)

	rec := env.putSettings(map[string]any{"thanks_time": map[string]any{"enabled": true, "weekday": 3, "start_minute": 600, "end_minute": 720}})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Equal(t, map[string]any{"enabled": false}, decodeJSON(t, rec)["leader_nudge"], "sending the thanks time keeps it")

	rec = env.putSettings(map[string]any{"recognition_channel_id": chPublic, "timezone": "UTC"})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Equal(t, map[string]any{"enabled": false}, decodeJSON(t, rec)["leader_nudge"], "a client that knows nothing of it keeps it (US3-6)")

	rec = env.putSettings(map[string]any{"leader_nudge": nil})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Equal(t, map[string]any{"enabled": false}, decodeJSON(t, rec)["leader_nudge"], "null keeps it too")
	require.False(t, env.mem.settings[rrTeam].Weekly.LeaderNudgeEnabled)
}

func TestPutSettingsRejectsABadLeaderNudge(t *testing.T) {
	env := newRecognitionEnv(t)
	rec := env.putSettings(map[string]any{"leader_nudge": map[string]any{}})
	require.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
	require.Equal(t, "rr.request.invalid", decodeJSON(t, rec)["id"])
	_, saved := env.mem.settings[rrTeam]
	require.False(t, saved, "nothing is saved")
}

func TestPutLeaderNudgeNeedsAnAdmin(t *testing.T) {
	env := newRecognitionEnv(t)
	rec := env.do(http.MethodPut, "/settings?team_id="+rrTeam, rrMember, map[string]any{
		"timezone": "Asia/Seoul", "leader_nudge": map[string]any{"enabled": false},
	})
	require.Equal(t, http.StatusForbidden, rec.Code, "US3-5")
	_, saved := env.mem.settings[rrTeam]
	require.False(t, saved)
}
