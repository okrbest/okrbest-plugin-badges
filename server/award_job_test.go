package main

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// Tests for the daily award job (specs/023-award-programs/research.md R4, R5).

const (
	awStarted = "**이달의 동료** 추천을 시작했어요. 1월 10일까지 함께 축하하고 싶은 동료를 추천해 주세요.\n> 서로 도운 동료\n칭찬 패널의 시상 탭에서 추천할 수 있어요."
	awEnding  = "**이달의 동료** 추천이 내일(1월 10일) 끝나요. 아직 추천하지 않았다면 동료를 떠올려 보세요.\n칭찬 패널의 시상 탭에서 추천할 수 있어요."
)

func (e *awardEnv) runAwards() {
	e.t.Helper()
	require.NoError(e.t, e.p.runAwards(rrTeam))
}

func TestAwardsJobIsScheduled(t *testing.T) {
	for _, job := range notificationJobs {
		if job.Kind == awardsKind {
			require.Equal(t, Daily{Hour: 9}, job.Schedule)
			return
		}
	}
	t.Fatal("the awards job is not registered")
}

func TestAwardsJobOpensAndAnnounces(t *testing.T) {
	env := newAwardEnv(t)
	p := env.addProgram(nil)
	env.at("2026-12-31", 9)
	env.runAwards()
	require.Empty(t, env.mem.awards.cycles, "not started")

	env.at("2027-01-01", 9)
	env.runAwards()
	env.runAwards()
	require.Len(t, env.mem.awards.cycles, 1)
	c := env.mem.awards.cycles[0]
	require.Equal(t, []string{"2027-01-01", "2027-01-10"}, []string{c.StartsOn, c.EndsOn})
	require.Equal(t, awardNominateUntil(awardDate(t, "2027-01-10"), env.seoul), c.NominateUntil)
	require.Equal(t, []string{awStarted}, env.awardPosts(chPublic), "announced once")
	post := env.flow.postsIn(chPublic)[0]
	require.Equal(t, "bot", post.UserId)
	require.Equal(t, true, post.GetProp("from_plugin"))
	require.Equal(t, c.ID, post.GetProp("rr_award_cycle_id"))
	require.Equal(t, "start", post.GetProp("rr_award_kind"))

	env.at("2027-02-01", 9)
	env.runAwards()
	require.Len(t, env.mem.awards.cycles, 2)
	require.Equal(t, p.ID, env.mem.awards.cycles[1].ProgramID)
}

func TestAwardsJobSkipsPastPeriods(t *testing.T) {
	env := newAwardEnv(t)
	env.addProgram(nil)
	env.at("2027-03-04", 9)
	env.runAwards()
	require.Len(t, env.mem.awards.cycles, 1, "late but still open; January and February are gone")
	require.Equal(t, "2027-03-01", env.mem.awards.cycles[0].StartsOn)
	require.Len(t, env.awardPosts(chPublic), 1)
}

func TestAwardsJobReminds(t *testing.T) {
	env := newAwardEnv(t)
	env.addProgram(nil)
	env.runAwards()
	env.at("2027-01-08", 9)
	env.runAwards()
	require.Len(t, env.awardPosts(chPublic), 1)
	env.at("2027-01-09", 9)
	env.runAwards()
	env.runAwards()
	require.Equal(t, []string{awStarted, awEnding}, env.awardPosts(chPublic), "reminded once, the day before the last")
	require.Equal(t, "reminder", env.flow.postsIn(chPublic)[1].GetProp("rr_award_kind"))
	env.at("2027-01-10", 9)
	env.runAwards()
	require.Len(t, env.awardPosts(chPublic), 2)
}

func TestAwardsJobDoesNotRemindInShortPeriods(t *testing.T) {
	env := newAwardEnv(t)
	env.addProgram(func(p *sqlstore.AwardProgram) { p.EndOn = "2027-01-02" })
	env.addProgram(func(p *sqlstore.AwardProgram) { p.EndOn = "2027-01-01" })
	for _, day := range []string{"2027-01-01", "2027-01-02", "2027-01-03"} {
		env.at(day, 9)
		env.runAwards()
	}
	require.Len(t, env.awardPosts(chPublic), 2, "only the two announcements")
}

// A start announced late, on the day a reminder is due, is not followed by a reminder that day.
func TestAwardsJobDoesNotRemindOnTheDayItAnnounces(t *testing.T) {
	env := newAwardEnv(t)
	env.addProgram(nil)
	env.at("2027-01-09", 9)
	env.runAwards()
	env.runAwards()
	require.Equal(t, []string{awStarted}, env.awardPosts(chPublic))
}

func TestAwardsJobWithoutAChannel(t *testing.T) {
	for _, channel := range []string{"", chArchived, chPrivate, chMissing} {
		t.Run(channel, func(t *testing.T) {
			env := newAwardEnv(t)
			env.saveChannel(channel)
			env.addProgram(nil)
			env.runAwards()
			require.Len(t, env.mem.awards.cycles, 1, "the cycle opens")
			require.Empty(t, *env.flow.posts)

			env.saveChannel(chPublic)
			env.at("2027-01-03", 9)
			env.runAwards()
			require.Equal(t, []string{awStarted}, env.awardPosts(chPublic), "announced when the channel is back")
		})
	}
}

func TestAwardsJobNeverAnnouncesAfterTheDeadline(t *testing.T) {
	env := newAwardEnv(t)
	env.saveChannel("")
	env.addProgram(nil)
	env.runAwards()
	env.saveChannel(chPublic)
	env.at("2027-01-11", 9)
	env.runAwards()
	require.Empty(t, env.awardPosts(chPublic))
}

func TestAwardsJobTriesAFailedPostAgain(t *testing.T) {
	env := newAwardEnv(t)
	env.addProgram(nil)
	env.failPost(chPublic, true)
	err := env.p.runAwards(rrTeam)
	require.Error(t, err, "the next cycle runs it again")
	require.NotContains(t, err.Error(), "서로 도운")
	require.Nil(t, env.mem.awards.cycles[0].AnnouncedAt)
	env.failPost(chPublic, false)
	env.runAwards()
	require.Equal(t, []string{awStarted}, env.awardPosts(chPublic))
}

func TestAwardsJobAfterAProgramEnds(t *testing.T) {
	env := newAwardEnv(t)
	p := env.addProgram(nil)
	env.runAwards()
	require.NoError(t, env.mem.EndAwardProgram(rrTeam, p.ID, rrAdmin, 5))
	env.at("2027-01-09", 9)
	env.runAwards()
	require.Len(t, env.awardPosts(chPublic), 2, "the open cycle goes on")
	env.at("2027-02-01", 9)
	env.runAwards()
	require.Len(t, env.mem.awards.cycles, 1, "no new cycle")
}

func TestAwardAnnouncementNamesTheScope(t *testing.T) {
	env := newAwardEnv(t)
	unit := "divisionaaaaaaaaaaaaaaaaaa"
	env.mem.org = memOrg{available: true, units: []sqlstore.OrgUnit{{ID: unit, Name: "개발본부", Type: "division"}}}
	env.addProgram(func(p *sqlstore.AwardProgram) { p.ScopeUnitID, p.Description = &unit, "" })
	env.runAwards()
	require.Equal(t, []string{"**이달의 동료** 추천을 시작했어요. 1월 10일까지 함께 축하하고 싶은 동료를 추천해 주세요.\n추천 대상: 개발본부\n칭찬 패널의 시상 탭에서 추천할 수 있어요."},
		env.awardPosts(chPublic))
}

func TestAwardsJobWithNoPrograms(t *testing.T) {
	env := newAwardEnv(t)
	env.runAwards()
	require.Empty(t, *env.flow.posts)
	require.Empty(t, env.loggedErrors())
}

const awSelect = "**이달의 동료** 추천이 끝났어요. 2명이 추천을 받았어요. 칭찬 패널의 시상 탭에서 수상자를 정해 주세요."

// committeeCycle has two people nominated and junho, the admin and a guest on its committee.
func (e *awardEnv) committeeCycle() *sqlstore.AwardCycle {
	e.t.Helper()
	c := e.openCycle(func(p *sqlstore.AwardProgram) { p.CommitteeIDs = []string{sdJunho, rrAdmin, sdGuest} })
	for _, n := range [][2]string{{rrMember, sdSora}, {sdJunho, sdSora}, {sdSora, rrMember}} {
		require.Equal(e.t, 200, e.nominate(c.ID, n[0], n[1], awReason).Code)
	}
	e.at("2027-01-11", 9)
	return c
}

func TestAwardsJobTellsTheCommittee(t *testing.T) {
	env := newAwardEnv(t)
	c := env.committeeCycle()
	env.runAwards()
	env.runAwards()
	for who, want := range map[string][]string{sdJunho: {awSelect}, rrAdmin: {awSelect}, sdGuest: {}, sdSora: {}} {
		require.Equal(t, want, env.dmsTo(who), who)
	}
	require.Equal(t, sqlstore.AwardOpen, env.mem.awards.cycles[0].Status)
	require.NotNil(t, c.NotifiedAt)
}

func TestAwardsJobTriesAFailedCommitteeNoticeAgain(t *testing.T) {
	env := newAwardEnv(t)
	c := env.committeeCycle()
	env.failPost("dm-"+sdJunho, true)
	env.runAwards()
	require.NotNil(t, c.NotifiedAt, "one of them was told")
	require.Equal(t, []string{awSelect}, env.dmsTo(rrAdmin))

	env = newAwardEnv(t)
	c = env.committeeCycle()
	env.failPost("dm-"+sdJunho, true)
	env.failPost("dm-"+rrAdmin, true)
	require.Error(t, env.p.runAwards(rrTeam))
	require.Nil(t, c.NotifiedAt, "no one was told")
	env.failPost("dm-"+sdJunho, false)
	env.failPost("dm-"+rrAdmin, false)
	env.runAwards()
	require.Equal(t, []string{awSelect}, env.dmsTo(sdJunho))
}

func TestAwardsJobWaitsForACommittee(t *testing.T) {
	env := newAwardEnv(t)
	c := env.committeeCycle()
	env.mem.awards.programs[0].CommitteeIDs = []string{sdGuest, sdInactive}
	env.runAwards()
	require.Nil(t, c.NotifiedAt, "no one could be told")
	env.mem.awards.programs[0].CommitteeIDs = []string{sdJunho}
	env.at("2027-01-12", 9)
	env.runAwards()
	require.Equal(t, []string{awSelect}, env.dmsTo(sdJunho), "told the day after someone was named")
}

func TestAwardsJobClosesAnEmptyCycle(t *testing.T) {
	env := newAwardEnv(t)
	c := env.openCycle(nil)
	env.at("2027-01-10", 9)
	env.runAwards()
	require.Equal(t, sqlstore.AwardOpen, c.Status)
	env.at("2027-01-11", 9)
	env.runAwards()
	require.Equal(t, sqlstore.AwardNoAward, c.Status)
	require.Nil(t, c.DecidedBy)
	require.Empty(t, env.dmsTo(sdJunho))
	require.Len(t, env.awardPosts(chPublic), 1, "nothing more in the channel")
}

func TestAwardsJobClosesWithoutAChannel(t *testing.T) {
	env := newAwardEnv(t)
	c := env.openCycle(nil)
	env.saveChannel("")
	env.at("2027-01-11", 9)
	env.runAwards()
	require.Equal(t, sqlstore.AwardNoAward, c.Status)
}
