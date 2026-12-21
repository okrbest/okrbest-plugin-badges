package main

import (
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/stretchr/testify/require"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// memWeeklyStore answers the weekly queries with set results and records the ranges asked for.
type memWeeklyStore struct {
	mu       sync.Mutex
	stats    sqlstore.ThanksTimeStats
	statsErr error
	ranges   [][2]int64

	// Personal weekly summary fakes (weekly_summary_test.go).
	recipients      []string
	recipientRanges [][2]int64
	recipientTeams  []string
	summaries       map[string]*sqlstore.WeeklySummary
	summaryErr      map[string]error
	// Feedback receivers for the weekly summary (025 R14).
	feedbackReceivers []string

	// Leader nudge fakes (leader_nudge_test.go).
	members     map[string][]sqlstore.NudgeMember
	membersErr  error
	memberTeams []string
}

func (m *memWeeklyStore) ThanksTimeStats(_ string, from, to int64) (*sqlstore.ThanksTimeStats, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.ranges = append(m.ranges, [2]int64{from, to})
	if m.statsErr != nil {
		return nil, m.statsErr
	}
	stats := m.stats
	return &stats, nil
}

func (m *memWeeklyStore) asked() [][2]int64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([][2]int64(nil), m.ranges...)
}

// weeklyStoreMix adds the weekly fake to the notification test stores.
type weeklyStoreMix struct {
	notificationStoreMix
	weekly *memWeeklyStore
}

func (s weeklyStoreMix) ThanksTimeStats(teamID string, from, to int64) (*sqlstore.ThanksTimeStats, error) {
	return s.weekly.ThanksTimeStats(teamID, from, to)
}

func (s weeklyStoreMix) WeeklySummaryRecipients(teamID string, from, to int64) ([]string, error) {
	return s.weekly.WeeklySummaryRecipients(teamID, from, to)
}

func (s weeklyStoreMix) WeeklyFeedbackReceivers(teamID string, from, to int64) ([]string, error) {
	return s.weekly.WeeklyFeedbackReceivers(teamID, from, to)
}

func (s weeklyStoreMix) NudgeMembers(teamID string) ([]sqlstore.NudgeMember, error) {
	return s.weekly.NudgeMembers(teamID)
}

func (s weeklyStoreMix) WeeklySummaryFor(teamID, userID string, from, to int64, limit int) (*sqlstore.WeeklySummary, error) {
	return s.weekly.WeeklySummaryFor(teamID, userID, from, to, limit)
}

type thanksEnv struct {
	*gateEnv
	weekly *memWeeklyStore
	seoul  *time.Location
}

// newThanksEnv sets up rrTeam with the default thanks time (Friday 15:00 to 18:00, Seoul) posting
// in chPublic. The other team has no recognition channel.
func newThanksEnv(t *testing.T) *thanksEnv {
	t.Helper()
	env := newRunnerEnv(t)
	weekly := &memWeeklyStore{
		stats:     sqlstore.ThanksTimeStats{TopValues: []string{}},
		summaries: map[string]*sqlstore.WeeklySummary{}, summaryErr: map[string]error{},
	}
	env.p.store = weeklyStoreMix{env.p.store.(notificationStoreMix), weekly}
	seoul, err := time.LoadLocation("Asia/Seoul")
	require.NoError(t, err)
	e := &thanksEnv{gateEnv: env, weekly: weekly, seoul: seoul}
	e.setThanksTeam(chPublic, sqlstore.DefaultWeeklySettings())
	return e
}

func (e *thanksEnv) setThanksTeam(channelID string, w sqlstore.WeeklySettings) {
	e.mem.mu.Lock()
	defer e.mem.mu.Unlock()
	e.mem.settings[rrTeam] = sqlstore.TeamRecognitionSettings{
		TeamID: rrTeam, RecognitionChannelID: &channelID, Timezone: "Asia/Seoul", Weekly: &w,
	}
}

// friday sets the clock to 2026-12-11 (a Friday) at the given Seoul time.
func (e *thanksEnv) friday(h, m int) time.Time {
	at := time.Date(2026, 12, 11, h, m, 0, 0, e.seoul)
	e.setClock(at)
	return at
}

func (e *thanksEnv) posts() []*model.Post {
	return e.dmsTo(chPublic)
}

func TestThanksTimeStartPost(t *testing.T) {
	env := newThanksEnv(t)
	env.friday(15, 0)

	require.NoError(t, env.p.postThanksTime(rrTeam, thanksTimeStart))
	posts := env.posts()
	require.Len(t, posts, 1)
	require.Equal(t, "bot", posts[0].UserId)
	require.Equal(t, chPublic, posts[0].ChannelId)
	require.Equal(t, true, posts[0].GetProp("from_plugin"))
	require.Equal(t, "🙌 주간 감사 타임이에요. 이번 주 고마웠던 동료에게 `/칭찬`(또는 `/kudos`)으로 칭찬을 보내 보세요. 18:00에 이번 주 요약을 올릴게요.", posts[0].Message)
	require.Empty(t, env.weekly.asked(), "the start post counts nothing")
}

func TestThanksTimeProgressPost(t *testing.T) {
	env := newThanksEnv(t)
	now := env.friday(17, 10)
	env.weekly.stats = sqlstore.ThanksTimeStats{Recognitions: 4, Participants: 3, TopValues: []string{"Ownership"}}

	require.NoError(t, env.p.postThanksTime(rrTeam, thanksTimeProgress))
	posts := env.posts()
	require.Len(t, posts, 1)
	require.Equal(t, "지금까지 감사 타임에 3명이 칭찬 4건을 나눴어요. 18:00에 마감해요.", posts[0].Message)
	start := time.Date(2026, 12, 11, 15, 0, 0, 0, env.seoul)
	require.Equal(t, [][2]int64{{start.UnixMilli(), now.UnixMilli()}}, env.weekly.asked(), "from the start until now")
}

func TestThanksTimeClosePost(t *testing.T) {
	env := newThanksEnv(t)
	env.friday(18, 5)
	env.weekly.stats = sqlstore.ThanksTimeStats{Recognitions: 5, Participants: 4, TopValues: []string{"Ownership", "Customer focus"}}

	require.NoError(t, env.p.postThanksTime(rrTeam, thanksTimeClose))
	posts := env.posts()
	require.Len(t, posts, 1)
	require.Equal(t, "이번 주 칭찬 요약: 칭찬 5건, 참여한 사람 4명\n많이 나온 가치: Ownership, Customer focus", posts[0].Message)
	monday := time.Date(2026, 12, 7, 0, 0, 0, 0, env.seoul)
	end := time.Date(2026, 12, 11, 18, 0, 0, 0, env.seoul)
	require.Equal(t, [][2]int64{{monday.UnixMilli(), end.UnixMilli()}}, env.weekly.asked(), "from Monday 0:00 until the end")
}

// A close judged due late on a Sunday can be posted after midnight. It still counts the week of
// the thanks time, not the new week.
func TestThanksTimeClosePostAfterMidnightCountsTheThanksTimeWeek(t *testing.T) {
	env := newThanksEnv(t)
	w := sqlstore.DefaultWeeklySettings()
	w.ThanksTimeWeekday, w.ThanksTimeStartMinute, w.ThanksTimeEndMinute = int(time.Sunday), 22*60, 23*60+50
	env.setThanksTeam(chPublic, w)
	env.setClock(time.Date(2026, 12, 14, 0, 0, 30, 0, env.seoul)) // Monday, just after midnight

	require.NoError(t, env.p.postThanksTime(rrTeam, thanksTimeClose))
	monday := time.Date(2026, 12, 7, 0, 0, 0, 0, env.seoul)
	end := time.Date(2026, 12, 13, 23, 50, 0, 0, env.seoul)
	require.Equal(t, [][2]int64{{monday.UnixMilli(), end.UnixMilli()}}, env.weekly.asked(),
		"from the Monday of the thanks time's week until its end")
}

// A progress post that slips past midnight counts from the thanks time's start, not the new day's.
func TestThanksTimeProgressPostAfterMidnightCountsFromTheStart(t *testing.T) {
	env := newThanksEnv(t)
	w := sqlstore.DefaultWeeklySettings()
	w.ThanksTimeWeekday, w.ThanksTimeStartMinute, w.ThanksTimeEndMinute = int(time.Friday), 21*60, 23*60+50
	env.setThanksTeam(chPublic, w)
	now := time.Date(2026, 12, 12, 0, 0, 30, 0, env.seoul) // Saturday, just after midnight
	env.setClock(now)

	require.NoError(t, env.p.postThanksTime(rrTeam, thanksTimeProgress))
	start := time.Date(2026, 12, 11, 21, 0, 0, 0, env.seoul)
	require.Equal(t, [][2]int64{{start.UnixMilli(), now.UnixMilli()}}, env.weekly.asked())
}

func TestThanksTimeClosePostWithNothing(t *testing.T) {
	env := newThanksEnv(t)
	env.friday(18, 5)

	require.NoError(t, env.p.postThanksTime(rrTeam, thanksTimeClose))
	posts := env.posts()
	require.Len(t, posts, 1, "the summary goes out even with no recognitions")
	require.Equal(t, "이번 주 칭찬 요약: 칭찬 0건, 참여한 사람 0명", posts[0].Message, "no values line")
}

func TestThanksTimeUnusableChannel(t *testing.T) {
	for _, channelID := range []string{chPrivate, chArchived, chOther, chMissing} {
		t.Run(channelID, func(t *testing.T) {
			env := newThanksEnv(t)
			env.setThanksTeam(channelID, sqlstore.DefaultWeeklySettings())
			env.friday(18, 5)

			require.NoError(t, env.p.postThanksTime(rrTeam, thanksTimeClose), "the stage ends for the week")
			require.Empty(t, env.dmsTo(channelID))
			require.Empty(t, env.weekly.asked())
			require.True(t, containsLog(env.loggedErrors(), channelID), "the admin can find out why")
		})
	}
}

func TestThanksTimeFailuresAreRetried(t *testing.T) {
	env := newThanksEnv(t)
	env.friday(18, 5)

	env.weekly.mu.Lock()
	env.weekly.statsErr = errors.New("database is down")
	env.weekly.mu.Unlock()
	require.ErrorContains(t, env.p.postThanksTime(rrTeam, thanksTimeClose), "database is down")
	require.Empty(t, env.posts())

	env.weekly.mu.Lock()
	env.weekly.statsErr = nil
	env.weekly.mu.Unlock()
	env.mu.Lock()
	env.dmFail[chPublic] = true
	env.mu.Unlock()
	require.Error(t, env.p.postThanksTime(rrTeam, thanksTimeClose), "a failed post is retried")
}

// cycle runs the registered jobs at the given time, as the runner would.
func (e *thanksEnv) cycle(at time.Time) {
	e.setClock(at)
	e.p.runNotificationCycle(notificationJobs, at)
}

func (e *thanksEnv) postCount() int {
	return len(e.posts())
}

func TestThanksTimeCycleRunsEachStageOnce(t *testing.T) {
	env := newThanksEnv(t)
	at := func(d, h, m int) time.Time { return time.Date(2026, 12, d, h, m, 0, 0, env.seoul) }

	for _, step := range []struct {
		at    time.Time
		posts int
	}{
		{at(11, 14, 55), 0},
		{at(11, 15, 0), 1},
		{at(11, 15, 5), 1},
		{at(11, 16, 55), 1},
		{at(11, 17, 0), 2},
		{at(11, 17, 5), 2},
		{at(11, 18, 0), 3},
		{at(11, 18, 5), 3},
		{at(11, 23, 55), 3},
		{at(12, 0, 0), 3},
		{at(13, 15, 0), 3},
	} {
		env.cycle(step.at)
		require.Equal(t, step.posts, env.postCount(), "after the cycle at %s", step.at.Format("Mon 15:04"))
	}
	require.Empty(t, env.dmsTo(chOther), "the team without a recognition channel posts nothing")
}

func TestThanksTimeCycleAfterTheDayPostsNothing(t *testing.T) {
	env := newThanksEnv(t)

	env.cycle(time.Date(2026, 12, 12, 0, 0, 0, 0, env.seoul)) // Saturday: the server was down on Friday
	env.cycle(time.Date(2026, 12, 14, 18, 0, 0, 0, env.seoul))
	require.Zero(t, env.postCount())
}

func TestThanksTimeCycleLateInTheDayPostsOnlyTheClose(t *testing.T) {
	env := newThanksEnv(t)

	env.cycle(time.Date(2026, 12, 11, 19, 0, 0, 0, env.seoul)) // the server came back after the end
	posts := env.posts()
	require.Len(t, posts, 1)
	require.Contains(t, posts[0].Message, "이번 주 칭찬 요약")
}

func TestThanksTimeCycleFollowsAChangedTime(t *testing.T) {
	env := newThanksEnv(t)
	at := func(h, m int) time.Time { return time.Date(2026, 12, 11, h, m, 0, 0, env.seoul) }

	env.cycle(at(15, 0))
	require.Equal(t, 1, env.postCount())

	// The admin moves today's session to 16:00-20:00 after the start post.
	w := sqlstore.DefaultWeeklySettings()
	w.ThanksTimeStartMinute, w.ThanksTimeEndMinute = 16*60, 20*60
	env.setThanksTeam(chPublic, w)

	env.cycle(at(16, 0))
	require.Equal(t, 1, env.postCount(), "the start does not post again")
	env.cycle(at(17, 0))
	require.Equal(t, 1, env.postCount(), "progress follows the new start")
	env.cycle(at(18, 0))
	require.Equal(t, 2, env.postCount())
	require.Contains(t, env.posts()[1].Message, "20:00")
	env.cycle(at(19, 55))
	require.Equal(t, 2, env.postCount(), "close follows the new end")
	env.cycle(at(20, 0))
	require.Equal(t, 3, env.postCount())
	end := at(20, 0).UnixMilli()
	asked := env.weekly.asked()
	require.Equal(t, end, asked[len(asked)-1][1], "the week's summary runs until the new end")
}

func TestThanksTimeCycleFollowsAChangedTimeZone(t *testing.T) {
	env := newThanksEnv(t)

	env.cycle(time.Date(2026, 12, 11, 15, 0, 0, 0, env.seoul))
	require.Equal(t, 1, env.postCount())

	settings := env.mem.settings[rrTeam]
	settings.Timezone = "UTC"
	env.mem.mu.Lock()
	env.mem.settings[rrTeam] = settings
	env.mem.mu.Unlock()

	env.cycle(time.Date(2026, 12, 11, 18, 0, 0, 0, env.seoul)) // 09:00 UTC
	require.Equal(t, 1, env.postCount(), "the stages now follow UTC")
	env.cycle(time.Date(2026, 12, 11, 17, 0, 0, 0, time.UTC))
	require.Equal(t, 2, env.postCount(), "progress at 17:00 UTC")
	env.cycle(time.Date(2026, 12, 11, 18, 0, 0, 0, time.UTC))
	require.Equal(t, 3, env.postCount(), "close at 18:00 UTC")
}

func TestThanksTimeJobsAreRegistered(t *testing.T) {
	kinds := map[string]NotificationSchedule{}
	for _, job := range notificationJobs {
		kinds[job.Kind] = job.Schedule
	}
	require.Equal(t, thanksTimeSchedule{Stage: thanksTimeStart}, kinds["thanks_time_start"])
	require.Equal(t, thanksTimeSchedule{Stage: thanksTimeProgress}, kinds["thanks_time_progress"])
	require.Equal(t, thanksTimeSchedule{Stage: thanksTimeClose}, kinds["thanks_time_close"])
	require.NoError(t, validateNotificationJobs(notificationJobs))
}

const thanksTeamID = "thanksteamaaaaaaaaaaaaaaaa"

// thanksTeam is a team with a recognition channel and the given weekly settings.
func thanksTeam(w sqlstore.WeeklySettings) *sqlstore.TeamRecognitionSettings {
	channelID := "thankschannelaaaaaaaaaaaaa"
	return &sqlstore.TeamRecognitionSettings{
		TeamID: thanksTeamID, RecognitionChannelID: &channelID, Timezone: "Asia/Seoul", Weekly: &w,
	}
}

func TestThanksTimeStageWindows(t *testing.T) {
	seoul, err := time.LoadLocation("Asia/Seoul")
	require.NoError(t, err)
	// 2026-12-11 is a Friday; the default thanks time is Friday 15:00 to 18:00.
	at := func(d, h, mi int) time.Time { return time.Date(2026, 12, d, h, mi, 0, 0, seoul) }
	team := thanksTeam(sqlstore.DefaultWeeklySettings())

	for _, tc := range []struct {
		name                   string
		now                    time.Time
		start, progress, close bool
	}{
		{"a minute before the start", at(11, 14, 59), false, false, false},
		{"at the start", at(11, 15, 0), true, false, false},
		{"just before two hours", at(11, 16, 59), true, false, false},
		{"two hours in", at(11, 17, 0), true, true, false},
		{"a minute before the end", at(11, 17, 59), true, true, false},
		{"at the end", at(11, 18, 0), false, false, true},
		{"last minute of the day", at(11, 23, 59), false, false, true},
		{"the next day", at(12, 0, 0), false, false, false},
		{"another weekday", at(10, 15, 30), false, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for stage, want := range map[thanksTimeStage]bool{
				thanksTimeStart: tc.start, thanksTimeProgress: tc.progress, thanksTimeClose: tc.close,
			} {
				key, due := thanksTimeSchedule{Stage: stage}.Due(team, tc.now)
				require.Equal(t, "2026-W50", key)
				require.Equal(t, want, due, "stage %d", stage)
			}
		})
	}
}

func TestThanksTimeSkipsProgressForShortSessions(t *testing.T) {
	seoul, err := time.LoadLocation("Asia/Seoul")
	require.NoError(t, err)
	progress := thanksTimeSchedule{Stage: thanksTimeProgress}

	for _, length := range []int{60, 120} {
		w := sqlstore.DefaultWeeklySettings()
		w.ThanksTimeEndMinute = w.ThanksTimeStartMinute + length
		team := thanksTeam(w)
		for m := w.ThanksTimeStartMinute; m < 1440; m++ {
			_, due := progress.Due(team, time.Date(2026, 12, 11, m/60, m%60, 0, 0, seoul))
			require.False(t, due, "a %d-minute session has no progress post (minute %d)", length, m)
		}
	}

	w := sqlstore.DefaultWeeklySettings()
	w.ThanksTimeEndMinute = w.ThanksTimeStartMinute + 121
	_, due := progress.Due(thanksTeam(w), time.Date(2026, 12, 11, 17, 0, 0, 0, seoul))
	require.True(t, due, "121 minutes leaves one minute for it")
}

func TestThanksTimeNeedsTheTeamReady(t *testing.T) {
	seoul, err := time.LoadLocation("Asia/Seoul")
	require.NoError(t, err)
	friday1730 := time.Date(2026, 12, 11, 17, 30, 0, 0, seoul)
	friday1830 := time.Date(2026, 12, 11, 18, 30, 0, 0, seoul)

	off := sqlstore.DefaultWeeklySettings()
	off.ThanksTimeEnabled = false
	noChannel := thanksTeam(sqlstore.DefaultWeeklySettings())
	noChannel.RecognitionChannelID = nil
	empty := ""
	emptyChannel := thanksTeam(sqlstore.DefaultWeeklySettings())
	emptyChannel.RecognitionChannelID = &empty
	unsaved := thanksTeam(sqlstore.DefaultWeeklySettings())
	unsaved.Weekly = nil

	for name, team := range map[string]*sqlstore.TeamRecognitionSettings{
		"turned off": thanksTeam(off), "no channel": noChannel, "empty channel": emptyChannel,
	} {
		for _, stage := range []thanksTimeStage{thanksTimeStart, thanksTimeProgress, thanksTimeClose} {
			_, due := thanksTimeSchedule{Stage: stage}.Due(team, friday1730)
			require.False(t, due, "%s, stage %d", name, stage)
			_, due = thanksTimeSchedule{Stage: stage}.Due(team, friday1830)
			require.False(t, due, "%s, stage %d", name, stage)
		}
	}

	_, due := thanksTimeSchedule{Stage: thanksTimeClose}.Due(unsaved, friday1830)
	require.True(t, due, "settings without weekly values use the defaults")
}
