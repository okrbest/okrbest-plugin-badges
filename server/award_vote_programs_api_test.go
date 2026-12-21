package main

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// Tests for the vote and the bonus of award programs (specs/024-award-voting/contracts/api.md, 관리자).

func TestAwardProgramVoteDefaults(t *testing.T) {
	env := newAwardEnv(t)
	rec := env.do(http.MethodPost, programsPath(rrTeam), rrAdmin, programBody(nil))
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	body := decodeJSON(t, rec)
	require.Equal(t, "committee", body["selection"])
	require.Equal(t, float64(3), body["vote_days"])
	require.Equal(t, float64(0), body["bonus_points"])
	list := decodeJSON(t, env.do(http.MethodGet, programsPath(rrTeam), rrAdmin, nil))
	require.Equal(t, false, list["points_enabled"])
	require.Nil(t, env.mem.awards.programs[0].VoteDays)
	require.Nil(t, env.mem.awards.cycles[0].VoteUntil, "a committee cycle has no vote")
}

func TestAwardProgramChecksVoteValues(t *testing.T) {
	env := newAwardEnv(t)
	for name, tc := range map[string]struct {
		change    map[string]any
		id, field string
	}{
		"unknown selection":     {map[string]any{"selection": "jury"}, "rr.request.invalid", "selection"},
		"no vote days":          {map[string]any{"selection": "vote", "vote_days": 0}, "rr.awards.vote_days_invalid", "vote_days"},
		"too many vote days":    {map[string]any{"selection": "vote", "vote_days": 15}, "rr.awards.vote_days_invalid", "vote_days"},
		"vote into next cycle":  {map[string]any{"selection": "vote", "vote_days": 9, "end_on": "2027-01-20"}, "rr.awards.period_invalid", "vote_days"},
		"negative bonus":        {map[string]any{"bonus_points": -1}, "rr.awards.bonus_invalid", "bonus_points"},
		"bonus too big":         {map[string]any{"bonus_points": 10001}, "rr.awards.bonus_invalid", "bonus_points"},
		"bonus with points off": {map[string]any{"bonus_points": 50}, "rr.awards.bonus_points_off", "bonus_points"},
	} {
		t.Run(name, func(t *testing.T) {
			requireRecognitionError(t, env.do(http.MethodPost, programsPath(rrTeam), rrAdmin, programBody(tc.change)), http.StatusBadRequest, tc.id, tc.field)
		})
	}
	require.Empty(t, env.mem.awards.programs)
}

func TestCreateVoteProgramWithBonus(t *testing.T) {
	env := newAwardEnv(t)
	env.turnPointsOn(t)
	rec := env.do(http.MethodPost, programsPath(rrTeam), rrAdmin, programBody(map[string]any{"selection": "vote", "vote_days": 3, "bonus_points": 50}))
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	body := decodeJSON(t, rec)
	require.Equal(t, "vote", body["selection"])
	require.Equal(t, float64(3), body["vote_days"])
	require.Equal(t, float64(50), body["bonus_points"])
	require.Equal(t, true, decodeJSON(t, env.do(http.MethodGet, programsPath(rrTeam), rrAdmin, nil))["points_enabled"])

	// The cycle that opened today votes from the 11th to the 13th and gives the bonus (research R1).
	require.Len(t, env.mem.awards.cycles, 1)
	c := env.mem.awards.cycles[0]
	require.Equal(t, time.Date(2027, 1, 14, 0, 0, 0, 0, env.seoul).UnixMilli(), *c.VoteUntil)
	require.Equal(t, 50, c.BonusPoints)
}

func TestVoteProgramChangesFromTheNextCycle(t *testing.T) {
	env := newAwardEnv(t)
	env.turnPointsOn(t)
	c := env.openCycle(nil)
	rec := env.do(http.MethodPut, programPath(c.ProgramID), rrAdmin, programBody(map[string]any{
		"start_on": nil, "end_on": nil, "selection": "vote", "vote_days": 5, "bonus_points": 30,
	}))
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Nil(t, env.mem.awards.cycles[0].VoteUntil, "the open cycle stays as it was (FR-004)")
	require.Equal(t, 0, env.mem.awards.cycles[0].BonusPoints)
	p := env.mem.awards.programs[0]
	require.Equal(t, 5, *p.VoteDays)
	require.Equal(t, 30, p.BonusPoints)

	// Leaving out the new values keeps them.
	require.Equal(t, http.StatusOK, env.do(http.MethodPut, programPath(c.ProgramID), rrAdmin, programBody(map[string]any{"start_on": nil, "end_on": nil})).Code)
	require.Equal(t, 5, *env.mem.awards.programs[0].VoteDays)
	require.Equal(t, 30, env.mem.awards.programs[0].BonusPoints)

	// Back to the committee.
	require.Equal(t, http.StatusOK, env.do(http.MethodPut, programPath(c.ProgramID), rrAdmin,
		programBody(map[string]any{"start_on": nil, "end_on": nil, "selection": "committee"})).Code)
	require.Nil(t, env.mem.awards.programs[0].VoteDays)
}

// With points off the saved bonus stays and other changes still save (research R12).
func TestBonusKeptWhenPointsAreOff(t *testing.T) {
	env := newAwardEnv(t)
	env.turnPointsOn(t)
	c := env.openCycle(func(p *sqlstore.AwardProgram) { p.BonusPoints = 50 })
	settings, err := env.mem.GetTeamRecognitionSettings(rrTeam)
	require.NoError(t, err)
	settings.Points.Enabled = false
	require.NoError(t, env.mem.SaveTeamRecognitionSettings(settings))

	keep := map[string]any{"start_on": nil, "end_on": nil, "name": "새 이름"}
	require.Equal(t, http.StatusOK, env.do(http.MethodPut, programPath(c.ProgramID), rrAdmin, programBody(keep)).Code)
	keep["bonus_points"] = 50
	require.Equal(t, http.StatusOK, env.do(http.MethodPut, programPath(c.ProgramID), rrAdmin, programBody(keep)).Code)
	keep["bonus_points"] = 60
	requireRecognitionError(t, env.do(http.MethodPut, programPath(c.ProgramID), rrAdmin, programBody(keep)), http.StatusBadRequest, "rr.awards.bonus_points_off", "bonus_points")
	require.Equal(t, 50, env.mem.awards.programs[0].BonusPoints)
}

func TestEndedAwardRefusesVoteChanges(t *testing.T) {
	env := newAwardEnv(t)
	env.turnPointsOn(t)
	c := env.openCycle(func(p *sqlstore.AwardProgram) { p.BonusPoints = 50 })
	require.Equal(t, http.StatusNoContent, env.do(http.MethodPost, "/award_programs/"+c.ProgramID+"/end?team_id="+rrTeam, rrAdmin, nil).Code)
	keep := map[string]any{"name": "이달의 동료", "start_on": nil, "end_on": nil, "committee_ids": []string{sdSora}}
	for name, change := range map[string]map[string]any{
		"selection": {"selection": "vote"}, "bonus": {"bonus_points": 10},
	} {
		body := programBody(keep)
		for k, v := range change {
			body[k] = v
		}
		requireRecognitionError(t, env.do(http.MethodPut, programPath(c.ProgramID), rrAdmin, body), http.StatusConflict, "rr.awards.ended", "")
		_ = name
	}
	body := programBody(keep)
	body["selection"], body["bonus_points"] = "committee", 50
	require.Equal(t, http.StatusOK, env.do(http.MethodPut, programPath(c.ProgramID), rrAdmin, body).Code, "the same values may come back")
}
