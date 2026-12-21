package main

import (
	"testing"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/stretchr/testify/require"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// Tests for the vote in the daily award job (specs/024-award-voting/research.md R2, R3, R14).

const (
	awVoteStarted = "**이달의 동료** 추천을 시작했어요. 1월 10일까지 함께 축하하고 싶은 동료를 추천해 주세요.\n추천이 끝나면 1월 13일까지 투표해요.\n> 서로 도운 동료\n칭찬 패널의 시상 탭에서 추천할 수 있어요."
	awVote        = "**이달의 동료** 투표를 시작했어요. 추천받은 동료 가운데 한 명에게 1월 13일까지 투표해 주세요.\n칭찬 패널의 시상 탭에서 투표할 수 있어요."
	awVoteSelect  = "**이달의 동료** 투표가 끝났어요. 2명이 후보였고 1명이 투표했어요. 칭찬 패널의 시상 탭에서 득표수를 보고 수상자를 정해 주세요."
)

// voteCycle is committeeCycle with a three-day vote: two people nominated, the clock at the end
// of nominations.
func (e *awardEnv) voteCycle() *sqlstore.AwardCycle {
	e.t.Helper()
	c := e.openCycle(func(p *sqlstore.AwardProgram) {
		p.CommitteeIDs = []string{sdJunho, rrAdmin, sdGuest}
		p.VoteDays = model.NewPointer(3)
	})
	for _, n := range [][2]string{{rrMember, sdSora}, {sdJunho, sdSora}, {sdSora, rrMember}} {
		require.Equal(e.t, 200, e.nominate(c.ID, n[0], n[1], awReason).Code)
	}
	e.at("2027-01-11", 9)
	return c
}

func TestAwardStatusVoting(t *testing.T) {
	until := int64(300)
	c := &sqlstore.AwardCycle{Status: sqlstore.AwardOpen, NominateUntil: 100, VoteUntil: &until}
	for now, want := range map[int64]string{99: "nominating", 100: "voting", 299: "voting", 300: "selecting"} {
		require.Equal(t, want, awardStatus(c, now), now)
		require.Equal(t, now >= 300, now >= awardDecidableAt(c), now)
	}
	c.VoteUntil = nil
	require.Equal(t, "selecting", awardStatus(c, 100), "committee selection has no vote")
	require.Equal(t, int64(100), awardDecidableAt(c))
}

func TestAwardsJobAnnouncesTheVoteOnce(t *testing.T) {
	env := newAwardEnv(t)
	c := env.voteCycle()
	require.Equal(t, []string{awVoteStarted}, env.awardPosts(chPublic), "the start says when the vote ends")
	env.runAwards()
	env.runAwards()
	require.Equal(t, []string{awVoteStarted, awVote}, env.awardPosts(chPublic))
	post := env.flow.postsIn(chPublic)[1]
	require.Equal(t, c.ID, post.GetProp("rr_award_cycle_id"))
	require.Equal(t, "vote", post.GetProp("rr_award_kind"))
	require.NotNil(t, c.VoteAnnouncedAt)
	require.Empty(t, env.dmsTo(sdJunho), "the committee waits for the vote")
	require.Nil(t, c.NotifiedAt)

	env.at("2027-01-12", 9)
	require.NoError(t, env.mem.SaveVote(sqlstore.AwardVote{CycleID: c.ID, VoterID: sdJunho, NomineeID: sdSora, UpdatedAt: 5}))
	env.runAwards()
	require.Len(t, env.awardPosts(chPublic), 2)
	require.Empty(t, env.dmsTo(sdJunho))

	env.at("2027-01-14", 9)
	env.runAwards()
	env.runAwards()
	for who, want := range map[string][]string{sdJunho: {awVoteSelect}, rrAdmin: {awVoteSelect}, sdGuest: {}, sdSora: {}} {
		require.Equal(t, want, env.dmsTo(who), who)
	}
	require.Len(t, env.awardPosts(chPublic), 2, "nothing more in the channel")
	require.Equal(t, sqlstore.AwardOpen, c.Status)
}

func TestAwardsJobHasNoVoteWithoutNominations(t *testing.T) {
	env := newAwardEnv(t)
	c := env.openCycle(func(p *sqlstore.AwardProgram) { p.VoteDays = model.NewPointer(3) })
	env.at("2027-01-11", 9)
	env.runAwards()
	require.Equal(t, sqlstore.AwardNoAward, c.Status)
	require.Nil(t, c.VoteAnnouncedAt)
	require.Len(t, env.awardPosts(chPublic), 1, "only the start")
}

func TestAwardsJobAnnouncesTheVoteWhenTheChannelIsBack(t *testing.T) {
	env := newAwardEnv(t)
	c := env.voteCycle()
	env.saveChannel("")
	env.runAwards()
	require.Nil(t, c.VoteAnnouncedAt)
	env.saveChannel(chPublic)
	env.at("2027-01-13", 9)
	env.runAwards()
	require.Equal(t, []string{awVoteStarted, awVote}, env.awardPosts(chPublic))
}

// A vote that ended while nothing ran is not announced; the committee is told (R14).
func TestAwardsJobSkipsAVoteThatEnded(t *testing.T) {
	env := newAwardEnv(t)
	c := env.voteCycle()
	env.at("2027-01-14", 9)
	env.runAwards()
	require.Nil(t, c.VoteAnnouncedAt)
	require.Equal(t, []string{awVoteStarted}, env.awardPosts(chPublic))
	require.Equal(t, []string{"**이달의 동료** 투표가 끝났어요. 2명이 후보였고 0명이 투표했어요. 칭찬 패널의 시상 탭에서 득표수를 보고 수상자를 정해 주세요."}, env.dmsTo(sdJunho))
}
