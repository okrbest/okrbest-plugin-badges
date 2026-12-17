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
	mu     sync.Mutex
	people map[string][]sqlstore.CelebrationPerson
	// csvUsers are the people an import can name, in every team.
	csvUsers []sqlstore.CelebrationCSVUser
	// saveBatches counts SaveCelebrationProfiles calls; failBatch makes the next one fail.
	saveBatches int
	failBatch   bool
	profiles    map[string][]sqlstore.CelebrationProfile
	posts       map[sqlstore.CelebrationPostKey]memCelebrationPost
	peopleErr   error
	pruned      []int64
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

func (m *memCelebrationStore) SaveCelebrationProfiles(profiles []sqlstore.CelebrationProfile) error {
	m.mu.Lock()
	m.saveBatches++
	fail := m.failBatch
	m.failBatch = false
	m.mu.Unlock()
	if fail {
		return errors.New("batch failed")
	}
	for _, p := range profiles {
		if err := m.SaveCelebrationProfile(p); err != nil {
			return err
		}
	}
	return nil
}

func (m *memCelebrationStore) CelebrationCSVUsers(teamID string, usernames, emails []string) ([]sqlstore.CelebrationCSVUser, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	want := map[string]bool{}
	for _, v := range append(append([]string{}, usernames...), emails...) {
		want[v] = true
	}
	out := []sqlstore.CelebrationCSVUser{}
	for _, u := range m.csvUsers {
		if want[u.Username] || want[u.Email] {
			out = append(out, u)
		}
	}
	return out, nil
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

func (m *memCelebrationStore) CelebrationPostKeysFor(teamID string, fromYear, toYear int) ([]sqlstore.CelebrationPostKey, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	keys := []sqlstore.CelebrationPostKey{}
	for k := range m.posts {
		if k.TeamID == teamID && k.Year >= fromYear && k.Year <= toYear {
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

// celebrationCycle runs the registered jobs at the given Seoul time, as the runner would.
func (e *celebrationEnv) celebrationCycle(m time.Month, d, h, mi int) {
	e.cycle(e.seoulAt(m, d, h, mi))
}

func (e *celebrationEnv) cardsFor(user string) int {
	n := 0
	for _, c := range e.cards() {
		if c.GetProp("rr_celebration_user_id") == user+"id" {
			n++
		}
	}
	return n
}

func TestCelebrationCycleRunsOncePerDay(t *testing.T) {
	env := newCelebrationEnv(t)
	env.addPerson(rrTeam, "minji", "12-17", "2023-12-17", true, true)

	for _, step := range []struct {
		h, m  int
		cards int
	}{{8, 55, 0}, {9, 0, 2}, {9, 5, 2}, {14, 0, 2}, {23, 55, 2}} {
		env.celebrationCycle(12, 17, step.h, step.m)
		require.Len(t, env.cards(), step.cards, "after the cycle at %02d:%02d", step.h, step.m)
	}
	require.Empty(t, env.dmsTo(chOther), "the team without a recognition channel posts nothing")
}

func TestCelebrationOverlappingCyclesPostOnce(t *testing.T) {
	env := newCelebrationEnv(t)
	env.addPerson(rrTeam, "minji", "12-17", "", true, true)
	env.addPerson(rrTeam, "junho", "12-17", "", true, true)
	at := env.seoulAt(12, 17, 9, 0)
	env.setClock(at)

	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = env.p.postCelebrations(rrTeam, "2026-12-17")
		}()
	}
	wg.Wait()
	require.Equal(t, 1, env.cardsFor("minji"))
	require.Equal(t, 1, env.cardsFor("junho"))
}

func TestCelebrationWeekendCardsAreNotPostedAgain(t *testing.T) {
	env := newCelebrationEnv(t)
	env.addPerson(rrTeam, "sat", "12-19", "", true, true)
	env.celebrationCycle(12, 18, 9, 0)
	require.Equal(t, 1, env.cardsFor("sat"), "posted early on Friday")
	env.celebrationCycle(12, 19, 9, 0)
	env.celebrationCycle(12, 20, 9, 0)
	require.Equal(t, 1, env.cardsFor("sat"), "not again at the weekend")
}

func TestCelebrationNotPostedAgainAfterADateChange(t *testing.T) {
	env := newCelebrationEnv(t)
	env.addPerson(rrTeam, "minji", "12-17", "", true, true)
	env.celebrationCycle(12, 17, 9, 0)
	require.Equal(t, 1, env.cardsFor("minji"))

	m, d := 12, 22
	require.NoError(t, env.cel.SaveCelebrationProfile(sqlstore.CelebrationProfile{
		TeamID: rrTeam, UserID: "minjiid", BirthMonth: &m, BirthDay: &d, UpdatedBy: "hr", UpdatedAt: 2,
	}))
	env.celebrationCycle(12, 22, 9, 0)
	require.Equal(t, 1, env.cardsFor("minji"), "one birthday card a year, even after the date is changed (US1-9)")
}

func TestCelebrationFailedCardIsRetriedAlone(t *testing.T) {
	env := newCelebrationEnv(t)
	env.addPerson(rrTeam, "minji", "12-17", "2023-12-17", true, true)
	env.addPerson(rrTeam, "junho", "12-17", "", true, true)
	failing := true
	env.mu.Lock()
	env.failPost = func(post *model.Post) bool {
		return failing && post.GetProp("rr_celebration_user_id") == "minjiid"
	}
	env.mu.Unlock()
	env.setClock(env.seoulAt(12, 17, 9, 0))

	err := env.p.postCelebrations(rrTeam, "2026-12-17")
	require.EqualError(t, err, "2 of 3 celebration cards failed (first: minjiid, minjiid)")
	messageHasNoDates(t, err.Error())
	require.Equal(t, 1, env.cardsFor("junho"), "one failed card does not hold back the others")
	require.Equal(t, 0, env.cardsFor("minji"))
	require.Empty(t, env.cel.status(rrTeam, "minjiid", "birthday", 2026), "the failed claim is released")

	env.mu.Lock()
	failing = false
	env.mu.Unlock()
	env.celebrationCycle(12, 17, 9, 5)
	require.Equal(t, 2, env.cardsFor("minji"), "the next cycle posts the failed cards")
	require.Equal(t, 1, env.cardsFor("junho"), "and only them")
	for _, line := range append(env.loggedErrors(), env.loggedWarnings()...) {
		messageHasNoDates(t, line)
	}
}

func TestCelebrationFailureErrorNamesFiveAtMost(t *testing.T) {
	env := newCelebrationEnv(t)
	for _, u := range []string{"a", "b", "c", "d", "e", "f"} {
		env.addPerson(rrTeam, u, "12-17", "", true, true)
	}
	env.mu.Lock()
	env.failPost = func(*model.Post) bool { return true }
	env.mu.Unlock()
	env.setClock(env.seoulAt(12, 17, 9, 0))
	require.EqualError(t, env.p.postCelebrations(rrTeam, "2026-12-17"), "6 of 6 celebration cards failed (first: aid, bid, cid, did, eid)")
}

func TestCelebrationDayIsNotPostedLate(t *testing.T) {
	env := newCelebrationEnv(t)
	env.addPerson(rrTeam, "thu", "12-17", "", true, true)
	env.addPerson(rrTeam, "fri", "12-18", "", true, true)
	// The server was down all Thursday.
	env.celebrationCycle(12, 18, 0, 5)
	env.celebrationCycle(12, 18, 9, 0)
	require.Equal(t, 0, env.cardsFor("thu"), "a missed day is not posted the next day")
	require.Equal(t, 1, env.cardsFor("fri"))
}

func TestCelebrationChannelSetLateInTheDay(t *testing.T) {
	env := newCelebrationEnv(t)
	env.addPerson(rrTeam, "wed", "12-16", "", true, true)
	env.addPerson(rrTeam, "thu", "12-17", "", true, true)
	env.mem.mu.Lock()
	s := env.mem.settings[rrTeam]
	s.RecognitionChannelID = nil
	env.mem.settings[rrTeam] = s
	env.mem.mu.Unlock()

	env.celebrationCycle(12, 16, 9, 0)
	env.setThanksTeam(chPublic, sqlstore.DefaultWeeklySettings())
	env.celebrationCycle(12, 16, 10, 0)
	require.Equal(t, 0, env.cardsFor("wed"), "a channel set later in the day does not bring that day back (US1-10)")
	env.celebrationCycle(12, 17, 9, 0)
	require.Equal(t, 1, env.cardsFor("thu"), "cards start on the next day")
}

func TestCelebrationTurnedOnAgainTheSameDay(t *testing.T) {
	env := newCelebrationEnv(t)
	env.addPerson(rrTeam, "minji", "12-17", "", true, true)
	env.setWeekly(func(w *sqlstore.WeeklySettings) { w.CelebrationsEnabled = false })
	env.celebrationCycle(12, 17, 9, 0)
	require.Empty(t, env.cards(), "a team with celebrations off posts nothing")

	env.setWeekly(func(w *sqlstore.WeeklySettings) {})
	env.celebrationCycle(12, 17, 15, 0)
	require.Equal(t, 1, env.cardsFor("minji"), "turned on again the same day, the next cycle posts (US5-3)")
}

func TestCelebrationAnniversaryYearsFollowTheTeam(t *testing.T) {
	env := newCelebrationEnv(t)
	env.addPerson(rrTeam, "two", "", "2024-12-17", false, true)
	env.celebrationCycle(12, 17, 9, 0)
	require.Equal(t, 0, env.cardsFor("two"), "2 years are not marked by default")

	env2 := newCelebrationEnv(t)
	env2.addPerson(rrTeam, "two", "", "2024-12-17", false, true)
	env2.setWeekly(func(w *sqlstore.WeeklySettings) { w.AnniversaryYears = sqlstore.AnniversaryYearsEvery })
	env2.celebrationCycle(12, 17, 9, 0)
	require.Equal(t, 1, env2.cardsFor("two"), "every year")
}

func TestCelebrationStalePendingIsReportedOnce(t *testing.T) {
	env := newCelebrationEnv(t)
	claimedAt := env.seoulAt(12, 17, 9, 2)
	key := sqlstore.CelebrationPostKey{TeamID: rrTeam, UserID: "minjiid", Kind: "birthday", Year: 2026}
	ok, err := env.cel.ClaimCelebrationPost(key, "2026-12-17", claimedAt.UnixMilli())
	require.NoError(t, err)
	require.True(t, ok)

	stale := func() int {
		n := 0
		for _, w := range env.loggedWarnings() {
			if strings.Contains(w, "may not have been posted") {
				n++
			}
		}
		return n
	}
	for _, mi := range []int{5, 30, 55, 60} {
		env.celebrationCycle(12, 17, 9, mi)
	}
	require.Equal(t, 0, stale(), "not before an hour")
	env.celebrationCycle(12, 17, 10, 5)
	require.Equal(t, 1, stale())
	env.celebrationCycle(12, 17, 10, 10)
	env.celebrationCycle(12, 17, 11, 0)
	require.Equal(t, 1, stale(), "reported once")
	require.Equal(t, "pending", env.cel.status(rrTeam, "minjiid", "birthday", 2026), "not posted again")
	for _, w := range env.loggedWarnings() {
		messageHasNoDates(t, w)
	}

	env.cel.mu.Lock()
	last := env.cel.pruned[len(env.cel.pruned)-1]
	env.cel.mu.Unlock()
	require.Equal(t, env.seoulAt(12, 17, 11, 0).Add(-400*24*time.Hour).UnixMilli(), last, "records older than 400 days are deleted")
}

// A failing celebration job leaves the weekly thanks time and the personal weekly summary alone, and
// posts once it recovers (016 FR-019, SC-008).
func TestCelebrationFailureLeavesTheOtherJobsAlone(t *testing.T) {
	env := newCelebrationEnv(t)
	env.addPerson(rrTeam, "minji", "12-14", "", true, true)
	env.setSummary(sdJunho, &sqlstore.WeeklySummary{Count: 1, TopValues: []string{},
		Recent: []sqlstore.WeeklySummaryItem{{SenderID: sdSora, Message: "m"}}})
	env.cel.mu.Lock()
	env.cel.peopleErr = errors.New("database is down")
	env.cel.mu.Unlock()

	env.celebrationCycle(12, 11, 15, 0)
	require.Len(t, env.posts(), 1, "the Friday thanks time opens")
	require.Empty(t, env.cards())
	env.celebrationCycle(12, 14, 9, 0)
	require.Len(t, env.dmsTo(sdJunho), 1, "the Monday summary goes out")
	require.Empty(t, env.cards())
	done, err := env.p.store.NotificationRunFinished("celebrations", rrTeam, "2026-12-14")
	require.NoError(t, err)
	require.False(t, done, "the failed day is tried again")

	env.cel.mu.Lock()
	env.cel.peopleErr = nil
	env.cel.mu.Unlock()
	env.celebrationCycle(12, 14, 9, 5)
	require.Equal(t, 1, env.cardsFor("minji"), "the next cycle posts")
	require.Len(t, env.dmsTo(sdJunho), 1, "the summary is not sent twice")
	require.Len(t, env.posts(), 2, "the thanks time post and the card")
}

// A card names only its own person and kind: no hire date, no birth date, nobody else's dates, and
// no birthday card for someone who did not turn it on (016 FR-016, SC-004).
func TestCelebrationCardsCarryNoOtherDates(t *testing.T) {
	env := newCelebrationEnv(t)
	env.addPerson(rrTeam, "minji", "12-17", "2023-12-17", false, true)
	env.addPerson(rrTeam, "junho", "12-17", "2020-03-03", true, true)
	env.addPerson(rrTeam, "sora", "12-17", "", false, true)
	env.addPerson(rrTeam, "hana", "05-05", "2019-06-06", true, true)
	env.celebrationCycle(12, 17, 9, 0)

	type card struct{ user, kind string }
	var got []card
	for _, c := range env.cards() {
		got = append(got, card{c.GetProp("rr_celebration_user_id").(string), c.GetProp("rr_celebration_kind").(string)})
		keys := []string{}
		for k := range c.GetProps() {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		want := []string{"from_plugin", "rr_celebration_date", "rr_celebration_kind", "rr_celebration_user_id"}
		if c.GetProp("rr_celebration_kind") == celebrationAnniversary {
			want = append(want, "rr_celebration_years")
		}
		require.Equal(t, want, keys)
		require.Equal(t, "2026-12-17", c.GetProp("rr_celebration_date"), "only the celebrated day of this year")
		text := c.Message + fmt.Sprint(c.GetProps())
		for _, d := range []string{"2023", "2020", "2019", "03-03", "06-06", "05-05", "hana", "sora"} {
			require.NotContains(t, text, d)
		}
	}
	require.ElementsMatch(t, []card{{"minjiid", celebrationAnniversary}, {"junhoid", celebrationBirthday}}, got,
		"minji's and sora's birthdays are off; junho's anniversary is not a marked year")
}
