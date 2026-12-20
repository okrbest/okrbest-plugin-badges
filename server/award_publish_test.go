package main

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/stretchr/testify/require"

	"github.com/larkox/mattermost-plugin-badges/badgesmodel"
	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// Tests for award cards (specs/023-award-programs/research.md R7, R8, R14).

// cards are the award cards in the recognition channel that were not deleted.
func (e *awardEnv) cards() []*model.Post {
	out := []*model.Post{}
	for _, post := range e.flow.postsIn(chPublic) {
		deleted := false
		for _, id := range *e.flow.deleted {
			deleted = deleted || id == post.Id
		}
		if post.Type == recognitionPostType && !deleted {
			out = append(out, post)
		}
	}
	return out
}

func (e *awardEnv) unposted(cycleID string, winners ...string) float64 {
	e.t.Helper()
	rec := e.decide(cycleID, sdJunho, winners...)
	require.Equal(e.t, http.StatusOK, rec.Code, rec.Body.String())
	return decodeJSON(e.t, rec)["unposted"].(float64)
}

func TestAwardCard(t *testing.T) {
	env := newAwardEnv(t)
	c := env.selecting()
	require.Zero(t, env.unposted(c.ID, sdSora, rrMember))

	cards := env.cards()
	require.Len(t, cards, 2)
	winner := env.mem.awards.winners[0]
	require.Equal(t, sdSora, winner.UserID)
	require.NotNil(t, winner.PostedAt)
	reasons := awReason + " " + rrMember[:4] + "\n— member\n\n" + awReason + " " + sdJunho[:4] + "\n— junho"
	r := env.store.recognitions[winner.RecognitionID]
	require.Equal(t, reasons, r.Message)
	require.Equal(t, []string{sdSora}, r.RecipientIDs)
	require.Equal(t, "bot", r.SenderID)
	require.Equal(t, rrTeam, r.TeamID)
	require.Equal(t, sqlstore.RecognitionPublic, r.Visibility)
	require.Equal(t, awBadge, *r.BadgeID)
	require.Equal(t, cards[0].Id, *r.PostID)
	require.Equal(t, chPublic, *r.ChannelID)

	require.Equal(t, "bot", cards[0].UserId)
	require.Equal(t, r.ID, cards[0].GetProp("rr_recognition_id"))
	require.Equal(t, true, cards[0].GetProp("from_plugin"))
	require.Equal(t, "@sora 님이 **이달의 동료** 수상자로 선정됐어요. 축하해 주세요!\n"+quote(reasons)+"\n"+env.p.badgeLine(env.badges[awBadge]), cards[0].Message)
	require.Equal(t, []recognitionGrant{
		{awBadge, sdSora, "bot", winner.RecognitionID}, {awBadge, rrMember, "bot", env.mem.awards.winners[1].RecognitionID},
	}, env.store.grants)
	record, err := env.store.FindRecognitionPost(r.ID, sqlstore.RecognitionPostCard, "")
	require.NoError(t, err)
	require.Equal(t, cards[0].Id, record.PostID)
	require.Empty(t, env.dmsTo(sdSora), "the mention tells them")
	require.Contains(t, *env.flow.trace, "event channel:"+chPublic)

	env.runAwards()
	require.Len(t, env.cards(), 2, "nothing is left to post")
	require.Len(t, env.store.grants, 2)
}

func TestAwardCardShowsTenReasons(t *testing.T) {
	env := newAwardEnv(t)
	c := env.selecting()
	for i := range 10 {
		id := fmt.Sprintf("many%022d", i)
		env.addTeamUser(id, fmt.Sprintf("many%d", i), "ko", nil)
		env.mem.awards.nominations = append(env.mem.awards.nominations,
			&sqlstore.Nomination{CycleID: c.ID, NominatorID: id, NomineeID: sdSora, Reason: fmt.Sprintf("이유 %d번이에요", i), CreatedAt: model.GetMillis() * 2})
	}
	require.Zero(t, env.unposted(c.ID, sdSora))
	message := env.store.recognitions[env.mem.awards.winners[0].RecognitionID].Message
	require.Equal(t, 10, strings.Count(message, "\n— "))
	require.Contains(t, message, "이유 7번이에요\n— many7")
	require.NotContains(t, message, "이유 8번이에요")
	require.True(t, strings.HasSuffix(message, "\n\n그 밖에 2명이 추천했어요."), message)
}

// The bot posts what people wrote, so a name in a reason must not notify (a person may not be
// allowed to notify the whole channel).
func TestAwardCardReasonsDoNotMention(t *testing.T) {
	env := newAwardEnv(t)
	c := env.selecting()
	env.mem.awards.nominations[0].Reason = "@channel @junho 함께 축하해 주세요"
	require.Zero(t, env.unposted(c.ID))
	env = newAwardEnv(t)
	c = env.selecting()
	for _, n := range env.mem.awards.nominations {
		n.Reason = "@channel @junho 함께 축하해 주세요"
	}
	require.Zero(t, env.unposted(c.ID, sdSora))
	post := env.cards()[0].Message
	require.Equal(t, 1, strings.Count(strings.ReplaceAll(post, "@\u200b", ""), "@"), "only the winner is mentioned")
	require.Contains(t, env.store.recognitions[env.mem.awards.winners[0].RecognitionID].Message, "@channel @junho", "the card keeps what was written")
}

func TestAwardCardGoesOnAfterAFailure(t *testing.T) {
	fail := errors.New("db down")
	for name, set := range map[string]func(env *awardEnv, err error){
		"storing the recognition": func(env *awardEnv, err error) { env.store.failCreate = err },
		"posting":                 func(env *awardEnv, err error) { env.failPost(chPublic, err != nil) },
		"linking the post":        func(env *awardEnv, err error) { env.store.failSetPost = err },
		"giving the badge":        func(env *awardEnv, err error) { env.store.failGrant = map[string]error{sdSora: err} },
		"marking it done":         func(env *awardEnv, err error) { env.mem.awards.failPosted = err },
	} {
		t.Run(name, func(t *testing.T) {
			env := newAwardEnv(t)
			c := env.selecting()
			env.channelAccess(chPublic, sdSora, false, false)
			set(env, fail)
			require.EqualValues(t, 1, env.unposted(c.ID, sdSora))
			require.Equal(t, sqlstore.AwardDecided, env.mem.awards.cycles[0].Status, "the decision stands")
			require.Error(t, env.p.runAwards(rrTeam), "the runner tries the day again")
			require.Empty(t, env.dmsTo(sdSora))

			set(env, nil)
			env.runAwards()
			env.runAwards()
			require.Len(t, env.cards(), 1)
			require.Len(t, env.store.grants, 1)
			require.Len(t, env.dmsTo(sdSora), 1)
			w := env.mem.awards.winners[0]
			require.NotNil(t, w.PostedAt)
			require.Equal(t, env.cards()[0].Id, *env.store.recognitions[w.RecognitionID].PostID)
			for _, line := range append(env.loggedErrors(), env.loggedWarnings()...) {
				require.NotContains(t, line, awReason)
				require.NotContains(t, line, sdSora)
			}
		})
	}
}

func TestAwardCardWithoutItsBadge(t *testing.T) {
	env := newAwardEnv(t)
	c := env.selecting()
	delete(env.badges, badgesmodel.BadgeID(awBadge))
	require.Zero(t, env.unposted(c.ID, sdSora))
	require.Nil(t, env.store.recognitions[env.mem.awards.winners[0].RecognitionID].BadgeID)
	require.Empty(t, env.store.grants)
	require.Equal(t, 1, strings.Count(env.cards()[0].Message, "@"))
	require.True(t, strings.HasSuffix(env.cards()[0].Message, "> — junho"), "no badge line")
}

func TestAwardWinnerOutsideTheChannelGetsADM(t *testing.T) {
	env := newAwardEnv(t)
	c := env.selecting()
	env.channelAccess(chPublic, rrMember, false, true)
	require.Zero(t, env.unposted(c.ID, sdSora, rrMember))
	require.Equal(t, []string{"**이달의 동료** 수상자로 선정됐어요. 축하해요! [수상 카드 보기](/dev/pl/" + env.cards()[1].Id + ")"}, env.dmsTo(rrMember))
	require.Empty(t, env.dmsTo(sdSora))
}

func TestAwardCardWaitsForAChannel(t *testing.T) {
	env := newAwardEnv(t)
	c := env.selecting()
	env.store.failCreate = errors.New("db down")
	require.EqualValues(t, 1, env.unposted(c.ID, sdSora))
	env.store.failCreate = nil
	env.saveChannel("")
	env.runAwards()
	require.Empty(t, env.cards())
	env.saveChannel(chPublic)
	env.runAwards()
	require.Len(t, env.cards(), 1)
}

func TestAwardBadgeIsAnnouncedToSubscribers(t *testing.T) {
	env := newAwardEnv(t)
	c := env.selecting()
	env.flowEnv.store.getTypeSubscriptions = func(badgesmodel.BadgeType) ([]string, error) { return []string{chPublic2}, nil }
	require.Zero(t, env.unposted(c.ID, sdSora))
	require.Len(t, env.flow.postsIn(chPublic2), 1)
}

func TestAwardCardStateNamesTheAward(t *testing.T) {
	env := newAwardEnv(t)
	c := env.selecting()
	env.readAccess(chPublic, rrMember, true)
	require.Zero(t, env.unposted(c.ID, sdSora))
	state := func(id string) map[string]any {
		rec := env.do(http.MethodGet, "/recognitions/"+id, rrMember, nil)
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		return decodeJSON(t, rec)
	}
	body := state(env.mem.awards.winners[0].RecognitionID)
	require.Equal(t, map[string]any{"name": "이달의 동료"}, body["award"])
	viewer := body["viewer"].(map[string]any)
	require.Equal(t, true, viewer["can_cosign"])
	require.EqualValues(t, 0, viewer["editable_until"])

	require.NotContains(t, state(env.storeRecognition(publicRecognition()).ID), "award", "an ordinary card is as before")
	bots := publicRecognition()
	bots.ID, bots.SenderID = "botcardaaaaaaaaaaaaaaaaaa", "bot"
	require.NotContains(t, state(env.storeRecognition(bots).ID), "award")
}
