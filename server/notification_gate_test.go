package main

import (
	"errors"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/larkox/mattermost-plugin-badges/server/i18n"
	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

const (
	ntNadia = "nadiaaaaaaaaaaaaaaaaaaaaaa" // member of both rrTeam and rrOtherTeamID
)

// memNotificationStore keeps notification records in memory with the semantics of the SQL store,
// whose locking is tested against PostgreSQL in sqlstore/notification_store_test.go.
type memNotificationStore struct {
	mu   sync.Mutex
	log  map[sqlstore.NotificationKey]memNotificationRecord
	runs map[[3]string]int64

	claimErr error
	claims   []sqlstore.NotificationClaim
}

type memNotificationRecord struct {
	status    string
	createdAt int64
}

func newMemNotificationStore() *memNotificationStore {
	return &memNotificationStore{log: map[sqlstore.NotificationKey]memNotificationRecord{}, runs: map[[3]string]int64{}}
}

func (m *memNotificationStore) ClaimNotification(c sqlstore.NotificationClaim) (sqlstore.ClaimResult, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.claims = append(m.claims, c)
	if m.claimErr != nil {
		return "", m.claimErr
	}
	if _, ok := m.log[c.Key]; ok {
		return sqlstore.ClaimDuplicate, nil
	}
	result := sqlstore.ClaimPending
	if c.Off {
		result = sqlstore.ClaimSkippedOff
	} else if !c.Uncapped {
		uncounted := map[string]bool{}
		for _, kind := range c.UncountedKinds {
			uncounted[kind] = true
		}
		today := 0
		for k, r := range m.log {
			if k.UserID == c.Key.UserID && !uncounted[k.Kind] && (r.status == "sent" || r.status == "pending") && r.createdAt >= c.DayStart && r.createdAt < c.DayEnd {
				today++
			}
		}
		if today >= c.DailyCap {
			result = sqlstore.ClaimSkippedCap
		}
	}
	m.log[c.Key] = memNotificationRecord{status: string(result), createdAt: c.Now}
	return result, nil
}

func (m *memNotificationStore) NotificationDecided(key sqlstore.NotificationKey) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	_, ok := m.log[key]
	return ok, nil
}

func (s notificationStoreMix) NotificationDecided(key sqlstore.NotificationKey) (bool, error) {
	return s.memNotificationStore.NotificationDecided(key)
}

func (m *memNotificationStore) MarkNotificationSent(key sqlstore.NotificationKey, _ int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if r, ok := m.log[key]; ok && r.status == "pending" {
		r.status = "sent"
		m.log[key] = r
	}
	return nil
}

func (m *memNotificationStore) DeleteNotificationClaim(key sqlstore.NotificationKey) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if r, ok := m.log[key]; ok && r.status == "pending" {
		delete(m.log, key)
	}
	return nil
}

func (m *memNotificationStore) NotificationRunFinished(kind, teamID, periodKey string) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	_, ok := m.runs[[3]string{kind, teamID, periodKey}]
	return ok, nil
}

func (m *memNotificationStore) FinishNotificationRun(kind, teamID, periodKey string, now int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.runs[[3]string{kind, teamID, periodKey}]; !ok {
		m.runs[[3]string{kind, teamID, periodKey}] = now
	}
	return nil
}

func (m *memNotificationStore) DeleteNotificationRecordsBefore(cutoff int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for k, r := range m.log {
		if r.createdAt < cutoff {
			delete(m.log, k)
		}
	}
	for k, at := range m.runs {
		if at < cutoff {
			delete(m.runs, k)
		}
	}
	return nil
}

func (m *memNotificationStore) status(team, user, kind, period string) string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.log[sqlstore.NotificationKey{TeamID: team, UserID: user, Kind: kind, PeriodKey: period}].status
}

func (m *memNotificationStore) count() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.log)
}

// notificationStoreMix serves recognition calls from the recognition fake and notification calls
// from the notification fake.
type notificationStoreMix struct {
	*memRecognitionStore
	*memNotificationStore
	*memCelebrationStore
}

func (s notificationStoreMix) ClaimNotification(c sqlstore.NotificationClaim) (sqlstore.ClaimResult, error) {
	return s.memNotificationStore.ClaimNotification(c)
}

func (s notificationStoreMix) MarkNotificationSent(key sqlstore.NotificationKey, now int64) error {
	return s.memNotificationStore.MarkNotificationSent(key, now)
}

func (s notificationStoreMix) DeleteNotificationClaim(key sqlstore.NotificationKey) error {
	return s.memNotificationStore.DeleteNotificationClaim(key)
}

func (s notificationStoreMix) NotificationRunFinished(kind, teamID, periodKey string) (bool, error) {
	return s.memNotificationStore.NotificationRunFinished(kind, teamID, periodKey)
}

func (s notificationStoreMix) FinishNotificationRun(kind, teamID, periodKey string, now int64) error {
	return s.memNotificationStore.FinishNotificationRun(kind, teamID, periodKey, now)
}

func (s notificationStoreMix) DeleteNotificationRecordsBefore(cutoff int64) error {
	return s.memNotificationStore.DeleteNotificationRecordsBefore(cutoff)
}

type gateEnv struct {
	*sendEnv
	notes *memNotificationStore

	mu       sync.Mutex
	prefs    map[string][]model.Preference
	prefErr  map[string]bool
	dmFail   map[string]bool
	dms      map[string][]*model.Post
	clockNow time.Time
	// failPost, when set, makes CreatePost fail for the posts it returns true for.
	failPost func(post *model.Post) bool
}

func newGateEnv(t *testing.T) *gateEnv {
	t.Helper()
	env := &gateEnv{
		sendEnv:  newSendEnv(t),
		notes:    newMemNotificationStore(),
		prefs:    map[string][]model.Preference{},
		prefErr:  map[string]bool{},
		dmFail:   map[string]bool{},
		dms:      map[string][]*model.Post{},
		clockNow: time.Date(2026, 12, 7, 9, 0, 0, 0, time.UTC),
	}
	env.p.store = notificationStoreMix{memRecognitionStore: env.mem, memNotificationStore: env.notes, memCelebrationStore: newMemCelebrationStore()}

	nadia := &model.User{Id: ntNadia, Username: "nadia", Locale: "en", Roles: model.SystemUserRoleId}
	env.api.On("GetUser", ntNadia).Return(nadia, nil).Maybe()
	for _, team := range []string{rrTeam, rrOtherTeamID} {
		env.api.On("GetTeamMember", team, ntNadia).Return(&model.TeamMember{TeamId: team, UserId: ntNadia}, nil).Maybe()
	}
	env.api.On("GetUser", "missingaaaaaaaaaaaaaaaaaaa").
		Return(nil, model.NewAppError("GetUser", "app.user.missing_account.const", nil, "", http.StatusNotFound)).Maybe()

	env.api.On("GetPreferencesForUser", mock.Anything).Return(
		func(userID string) []model.Preference {
			env.mu.Lock()
			defer env.mu.Unlock()
			return env.prefs[userID]
		},
		func(userID string) *model.AppError {
			env.mu.Lock()
			defer env.mu.Unlock()
			if env.prefErr[userID] {
				return model.NewAppError("GetPreferencesForUser", "app.preference.get_all.app_error", nil, "", http.StatusInternalServerError)
			}
			return nil
		}).Maybe()
	env.api.On("GetDirectChannel", "bot", mock.Anything).Return(func(_, other string) *model.Channel {
		return &model.Channel{Id: "dm-" + other}
	}, nil).Maybe()
	env.api.On("CreatePost", mock.Anything).Return(
		func(post *model.Post) *model.Post {
			env.mu.Lock()
			defer env.mu.Unlock()
			user := strings.TrimPrefix(post.ChannelId, "dm-")
			if !env.dmFail[user] && (env.failPost == nil || !env.failPost(post)) {
				env.dms[user] = append(env.dms[user], post.Clone())
			}
			// pluginapi copies the result into the post, so it must be another object.
			return post.Clone()
		},
		func(post *model.Post) *model.AppError {
			env.mu.Lock()
			defer env.mu.Unlock()
			if env.dmFail[strings.TrimPrefix(post.ChannelId, "dm-")] || (env.failPost != nil && env.failPost(post)) {
				return model.NewAppError("CreatePost", "app.post.save.app_error", nil, "", http.StatusInternalServerError)
			}
			return nil
		}).Maybe()

	previous := notificationNow
	notificationNow = func() time.Time {
		env.mu.Lock()
		defer env.mu.Unlock()
		return env.clockNow
	}
	t.Cleanup(func() { notificationNow = previous })
	return env
}

func (e *gateEnv) setPref(userID, kind, value string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.prefs[userID] = append(e.prefs[userID], model.Preference{
		UserId: userID, Category: notificationPreferenceCategory(), Name: notificationPreferenceName(kind), Value: value,
	})
}

func (e *gateEnv) setClock(at time.Time) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.clockNow = at
}

func (e *gateEnv) dmsTo(userID string) []*model.Post {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]*model.Post(nil), e.dms[userID]...)
}

func (e *gateEnv) send(team, user, kind, period string) (NotificationResult, error) {
	return e.p.sendPeriodicNotification(PeriodicNotification{
		TeamID: team, UserID: user, Kind: kind, PeriodKey: period,
		Build: func(u *model.User, t i18n.Func) (*model.Post, error) {
			return &model.Post{Message: "hello " + u.Username + " " + kind}, nil
		},
	})
}

func TestPeriodicNotificationSkipsIneligiblePeople(t *testing.T) {
	env := newGateEnv(t)

	for name, user := range map[string]string{
		"inactive":       sdInactive,
		"bot":            sdBot,
		"guest":          sdGuest,
		"not a member":   rrOutsider,
		"left the team":  rrLeftMember,
		"no such person": "missingaaaaaaaaaaaaaaaaaaa",
	} {
		t.Run(name, func(t *testing.T) {
			got, err := env.send(rrTeam, user, "k", "p1")
			require.NoError(t, err)
			require.Equal(t, NotificationIneligible, got)
			require.Empty(t, env.dmsTo(user))
		})
	}
	require.Zero(t, env.notes.count(), "ineligible people leave no record")
}

func TestPeriodicNotificationRetriesWhenMembershipCannotBeRead(t *testing.T) {
	env := newGateEnv(t)
	env.api.ExpectedCalls = removeCallsWith(env.api.ExpectedCalls, "GetTeamMember", rrTeam, sdJunho)
	env.api.On("GetTeamMember", rrTeam, sdJunho).
		Return(nil, model.NewAppError("GetTeamMember", "app.team.get_member.app_error", nil, "", http.StatusInternalServerError))

	_, err := env.send(rrTeam, sdJunho, "k", "p1")
	require.Error(t, err, "a passing error is not the same as not being a member")
	require.Zero(t, env.notes.count())
	require.Empty(t, env.dmsTo(sdJunho))
}

func TestPeriodicNotificationFollowsTheSetting(t *testing.T) {
	env := newGateEnv(t)
	env.setPref(sdJunho, "k", "off")
	env.setPref(sdJunho, "other", "on")
	env.setPref(sdSora, "k", "sometimes")

	got, err := env.send(rrTeam, sdJunho, "k", "p1")
	require.NoError(t, err)
	require.Equal(t, NotificationSkippedOff, got)
	require.Empty(t, env.dmsTo(sdJunho), "SC-001")
	require.Equal(t, "skipped_off", env.notes.status(rrTeam, sdJunho, "k", "p1"))

	got, err = env.send(rrTeam, sdJunho, "other", "p1")
	require.NoError(t, err)
	require.Equal(t, NotificationSent, got, "other kinds are not affected")

	got, err = env.send(rrTeam, sdSora, "k", "p1")
	require.NoError(t, err)
	require.Equal(t, NotificationSent, got, "an unknown value counts as on")

	got, err = env.send(rrTeam, rrMember, "k", "p1")
	require.NoError(t, err)
	require.Equal(t, NotificationSent, got, "no value counts as on")
	require.Equal(t, "sent", env.notes.status(rrTeam, rrMember, "k", "p1"))
}

func TestPeriodicNotificationTurnedBackOnArrivesNextPeriod(t *testing.T) {
	env := newGateEnv(t)
	env.setPref(sdJunho, "k", "off")

	got, err := env.send(rrTeam, sdJunho, "k", "p1")
	require.NoError(t, err)
	require.Equal(t, NotificationSkippedOff, got)

	env.mu.Lock()
	env.prefs[sdJunho] = nil
	env.mu.Unlock()
	env.setPref(sdJunho, "k", "on")
	env.setClock(env.clockNow.AddDate(0, 0, 7))

	got, err = env.send(rrTeam, sdJunho, "k", "p2")
	require.NoError(t, err)
	require.Equal(t, NotificationSent, got)
	require.Len(t, env.dmsTo(sdJunho), 1)
}

func TestPeriodicNotificationDoesNotSendWhenTheSettingCannotBeRead(t *testing.T) {
	env := newGateEnv(t)
	env.prefErr[sdJunho] = true

	_, err := env.send(rrTeam, sdJunho, "k", "p1")
	require.Error(t, err)
	require.Empty(t, env.dmsTo(sdJunho))
	require.Zero(t, env.notes.count(), "the next run decides again")
}

func TestPeriodicNotificationAddsTheFooterInThePersonsLanguage(t *testing.T) {
	env := newGateEnv(t)

	_, err := env.send(rrTeam, sdJunho, "k", "p1")
	require.NoError(t, err)
	_, err = env.send(rrTeam, sdSora, "k", "p1")
	require.NoError(t, err)

	ko := env.dmsTo(sdJunho)
	require.Len(t, ko, 1)
	require.Equal(t, "hello junho k\n\n"+env.p.i18n.For("ko")("badges.server.rr.notify.footer"), ko[0].Message)
	// The host shows plugin settings in "설정" (Settings); "계정 설정" is the profile window.
	require.Contains(t, ko[0].Message, "설정 > 칭찬")
	require.NotContains(t, ko[0].Message, "계정 설정")
	require.Equal(t, "dm-"+sdJunho, ko[0].ChannelId)
	require.Equal(t, "bot", ko[0].UserId)

	en := env.dmsTo(sdSora)
	require.Len(t, en, 1)
	require.True(t, strings.HasSuffix(en[0].Message, "\n\n"+env.p.i18n.For("en")("badges.server.rr.notify.footer")))
	require.Contains(t, en[0].Message, "Settings")
}

func TestPeriodicNotificationFailureLeavesNoRecord(t *testing.T) {
	env := newGateEnv(t)

	env.dmFail[sdJunho] = true
	_, err := env.send(rrTeam, sdJunho, "k", "p1")
	require.Error(t, err)
	require.Zero(t, env.notes.count(), "a failed message is not recorded as sent")

	got, err := env.p.sendPeriodicNotification(PeriodicNotification{
		TeamID: rrTeam, UserID: sdSora, Kind: "k", PeriodKey: "p1",
		Build: func(*model.User, i18n.Func) (*model.Post, error) { return nil, errBuildFailed },
	})
	require.ErrorIs(t, err, errBuildFailed)
	require.Empty(t, got)
	require.Zero(t, env.notes.count())
	require.Empty(t, env.dmsTo(sdSora))
}

var errBuildFailed = errors.New("build failed")

func TestPeriodicNotificationIsSentOncePerPeriod(t *testing.T) {
	env := newGateEnv(t)

	got, err := env.send(rrTeam, sdJunho, "k", "p1")
	require.NoError(t, err)
	require.Equal(t, NotificationSent, got)
	got, err = env.send(rrTeam, sdJunho, "k", "p1")
	require.NoError(t, err)
	require.Equal(t, NotificationDuplicate, got, "SC-003")
	require.Len(t, env.dmsTo(sdJunho), 1)

	got, err = env.send(rrOtherTeamID, ntNadia, "k", "p1")
	require.NoError(t, err)
	require.Equal(t, NotificationSent, got)
	got, err = env.send(rrTeam, ntNadia, "k", "p1")
	require.NoError(t, err)
	require.Equal(t, NotificationSent, got, "each team sends its own period")
}

func TestPeriodicNotificationRerunOfADecidedPeriodIsCheap(t *testing.T) {
	env := newGateEnv(t)

	got, err := env.send(rrTeam, sdJunho, "k", "p1")
	require.NoError(t, err)
	require.Equal(t, NotificationSent, got)

	prefReads := len(callsOf(env.api.Calls, "GetPreferencesForUser"))
	memberReads := len(callsOf(env.api.Calls, "GetTeamMember"))
	got, err = env.send(rrTeam, sdJunho, "k", "p1")
	require.NoError(t, err)
	require.Equal(t, NotificationDuplicate, got)
	require.Len(t, callsOf(env.api.Calls, "GetPreferencesForUser"), prefReads, "a rerun does not read the setting again")
	require.Len(t, callsOf(env.api.Calls, "GetTeamMember"), memberReads, "a rerun does not read the membership again")
}

func callsOf(calls []mock.Call, method string) []mock.Call {
	out := []mock.Call{}
	for _, c := range calls {
		if c.Method == method {
			out = append(out, c)
		}
	}
	return out
}

func TestPeriodicNotificationOverlappingCallsSendOnce(t *testing.T) {
	env := newGateEnv(t)

	results := make(chan NotificationResult, 6)
	var wg sync.WaitGroup
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			got, err := env.send(rrTeam, sdSora, "k", "p1")
			require.NoError(t, err)
			results <- got
		}()
	}
	wg.Wait()
	close(results)
	counts := map[NotificationResult]int{}
	for r := range results {
		counts[r]++
	}
	require.Equal(t, map[NotificationResult]int{NotificationSent: 1, NotificationDuplicate: 5}, counts)
	require.Len(t, env.dmsTo(sdSora), 1)
}

func TestPeriodicNotificationRetriesAfterAFailedMessage(t *testing.T) {
	env := newGateEnv(t)

	env.dmFail[sdJunho] = true
	_, err := env.send(rrTeam, sdJunho, "k", "p1")
	require.Error(t, err)

	env.mu.Lock()
	env.dmFail[sdJunho] = false
	env.mu.Unlock()
	got, err := env.send(rrTeam, sdJunho, "k", "p1")
	require.NoError(t, err)
	require.Equal(t, NotificationSent, got)
	got, err = env.send(rrTeam, sdJunho, "k", "p1")
	require.NoError(t, err)
	require.Equal(t, NotificationDuplicate, got)
	require.Len(t, env.dmsTo(sdJunho), 1)
}

func (e *gateEnv) setTimezone(team, name string) {
	e.mem.settings[team] = sqlstore.TeamRecognitionSettings{TeamID: team, Timezone: name}
}

func TestPeriodicNotificationCapsTheDay(t *testing.T) {
	env := newGateEnv(t)
	env.setPref(rrMember, "off_kind", "off")

	got, err := env.send(rrTeam, rrMember, "off_kind", "p1")
	require.NoError(t, err)
	require.Equal(t, NotificationSkippedOff, got)
	for _, kind := range []string{"a", "b"} {
		got, err = env.send(rrTeam, rrMember, kind, "p1")
		require.NoError(t, err)
		require.Equal(t, NotificationSent, got, kind)
	}
	got, err = env.send(rrTeam, rrMember, "a", "p1")
	require.NoError(t, err)
	require.Equal(t, NotificationDuplicate, got, "a duplicate is not counted")

	got, err = env.send(rrTeam, rrMember, "c", "p1")
	require.NoError(t, err)
	require.Equal(t, NotificationSkippedCap, got, "SC-002")
	require.Equal(t, "skipped_cap", env.notes.status(rrTeam, rrMember, "c", "p1"))
	require.Len(t, env.dmsTo(rrMember), 2)

	// 2026-12-07 09:00 UTC is 18:00 in Seoul; the next Seoul day starts at 15:00 UTC.
	env.setClock(time.Date(2026, 12, 7, 15, 0, 0, 0, time.UTC))
	got, err = env.send(rrTeam, rrMember, "d", "p1")
	require.NoError(t, err)
	require.Equal(t, NotificationSent, got, "the next day in the team's time zone starts over")

	got, err = env.send(rrTeam, rrMember, "c", "p1")
	require.NoError(t, err)
	require.Equal(t, NotificationDuplicate, got, "a capped notification is not sent later (FR-007)")
}

func TestPeriodicNotificationCapCountsEveryTeam(t *testing.T) {
	env := newGateEnv(t)
	env.setTimezone(rrTeam, "Asia/Seoul")
	env.setTimezone(rrOtherTeamID, "America/New_York")

	// 14:59 UTC is 23:59 in Seoul and 09:59 in New York, both on 2026-12-07.
	env.setClock(time.Date(2026, 12, 7, 14, 59, 0, 0, time.UTC))
	for _, kind := range []string{"a", "b"} {
		got, err := env.send(rrTeam, ntNadia, kind, "p1")
		require.NoError(t, err)
		require.Equal(t, NotificationSent, got)
	}

	env.setClock(time.Date(2026, 12, 7, 15, 0, 0, 0, time.UTC))
	got, err := env.send(rrOtherTeamID, ntNadia, "c", "p1")
	require.NoError(t, err)
	require.Equal(t, NotificationSkippedCap, got, "New York's day still holds both Seoul notifications")

	got, err = env.send(rrTeam, ntNadia, "c", "p1")
	require.NoError(t, err)
	require.Equal(t, NotificationSent, got, "Seoul's new day has started")
	require.Len(t, env.dmsTo(ntNadia), 3)
}

func TestPeriodicNotificationTeamTimeZone(t *testing.T) {
	env := newGateEnv(t)

	// No saved time zone: Asia/Seoul. 2026-12-07 15:00 UTC is already 12-08 in Seoul.
	env.setClock(time.Date(2026, 12, 7, 14, 0, 0, 0, time.UTC))
	for _, kind := range []string{"a", "b"} {
		_, err := env.send(rrTeam, rrMember, kind, "p1")
		require.NoError(t, err)
	}
	env.setClock(time.Date(2026, 12, 7, 15, 0, 0, 0, time.UTC))
	got, err := env.send(rrTeam, rrMember, "c", "p1")
	require.NoError(t, err)
	require.Equal(t, NotificationSent, got)

	env.setTimezone(rrTeam, "Mars/Olympus")
	_, err = env.send(rrTeam, sdJunho, "a", "p1")
	require.Error(t, err)
	require.Empty(t, env.dmsTo(sdJunho))
}

func (m *memNotificationStore) claimsFor(kind string) []sqlstore.NotificationClaim {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []sqlstore.NotificationClaim{}
	for _, c := range m.claims {
		if c.Key.Kind == kind {
			out = append(out, c)
		}
	}
	return out
}

func TestPeriodicNotificationLeaderNudgeIsUncapped(t *testing.T) {
	env := newGateEnv(t)

	_, err := env.send(rrTeam, sdJunho, "weekly_summary", "p1")
	require.NoError(t, err)
	_, err = env.send(rrTeam, sdJunho, "thanks_digest", "p1")
	require.NoError(t, err)
	got, err := env.send(rrTeam, sdJunho, "leader_nudge", "p1")
	require.NoError(t, err)
	require.Equal(t, NotificationSent, got, "two notifications today do not hold back the leader nudge (US2-1)")

	nudge := env.notes.claimsFor("leader_nudge")
	require.Len(t, nudge, 1)
	require.True(t, nudge[0].Uncapped)
	for _, kind := range []string{"weekly_summary", "thanks_digest"} {
		claims := env.notes.claimsFor(kind)
		require.Len(t, claims, 1)
		require.False(t, claims[0].Uncapped, kind)
		require.Equal(t, []string{"leader_nudge"}, claims[0].UncountedKinds, "every claim leaves the leader nudge out of the count")
	}

	got, err = env.send(rrTeam, sdJunho, "other_kind", "p1")
	require.NoError(t, err)
	require.Equal(t, NotificationSkippedCap, got, "other kinds keep the cap (SC-004)")
}

func TestPeriodicNotificationLeaderNudgeCountsNothing(t *testing.T) {
	env := newGateEnv(t)

	got, err := env.send(rrTeam, sdSora, "leader_nudge", "p1")
	require.NoError(t, err)
	require.Equal(t, NotificationSent, got)
	for _, kind := range []string{"weekly_summary", "thanks_digest"} {
		got, err = env.send(rrTeam, sdSora, kind, "p1")
		require.NoError(t, err)
		require.Equal(t, NotificationSent, got, "the leader nudge is not in the day's count (US2-2)")
	}
}

func TestPeriodicNotificationLeaderNudgeFollowsTheSetting(t *testing.T) {
	env := newGateEnv(t)
	env.setPref(sdJunho, "leader_nudge", "off")

	got, err := env.send(rrTeam, sdJunho, "leader_nudge", "p1")
	require.NoError(t, err)
	require.Equal(t, NotificationSkippedOff, got, "US2-3")
	require.Empty(t, env.dmsTo(sdJunho))
}

func TestPeriodicNotificationWeeklySummaryKeepsTheCap(t *testing.T) {
	env := newGateEnv(t)

	for _, kind := range []string{"leader_nudge", "thanks_digest", "other_kind"} {
		got, err := env.send(rrTeam, sdJunho, kind, "p1")
		require.NoError(t, err)
		require.Equal(t, NotificationSent, got, kind)
	}
	got, err := env.send(rrTeam, sdJunho, "weekly_summary", "p1")
	require.NoError(t, err)
	require.Equal(t, NotificationSkippedCap, got, "the personal weekly summary is still held back by the cap (FR-015)")
	require.False(t, env.notes.claimsFor("weekly_summary")[0].Uncapped)
}
