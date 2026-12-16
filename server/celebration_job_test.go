package main

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/stretchr/testify/require"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// memCelebrationStore keeps celebration data in memory with the semantics of the SQL store.
type memCelebrationStore struct {
	mu        sync.Mutex
	people    map[string][]sqlstore.CelebrationPerson
	profiles  map[string][]sqlstore.CelebrationProfile
	posts     map[sqlstore.CelebrationPostKey]memCelebrationPost
	peopleErr error
	pruned    []int64
}

type memCelebrationPost struct {
	status, postID, date string
	createdAt            int64
}

func newMemCelebrationStore() *memCelebrationStore {
	return &memCelebrationStore{
		people:   map[string][]sqlstore.CelebrationPerson{},
		profiles: map[string][]sqlstore.CelebrationProfile{},
		posts:    map[sqlstore.CelebrationPostKey]memCelebrationPost{},
	}
}

func (m *memCelebrationStore) CelebrationProfiles(teamID string) ([]sqlstore.CelebrationProfile, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := append([]sqlstore.CelebrationProfile{}, m.profiles[teamID]...)
	sort.Slice(out, func(i, j int) bool { return out[i].UserID < out[j].UserID })
	return out, nil
}

func (m *memCelebrationStore) CelebrationProfile(teamID, userID string) (*sqlstore.CelebrationProfile, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, p := range m.profiles[teamID] {
		if p.UserID == userID {
			p := p
			return &p, nil
		}
	}
	return nil, nil
}

func (m *memCelebrationStore) SaveCelebrationProfile(p sqlstore.CelebrationProfile) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	kept := []sqlstore.CelebrationProfile{}
	for _, old := range m.profiles[p.TeamID] {
		if old.UserID != p.UserID {
			kept = append(kept, old)
		}
	}
	if p.BirthMonth != nil || p.HireDate != nil {
		kept = append(kept, p)
	}
	m.profiles[p.TeamID] = kept
	return nil
}

func (m *memCelebrationStore) DeleteCelebrationProfile(teamID, userID string) error {
	return m.SaveCelebrationProfile(sqlstore.CelebrationProfile{TeamID: teamID, UserID: userID})
}

func (m *memCelebrationStore) CelebrationPeople(teamID, category string) ([]sqlstore.CelebrationPerson, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if category != notificationPreferenceCategory() {
		return nil, fmt.Errorf("unexpected preference category %q", category)
	}
	if m.peopleErr != nil {
		return nil, m.peopleErr
	}
	return append([]sqlstore.CelebrationPerson{}, m.people[teamID]...), nil
}

func (m *memCelebrationStore) ClaimCelebrationPost(key sqlstore.CelebrationPostKey, date string, now int64) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.posts[key]; ok {
		return false, nil
	}
	m.posts[key] = memCelebrationPost{status: "pending", date: date, createdAt: now}
	return true, nil
}

func (m *memCelebrationStore) MarkCelebrationPosted(key sqlstore.CelebrationPostKey, postID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	row := m.posts[key]
	row.status, row.postID = "posted", postID
	m.posts[key] = row
	return nil
}

func (m *memCelebrationStore) ReleaseCelebrationPost(key sqlstore.CelebrationPostKey) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.posts[key].status == "pending" {
		delete(m.posts, key)
	}
	return nil
}

func (m *memCelebrationStore) PendingCelebrationPostsBetween(from, to int64) ([]sqlstore.CelebrationPostKey, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	keys := []sqlstore.CelebrationPostKey{}
	for k, row := range m.posts {
		if row.status == "pending" && row.createdAt >= from && row.createdAt < to {
			keys = append(keys, k)
		}
	}
	return keys, nil
}

func (m *memCelebrationStore) DeleteCelebrationPostsBefore(cutoff int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.pruned = append(m.pruned, cutoff)
	for k, row := range m.posts {
		if row.createdAt < cutoff {
			delete(m.posts, k)
		}
	}
	return nil
}

func (m *memCelebrationStore) status(team, user, kind string, year int) string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.posts[sqlstore.CelebrationPostKey{TeamID: team, UserID: user, Kind: kind, Year: year}].status
}

type celebrationEnv struct {
	*thanksEnv
	cel *memCelebrationStore
}

// newCelebrationEnv sets up rrTeam (Seoul, celebrations on with the default years) posting in chPublic.
func newCelebrationEnv(t *testing.T) *celebrationEnv {
	t.Helper()
	te := newThanksEnv(t)
	return &celebrationEnv{thanksEnv: te, cel: te.p.store.(weeklyStoreMix).memCelebrationStore}
}

// addPerson adds a team member. birthday is "MM-DD" or "", hire is "YYYY-MM-DD" or "".
func (e *celebrationEnv) addPerson(team, user, birthday, hire string, birthdayOn, anniversaryOn bool) {
	e.cel.mu.Lock()
	e.cel.people[team] = append(e.cel.people[team], sqlstore.CelebrationPerson{
		UserID: user + "id", Username: user, BirthdayOn: birthdayOn, AnniversaryOn: anniversaryOn,
	})
	e.cel.mu.Unlock()
	p := sqlstore.CelebrationProfile{TeamID: team, UserID: user + "id", UpdatedBy: "hr", UpdatedAt: 1}
	if birthday != "" {
		var m, d int
		_, _ = fmt.Sscanf(birthday, "%d-%d", &m, &d)
		p.BirthMonth, p.BirthDay = &m, &d
	}
	if hire != "" {
		p.HireDate = &hire
	}
	if birthday != "" || hire != "" {
		_ = e.cel.SaveCelebrationProfile(p)
	}
}

func (e *celebrationEnv) setWeekly(change func(w *sqlstore.WeeklySettings)) {
	w := sqlstore.DefaultWeeklySettings()
	change(&w)
	e.setThanksTeam(chPublic, w)
}

// cards are the celebration cards posted in the recognition channel.
func (e *celebrationEnv) cards() []*model.Post {
	var out []*model.Post
	for _, p := range e.posts() {
		if p.Type == celebrationPostType {
			out = append(out, p)
		}
	}
	return out
}

func (e *celebrationEnv) seoulAt(m time.Month, d, h, mi int) time.Time {
	return time.Date(2026, m, d, h, mi, 0, 0, e.seoul)
}

func TestCelebrationCardPost(t *testing.T) {
	env := newCelebrationEnv(t)
	env.addPerson(rrTeam, "minji", "12-17", "2023-12-17", true, true)
	env.setClock(env.seoulAt(12, 17, 9, 0))

	require.NoError(t, env.p.postCelebrations(rrTeam, "2026-12-17"))
	cards := env.cards()
	require.Len(t, cards, 2)

	b := cards[0]
	require.Equal(t, "bot", b.UserId)
	require.Equal(t, chPublic, b.ChannelId)
	require.Equal(t, true, b.GetProp("from_plugin"))
	require.Equal(t, "minjiid", b.GetProp("rr_celebration_user_id"))
	require.Equal(t, "birthday", b.GetProp("rr_celebration_kind"))
	require.Equal(t, "2026-12-17", b.GetProp("rr_celebration_date"))
	require.Nil(t, b.GetProp("rr_celebration_years"), "a birthday has no years")
	require.Equal(t, "오늘은 @minji 님의 생일이에요! 모두 함께 축하해 주세요.", b.Message)

	a := cards[1]
	require.Equal(t, "anniversary", a.GetProp("rr_celebration_kind"))
	require.EqualValues(t, 3, a.GetProp("rr_celebration_years"))
	require.Equal(t, "오늘은 @minji 님의 입사 3주년이에요! 함께해 줘서 고마워요.", a.Message)

	require.Equal(t, "posted", env.cel.status(rrTeam, "minjiid", "birthday", 2026))
	require.Equal(t, "posted", env.cel.status(rrTeam, "minjiid", "anniversary", 2026))
}

func TestCelebrationCardPostAheadInEnglish(t *testing.T) {
	env := newCelebrationEnv(t)
	env.api.ExpectedCalls = removeCallsWith(env.api.ExpectedCalls, "GetConfig")
	env.api.On("GetConfig").Return(&model.Config{
		LocalizationSettings: model.LocalizationSettings{DefaultServerLocale: model.NewPointer("en")},
	}).Maybe()
	env.addPerson(rrTeam, "sat", "12-19", "", true, true)
	env.addPerson(rrTeam, "sun", "", "2025-12-20", false, true)
	env.setClock(env.seoulAt(12, 18, 9, 0))

	require.NoError(t, env.p.postCelebrations(rrTeam, "2026-12-18"))
	var messages []string
	for _, c := range env.cards() {
		messages = append(messages, c.Message)
	}
	require.Equal(t, []string{
		"This Saturday is @sat's birthday! Let's celebrate early.",
		"This Sunday marks @sun's 1st work anniversary! Thanks for being with us.",
	}, messages)
	require.Equal(t, "2026-12-19", env.cards()[0].GetProp("rr_celebration_date"), "the card keeps the celebrated day")
}

func TestCelebrationCardPostAheadInKorean(t *testing.T) {
	env := newCelebrationEnv(t)
	env.addPerson(rrTeam, "sat", "", "2016-12-19", false, true)
	env.addPerson(rrTeam, "sun", "12-20", "", true, true)
	env.setClock(env.seoulAt(12, 18, 9, 0))

	require.NoError(t, env.p.postCelebrations(rrTeam, "2026-12-18"))
	var messages []string
	for _, c := range env.cards() {
		messages = append(messages, c.Message)
	}
	require.Equal(t, []string{
		"이번 토요일은 @sat 님의 입사 10주년이에요! 함께해 줘서 고마워요.",
		"이번 일요일은 @sun 님의 생일이에요! 미리 축하해 주세요.",
	}, messages)
}

func TestEnglishOrdinal(t *testing.T) {
	for n, want := range map[int]string{
		1: "1st", 2: "2nd", 3: "3rd", 4: "4th", 10: "10th", 11: "11th", 12: "12th", 13: "13th",
		21: "21st", 22: "22nd", 23: "23rd", 101: "101st", 111: "111th", 112: "112th",
	} {
		require.Equal(t, want, englishOrdinal(n), n)
	}
}

func TestCelebrationCardsNeedAUsableChannel(t *testing.T) {
	for _, channelID := range []string{chPrivate, chArchived, chOther, chMissing} {
		t.Run(channelID, func(t *testing.T) {
			env := newCelebrationEnv(t)
			env.setThanksTeam(channelID, sqlstore.DefaultWeeklySettings())
			env.addPerson(rrTeam, "minji", "12-17", "", true, true)
			env.setClock(env.seoulAt(12, 17, 9, 0))

			require.NoError(t, env.p.postCelebrations(rrTeam, "2026-12-17"), "the day ends")
			require.Empty(t, env.dmsTo(channelID))
			require.True(t, containsLog(env.loggedErrors(), channelID), "the admin can find out why")
			require.Empty(t, env.cel.status(rrTeam, "minjiid", "birthday", 2026), "nothing is claimed")
		})
	}

	env := newCelebrationEnv(t)
	env.mem.mu.Lock()
	s := env.mem.settings[rrTeam]
	s.RecognitionChannelID = nil
	env.mem.settings[rrTeam] = s
	env.mem.mu.Unlock()
	env.addPerson(rrTeam, "minji", "12-17", "", true, true)
	require.NoError(t, env.p.postCelebrations(rrTeam, "2026-12-17"), "no channel is not an error")
	require.Empty(t, env.cards())
}

func TestCelebrationCardsAtTheWeekend(t *testing.T) {
	env := newCelebrationEnv(t)
	env.addPerson(rrTeam, "sat", "12-19", "", true, true)
	env.cel.peopleErr = errors.New("must not be read")
	require.NoError(t, env.p.postCelebrations(rrTeam, "2026-12-19"), "Saturday has nothing to post")
	require.NoError(t, env.p.postCelebrations(rrTeam, "2026-12-20"))
	require.Empty(t, env.cards())
}

func TestCelebrationReadFailureIsRetried(t *testing.T) {
	env := newCelebrationEnv(t)
	env.cel.peopleErr = errors.New("database is down")
	require.ErrorContains(t, env.p.postCelebrations(rrTeam, "2026-12-17"), "database is down")
}

func TestCelebrationsJobIsRegistered(t *testing.T) {
	var job *NotificationJob
	for i := range notificationJobs {
		if notificationJobs[i].Kind == "celebrations" {
			job = &notificationJobs[i]
		}
	}
	require.NotNil(t, job)
	require.False(t, isUncappedNotificationKind("celebrations"), "the job posts in a channel; the daily DM cap never sees it")

	seoul, err := time.LoadLocation("Asia/Seoul")
	require.NoError(t, err)
	on := thanksTeam(sqlstore.DefaultWeeklySettings())
	key, due := job.Schedule.Due(on, time.Date(2026, 12, 17, 9, 0, 0, 0, seoul))
	require.True(t, due)
	require.Equal(t, "2026-12-17", key)
	_, due = job.Schedule.Due(on, time.Date(2026, 12, 17, 8, 55, 0, 0, seoul))
	require.False(t, due)

	off := sqlstore.DefaultWeeklySettings()
	off.CelebrationsEnabled = false
	_, due = job.Schedule.Due(thanksTeam(off), time.Date(2026, 12, 17, 9, 0, 0, 0, seoul))
	require.False(t, due, "a team with celebrations off is not due")
}

// messageHasNoDates checks a log or error string names no date.
func messageHasNoDates(t *testing.T, s string) {
	t.Helper()
	for _, part := range []string{"2026-", "12-17", "2023-"} {
		require.False(t, strings.Contains(s, part), "%q names a date", s)
	}
}
