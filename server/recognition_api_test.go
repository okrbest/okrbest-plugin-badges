package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/stretchr/testify/require"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// memRecognitionStore keeps recognition settings in memory for API tests.
type memRecognitionStore struct {
	Store

	mu       sync.Mutex
	settings map[string]sqlstore.TeamRecognitionSettings
}

func (m *memRecognitionStore) GetTeamRecognitionSettings(teamID string) (*sqlstore.TeamRecognitionSettings, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if s, ok := m.settings[teamID]; ok {
		return &s, nil
	}
	return &sqlstore.TeamRecognitionSettings{TeamID: teamID, Timezone: sqlstore.DefaultRecognitionTimezone}, nil
}

func (m *memRecognitionStore) SaveTeamRecognitionSettings(s *sqlstore.TeamRecognitionSettings) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.settings[s.TeamID] = *s
	return nil
}

const (
	chPublic   = "chpublicaaaaaaaaaaaaaaaaaa"
	chPublic2  = "chpublic2aaaaaaaaaaaaaaaaa"
	chPrivate  = "chprivateaaaaaaaaaaaaaaaaa"
	chArchived = "charchivedaaaaaaaaaaaaaaaa"
	chOther    = "chotheraaaaaaaaaaaaaaaaaaa"
	chMissing  = "chmissingaaaaaaaaaaaaaaaaa"
)

type recognitionEnv struct {
	*flowEnv
	mem *memRecognitionStore
}

func newRecognitionEnv(t *testing.T) *recognitionEnv {
	t.Helper()
	env := newFlowEnv(t, "ko")
	env.addRecognitionUsers()
	mem := &memRecognitionStore{Store: env.store, settings: map[string]sqlstore.TeamRecognitionSettings{}}
	env.p.store = mem
	env.p.initializeAPI()

	channel := func(id, team string, typ model.ChannelType, deleteAt int64) {
		env.api.On("GetChannel", id).Return(&model.Channel{Id: id, TeamId: team, Type: typ, DeleteAt: deleteAt, Name: id[:8], DisplayName: "채널 " + id[:8]}, nil).Maybe()
	}
	channel(chPublic, rrTeam, model.ChannelTypeOpen, 0)
	channel(chPublic2, rrTeam, model.ChannelTypeOpen, 0)
	channel(chPrivate, rrTeam, model.ChannelTypePrivate, 0)
	channel(chArchived, rrTeam, model.ChannelTypeOpen, 1)
	channel(chOther, rrOtherTeamID, model.ChannelTypeOpen, 0)
	env.api.On("GetChannel", chMissing).Return(nil, model.NewAppError("GetChannel", "app.channel.get.existing.app_error", nil, "", http.StatusNotFound)).Maybe()

	return &recognitionEnv{flowEnv: env, mem: mem}
}

func (e *recognitionEnv) do(method, path, userID string, body any) *httptest.ResponseRecorder {
	e.t.Helper()
	var reader *bytes.Reader
	if body != nil {
		b, err := json.Marshal(body)
		require.NoError(e.t, err)
		reader = bytes.NewReader(b)
	} else {
		reader = bytes.NewReader(nil)
	}
	req := httptest.NewRequest(method, "/api/v1"+path, reader)
	req.Header.Set("Mattermost-User-ID", userID)
	rec := httptest.NewRecorder()
	e.p.router.ServeHTTP(rec, req)
	return rec
}

func decodeJSON(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var body map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body), rec.Body.String())
	return body
}

func (e *recognitionEnv) saveChannel(channelID string) {
	id := channelID
	e.mem.settings[rrTeam] = sqlstore.TeamRecognitionSettings{TeamID: rrTeam, RecognitionChannelID: &id, Timezone: "Asia/Seoul", UpdatedBy: rrAdmin, UpdatedAt: 5}
}

func TestGetSettingsReturnsDefaults(t *testing.T) {
	env := newRecognitionEnv(t)

	rec := env.do(http.MethodGet, "/settings?team_id="+rrTeam, rrMember, nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	body := decodeJSON(t, rec)
	require.Equal(t, rrTeam, body["team_id"])
	require.Nil(t, body["recognition_channel"])
	require.Equal(t, "Asia/Seoul", body["timezone"])
	require.Equal(t, "", body["updated_by"])
	require.EqualValues(t, 0, body["updated_at"])
	require.Equal(t, false, body["can_manage"])

	require.Equal(t, true, decodeJSON(t, env.do(http.MethodGet, "/settings?team_id="+rrTeam, rrAdmin, nil))["can_manage"])
}

func TestGetSettingsReportsChannelValidity(t *testing.T) {
	cases := []struct {
		channel string
		valid   bool
		reason  string
		named   bool
	}{
		{chPublic, true, "", true},
		{chMissing, false, "not_found", false},
		{chOther, false, "other_team", true},
		{chPrivate, false, "not_public", true},
		{chArchived, false, "archived", true},
	}
	for _, c := range cases {
		env := newRecognitionEnv(t)
		env.saveChannel(c.channel)

		body := decodeJSON(t, env.do(http.MethodGet, "/settings?team_id="+rrTeam, rrAdmin, nil))
		ch, ok := body["recognition_channel"].(map[string]any)
		require.True(t, ok, c.channel)
		require.Equal(t, c.channel, ch["id"])
		require.Equal(t, c.valid, ch["valid"], c.channel)
		require.Equal(t, c.reason, ch["invalid_reason"], c.channel)
		if c.named {
			require.NotEmpty(t, ch["display_name"], c.channel)
			require.NotEmpty(t, ch["name"], c.channel)
		} else {
			require.Equal(t, "", ch["display_name"])
			require.Equal(t, "", ch["name"])
		}
	}
}

func TestPutSettingsSavesBothFields(t *testing.T) {
	env := newRecognitionEnv(t)

	rec := env.do(http.MethodPut, "/settings?team_id="+rrTeam, rrAdmin, map[string]any{"recognition_channel_id": chPublic, "timezone": "Europe/Berlin"})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	body := decodeJSON(t, rec)
	require.Equal(t, chPublic, body["recognition_channel"].(map[string]any)["id"])
	require.Equal(t, "Europe/Berlin", body["timezone"])
	require.Equal(t, rrAdmin, body["updated_by"])
	require.NotZero(t, body["updated_at"])

	saved := env.mem.settings[rrTeam]
	require.Equal(t, chPublic, *saved.RecognitionChannelID)
	require.Equal(t, "Europe/Berlin", saved.Timezone)

	for _, empty := range []any{nil, ""} {
		rec = env.do(http.MethodPut, "/settings?team_id="+rrTeam, rrAdmin, map[string]any{"recognition_channel_id": empty, "timezone": "UTC"})
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		require.Nil(t, decodeJSON(t, rec)["recognition_channel"])
		require.Nil(t, env.mem.settings[rrTeam].RecognitionChannelID)
	}
}

func TestPutSettingsRejectsUnusableChannels(t *testing.T) {
	for _, ch := range []string{chMissing, chOther, chPrivate, chArchived} {
		env := newRecognitionEnv(t)
		rec := env.do(http.MethodPut, "/settings?team_id="+rrTeam, rrAdmin, map[string]any{"recognition_channel_id": ch, "timezone": "UTC"})
		require.Equal(t, http.StatusBadRequest, rec.Code, ch)
		body := decodeJSON(t, rec)
		require.Equal(t, "rr.settings.channel_invalid", body["id"], ch)
		require.Equal(t, "recognition_channel_id", body["field"])
		require.NotEmpty(t, body["message"])
		_, saved := env.mem.settings[rrTeam]
		require.False(t, saved, ch)
	}
}

func TestPutSettingsKeepsUnchangedInvalidChannel(t *testing.T) {
	env := newRecognitionEnv(t)
	env.saveChannel(chArchived)

	rec := env.do(http.MethodPut, "/settings?team_id="+rrTeam, rrAdmin, map[string]any{"recognition_channel_id": chArchived, "timezone": "UTC"})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Equal(t, "UTC", env.mem.settings[rrTeam].Timezone)
	require.Equal(t, false, decodeJSON(t, rec)["recognition_channel"].(map[string]any)["valid"])

	// Moving to another channel is checked again.
	rec = env.do(http.MethodPut, "/settings?team_id="+rrTeam, rrAdmin, map[string]any{"recognition_channel_id": chPrivate, "timezone": "UTC"})
	require.Equal(t, http.StatusBadRequest, rec.Code)
	rec = env.do(http.MethodPut, "/settings?team_id="+rrTeam, rrAdmin, map[string]any{"recognition_channel_id": chPublic2, "timezone": "UTC"})
	require.Equal(t, http.StatusOK, rec.Code)
}

func TestPutSettingsRejectsBadTimezones(t *testing.T) {
	for _, tz := range []string{"", "Local", "Mars/Olympus", "../etc/passwd"} {
		env := newRecognitionEnv(t)
		rec := env.do(http.MethodPut, "/settings?team_id="+rrTeam, rrAdmin, map[string]any{"recognition_channel_id": nil, "timezone": tz})
		require.Equal(t, http.StatusBadRequest, rec.Code, tz)
		body := decodeJSON(t, rec)
		require.Equal(t, "rr.settings.timezone_invalid", body["id"], tz)
		require.Equal(t, "timezone", body["field"])
	}
}

func TestSettingsRequestValidation(t *testing.T) {
	env := newRecognitionEnv(t)

	rec := env.do(http.MethodGet, "/settings", rrAdmin, nil)
	require.Equal(t, http.StatusBadRequest, rec.Code)
	require.Equal(t, "rr.request.invalid", decodeJSON(t, rec)["id"])

	req := httptest.NewRequest(http.MethodPut, "/api/v1/settings?team_id="+rrTeam, bytes.NewReader([]byte("{")))
	req.Header.Set("Mattermost-User-ID", rrAdmin)
	rec = httptest.NewRecorder()
	env.p.router.ServeHTTP(rec, req)
	require.Equal(t, http.StatusBadRequest, rec.Code)
	require.Equal(t, "rr.request.invalid", decodeJSON(t, rec)["id"])
}
