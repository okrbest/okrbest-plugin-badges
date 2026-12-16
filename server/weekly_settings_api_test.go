package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

var defaultThanksTime = map[string]any{"enabled": true, "weekday": float64(5), "start_minute": float64(900), "end_minute": float64(1080)}

func (e *recognitionEnv) putSettings(body map[string]any) *httptest.ResponseRecorder {
	e.t.Helper()
	if _, ok := body["timezone"]; !ok {
		body["timezone"] = "Asia/Seoul"
	}
	return e.do(http.MethodPut, "/settings?team_id="+rrTeam, rrAdmin, body)
}

func TestGetSettingsIncludesWeeklyDefaults(t *testing.T) {
	env := newRecognitionEnv(t)

	body := decodeJSON(t, env.do(http.MethodGet, "/settings?team_id="+rrTeam, rrMember, nil))
	require.Equal(t, defaultThanksTime, body["thanks_time"])
	require.Equal(t, map[string]any{"enabled": true}, body["weekly_summary"])
}

func TestPutSettingsSavesWeeklySettings(t *testing.T) {
	env := newRecognitionEnv(t)
	thanks := map[string]any{"enabled": false, "weekday": 4, "start_minute": 960, "end_minute": 1050}

	rec := env.putSettings(map[string]any{"thanks_time": thanks, "weekly_summary": map[string]any{"enabled": false}})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	want := map[string]any{"enabled": false, "weekday": float64(4), "start_minute": float64(960), "end_minute": float64(1050)}
	require.Equal(t, want, decodeJSON(t, rec)["thanks_time"])

	body := decodeJSON(t, env.do(http.MethodGet, "/settings?team_id="+rrTeam, rrAdmin, nil))
	require.Equal(t, want, body["thanks_time"])
	require.Equal(t, map[string]any{"enabled": false}, body["weekly_summary"])
	require.Equal(t, &sqlstore.WeeklySettings{
		ThanksTimeEnabled: false, ThanksTimeWeekday: 4, ThanksTimeStartMinute: 960, ThanksTimeEndMinute: 1050,
		WeeklySummaryEnabled: false, LeaderNudgeEnabled: true,
		CelebrationsEnabled: true, AnniversaryYears: sqlstore.AnniversaryYearsDefault,
	}, env.mem.settings[rrTeam].Weekly, "the leader nudge keeps its saved value when not sent")
}

func TestPutSettingsKeepsWhatIsNotSent(t *testing.T) {
	env := newRecognitionEnv(t)
	thanks := map[string]any{"enabled": true, "weekday": 3, "start_minute": 600, "end_minute": 720}
	want := map[string]any{"enabled": true, "weekday": float64(3), "start_minute": float64(600), "end_minute": float64(720)}

	require.Equal(t, http.StatusOK, env.putSettings(map[string]any{"thanks_time": thanks}).Code)
	rec := env.putSettings(map[string]any{"weekly_summary": map[string]any{"enabled": false}})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	body := decodeJSON(t, rec)
	require.Equal(t, want, body["thanks_time"], "sending one object keeps the other")
	require.Equal(t, map[string]any{"enabled": false}, body["weekly_summary"])

	// A client that knows nothing of the new fields keeps them.
	rec = env.putSettings(map[string]any{"recognition_channel_id": chPublic, "timezone": "UTC"})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	body = decodeJSON(t, rec)
	require.Equal(t, want, body["thanks_time"])
	require.Equal(t, map[string]any{"enabled": false}, body["weekly_summary"])
	require.Equal(t, 3, env.mem.settings[rrTeam].Weekly.ThanksTimeWeekday)

	rec = env.putSettings(map[string]any{"thanks_time": nil, "weekly_summary": nil})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Equal(t, want, decodeJSON(t, rec)["thanks_time"], "null keeps them too")
}

func TestPutSettingsRejectsBadThanksTimes(t *testing.T) {
	for name, tc := range map[string]struct {
		thanks map[string]any
		id     string
	}{
		"weekday below":        {map[string]any{"enabled": true, "weekday": -1, "start_minute": 900, "end_minute": 1080}, "rr.settings.thanks_time_invalid"},
		"weekday above":        {map[string]any{"enabled": true, "weekday": 7, "start_minute": 900, "end_minute": 1080}, "rr.settings.thanks_time_invalid"},
		"start below":          {map[string]any{"enabled": true, "weekday": 5, "start_minute": -30, "end_minute": 1080}, "rr.settings.thanks_time_invalid"},
		"end above":            {map[string]any{"enabled": true, "weekday": 5, "start_minute": 900, "end_minute": 1440}, "rr.settings.thanks_time_invalid"},
		"end equals start":     {map[string]any{"enabled": true, "weekday": 5, "start_minute": 900, "end_minute": 900}, "rr.settings.thanks_time_order"},
		"end before start":     {map[string]any{"enabled": true, "weekday": 5, "start_minute": 900, "end_minute": 840}, "rr.settings.thanks_time_order"},
		"missing end":          {map[string]any{"enabled": true, "weekday": 5, "start_minute": 900}, "rr.settings.thanks_time_invalid"},
		"missing enabled":      {map[string]any{"weekday": 5, "start_minute": 900, "end_minute": 1080}, "rr.settings.thanks_time_invalid"},
		"turned off still bad": {map[string]any{"enabled": false, "weekday": 5, "start_minute": 900, "end_minute": 840}, "rr.settings.thanks_time_order"},
		"not a whole number":   {map[string]any{"enabled": true, "weekday": 5, "start_minute": 900.5, "end_minute": 1080}, "rr.request.invalid"},
	} {
		t.Run(name, func(t *testing.T) {
			env := newRecognitionEnv(t)
			rec := env.putSettings(map[string]any{"thanks_time": tc.thanks})
			body := decodeJSON(t, rec)
			require.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
			require.Equal(t, tc.id, body["id"])
			if tc.id != "rr.request.invalid" {
				require.Equal(t, "thanks_time", body["field"])
			}
			require.NotEmpty(t, body["message"])
			_, saved := env.mem.settings[rrTeam]
			require.False(t, saved, "nothing is saved")
		})
	}

	env := newRecognitionEnv(t)
	rec := env.putSettings(map[string]any{"thanks_time": map[string]any{"enabled": true, "weekday": 5, "start_minute": 900, "end_minute": 840}})
	require.Equal(t, "마감 시각은 시작 시각보다 늦어야 해요.", decodeJSON(t, rec)["message"], "in the requester's language")
}

func TestPutSettingsRejectsBadWeeklySummary(t *testing.T) {
	env := newRecognitionEnv(t)
	rec := env.putSettings(map[string]any{"weekly_summary": map[string]any{}})
	require.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
	require.Equal(t, "rr.request.invalid", decodeJSON(t, rec)["id"])
}

func TestPutWeeklySettingsNeedsAnAdmin(t *testing.T) {
	env := newRecognitionEnv(t)
	rec := env.do(http.MethodPut, "/settings?team_id="+rrTeam, rrMember, map[string]any{
		"timezone": "Asia/Seoul", "weekly_summary": map[string]any{"enabled": false},
	})
	require.Equal(t, http.StatusForbidden, rec.Code)
	_, saved := env.mem.settings[rrTeam]
	require.False(t, saved)
}
