package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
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
	values   []*sqlstore.CompanyValue
	org      memOrg
	// analytics are the members and counts of 026.
	analytics memAnalytics
	// culture are the stats of 028.
	culture  memCulture
	managers map[string][]string
	// rewardManagers are the reward managers of 018, keyed by team.
	rewardManagers map[string][]string
	// settlementManagers are the settlement managers of 020, keyed by team.
	settlementManagers map[string][]string
	settlement         memSettlement
	rewards            memRewards
	redemptions        memRedemptions
	// awards are the award programs of 023.
	awards memAwards
	// feedback is the peer feedback of 025.
	feedback memFeedback
}

func (m *memRecognitionStore) teamValues(teamID string, includeInactive bool) []*sqlstore.CompanyValue {
	out := []*sqlstore.CompanyValue{}
	for _, v := range m.values {
		if v.TeamID == teamID && (includeInactive || v.Active) {
			c := *v
			out = append(out, &c)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].SortOrder < out[j].SortOrder })
	return out
}

func (m *memRecognitionStore) named(teamID, name, exceptID string) *sqlstore.CompanyValue {
	for _, v := range m.values {
		if v.TeamID == teamID && v.ID != exceptID && strings.EqualFold(strings.TrimSpace(v.Name), strings.TrimSpace(name)) {
			c := *v
			return &c
		}
	}
	return nil
}

func (m *memRecognitionStore) ListCompanyValues(teamID string, includeInactive bool) ([]*sqlstore.CompanyValue, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.teamValues(teamID, includeInactive), nil
}

func (m *memRecognitionStore) GetCompanyValue(id string) (*sqlstore.CompanyValue, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, v := range m.values {
		if v.ID == id {
			c := *v
			return &c, nil
		}
	}
	return nil, sqlstore.ErrValueNotFound
}

func (m *memRecognitionStore) AddCompanyValue(v *sqlstore.CompanyValue) (*sqlstore.CompanyValue, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if existing := m.named(v.TeamID, v.Name, ""); existing != nil {
		return nil, &sqlstore.ValueNameTakenError{Existing: existing}
	}
	all := m.teamValues(v.TeamID, true)
	if len(all) >= sqlstore.MaxTotalCompanyValues {
		return nil, sqlstore.ErrTotalValueLimit
	}
	if len(m.teamValues(v.TeamID, false)) >= sqlstore.MaxActiveCompanyValues {
		return nil, sqlstore.ErrActiveValueLimit
	}
	added := *v
	added.ID = model.NewId()
	added.Name = strings.TrimSpace(v.Name)
	added.Active = true
	added.SortOrder = len(all)
	added.UpdatedBy, added.UpdatedAt = added.CreatedBy, added.CreatedAt
	m.values = append(m.values, &added)
	c := added
	return &c, nil
}

func (m *memRecognitionStore) UpdateCompanyValue(teamID, id string, patch sqlstore.CompanyValuePatch, by string, at int64) (*sqlstore.CompanyValue, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, v := range m.values {
		if v.ID != id || v.TeamID != teamID {
			continue
		}
		if patch.Name != nil {
			if existing := m.named(teamID, *patch.Name, id); existing != nil {
				return nil, &sqlstore.ValueNameTakenError{Existing: existing}
			}
			v.Name = strings.TrimSpace(*patch.Name)
		}
		if patch.Description != nil {
			v.Description = *patch.Description
		}
		if patch.Emoji != nil {
			v.Emoji = *patch.Emoji
		}
		if patch.Active != nil {
			if *patch.Active && !v.Active && len(m.teamValues(teamID, false)) >= sqlstore.MaxActiveCompanyValues {
				return nil, sqlstore.ErrActiveValueLimit
			}
			v.Active = *patch.Active
		}
		v.UpdatedBy, v.UpdatedAt = by, at
		c := *v
		return &c, nil
	}
	return nil, sqlstore.ErrValueNotFound
}

func (m *memRecognitionStore) ReorderCompanyValues(teamID string, ids []string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	byID := map[string]*sqlstore.CompanyValue{}
	for _, v := range m.values {
		if v.TeamID == teamID {
			byID[v.ID] = v
		}
	}
	if len(byID) != len(ids) {
		return sqlstore.ErrValueOrderMismatch
	}
	seen := map[string]bool{}
	for _, id := range ids {
		if byID[id] == nil || seen[id] {
			return sqlstore.ErrValueOrderMismatch
		}
		seen[id] = true
	}
	for i, id := range ids {
		byID[id].SortOrder = i
	}
	return nil
}

func (m *memRecognitionStore) GetTeamRecognitionSettings(teamID string) (*sqlstore.TeamRecognitionSettings, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	// Like the SQL store, reads always fill the weekly and point settings.
	weekly := sqlstore.DefaultWeeklySettings()
	points := sqlstore.DefaultPointSettings()
	if s, ok := m.settings[teamID]; ok {
		if s.Weekly != nil {
			weekly = *s.Weekly
		}
		if s.Points != nil {
			points = *s.Points
		}
		s.Weekly = &weekly
		s.Points = &points
		return &s, nil
	}
	return &sqlstore.TeamRecognitionSettings{TeamID: teamID, Timezone: sqlstore.DefaultRecognitionTimezone, Weekly: &weekly, Points: &points}, nil
}

func (m *memRecognitionStore) SaveTeamRecognitionSettings(s *sqlstore.TeamRecognitionSettings) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	saved := *s
	// Like the SQL store, a save without weekly settings keeps the saved ones.
	if saved.Weekly == nil {
		saved.Weekly = m.settings[s.TeamID].Weekly
	} else {
		weekly := *saved.Weekly
		saved.Weekly = &weekly
	}
	// The same goes for point settings.
	if saved.Points == nil {
		saved.Points = m.settings[s.TeamID].Points
	} else {
		points := *saved.Points
		saved.Points = &points
	}
	m.settings[s.TeamID] = saved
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
	// dms are the bot's direct messages, when a test records them.
	dms *[]*model.Post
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

func (e *recognitionEnv) addValue(name string) map[string]any {
	e.t.Helper()
	rec := e.do(http.MethodPost, "/values", rrAdmin, map[string]any{"team_id": rrTeam, "name": name, "description": "", "emoji": ""})
	require.Equal(e.t, http.StatusCreated, rec.Code, rec.Body.String())
	return decodeJSON(e.t, rec)
}

func requireRecognitionError(t *testing.T, rec *httptest.ResponseRecorder, status int, id, field string) map[string]any {
	t.Helper()
	require.Equal(t, status, rec.Code, rec.Body.String())
	body := decodeJSON(t, rec)
	require.Equal(t, id, body["id"])
	require.NotEmpty(t, body["message"])
	if field == "" {
		require.NotContains(t, body, "field")
	} else {
		require.Equal(t, field, body["field"])
	}
	return body
}

func TestAddValue(t *testing.T) {
	env := newRecognitionEnv(t)

	rec := env.do(http.MethodPost, "/values", rrAdmin, map[string]any{"team_id": rrTeam, "name": " 주도성 ", "description": "먼저 움직인다", "emoji": "rocket"})
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	v := decodeJSON(t, rec)
	require.Len(t, v["id"], 26)
	require.Equal(t, rrTeam, v["team_id"])
	require.Equal(t, "주도성", v["name"])
	require.Equal(t, "먼저 움직인다", v["description"])
	require.Equal(t, "rocket", v["emoji"])
	require.EqualValues(t, 0, v["sort_order"])
	require.Equal(t, true, v["active"])
	require.Equal(t, rrAdmin, v["created_by"])
	require.Equal(t, rrAdmin, v["updated_by"])
	require.NotZero(t, v["created_at"])
}

func TestAddValueValidatesFields(t *testing.T) {
	env := newRecognitionEnv(t)
	long := strings.Repeat("가", 31)
	cases := []struct {
		body  map[string]any
		id    string
		field string
	}{
		{map[string]any{"name": "   "}, "rr.values.name_length", "name"},
		{map[string]any{"name": long}, "rr.values.name_length", "name"},
		{map[string]any{"name": "좋아", "description": strings.Repeat("나", 201)}, "rr.values.description_length", "description"},
		{map[string]any{"name": "좋아", "emoji": "Rocket!"}, "rr.values.emoji_format", "emoji"},
		{map[string]any{"name": "좋아", "emoji": ":rocket:"}, "rr.values.emoji_format", "emoji"},
	}
	for _, c := range cases {
		c.body["team_id"] = rrTeam
		requireRecognitionError(t, env.do(http.MethodPost, "/values", rrAdmin, c.body), http.StatusBadRequest, c.id, c.field)
	}

	// Limits count characters, not bytes.
	rec := env.do(http.MethodPost, "/values", rrAdmin, map[string]any{"team_id": rrTeam, "name": strings.Repeat("가", 30), "description": strings.Repeat("나", 200), "emoji": "+1"})
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	require.Empty(t, env.mem.teamValues(rrOtherTeamID, true))
}

func TestAddValueReportsTheTakenName(t *testing.T) {
	env := newRecognitionEnv(t)
	existing := env.addValue("Ownership")
	rec := env.do(http.MethodPatch, "/values/"+existing["id"].(string), rrAdmin, map[string]any{"active": false})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

	body := requireRecognitionError(t, env.do(http.MethodPost, "/values", rrAdmin, map[string]any{"team_id": rrTeam, "name": " ownership"}), http.StatusConflict, "rr.values.name_taken", "name")
	require.Equal(t, map[string]any{"id": existing["id"], "name": "Ownership", "active": false}, body["existing_value"])
}

func TestValueLimits(t *testing.T) {
	env := newRecognitionEnv(t)
	for i := 0; i < sqlstore.MaxActiveCompanyValues; i++ {
		env.addValue(fmt.Sprintf("value %d", i))
	}
	body := requireRecognitionError(t, env.do(http.MethodPost, "/values", rrAdmin, map[string]any{"team_id": rrTeam, "name": "more"}), http.StatusConflict, "rr.values.active_limit", "")
	require.NotContains(t, body, "existing_value")

	first := env.mem.teamValues(rrTeam, true)[0].ID
	require.Equal(t, http.StatusOK, env.do(http.MethodPatch, "/values/"+first, rrAdmin, map[string]any{"active": false}).Code)
	env.addValue("more")
	requireRecognitionError(t, env.do(http.MethodPatch, "/values/"+first, rrAdmin, map[string]any{"active": true}), http.StatusConflict, "rr.values.active_limit", "")

	env2 := newRecognitionEnv(t)
	for i := 0; i < sqlstore.MaxTotalCompanyValues; i++ {
		v := env2.addValue(fmt.Sprintf("value %d", i))
		require.Equal(t, http.StatusOK, env2.do(http.MethodPatch, "/values/"+v["id"].(string), rrAdmin, map[string]any{"active": false}).Code)
	}
	requireRecognitionError(t, env2.do(http.MethodPost, "/values", rrAdmin, map[string]any{"team_id": rrTeam, "name": "more"}), http.StatusConflict, "rr.values.total_limit", "")
}

func TestListValues(t *testing.T) {
	env := newRecognitionEnv(t)
	a := env.addValue("a")
	env.addValue("b")
	require.Equal(t, http.StatusOK, env.do(http.MethodPatch, "/values/"+a["id"].(string), rrAdmin, map[string]any{"active": false}).Code)

	all := decodeJSON(t, env.do(http.MethodGet, "/values?team_id="+rrTeam+"&include_inactive=true", rrAdmin, nil))
	require.Len(t, all["values"], 2)
	require.EqualValues(t, 1, all["active_count"])
	require.EqualValues(t, 2, all["total_count"])
	require.EqualValues(t, 20, all["active_limit"])
	require.EqualValues(t, 100, all["total_limit"])

	active := decodeJSON(t, env.do(http.MethodGet, "/values?team_id="+rrTeam, rrAdmin, nil))
	require.Len(t, active["values"], 1)
	require.Equal(t, "b", active["values"].([]any)[0].(map[string]any)["name"])

	empty := decodeJSON(t, env.do(http.MethodGet, "/values?team_id="+rrOtherTeamID+"&include_inactive=true", rrSysadmin, nil))
	require.Equal(t, []any{}, empty["values"])
}

func TestUpdateValue(t *testing.T) {
	env := newRecognitionEnv(t)
	v := env.addValue("주도성")
	env.addValue("도전")
	path := "/values/" + v["id"].(string)

	rec := env.do(http.MethodPatch, path, rrAdmin, map[string]any{"name": "오너십", "description": "끝까지", "emoji": "muscle"})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	got := decodeJSON(t, rec)
	require.Equal(t, "오너십", got["name"])
	require.Equal(t, "끝까지", got["description"])
	require.Equal(t, "muscle", got["emoji"])
	require.Equal(t, true, got["active"])

	// Fields left out stay as they are.
	got = decodeJSON(t, env.do(http.MethodPatch, path, rrAdmin, map[string]any{"description": ""}))
	require.Equal(t, "오너십", got["name"])
	require.Equal(t, "", got["description"])

	requireRecognitionError(t, env.do(http.MethodPatch, path, rrAdmin, map[string]any{"name": ""}), http.StatusBadRequest, "rr.values.name_length", "name")
	requireRecognitionError(t, env.do(http.MethodPatch, path, rrAdmin, map[string]any{"emoji": "no spaces"}), http.StatusBadRequest, "rr.values.emoji_format", "emoji")
	requireRecognitionError(t, env.do(http.MethodPatch, path, rrAdmin, map[string]any{"name": "도전"}), http.StatusConflict, "rr.values.name_taken", "name")
	requireRecognitionError(t, env.do(http.MethodPatch, "/values/"+model.NewId(), rrAdmin, map[string]any{"name": "x"}), http.StatusNotFound, "rr.values.not_found", "")
}

func TestUpdateValueOfAnotherTeam(t *testing.T) {
	env := newRecognitionEnv(t)
	other := &sqlstore.CompanyValue{ID: model.NewId(), TeamID: rrOtherTeamID, Name: "남의 가치", Active: true}
	env.mem.values = append(env.mem.values, other)

	// A team admin of rrTeam cannot touch it; the value is judged by its own team.
	requireRecognitionError(t, env.do(http.MethodPatch, "/values/"+other.ID, rrAdmin, map[string]any{"name": "x"}), http.StatusNotFound, "rr.values.not_found", "")
	require.Equal(t, "남의 가치", other.Name)
}

func TestReorderValues(t *testing.T) {
	env := newRecognitionEnv(t)
	a := env.addValue("a")["id"].(string)
	b := env.addValue("b")["id"].(string)
	c := env.addValue("c")["id"].(string)

	rec := env.do(http.MethodPut, "/values/order?team_id="+rrTeam, rrAdmin, map[string]any{"ids": []string{c, a, b}})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	body := decodeJSON(t, rec)
	names := []string{}
	for _, v := range body["values"].([]any) {
		names = append(names, v.(map[string]any)["name"].(string))
	}
	require.Equal(t, []string{"c", "a", "b"}, names)
	require.EqualValues(t, 3, body["total_count"])

	requireRecognitionError(t, env.do(http.MethodPut, "/values/order?team_id="+rrTeam, rrAdmin, map[string]any{"ids": []string{c, a}}), http.StatusConflict, "rr.values.order_mismatch", "")
	requireRecognitionError(t, env.do(http.MethodPut, "/values/order?team_id="+rrTeam, rrAdmin, map[string]any{}), http.StatusConflict, "rr.values.order_mismatch", "")
}

func TestValuesRequestValidation(t *testing.T) {
	env := newRecognitionEnv(t)
	requireRecognitionError(t, env.do(http.MethodGet, "/values", rrAdmin, nil), http.StatusBadRequest, "rr.request.invalid", "")
	requireRecognitionError(t, env.do(http.MethodPost, "/values", rrAdmin, map[string]any{"name": "x"}), http.StatusBadRequest, "rr.request.invalid", "")
	requireRecognitionError(t, env.do(http.MethodPut, "/values/order", rrAdmin, map[string]any{"ids": []string{}}), http.StatusBadRequest, "rr.request.invalid", "")
}

// TestRecognitionPermissionMatrix tries every endpoint as each kind of user
// (contracts/api.md, 공통 and each endpoint's permission).
func TestRecognitionPermissionMatrix(t *testing.T) {
	type call struct {
		name   string
		method string
		path   string
		body   func(valueID string) any
	}
	calls := []call{
		{"read settings", http.MethodGet, "/settings?team_id=" + rrTeam, nil},
		{"save settings", http.MethodPut, "/settings?team_id=" + rrTeam, func(string) any { return map[string]any{"recognition_channel_id": nil, "timezone": "UTC"} }},
		{"read values", http.MethodGet, "/values?team_id=" + rrTeam, nil},
		{"read all values", http.MethodGet, "/values?team_id=" + rrTeam + "&include_inactive=true", nil},
		{"add value", http.MethodPost, "/values", func(string) any { return map[string]any{"team_id": rrTeam, "name": "새 가치"} }},
		{"change value", http.MethodPatch, "/values/{id}", func(string) any { return map[string]any{"description": "바꿈"} }},
		{"reorder values", http.MethodPut, "/values/order?team_id=" + rrTeam, nil},
	}
	allowed := []int{http.StatusOK, http.StatusOK, http.StatusOK, http.StatusOK, http.StatusCreated, http.StatusOK, http.StatusOK}
	memberOnly := []int{http.StatusOK, http.StatusForbidden, http.StatusOK, http.StatusForbidden, http.StatusForbidden, http.StatusForbidden, http.StatusForbidden}
	// Someone outside the team is not told that its values exist.
	outside := []int{http.StatusForbidden, http.StatusForbidden, http.StatusForbidden, http.StatusForbidden, http.StatusForbidden, http.StatusNotFound, http.StatusForbidden}

	users := []struct {
		name string
		id   string
		want []int
	}{
		{"team admin", rrAdmin, allowed},
		{"system admin outside the team", rrSysadmin, allowed},
		{"member", rrMember, memberOnly},
		{"user of another team", rrOutsider, outside},
		{"member who left", rrLeftMember, outside},
	}

	for _, u := range users {
		for i, c := range calls {
			env := newRecognitionEnv(t)
			v := env.addValue("주도성")
			inactive := env.addValue("도전")
			require.Equal(t, http.StatusOK, env.do(http.MethodPatch, "/values/"+inactive["id"].(string), rrAdmin, map[string]any{"active": false}).Code)
			id := v["id"].(string)

			path := strings.Replace(c.path, "{id}", id, 1)
			var body any
			if c.body != nil {
				body = c.body(id)
			}
			if c.name == "reorder values" {
				body = map[string]any{"ids": []string{inactive["id"].(string), id}}
			}
			rec := env.do(c.method, path, u.id, body)
			require.Equal(t, u.want[i], rec.Code, "%s: %s: %s", u.name, c.name, rec.Body.String())

			if rec.Code == http.StatusForbidden {
				require.Equal(t, "rr.forbidden", decodeJSON(t, rec)["id"])
			}
			if c.name == "read values" && rec.Code == http.StatusOK {
				list := decodeJSON(t, rec)
				require.Len(t, list["values"], 1, u.name)
				require.EqualValues(t, 1, list["active_count"], u.name)
				require.EqualValues(t, 1, list["total_count"], "%s: without inactive values the total is the active count", u.name)
			}
		}
	}
}

func TestGetSettingsHidesUnusableChannelNamesFromMembers(t *testing.T) {
	for _, ch := range []string{chPrivate, chOther} {
		env := newRecognitionEnv(t)
		env.saveChannel(ch)

		member := decodeJSON(t, env.do(http.MethodGet, "/settings?team_id="+rrTeam, rrMember, nil))["recognition_channel"].(map[string]any)
		require.Equal(t, "", member["display_name"], ch)
		require.Equal(t, "", member["name"], ch)
		require.Equal(t, false, member["valid"])

		admin := decodeJSON(t, env.do(http.MethodGet, "/settings?team_id="+rrTeam, rrAdmin, nil))["recognition_channel"].(map[string]any)
		require.NotEmpty(t, admin["display_name"], ch)
	}
}

// settingsOrg has two active duties, an active position and the saved leader duty "lead" plus one
// that is no longer active.
func settingsOrg() memOrg {
	return memOrg{
		available: true,
		positions: []sqlstore.OrgPosition{
			{ID: "part", Name: "파트장", Kind: sqlstore.OrgKindDuty},
			{ID: "lead", Name: "팀장", Kind: sqlstore.OrgKindDuty},
			{ID: "senior", Name: "부장", Rank: 1, Kind: sqlstore.OrgKindPosition},
		},
		leaderDuties: map[string][]string{rrTeam: {"gone", "lead"}},
	}
}

func TestGetSettingsListsLeaderDuties(t *testing.T) {
	env := newRecognitionEnv(t)
	env.mem.org = settingsOrg()

	for _, user := range []string{rrAdmin, rrMember} {
		body := decodeJSON(t, env.do(http.MethodGet, "/settings?team_id="+rrTeam, user, nil))
		require.Equal(t, []any{"lead"}, body["leader_duty_ids"], "only active duties")
		require.Equal(t, map[string]any{
			"available": true,
			"duties": []any{
				map[string]any{"id": "part", "name": "파트장"},
				map[string]any{"id": "lead", "name": "팀장"},
			},
		}, body["org"], "the team's active duties, not positions; members see them too")
	}

	env.mem.org = memOrg{}
	body := decodeJSON(t, env.do(http.MethodGet, "/settings?team_id="+rrTeam, rrAdmin, nil))
	require.Equal(t, []any{}, body["leader_duty_ids"])
	require.Equal(t, map[string]any{"available": false, "duties": []any{}}, body["org"])
}

func TestPutSettingsSavesLeaderDuties(t *testing.T) {
	env := newRecognitionEnv(t)
	env.mem.org = settingsOrg()
	put := func(body map[string]any) *httptest.ResponseRecorder {
		body["timezone"] = "UTC"
		return env.do(http.MethodPut, "/settings?team_id="+rrTeam, rrAdmin, body)
	}

	rec := put(map[string]any{"leader_duty_ids": []any{"part", "lead", "part"}})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Equal(t, []any{"lead", "part"}, decodeJSON(t, rec)["leader_duty_ids"], "a duplicate counts once")
	require.Equal(t, []string{"lead", "part"}, env.mem.org.leaderDuties[rrTeam])

	rec = put(map[string]any{})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Equal(t, []string{"lead", "part"}, env.mem.org.leaderDuties[rrTeam], "a missing field keeps them")
	rec = put(map[string]any{"leader_duty_ids": nil})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Equal(t, []string{"lead", "part"}, env.mem.org.leaderDuties[rrTeam], "null keeps them")

	rec = put(map[string]any{"leader_duty_ids": []any{}})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Empty(t, env.mem.org.leaderDuties[rrTeam], "an empty list clears them")
	require.Equal(t, []any{}, decodeJSON(t, rec)["leader_duty_ids"])
}

func TestPutSettingsRejectsUnusableLeaderDuties(t *testing.T) {
	for name, ids := range map[string][]any{
		"inactive or another team's": {"lead", "gone"},
		"a position, not a duty":     {"senior"},
	} {
		env := newRecognitionEnv(t)
		env.mem.org = settingsOrg()
		rec := env.do(http.MethodPut, "/settings?team_id="+rrTeam, rrAdmin, map[string]any{"timezone": "UTC", "leader_duty_ids": ids})
		requireRecognitionError(t, rec, http.StatusBadRequest, "rr.leader_duty.invalid", "leader_duty_ids")
		require.Equal(t, []string{"gone", "lead"}, env.mem.org.leaderDuties[rrTeam], name)
	}

	env := newRecognitionEnv(t)
	rec := env.do(http.MethodPut, "/settings?team_id="+rrTeam, rrAdmin, map[string]any{"timezone": "UTC", "leader_duty_ids": []any{"lead"}})
	body := requireRecognitionError(t, rec, http.StatusBadRequest, "rr.leader_duty.invalid", "leader_duty_ids")
	require.Equal(t, "고를 수 없는 직책이 있어요. 목록을 새로 고친 뒤 다시 고르세요.", body["message"])
	rec = env.do(http.MethodPut, "/settings?team_id="+rrTeam, rrAdmin, map[string]any{"timezone": "UTC", "leader_duty_ids": []any{}})
	require.Equal(t, http.StatusOK, rec.Code, "no org data takes only an empty list")

	rec = env.do(http.MethodPut, "/settings?team_id="+rrTeam, rrMember, map[string]any{"timezone": "UTC", "leader_duty_ids": []any{}})
	requireRecognitionError(t, rec, http.StatusForbidden, "rr.forbidden", "")
}

// HR managers (specs/016-celebrations/contracts/api.md §1).
const (
	rrHR1   = "hroneaaaaaaaaaaaaaaaaaaaaa"
	rrHR2   = "hrtwoaaaaaaaaaaaaaaaaaaaaa"
	rrGuest = "guestaaaaaaaaaaaaaaaaaaaaa"
	rrBotID = "botaaaaaaaaaaaaaaaaaaaaaaa"
)

// addCelebrationPeople adds two members who can be HR managers, a guest and a bot of the team.
func (e *recognitionEnv) addCelebrationPeople() {
	e.addUser(rrHR1, "hrone", "ko", model.SystemUserRoleId)
	e.addUser(rrHR2, "hrtwo", "ko", model.SystemUserRoleId)
	e.addUser(rrGuest, "guest", "ko", model.SystemGuestRoleId)
	bot := e.addUser(rrBotID, "helperbot", "ko", model.SystemUserRoleId)
	bot.IsBot = true
	notFound := model.NewAppError("GetTeamMember", "app.team.get_member.missing.app_error", nil, "", http.StatusNotFound)
	for _, u := range []string{rrHR1, rrHR2, rrGuest, rrBotID} {
		e.api.On("GetTeamMember", rrTeam, u).Return(&model.TeamMember{TeamId: rrTeam, UserId: u}, nil).Maybe()
		e.api.On("GetTeamMember", rrOtherTeamID, u).Return(nil, notFound).Maybe()
		e.api.On("HasPermissionToTeam", u, rrTeam, model.PermissionManageTeam).Return(false).Maybe()
	}
}

func (e *recognitionEnv) putManagers(userID string, ids any) *httptest.ResponseRecorder {
	return e.do(http.MethodPut, "/settings?team_id="+rrTeam, userID, map[string]any{"timezone": "UTC", "celebration_manager_ids": ids})
}

func TestSettingsListCelebrationManagers(t *testing.T) {
	env := newRecognitionEnv(t)
	env.addCelebrationPeople()

	body := decodeJSON(t, env.do(http.MethodGet, "/settings?team_id="+rrTeam, rrMember, nil))
	require.Equal(t, []any{}, body["celebration_managers"])
	require.Equal(t, false, body["can_manage_celebrations"])
	require.Equal(t, true, decodeJSON(t, env.do(http.MethodGet, "/settings?team_id="+rrTeam, rrAdmin, nil))["can_manage_celebrations"],
		"a team admin manages celebrations")

	rec := env.putManagers(rrAdmin, []any{rrHR2, rrHR1})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	want := []any{
		map[string]any{"user_id": rrHR1, "active": true},
		map[string]any{"user_id": rrHR2, "active": true},
	}
	require.Equal(t, want, decodeJSON(t, rec)["celebration_managers"])

	body = decodeJSON(t, env.do(http.MethodGet, "/settings?team_id="+rrTeam, rrMember, nil))
	require.Equal(t, want, body["celebration_managers"], "members can read who the managers are")
	require.Equal(t, false, body["can_manage_celebrations"])
	body = decodeJSON(t, env.do(http.MethodGet, "/settings?team_id="+rrTeam, rrHR1, nil))
	require.Equal(t, true, body["can_manage_celebrations"])
	require.Equal(t, false, body["can_manage"], "a manager is not a team admin")
}

func TestPutSettingsKeepsOrClearsCelebrationManagers(t *testing.T) {
	env := newRecognitionEnv(t)
	env.addCelebrationPeople()
	require.Equal(t, http.StatusOK, env.putManagers(rrAdmin, []any{rrHR1}).Code)

	rec := env.do(http.MethodPut, "/settings?team_id="+rrTeam, rrAdmin, map[string]any{"timezone": "UTC"})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Equal(t, []string{rrHR1}, env.mem.managers[rrTeam], "a missing field keeps them")
	require.Equal(t, http.StatusOK, env.putManagers(rrAdmin, nil).Code)
	require.Equal(t, []string{rrHR1}, env.mem.managers[rrTeam], "null keeps them")

	rec = env.putManagers(rrAdmin, []any{})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Empty(t, env.mem.managers[rrTeam], "an empty list clears them")
	require.Equal(t, []any{}, decodeJSON(t, rec)["celebration_managers"])
}

// A named HR manager who left stays on the list until an admin takes them off (research R6),
// so the settings tab can still save other settings with the list as it is.
func TestPutSettingsKeepsANamedManagerWhoLeft(t *testing.T) {
	env := newRecognitionEnv(t)
	env.addCelebrationPeople()
	env.mem.managers = map[string][]string{rrTeam: {rrHR1, rrLeftMember}}

	rec := env.do(http.MethodPut, "/settings?team_id="+rrTeam, rrAdmin, map[string]any{
		"timezone":                "UTC",
		"celebration_manager_ids": []any{rrHR1, rrLeftMember},
	})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.ElementsMatch(t, []string{rrHR1, rrLeftMember}, env.mem.managers[rrTeam])

	rec = env.putManagers(rrAdmin, []any{rrLeftMember})
	require.Equal(t, http.StatusOK, rec.Code, "taking someone else off keeps the one who left: %s", rec.Body.String())
	require.Equal(t, []string{rrLeftMember}, env.mem.managers[rrTeam])

	rec = env.putManagers(rrAdmin, []any{})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	requireRecognitionError(t, env.putManagers(rrAdmin, []any{rrLeftMember}), http.StatusBadRequest, "rr.request.invalid", "celebration_manager_ids")
	require.Empty(t, env.mem.managers[rrTeam], "once taken off, a person who left cannot be named again")
}

func TestPutSettingsRejectsUnusableCelebrationManagers(t *testing.T) {
	tooMany := []any{}
	for i := 0; i < 21; i++ {
		tooMany = append(tooMany, rrHR1)
	}
	for name, ids := range map[string][]any{
		"21 people":                       tooMany,
		"a duplicate":                     {rrHR1, rrHR1},
		"a guest":                         {rrHR1, rrGuest},
		"a bot":                           {rrBotID},
		"not in the team":                 {rrOutsider},
		"left the team":                   {rrLeftMember},
		"no such person":                  {"nobodyaaaaaaaaaaaaaaaaaaaa"},
		"an empty id":                     {""},
		"a system admin outside the team": {rrMember, rrSysadmin},
	} {
		env := newRecognitionEnv(t)
		env.addCelebrationPeople()
		env.api.On("GetUser", "nobodyaaaaaaaaaaaaaaaaaaaa").Return(nil, model.NewAppError("GetUser", "app.user.missing_account.const", nil, "", http.StatusNotFound)).Maybe()
		env.api.On("GetTeamMember", rrTeam, "nobodyaaaaaaaaaaaaaaaaaaaa").Return(nil, model.NewAppError("GetTeamMember", "missing", nil, "", http.StatusNotFound)).Maybe()
		env.mem.managers = map[string][]string{rrTeam: {rrHR2}}
		rec := env.putManagers(rrAdmin, ids)
		requireRecognitionError(t, rec, http.StatusBadRequest, "rr.request.invalid", "celebration_manager_ids")
		require.Equal(t, []string{rrHR2}, env.mem.managers[rrTeam], name)
	}

	env := newRecognitionEnv(t)
	env.addCelebrationPeople()
	twenty := []any{}
	for i := 0; i < 20; i++ {
		id := fmt.Sprintf("hr%024d", i)
		env.addUser(id, fmt.Sprintf("hr%d", i), "ko", model.SystemUserRoleId)
		env.api.On("GetTeamMember", rrTeam, id).Return(&model.TeamMember{TeamId: rrTeam, UserId: id}, nil).Maybe()
		twenty = append(twenty, id)
	}
	rec := env.putManagers(rrAdmin, twenty)
	require.Equal(t, http.StatusOK, rec.Code, "20 people is the limit: %s", rec.Body.String())

	requireRecognitionError(t, env.putManagers(rrMember, []any{rrHR1}), http.StatusForbidden, "rr.forbidden", "")
	requireRecognitionError(t, env.putManagers(rrHR1, []any{rrHR1}), http.StatusForbidden, "rr.forbidden", "")
}

func TestCelebrationManagerWhoLeftHasNoAccess(t *testing.T) {
	env := newRecognitionEnv(t)
	env.addCelebrationPeople()
	// A guest here was named before becoming a guest.
	env.mem.managers = map[string][]string{rrTeam: {rrGuest, rrHR1, rrLeftMember, rrOutsider}}

	body := decodeJSON(t, env.do(http.MethodGet, "/settings?team_id="+rrTeam, rrAdmin, nil))
	require.Equal(t, []any{
		map[string]any{"user_id": rrGuest, "active": false},
		map[string]any{"user_id": rrHR1, "active": true},
		map[string]any{"user_id": rrLeftMember, "active": false},
		map[string]any{"user_id": rrOutsider, "active": false},
	}, body["celebration_managers"], "still listed, so the admin can remove them")

	for _, c := range []struct {
		user   string
		manage bool
	}{{rrAdmin, true}, {rrSysadmin, true}, {rrHR1, true}, {rrHR2, false}, {rrGuest, false}, {rrMember, false}, {rrLeftMember, false}, {rrOutsider, false}} {
		access, err := env.p.celebrationAccessFor(c.user, rrTeam)
		require.NoError(t, err)
		require.Equal(t, c.manage, access.manage, c.user)
	}
	requireRecognitionError(t, env.do(http.MethodGet, "/settings?team_id="+rrTeam, rrLeftMember, nil), http.StatusForbidden, "rr.forbidden", "")
}

func (m *memRecognitionStore) CelebrationManagerIDs(teamID string) ([]string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]string{}, m.managers[teamID]...), nil
}

func TestSettingsCelebrationsDefaultAndSave(t *testing.T) {
	env := newRecognitionEnv(t)

	body := decodeJSON(t, env.do(http.MethodGet, "/settings?team_id="+rrTeam, rrMember, nil))
	require.Equal(t, map[string]any{"enabled": true, "anniversary_years": "default"}, body["celebrations"], "a team never saved gets the defaults")

	off := map[string]any{"enabled": false, "anniversary_years": "every"}
	rec := env.putSettings(map[string]any{"celebrations": off})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Equal(t, off, decodeJSON(t, rec)["celebrations"])
	body = decodeJSON(t, env.do(http.MethodGet, "/settings?team_id="+rrTeam, rrMember, nil))
	require.Equal(t, off, body["celebrations"])
	w := env.mem.settings[rrTeam].Weekly
	require.False(t, w.CelebrationsEnabled)
	require.Equal(t, sqlstore.AnniversaryYearsEvery, w.AnniversaryYears)

	on := map[string]any{"enabled": true, "anniversary_years": "default"}
	rec = env.putSettings(map[string]any{"celebrations": on})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Equal(t, on, decodeJSON(t, rec)["celebrations"], "turned back on")
}

func TestPutSettingsCelebrationsKeepsTheOtherSettings(t *testing.T) {
	env := newRecognitionEnv(t)
	env.addCelebrationPeople()
	thanks := map[string]any{"enabled": true, "weekday": 3, "start_minute": 600, "end_minute": 720}
	require.Equal(t, http.StatusOK, env.putSettings(map[string]any{
		"thanks_time": thanks, "weekly_summary": map[string]any{"enabled": false},
		"leader_nudge": map[string]any{"enabled": false}, "celebration_manager_ids": []any{rrHR1},
	}).Code)

	rec := env.putSettings(map[string]any{"celebrations": map[string]any{"enabled": false, "anniversary_years": "every"}})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Equal(t, &sqlstore.WeeklySettings{
		ThanksTimeEnabled: true, ThanksTimeWeekday: 3, ThanksTimeStartMinute: 600, ThanksTimeEndMinute: 720,
		WeeklySummaryEnabled: false, LeaderNudgeEnabled: false,
		CelebrationsEnabled: false, AnniversaryYears: sqlstore.AnniversaryYearsEvery,
	}, env.mem.settings[rrTeam].Weekly)
	require.Equal(t, []string{rrHR1}, env.mem.managers[rrTeam], "the HR managers stay")

	// A client that knows nothing of celebrations keeps them (US5-4).
	for _, req := range []map[string]any{
		{"weekly_summary": map[string]any{"enabled": true}},
		{"recognition_channel_id": chPublic, "timezone": "UTC"},
		{"celebrations": nil},
	} {
		rec = env.putSettings(req)
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		require.Equal(t, map[string]any{"enabled": false, "anniversary_years": "every"}, decodeJSON(t, rec)["celebrations"], "%v", req)
	}
}

func TestPutSettingsRejectsBadCelebrations(t *testing.T) {
	for name, sent := range map[string]any{
		"empty":            map[string]any{},
		"only enabled":     map[string]any{"enabled": false},
		"only years":       map[string]any{"anniversary_years": "every"},
		"other years":      map[string]any{"enabled": true, "anniversary_years": "yearly"},
		"empty years":      map[string]any{"enabled": true, "anniversary_years": ""},
		"years upper case": map[string]any{"enabled": true, "anniversary_years": "EVERY"},
	} {
		t.Run(name, func(t *testing.T) {
			env := newRecognitionEnv(t)
			rec := env.putSettings(map[string]any{"celebrations": sent, "weekly_summary": map[string]any{"enabled": false}})
			requireRecognitionError(t, rec, http.StatusBadRequest, "rr.request.invalid", "celebrations")
			_, saved := env.mem.settings[rrTeam]
			require.False(t, saved, "nothing is saved")
		})
	}
}

func TestPutCelebrationsSettingNeedsAnAdmin(t *testing.T) {
	env := newRecognitionEnv(t)
	env.addCelebrationPeople()
	env.mem.managers = map[string][]string{rrTeam: {rrHR1}}
	for _, user := range []string{rrMember, rrHR1} {
		rec := env.do(http.MethodPut, "/settings?team_id="+rrTeam, user, map[string]any{
			"timezone": "Asia/Seoul", "celebrations": map[string]any{"enabled": false, "anniversary_years": "every"},
		})
		requireRecognitionError(t, rec, http.StatusForbidden, "rr.forbidden", "")
	}
	_, saved := env.mem.settings[rrTeam]
	require.False(t, saved, "an HR manager cannot change the team setting either")
}

// Point settings (specs/017-points-foundation/contracts/api.md §1).
func TestSettingsPointsDefaultAndSave(t *testing.T) {
	env := newRecognitionEnv(t)

	body := decodeJSON(t, env.do(http.MethodGet, "/settings?team_id="+rrTeam, rrMember, nil))
	require.Equal(t, map[string]any{
		"enabled": false, "monthly_allowance": float64(100), "per_recipient_max": float64(30), "krw_value": nil, "show_on_card": true,
	}, body["points"], "a team never saved gets the defaults")

	on := map[string]any{"enabled": true, "monthly_allowance": float64(200), "per_recipient_max": float64(50), "krw_value": float64(100), "show_on_card": false}
	rec := env.putSettings(map[string]any{"points": on})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Equal(t, on, decodeJSON(t, rec)["points"])
	require.Equal(t, on, decodeJSON(t, env.do(http.MethodGet, "/settings?team_id="+rrTeam, rrMember, nil))["points"])
	krw := 100
	require.Equal(t, &sqlstore.PointSettings{Enabled: true, MonthlyAllowance: 200, PerRecipientMax: 50, KRWValue: &krw}, env.mem.settings[rrTeam].Points)

	// The widest values the contract allows, and no won value.
	wide := map[string]any{"enabled": true, "monthly_allowance": float64(10000), "per_recipient_max": float64(10000), "krw_value": float64(1000000), "show_on_card": true}
	rec = env.putSettings(map[string]any{"points": wide})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Equal(t, wide, decodeJSON(t, rec)["points"])
	narrow := map[string]any{"enabled": false, "monthly_allowance": float64(1), "per_recipient_max": float64(1), "krw_value": nil, "show_on_card": true}
	rec = env.putSettings(map[string]any{"points": narrow})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Equal(t, narrow, decodeJSON(t, rec)["points"])
}

func TestPutSettingsKeepsPointsWhenNotSent(t *testing.T) {
	env := newRecognitionEnv(t)
	on := map[string]any{"enabled": true, "monthly_allowance": float64(200), "per_recipient_max": float64(50), "krw_value": nil, "show_on_card": true}
	require.Equal(t, http.StatusOK, env.putSettings(map[string]any{"points": on}).Code)

	// A client that knows nothing of points keeps them.
	for _, req := range []map[string]any{
		{"weekly_summary": map[string]any{"enabled": false}},
		{"recognition_channel_id": chPublic, "timezone": "UTC"},
		{"points": nil},
	} {
		rec := env.putSettings(req)
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		require.Equal(t, on, decodeJSON(t, rec)["points"], "%v", req)
	}
	require.True(t, env.mem.settings[rrTeam].Points.Enabled)

	// Points sent alone keep the weekly settings.
	require.Equal(t, http.StatusOK, env.putSettings(map[string]any{"weekly_summary": map[string]any{"enabled": false}}).Code)
	require.Equal(t, http.StatusOK, env.putSettings(map[string]any{"points": on}).Code)
	require.False(t, env.mem.settings[rrTeam].Weekly.WeeklySummaryEnabled)
}

func TestPutSettingsRejectsBadPoints(t *testing.T) {
	full := func(change map[string]any) map[string]any {
		p := map[string]any{"enabled": true, "monthly_allowance": 100, "per_recipient_max": 30, "krw_value": nil, "show_on_card": true}
		for k, v := range change {
			if v == "drop" {
				delete(p, k)
			} else {
				p[k] = v
			}
		}
		return p
	}
	for name, sent := range map[string]any{
		"empty":                   map[string]any{},
		"no enabled":              full(map[string]any{"enabled": "drop"}),
		"no allowance":            full(map[string]any{"monthly_allowance": "drop"}),
		"no per recipient max":    full(map[string]any{"per_recipient_max": "drop"}),
		"no won value":            full(map[string]any{"krw_value": "drop"}),
		"no show on card":         full(map[string]any{"show_on_card": "drop"}),
		"allowance 0":             full(map[string]any{"monthly_allowance": 0}),
		"allowance over 10000":    full(map[string]any{"monthly_allowance": 10001}),
		"max 0":                   full(map[string]any{"per_recipient_max": 0}),
		"max over the allowance":  full(map[string]any{"per_recipient_max": 101}),
		"won value 0":             full(map[string]any{"krw_value": 0}),
		"won value over 1000000":  full(map[string]any{"krw_value": 1000001}),
		"enabled is not a bool":   full(map[string]any{"enabled": "yes"}),
		"allowance is a fraction": full(map[string]any{"monthly_allowance": 10.5}),
	} {
		t.Run(name, func(t *testing.T) {
			env := newRecognitionEnv(t)
			rec := env.putSettings(map[string]any{"points": sent, "weekly_summary": map[string]any{"enabled": false}})
			require.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
			require.Equal(t, "rr.request.invalid", decodeJSON(t, rec)["id"])
			_, saved := env.mem.settings[rrTeam]
			require.False(t, saved, "nothing is saved")
		})
	}
}

func TestPutPointsSettingNeedsAnAdmin(t *testing.T) {
	env := newRecognitionEnv(t)
	rec := env.do(http.MethodPut, "/settings?team_id="+rrTeam, rrMember, map[string]any{
		"timezone": "Asia/Seoul",
		"points":   map[string]any{"enabled": true, "monthly_allowance": 100, "per_recipient_max": 30, "krw_value": nil, "show_on_card": true},
	})
	requireRecognitionError(t, rec, http.StatusForbidden, "rr.forbidden", "")
	_, saved := env.mem.settings[rrTeam]
	require.False(t, saved)
}
