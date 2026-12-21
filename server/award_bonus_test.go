package main

import (
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/stretchr/testify/require"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// Tests for showing the award bonus on the card, the DM and the history
// (specs/024-award-voting/research.md R8, R10, contracts/messages.md).

// bonusSelecting is selecting() for a program with a 50P bonus in a team with points on.
func (e *awardEnv) bonusSelecting(showOnCard bool) *sqlstore.AwardCycle {
	e.t.Helper()
	settings, err := e.mem.GetTeamRecognitionSettings(rrTeam)
	require.NoError(e.t, err)
	settings.Points.Enabled, settings.Points.ShowOnCard = true, showOnCard
	require.NoError(e.t, e.mem.SaveTeamRecognitionSettings(settings))
	c := e.openCycle(func(p *sqlstore.AwardProgram) {
		p.CommitteeIDs, p.BonusPoints = []string{sdJunho, rrAdmin}, 50
	})
	for _, n := range [][2]string{{rrAdmin, sdJunho}, {sdSora, rrMember}, {rrMember, sdSora}} {
		require.Equal(e.t, http.StatusOK, e.nominate(c.ID, n[0], n[1], awReason+" "+n[0][:4]).Code)
	}
	e.at("2027-01-11", 10)
	return c
}

func (e *awardEnv) cardAward(recognitionID string) any {
	e.t.Helper()
	e.readAccess(chPublic, rrMember, true)
	rec := e.do(http.MethodGet, "/recognitions/"+recognitionID, rrMember, nil)
	require.Equal(e.t, http.StatusOK, rec.Code, rec.Body.String())
	return decodeJSON(e.t, rec)["award"]
}

func TestAwardCardShowsTheBonus(t *testing.T) {
	env := newAwardEnv(t)
	c := env.bonusSelecting(true)
	env.channelAccess(chPublic, rrMember, false, true)
	require.Zero(t, env.unposted(c.ID, sdSora, rrMember))

	cards := env.cards()
	require.Len(t, cards, 2)
	lines := strings.Split(cards[0].Message, "\n")
	require.Equal(t, "@sora 님이 **이달의 동료** 수상자로 선정됐어요. 축하해 주세요!", lines[0])
	require.Equal(t, "보너스 50P를 받았어요.", lines[1])
	require.Equal(t, []string{"**이달의 동료** 수상자로 선정됐어요. 축하해요! [수상 카드 보기](/dev/pl/" + cards[1].Id + ")\n보너스 50P를 받았어요."}, env.dmsTo(rrMember))
	require.Equal(t, map[string]any{"name": "이달의 동료", "bonus_points": float64(50)}, env.cardAward(env.mem.awards.winners[0].RecognitionID))
}

// The card follows the team's card setting; the winner's DM always says what they got (FR-018).
func TestAwardBonusFollowsTheCardSetting(t *testing.T) {
	env := newAwardEnv(t)
	c := env.bonusSelecting(false)
	env.channelAccess(chPublic, rrMember, false, true)
	require.Zero(t, env.unposted(c.ID, sdSora, rrMember))

	for _, card := range env.cards() {
		require.NotContains(t, card.Message, "보너스")
	}
	require.Len(t, env.dmsTo(rrMember), 1)
	require.True(t, strings.HasSuffix(env.dmsTo(rrMember)[0], "\n보너스 50P를 받았어요."))
	require.Equal(t, map[string]any{"name": "이달의 동료"}, env.cardAward(env.mem.awards.winners[0].RecognitionID))
}

func TestAwardBonusLeavesTheCardWhenPointsTurnOff(t *testing.T) {
	env := newAwardEnv(t)
	c := env.bonusSelecting(true)
	require.Zero(t, env.unposted(c.ID, sdSora))
	settings, err := env.mem.GetTeamRecognitionSettings(rrTeam)
	require.NoError(t, err)
	settings.Points.Enabled = false
	require.NoError(t, env.mem.SaveTeamRecognitionSettings(settings))
	require.Equal(t, map[string]any{"name": "이달의 동료"}, env.cardAward(env.mem.awards.winners[0].RecognitionID))
}

// A cycle decided with points off paid nothing, so nothing is shown.
func TestAwardCardWithoutAPaidBonus(t *testing.T) {
	env := newAwardEnv(t)
	c := env.bonusSelecting(true)
	settings, err := env.mem.GetTeamRecognitionSettings(rrTeam)
	require.NoError(t, err)
	settings.Points.Enabled = false
	require.NoError(t, env.mem.SaveTeamRecognitionSettings(settings))
	env.channelAccess(chPublic, rrMember, false, true)
	require.Zero(t, env.unposted(c.ID, sdSora, rrMember))
	settings.Points.Enabled = true
	require.NoError(t, env.mem.SaveTeamRecognitionSettings(settings))

	require.NotContains(t, env.cards()[0].Message, "보너스")
	require.NotContains(t, env.dmsTo(rrMember)[0], "보너스")
	require.Equal(t, map[string]any{"name": "이달의 동료"}, env.cardAward(env.mem.awards.winners[0].RecognitionID))
}

func awardBonusEntry() *sqlstore.PointEntry {
	return &sqlstore.PointEntry{ID: "l1aaaaaaaaaaaaaaaaaaaaaaaa", Kind: sqlstore.PointKindAwardBonus, Delta: 50,
		ActorID: model.NewPointer(sdJunho), AwardName: model.NewPointer("이달의 동료"), CreatedAt: 1000}
}

// The history names the award and not who decided it (contracts/api.md).
func TestMyPointsShowAnAwardBonus(t *testing.T) {
	env := newCardEnv(t)
	env.turnPointsOn(t)
	env.addPointEntry(rrMember, awardBonusEntry())
	entries := decodeJSON(t, env.do(http.MethodGet, pointsMePath(rrTeam, ""), rrMember, nil))["entries"].([]any)
	require.Equal(t, []any{map[string]any{
		"id": "l1aaaaaaaaaaaaaaaaaaaaaaaa", "kind": "award_bonus", "delta": float64(50), "actor_id": nil,
		"recognition_id": nil, "permalink": nil, "award_name": "이달의 동료", "created_at": float64(1000),
	}}, entries)
}

func TestPersonPointsShowAnAwardBonus(t *testing.T) {
	env := newPointsAdminEnv(t)
	env.turnPointsOn(t)
	env.addPointEntry(rrMember, awardBonusEntry())
	rec := env.do(http.MethodGet, personPointsPath(rrTeam, rrMember, ""), rrAdmin, nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Equal(t, []any{map[string]any{
		"id": "l1aaaaaaaaaaaaaaaaaaaaaaaa", "kind": "award_bonus", "delta": float64(50), "actor_id": nil,
		"recognition_id": nil, "permalink": nil, "private": false, "award_name": "이달의 동료", "created_at": float64(1000),
	}}, decodeJSON(t, rec)["entries"])
}

// The committee learns before deciding whether the bonus will be paid (FR-017).
func TestNominationsSayWhetherTheBonusIsPaid(t *testing.T) {
	env := newAwardEnv(t)
	c := env.bonusSelecting(true)
	read := func() map[string]any {
		rec := env.nominations(c.ID, sdJunho)
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		return decodeJSON(t, rec)
	}
	require.Equal(t, true, read()["points_enabled"])
	settings, err := env.mem.GetTeamRecognitionSettings(rrTeam)
	require.NoError(t, err)
	settings.Points.Enabled = false
	require.NoError(t, env.mem.SaveTeamRecognitionSettings(settings))
	require.Equal(t, false, read()["points_enabled"])

	plain := newAwardEnv(t)
	require.NotContains(t, decodeJSON(t, plain.nominations(plain.selecting().ID, sdJunho)), "points_enabled", "no bonus, as in 023")
}

// The panel shows a cycle's bonus only while points are on (contracts/ui.md §6).
func TestAwardListSaysWhetherPointsAreOn(t *testing.T) {
	env := newAwardEnv(t)
	require.NotContains(t, env.awards(rrMember), "points_enabled", "no bonus, as in 023")
	env.bonusSelecting(true)
	require.Equal(t, true, env.awards(rrMember)["points_enabled"])
	settings, err := env.mem.GetTeamRecognitionSettings(rrTeam)
	require.NoError(t, err)
	settings.Points.Enabled = false
	require.NoError(t, env.mem.SaveTeamRecognitionSettings(settings))
	require.Equal(t, false, env.awards(rrMember)["points_enabled"])
}

// The DM tells the bonus that was paid, even if points went off before the card went out
// (FR-018; review finding 4). The card follows the setting at the time.
func TestAwardDMTellsThePaidBonusAfterPointsTurnOff(t *testing.T) {
	env := newAwardEnv(t)
	c := env.bonusSelecting(true)
	env.channelAccess(chPublic, rrMember, false, true)
	env.store.failCreate = errors.New("db down")
	require.EqualValues(t, 1, env.unposted(c.ID, rrMember))
	env.store.failCreate = nil
	settings, err := env.mem.GetTeamRecognitionSettings(rrTeam)
	require.NoError(t, err)
	settings.Points.Enabled = false
	require.NoError(t, env.mem.SaveTeamRecognitionSettings(settings))
	env.runAwards()

	require.Len(t, env.cards(), 1)
	require.NotContains(t, env.cards()[0].Message, "보너스")
	require.Len(t, env.dmsTo(rrMember), 1)
	require.True(t, strings.HasSuffix(env.dmsTo(rrMember)[0], "\n보너스 50P를 받았어요."))
}
