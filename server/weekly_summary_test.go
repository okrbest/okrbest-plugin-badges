package main

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

func (m *memWeeklyStore) WeeklySummaryRecipients(teamID string, from, to int64) ([]string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.recipientRanges = append(m.recipientRanges, [2]int64{from, to})
	m.recipientTeams = append(m.recipientTeams, teamID)
	return append([]string{}, m.recipients...), nil
}

func (m *memWeeklyStore) WeeklyFeedbackReceivers(_ string, _, _ int64) ([]string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]string{}, m.feedbackReceivers...), nil
}

func (m *memWeeklyStore) WeeklySummaryFor(_, userID string, _, _ int64, limit int) (*sqlstore.WeeklySummary, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := m.summaryErr[userID]; err != nil {
		return nil, err
	}
	s, ok := m.summaries[userID]
	if !ok {
		return &sqlstore.WeeklySummary{TopValues: []string{}, Recent: []sqlstore.WeeklySummaryItem{}}, nil
	}
	out := *s
	if len(out.Recent) > limit {
		out.Recent = out.Recent[:limit]
	}
	return &out, nil
}

func (e *thanksEnv) setSummary(userID string, s *sqlstore.WeeklySummary) {
	e.weekly.mu.Lock()
	defer e.weekly.mu.Unlock()
	e.weekly.recipients = append(e.weekly.recipients, userID)
	e.weekly.summaries[userID] = s
}

// monday9 is 2026-12-07 09:00 in Seoul, when last week's summaries go out.
func (e *thanksEnv) monday9() time.Time {
	at := time.Date(2026, 12, 7, 9, 0, 0, 0, e.seoul)
	e.setClock(at)
	return at
}

func TestWeeklySummaryMessage(t *testing.T) {
	env := newThanksEnv(t)
	env.monday9()
	long := strings.Repeat("가", 100)
	env.setSummary(sdJunho, &sqlstore.WeeklySummary{
		Count:     2,
		TopValues: []string{"협업", "고객 중심"},
		Recent: []sqlstore.WeeklySummaryItem{
			{SenderID: sdSora, Message: "발표 준비를 도와줘서 고마워요\n둘째 줄", CreatedAt: 2},
			{SenderID: "missingaaaaaaaaaaaaaaaaaaa", CosignCount: 2, Message: long, CreatedAt: 1},
		},
	})

	require.NoError(t, env.p.sendWeeklySummaries(rrTeam, "2026-W50"))
	dms := env.dmsTo(sdJunho)
	require.Len(t, dms, 1)
	require.Equal(t, "지난주 받은 칭찬 2건이에요.\n"+
		"많이 받은 가치: 협업, 고객 중심\n\n"+
		"- @sora: 발표 준비를 도와줘서 고마워요\n"+
		"- 알 수 없는 사람 외 2명: "+strings.Repeat("가", 80)+"…\n"+
		"모든 칭찬은 칭찬 패널에서 볼 수 있어요.\n\n"+
		"이 알림은 설정 > 칭찬에서 끌 수 있어요.", dms[0].Message)
	require.Equal(t, "bot", dms[0].UserId)
}

func TestWeeklySummaryMessageWithMore(t *testing.T) {
	env := newThanksEnv(t)
	env.monday9()
	recent := []sqlstore.WeeklySummaryItem{}
	for i := 0; i < 5; i++ {
		recent = append(recent, sqlstore.WeeklySummaryItem{SenderID: sdJunho, Message: "thanks", CreatedAt: int64(10 - i)})
	}
	env.setSummary(sdSora, &sqlstore.WeeklySummary{Count: 7, TopValues: []string{}, Recent: recent})

	require.NoError(t, env.p.sendWeeklySummaries(rrTeam, "2026-W50"))
	dms := env.dmsTo(sdSora)
	require.Len(t, dms, 1)
	require.Equal(t, "Recognitions you received last week: 7\n\n"+
		strings.Repeat("- @junho: thanks\n", 5)+
		"See 2 more in the recognition panel.\n\n"+
		"You can turn off this notification in Settings > Recognition.", dms[0].Message,
		"no values line; the person's language")
}

func TestWeeklySummaryCountsFeedback(t *testing.T) {
	env := newThanksEnv(t)
	env.monday9()
	env.setSummary(sdJunho, &sqlstore.WeeklySummary{Count: 1, FeedbackCount: 2, TopValues: []string{},
		Recent: []sqlstore.WeeklySummaryItem{{SenderID: sdSora, Message: "고마워요", CreatedAt: 1}}})
	env.setSummary(sdSora, &sqlstore.WeeklySummary{FeedbackCount: 1, TopValues: []string{}, Recent: []sqlstore.WeeklySummaryItem{}})
	env.weekly.mu.Lock()
	env.weekly.recipients = []string{sdJunho}
	env.weekly.feedbackReceivers = []string{sdJunho, sdSora}
	env.weekly.mu.Unlock()

	require.NoError(t, env.p.sendWeeklySummaries(rrTeam, "2026-W50"))
	junho := env.dmsTo(sdJunho)
	require.Len(t, junho, 1)
	require.Equal(t, "지난주 받은 칭찬 1건이에요.\n\n"+
		"- @sora: 고마워요\n"+
		"모든 칭찬은 칭찬 패널에서 볼 수 있어요.\n\n"+
		"피드백 2개를 받았어요. 칭찬 패널의 피드백 탭에서 볼 수 있어요.\n\n"+
		"이 알림은 설정 > 칭찬에서 끌 수 있어요.", junho[0].Message)
	sora := env.dmsTo(sdSora)
	require.Len(t, sora, 1)
	require.Equal(t, "Feedback you received last week: 1. See it in the Feedback tab of the recognition panel.\n\n"+
		"You can turn off this notification in Settings > Recognition.", sora[0].Message, "feedback alone, without the recognition lines")
}

func TestWeeklySummaryGoesOnlyToRecipients(t *testing.T) {
	env := newThanksEnv(t)
	at := env.monday9()
	env.setSummary(sdJunho, &sqlstore.WeeklySummary{Count: 1, TopValues: []string{},
		Recent: []sqlstore.WeeklySummaryItem{{SenderID: sdSora, Message: "m"}}})

	require.NoError(t, env.p.sendWeeklySummaries(rrTeam, "2026-W50"))
	require.Len(t, env.dmsTo(sdJunho), 1)
	require.Empty(t, env.dmsTo(sdSora), "SC-004")
	lastMonday := time.Date(2026, 11, 30, 0, 0, 0, 0, env.seoul)
	thisMonday := time.Date(2026, 12, 7, 0, 0, 0, 0, env.seoul)
	require.Equal(t, [][2]int64{{lastMonday.UnixMilli(), thisMonday.UnixMilli()}}, env.weekly.recipientRanges,
		"last week in the team's time, from %s", at)
}

func TestWeeklySummaryRespectsTheOffSetting(t *testing.T) {
	env := newThanksEnv(t)
	env.monday9()
	env.setPref(sdJunho, "weekly_summary", "off")
	env.setSummary(sdJunho, &sqlstore.WeeklySummary{Count: 1, TopValues: []string{},
		Recent: []sqlstore.WeeklySummaryItem{{SenderID: sdSora, Message: "m"}}})

	require.NoError(t, env.p.sendWeeklySummaries(rrTeam, "2026-W50"))
	require.Empty(t, env.dmsTo(sdJunho))
	require.Equal(t, "skipped_off", env.notes.status(rrTeam, sdJunho, "weekly_summary", "2026-W50"))
}

func TestWeeklySummaryFailureForOneDoesNotStopOthers(t *testing.T) {
	env := newThanksEnv(t)
	env.monday9()
	item := []sqlstore.WeeklySummaryItem{{SenderID: rrMember, Message: "m"}}
	env.setSummary(sdJunho, &sqlstore.WeeklySummary{Count: 1, TopValues: []string{}, Recent: item})
	env.setSummary(sdSora, &sqlstore.WeeklySummary{Count: 1, TopValues: []string{}, Recent: item})
	env.mu.Lock()
	env.dmFail[sdJunho] = true
	env.mu.Unlock()
	env.weekly.mu.Lock()
	env.weekly.summaryErr[sdSora] = errors.New("database is down")
	env.weekly.mu.Unlock()
	env.setSummary(ntNadia, &sqlstore.WeeklySummary{Count: 1, TopValues: []string{}, Recent: item})

	err := env.p.sendWeeklySummaries(rrTeam, "2026-W50")
	require.Error(t, err, "the next cycle tries again")
	require.ErrorContains(t, err, "database is down")
	require.Len(t, env.dmsTo(ntNadia), 1, "the others still get theirs")

	env.mu.Lock()
	env.dmFail[sdJunho] = false
	env.mu.Unlock()
	env.weekly.mu.Lock()
	delete(env.weekly.summaryErr, sdSora)
	env.weekly.mu.Unlock()
	require.NoError(t, env.p.sendWeeklySummaries(rrTeam, "2026-W50"))
	require.Len(t, env.dmsTo(sdJunho), 1)
	require.Len(t, env.dmsTo(sdSora), 1)
	require.Len(t, env.dmsTo(ntNadia), 1, "not sent twice")
}

func TestWeeklySummaryCycle(t *testing.T) {
	env := newThanksEnv(t)
	env.setSummary(sdJunho, &sqlstore.WeeklySummary{Count: 1, TopValues: []string{},
		Recent: []sqlstore.WeeklySummaryItem{{SenderID: sdSora, Message: "m"}}})
	at := func(d, h, m int) time.Time { return time.Date(2026, 12, d, h, m, 0, 0, env.seoul) }

	env.cycle(at(7, 8, 55))
	require.Empty(t, env.dmsTo(sdJunho))
	env.cycle(at(7, 9, 0))
	require.Len(t, env.dmsTo(sdJunho), 1)
	env.cycle(at(7, 9, 5))
	require.Len(t, env.dmsTo(sdJunho), 1)
}

func TestWeeklySummaryOnlyOnMonday(t *testing.T) {
	env := newThanksEnv(t)
	env.setSummary(sdJunho, &sqlstore.WeeklySummary{Count: 1, TopValues: []string{},
		Recent: []sqlstore.WeeklySummaryItem{{SenderID: sdSora, Message: "m"}}})

	// The server was down on Monday. (It is still Monday in the other team's New York.)
	env.cycle(time.Date(2026, 12, 8, 0, 0, 0, 0, env.seoul))
	require.Empty(t, env.dmsTo(sdJunho))
	require.NotContains(t, env.weekly.recipientTeams, rrTeam)
	require.Contains(t, env.weekly.recipientTeams, rrOtherTeamID, "each team follows its own day")
}

func TestWeeklySummaryTurnedOffForTheTeam(t *testing.T) {
	env := newThanksEnv(t)
	w := sqlstore.DefaultWeeklySettings()
	w.WeeklySummaryEnabled = false
	env.setThanksTeam(chPublic, w)
	env.setSummary(sdJunho, &sqlstore.WeeklySummary{Count: 1, TopValues: []string{},
		Recent: []sqlstore.WeeklySummaryItem{{SenderID: sdSora, Message: "m"}}})

	env.cycle(time.Date(2026, 12, 7, 9, 0, 0, 0, env.seoul))
	require.Empty(t, env.dmsTo(sdJunho))
	require.NotContains(t, env.weekly.recipientTeams, rrTeam, "no one is looked up")
}

func TestWeeklySummaryJobIsRegistered(t *testing.T) {
	for _, job := range notificationJobs {
		if job.Kind == "weekly_summary" {
			return
		}
	}
	t.Fatal("weekly_summary is not registered")
}

func TestWeeklySummaryNamesTheAward(t *testing.T) {
	env := newThanksEnv(t)
	env.monday9()
	env.setSummary(sdJunho, &sqlstore.WeeklySummary{Count: 3, TopValues: []string{}, Recent: []sqlstore.WeeklySummaryItem{
		{SenderID: "bot", Award: "이달의 동료", Message: "장애를 막아 줬어요\n— sora", CreatedAt: 3},
		{SenderID: "bot", Award: "올해의 동료", CosignCount: 2, Message: "든든했어요", CreatedAt: 2},
		{SenderID: sdSora, Message: "고마워요", CreatedAt: 1},
	}})
	require.NoError(t, env.p.sendWeeklySummaries(rrTeam, "2026-W50"))
	text := env.dmsTo(sdJunho)[0].Message
	require.Contains(t, text, "- 이달의 동료: 장애를 막아 줬어요\n- 올해의 동료 외 2명: 든든했어요\n- @sora: 고마워요\n")
}
