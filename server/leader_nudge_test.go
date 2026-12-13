package main

import (
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// nudgeOrg is 개발본부 (a division) over 개발1팀 and 개발2팀, and 영업팀 on its own. Leaders hold the
// duty "lead": the division head, two co-leaders in 개발1팀, one in 개발2팀 and one in 영업팀.
func nudgeOrg() *orgSnapshot {
	units := []sqlstore.OrgUnit{
		{ID: "div1", Name: "개발본부", Type: orgUnitTypeDivision},
		{ID: "dev1", Name: "개발1팀", Type: "team", ParentID: "div1"},
		{ID: "dev2", Name: "개발2팀", Type: "team", ParentID: "div1"},
		{ID: "sales", Name: "영업팀", Type: "team"},
	}
	profiles := []sqlstore.OrgProfile{
		{UserID: "divhead", UnitID: "div1", DutyID: "lead"},
		{UserID: "lead1", UnitID: "dev1", DutyID: "lead"},
		{UserID: "colead1", UnitID: "dev1", DutyID: "lead"},
		{UserID: "lead2", UnitID: "dev2", DutyID: "lead"},
		{UserID: "lead3", UnitID: "sales", DutyID: "lead"},
		{UserID: "minji", UnitID: "dev1"},
		{UserID: "sora", UnitID: "dev1"},
		{UserID: "junho", UnitID: "dev2"},
		{UserID: "sales1", UnitID: "sales"},
		{UserID: "gone", UnitID: "closed"}, // a unit that is no longer active
		{UserID: "nolead", UnitID: "dev2", DutyID: "member"},
	}
	return newOrgSnapshot(profiles, units, nil, []string{"lead"})
}

func nudgeMembers(ids ...string) []sqlstore.NudgeMember {
	members := make([]sqlstore.NudgeMember, 0, len(ids))
	for i, id := range ids {
		members = append(members, sqlstore.NudgeMember{UserID: id, Username: id, JoinedAt: int64(1000 + i)})
	}
	return members
}

func TestLeaderNudgeLists(t *testing.T) {
	members := nudgeMembers("divhead", "lead1", "colead1", "lead2", "lead3", "minji", "sora", "junho", "sales1", "nounit", "gone", "nolead")
	joined := map[string]int64{}
	for _, m := range members {
		joined[m.UserID] = m.JoinedAt
	}
	entry := func(id, unit string) nudgeEntry {
		return nudgeEntry{UserID: id, Username: id, UnitName: unit, JoinedAt: joined[id]}
	}
	// sora received a public recognition and sales1 a private thanks message; a recognition whose
	// card was deleted is not in this set, so the store leaves such a person out of it (FR-002).
	received := map[string]bool{"sora": true, "sales1": true}

	got := leaderNudgeLists(members, nudgeOrg(), received)

	require.Equal(t, map[string][]nudgeEntry{
		"divhead": {
			entry("colead1", "개발1팀"), entry("lead1", "개발1팀"), entry("minji", "개발1팀"),
			entry("junho", "개발2팀"), entry("lead2", "개발2팀"), entry("nolead", "개발2팀"),
		},
		"lead1":   {entry("colead1", "개발1팀"), entry("minji", "개발1팀")},
		"colead1": {entry("lead1", "개발1팀"), entry("minji", "개발1팀")},
		"lead2":   {entry("junho", "개발2팀"), entry("nolead", "개발2팀")},
		"lead3":   {},
	}, got, "a division covers every unit below it, co-leaders and lower leaders are listed, "+
		"the leader is not, people with no active unit are in no one's list, and the list is sorted by unit then username")
}

func TestLeaderNudgeListsWithoutLeaders(t *testing.T) {
	members := nudgeMembers("lead1", "minji")
	require.Empty(t, leaderNudgeLists(members, nil, nil), "no org data means no leaders")

	noDuties := newOrgSnapshot([]sqlstore.OrgProfile{{UserID: "lead1", UnitID: "dev1", DutyID: "lead"}, {UserID: "minji", UnitID: "dev1"}},
		[]sqlstore.OrgUnit{{ID: "dev1", Name: "개발1팀", Type: "team"}}, nil, nil)
	require.Empty(t, leaderNudgeLists(members, noDuties, nil), "no leader duty chosen means no leaders")

	noUnit := newOrgSnapshot([]sqlstore.OrgProfile{{UserID: "lead1", DutyID: "lead"}, {UserID: "minji", UnitID: "dev1"}},
		[]sqlstore.OrgUnit{{ID: "dev1", Name: "개발1팀", Type: "team"}}, nil, []string{"lead"})
	require.Empty(t, leaderNudgeLists(members, noUnit, nil), "a leader with no unit leads no one")
}

func (m *memWeeklyStore) NudgeMembers(teamID string) ([]sqlstore.NudgeMember, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.memberTeams = append(m.memberTeams, teamID)
	if m.membersErr != nil {
		return nil, m.membersErr
	}
	return append([]sqlstore.NudgeMember{}, m.members[teamID]...), nil
}

// lnID makes a 26-character user ID from a short name.
func lnID(name string) string {
	return name + strings.Repeat("a", 26-len(name))
}

// nudgeEnv is rrTeam on the default settings, with org data: 개발1팀 led by junho (Korean) and
// 개발2팀 led by sora (English). The clock is Monday 2026-12-07 10:00 in Seoul, in ISO week 50.
type nudgeEnv struct {
	*thanksEnv
	now time.Time
}

func newNudgeEnv(t *testing.T) *nudgeEnv {
	t.Helper()
	env := &nudgeEnv{thanksEnv: newThanksEnv(t)}
	env.mem.mu.Lock()
	env.mem.org = memOrg{
		available: true,
		units: []sqlstore.OrgUnit{
			{ID: "dev1", Name: "개발1팀", Type: "team"},
			{ID: "dev2", Name: "개발2팀", Type: "team"},
		},
		leaderDuties: map[string][]string{rrTeam: {"lead"}},
	}
	env.mem.mu.Unlock()
	env.weekly.mu.Lock()
	env.weekly.members = map[string][]sqlstore.NudgeMember{}
	env.weekly.mu.Unlock()
	env.now = time.Date(2026, 12, 7, 10, 0, 0, 0, env.seoul)
	env.setClock(env.now)
	env.addMember(sdJunho, "junho", "dev1", "lead", 0)
	env.addMember(sdSora, "sora", "dev2", "lead", 0)
	return env
}

// addMember puts the person in rrTeam with an org profile. joinedDaysAgo 0 means no join time.
func (e *nudgeEnv) addMember(userID, username, unitID, dutyID string, joinedDaysAgo time.Duration) {
	var joinedAt int64
	if joinedDaysAgo > 0 {
		joinedAt = e.now.Add(-joinedDaysAgo * 24 * time.Hour).UnixMilli()
	}
	e.mem.mu.Lock()
	e.mem.org.profiles = append(e.mem.org.profiles, sqlstore.OrgProfile{UserID: userID, UnitID: unitID, DutyID: dutyID})
	e.mem.mu.Unlock()
	e.weekly.mu.Lock()
	e.weekly.members[rrTeam] = append(e.weekly.members[rrTeam], sqlstore.NudgeMember{UserID: userID, Username: username, JoinedAt: joinedAt})
	e.weekly.mu.Unlock()
}

func (e *nudgeEnv) received(userIDs ...string) {
	e.weekly.mu.Lock()
	defer e.weekly.mu.Unlock()
	e.weekly.recipients = append(e.weekly.recipients, userIDs...)
}

func TestLeaderNudgeMessage(t *testing.T) {
	env := newNudgeEnv(t)
	env.addMember(lnID("minji"), "minji", "dev1", "", 400)
	env.addMember(lnID("newbie"), "newbie", "dev1", "", 12)
	env.addMember(lnID("nojoin"), "nojoin", "dev1", "", 0)
	env.addMember(lnID("taeho"), "taeho", "dev2", "", 12)
	env.addMember(lnID("veteran"), "veteran", "dev2", "", 30)
	env.addMember(lnID("sora2"), "sora2", "dev1", "", 3)
	env.received(lnID("sora2"))

	require.NoError(t, env.p.sendLeaderNudges(rrTeam, "2026-W50"))

	dms := env.dmsTo(sdJunho)
	require.Len(t, dms, 1)
	require.Equal(t, "지난 30일 동안 칭찬을 받지 못한 팀원이 3명 있어요.\n"+
		"- @minji (개발1팀)\n"+
		"- @newbie (개발1팀, 합류 12일)\n"+
		"- @nojoin (개발1팀)\n"+
		"이번 주에 이분들의 일을 살펴보고 `/칭찬`(또는 `/kudos`)으로 알아봐 주세요.\n\n"+
		"이 알림은 설정 > 칭찬에서 끌 수 있어요.", dms[0].Message, "no join days when the host has no join time")
	require.Equal(t, "bot", dms[0].UserId)

	dms = env.dmsTo(sdSora)
	require.Len(t, dms, 1)
	require.Equal(t, "Teammates with no recognition in the last 30 days: 2\n"+
		"- @taeho (개발2팀, joined 12 days ago)\n"+
		"- @veteran (개발2팀)\n"+
		"Take a look at their work this week and recognize them with `/kudos`.\n\n"+
		"You can turn off this notification in Settings > Recognition.", dms[0].Message,
		"the leader's language; 30 days or more is no longer new")

	from := env.now.Add(-30 * 24 * time.Hour).UnixMilli()
	require.Equal(t, [][2]int64{{from, env.now.UnixMilli()}}, env.weekly.recipientRanges, "the last 30 days up to now")
	require.Equal(t, "sent", env.notes.status(rrTeam, sdJunho, "leader_nudge", "2026-W50"))
}

func TestLeaderNudgeShowsTwentyPeople(t *testing.T) {
	env := newNudgeEnv(t)
	for i := 0; i < 21; i++ {
		name := fmt.Sprintf("m%02d", i)
		env.addMember(lnID(name), name, "dev1", "", 0)
	}

	require.NoError(t, env.p.sendLeaderNudges(rrTeam, "2026-W50"))
	dms := env.dmsTo(sdJunho)
	require.Len(t, dms, 1)
	lines := strings.Split(dms[0].Message, "\n")
	require.Equal(t, "지난 30일 동안 칭찬을 받지 못한 팀원이 21명 있어요.", lines[0], "the first line counts everyone")
	require.Equal(t, "- @m00 (개발1팀)", lines[1])
	require.Equal(t, "- @m19 (개발1팀)", lines[20])
	require.Equal(t, "외 1명", lines[21])
	require.NotContains(t, dms[0].Message, "@m20")
}

func TestLeaderNudgeSkipsLeadersWithEmptyLists(t *testing.T) {
	env := newNudgeEnv(t)
	env.addMember(lnID("minji"), "minji", "dev1", "", 0)
	env.addMember(lnID("taeho"), "taeho", "dev2", "", 0)
	env.received(lnID("taeho"))

	require.NoError(t, env.p.sendLeaderNudges(rrTeam, "2026-W50"))
	require.Len(t, env.dmsTo(sdJunho), 1)
	require.Empty(t, env.dmsTo(sdSora), "everyone in sora's scope was recognized (FR-004)")
	require.Empty(t, env.notes.status(rrTeam, sdSora, "leader_nudge", "2026-W50"), "no record either")
}

func TestLeaderNudgeWithoutOrgData(t *testing.T) {
	env := newNudgeEnv(t)
	env.addMember(lnID("minji"), "minji", "dev1", "", 0)
	env.mem.mu.Lock()
	env.mem.org.available = false
	env.mem.mu.Unlock()

	require.NoError(t, env.p.sendLeaderNudges(rrTeam, "2026-W50"), "no org data is not an error")
	require.Empty(t, env.dmsTo(sdJunho))
	require.Empty(t, env.weekly.recipientTeams, "nothing more is looked up")
}

func TestLeaderNudgeRespectsTheOffSetting(t *testing.T) {
	env := newNudgeEnv(t)
	env.addMember(lnID("minji"), "minji", "dev1", "", 0)
	env.setPref(sdJunho, "leader_nudge", "off")

	require.NoError(t, env.p.sendLeaderNudges(rrTeam, "2026-W50"))
	require.Empty(t, env.dmsTo(sdJunho))
	require.Equal(t, "skipped_off", env.notes.status(rrTeam, sdJunho, "leader_nudge", "2026-W50"), "SC-003")
}

func TestLeaderNudgeJobIsRegistered(t *testing.T) {
	for _, job := range notificationJobs {
		if job.Kind == "leader_nudge" {
			return
		}
	}
	t.Fatal("leader_nudge is not registered")
}

func (e *nudgeEnv) at(d, h, m int) time.Time {
	return time.Date(2026, 12, d, h, m, 0, 0, e.seoul)
}

func TestLeaderNudgeCycleSendsOncePerPeriod(t *testing.T) {
	env := newNudgeEnv(t)
	env.addMember(lnID("minji"), "minji", "dev1", "", 0)

	env.cycle(env.at(7, 9, 55))
	require.Empty(t, env.dmsTo(sdJunho), "before 10:00")
	env.cycle(env.at(7, 10, 0))
	require.Len(t, env.dmsTo(sdJunho), 1)
	env.cycle(env.at(7, 10, 5))
	env.cycle(env.at(7, 23, 55))
	require.Len(t, env.dmsTo(sdJunho), 1, "once in the period (US1-8)")
	env.cycle(env.at(14, 10, 0))
	require.Len(t, env.dmsTo(sdJunho), 1, "week 51 is odd (US1-7)")
	env.cycle(env.at(21, 10, 0))
	require.Len(t, env.dmsTo(sdJunho), 2, "week 52 is even")
	require.Empty(t, env.dmsTo(sdSora), "sora's scope has no one")
}

func TestLeaderNudgeOverlappingRunsSendOnce(t *testing.T) {
	env := newNudgeEnv(t)
	env.addMember(lnID("minji"), "minji", "dev1", "", 0)
	env.addMember(lnID("taeho"), "taeho", "dev2", "", 0)

	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			env.p.runNotificationJob(leaderNudgeJob(), rrTeam, env.now)
		}()
	}
	wg.Wait()
	require.Len(t, env.dmsTo(sdJunho), 1, "runs on several servers at once still send once (US1-8)")
	require.Len(t, env.dmsTo(sdSora), 1)
}

func TestLeaderNudgeOnlyOnTheDay(t *testing.T) {
	env := newNudgeEnv(t)
	env.addMember(lnID("minji"), "minji", "dev1", "", 0)

	// The server was down all Monday.
	env.cycle(env.at(8, 0, 0))
	require.Empty(t, env.dmsTo(sdJunho), "the period is skipped (FR-006)")
}

func TestLeaderNudgeTurnedBackOnTheSameDay(t *testing.T) {
	env := newNudgeEnv(t)
	env.addMember(lnID("minji"), "minji", "dev1", "", 0)
	off := sqlstore.DefaultWeeklySettings()
	off.LeaderNudgeEnabled = false
	env.setThanksTeam(chPublic, off)

	env.cycle(env.at(7, 10, 0))
	require.Empty(t, env.dmsTo(sdJunho), "turned off for the team (US3-2)")
	require.NotContains(t, env.weekly.memberTeams, rrTeam, "no one is looked up")

	env.setThanksTeam(chPublic, sqlstore.DefaultWeeklySettings())
	env.cycle(env.at(7, 10, 5))
	require.Len(t, env.dmsTo(sdJunho), 1, "turned back on the same day, the next cycle sends (US3-3)")
}

func TestLeaderNudgeFailureForOneLeaderDoesNotStopOthers(t *testing.T) {
	env := newNudgeEnv(t)
	env.addMember(lnID("minji"), "minji", "dev1", "", 0)
	env.addMember(lnID("taeho"), "taeho", "dev2", "", 0)
	env.mu.Lock()
	env.dmFail[sdJunho] = true
	env.mu.Unlock()

	err := env.p.sendLeaderNudges(rrTeam, "2026-W50")
	require.Error(t, err, "the next cycle tries again")
	require.ErrorContains(t, err, "1 of 2 leader nudges failed")
	require.ErrorContains(t, err, sdJunho)
	require.Len(t, env.dmsTo(sdSora), 1, "the other leader still gets theirs (US4-1)")

	env.mu.Lock()
	env.dmFail[sdJunho] = false
	env.mu.Unlock()
	require.NoError(t, env.p.sendLeaderNudges(rrTeam, "2026-W50"))
	require.Len(t, env.dmsTo(sdJunho), 1)
	require.Len(t, env.dmsTo(sdSora), 1, "not sent twice")
}

func TestLeaderNudgeErrorNamesOnlyTheFirstFailures(t *testing.T) {
	env := newNudgeEnv(t)
	env.addMember(lnID("minji"), "minji", "dev1", "", 0)
	for i := 0; i < 7; i++ {
		id := lnID(fmt.Sprintf("lead%d", i))
		env.addTeamUser(id, fmt.Sprintf("lead%d", i), "ko", nil)
		env.mu.Lock()
		env.dmFail[id] = true
		env.mu.Unlock()
	}
	for i := 0; i < 7; i++ {
		env.addMember(lnID(fmt.Sprintf("lead%d", i)), fmt.Sprintf("lead%d", i), "dev2", "lead", 0)
	}

	err := env.p.sendLeaderNudges(rrTeam, "2026-W50")
	require.ErrorContains(t, err, "7 of 9 leader nudges failed")
	named := 0
	for i := 0; i < 7; i++ {
		if strings.Contains(err.Error(), lnID(fmt.Sprintf("lead%d", i))) {
			named++
		}
	}
	require.Equal(t, 5, named, "the error names a few leaders, not all of them")
}
