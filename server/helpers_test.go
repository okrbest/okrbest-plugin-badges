package main

import (
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/mattermost/mattermost/server/public/plugin/plugintest"
	"github.com/mattermost/mattermost/server/public/pluginapi"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/larkox/mattermost-plugin-badges/badgesmodel"
	"github.com/larkox/mattermost-plugin-badges/server/i18n"
	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// fakeStore implements Store for flow tests. Methods a test does not set panic
// through the nil embedded interface, so unexpected store calls fail loudly.
type fakeStore struct {
	Store

	getBadge             func(badgesmodel.BadgeID) (*badgesmodel.Badge, error)
	getType              func(badgesmodel.BadgeType) (*badgesmodel.BadgeTypeDefinition, error)
	getBadgeDetails      func(badgesmodel.BadgeID) (*badgesmodel.BadgeDetails, error)
	getTypeSubscriptions func(badgesmodel.BadgeType) ([]string, error)
	getRawTypes          func() (badgesmodel.BadgeTypeList, error)
	getRawBadges         func() ([]*badgesmodel.Badge, error)
	addBadge             func(*badgesmodel.Badge) (*badgesmodel.Badge, error)
	addType              func(*badgesmodel.BadgeTypeDefinition) (*badgesmodel.BadgeTypeDefinition, error)
	grantBadge           func(badgesmodel.BadgeID, string, string, string) (bool, error)
	schemaState          func() (sqlstore.SchemaState, error)
	runsByKind           func(int64) ([]sqlstore.JobRuns, error)
}

func (s *fakeStore) GetBadge(id badgesmodel.BadgeID) (*badgesmodel.Badge, error) {
	return s.getBadge(id)
}

func (s *fakeStore) GetType(id badgesmodel.BadgeType) (*badgesmodel.BadgeTypeDefinition, error) {
	return s.getType(id)
}

func (s *fakeStore) GetBadgeDetails(id badgesmodel.BadgeID) (*badgesmodel.BadgeDetails, error) {
	return s.getBadgeDetails(id)
}

func (s *fakeStore) GetTypeSubscriptions(id badgesmodel.BadgeType) ([]string, error) {
	return s.getTypeSubscriptions(id)
}

func (s *fakeStore) GetRawTypes() (badgesmodel.BadgeTypeList, error) {
	return s.getRawTypes()
}

func (s *fakeStore) GetRawBadges() ([]*badgesmodel.Badge, error) {
	return s.getRawBadges()
}

func (s *fakeStore) AddBadge(b *badgesmodel.Badge) (*badgesmodel.Badge, error) {
	return s.addBadge(b)
}

func (s *fakeStore) AddType(t *badgesmodel.BadgeTypeDefinition) (*badgesmodel.BadgeTypeDefinition, error) {
	return s.addType(t)
}

func (s *fakeStore) GrantBadge(id badgesmodel.BadgeID, userID, grantedBy, reason string) (bool, error) {
	return s.grantBadge(id, userID, grantedBy, reason)
}

// flowEnv is a plugin wired to a mocked Mattermost API and a fake store.
type flowEnv struct {
	t     *testing.T
	p     *Plugin
	api   *plugintest.API
	store *fakeStore

	mu       sync.Mutex
	errorLog []string
	warnLog  []string
	infoLog  []string
}

func newFlowEnv(t *testing.T, serverLocale string) *flowEnv {
	t.Helper()
	api := &plugintest.API{}
	api.On("GetConfig").Return(&model.Config{
		LocalizationSettings: model.LocalizationSettings{DefaultServerLocale: model.NewPointer(serverLocale)},
	}).Maybe()

	tr, err := i18n.New()
	require.NoError(t, err)

	store := &fakeStore{}
	p := &Plugin{}
	p.SetAPI(api)
	p.mm = pluginapi.NewClient(api, nil)
	p.i18n = tr
	p.store = store
	p.BotUserID = "bot"

	env := &flowEnv{t: t, p: p, api: api, store: store}
	env.allowLogs()
	return env
}

// allowLogs accepts log calls with up to four key/value pairs and records each
// error message with its key/value pairs, joined by spaces.
func (e *flowEnv) allowLogs() {
	for _, level := range []string{"LogDebug", "LogInfo", "LogWarn", "LogError"} {
		for n := 1; n <= 9; n += 2 {
			args := make([]any, n)
			for i := range args {
				args[i] = mock.Anything
			}
			call := e.api.On(level, args...).Maybe()
			if level != "LogDebug" {
				level := level
				call.Run(func(a mock.Arguments) {
					e.mu.Lock()
					defer e.mu.Unlock()
					parts := make([]string, 0, len(a))
					for _, v := range a {
						parts = append(parts, fmt.Sprint(v))
					}
					switch level {
					case "LogWarn":
						e.warnLog = append(e.warnLog, strings.Join(parts, " "))
					case "LogInfo":
						e.infoLog = append(e.infoLog, strings.Join(parts, " "))
					default:
						e.errorLog = append(e.errorLog, strings.Join(parts, " "))
					}
				})
			}
		}
	}
}

func (e *flowEnv) loggedInfos() []string {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]string(nil), e.infoLog...)
}

func (e *flowEnv) loggedErrors() []string {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]string(nil), e.errorLog...)
}

func (e *flowEnv) loggedWarnings() []string {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]string(nil), e.warnLog...)
}

// addUser registers a user reachable by ID and username.
func (e *flowEnv) addUser(id, username, locale string, roles string) *model.User {
	u := &model.User{Id: id, Username: username, Locale: locale, Roles: roles}
	e.api.On("GetUser", id).Return(u, nil).Maybe()
	e.api.On("GetUserByUsername", username).Return(u, nil).Maybe()
	return u
}

// missingUsername makes a username lookup fail.
func (e *flowEnv) missingUsername(username string) {
	e.api.On("GetUserByUsername", username).
		Return(nil, model.NewAppError("GetUserByUsername", "app.user.missing_account.const", nil, "", http.StatusNotFound)).Maybe()
}

// captureEphemeral records copies of ephemeral posts sent to any user. The
// pluginapi client overwrites the post with the API result, so the copy is
// taken when the API is called.
func (e *flowEnv) captureEphemeral() *[]*model.Post {
	posts := &[]*model.Post{}
	e.api.ExpectedCalls = removeCalls(e.api.ExpectedCalls, "SendEphemeralPost")
	e.api.On("SendEphemeralPost", mock.Anything, mock.Anything).Run(func(a mock.Arguments) {
		e.mu.Lock()
		defer e.mu.Unlock()
		*posts = append(*posts, a.Get(1).(*model.Post).Clone())
	}).Return(&model.Post{}).Maybe()
	return posts
}

func removeCalls(calls []*mock.Call, method string) []*mock.Call {
	kept := calls[:0]
	for _, c := range calls {
		if c.Method != method {
			kept = append(kept, c)
		}
	}
	return kept
}

func TestFlowEnvBuilds(t *testing.T) {
	env := newFlowEnv(t, "ko")
	env.addUser("u1", "alice", "ko", model.SystemUserRoleId)
	require.Equal(t, "ko", env.p.userLocale("u1"))
	env.p.mm.Log.Error("boom", "k", "v")
	require.Equal(t, []string{"boom k v"}, env.loggedErrors())
}
