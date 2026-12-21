package main

import (
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// Tests for the award program API of team admins (specs/023-award-programs/contracts/api.md).

func programsPath(teamID string) string { return "/award_programs?team_id=" + teamID }

func programPath(id string) string { return "/award_programs/" + id + "?team_id=" + rrTeam }

// programBody is a valid request for a program starting today, with changes.
func programBody(change map[string]any) map[string]any {
	body := map[string]any{
		"name": " 이달의 동료 ", "description": "서로 도운 동료", "cadence": "monthly", "start_on": "2027-01-01", "end_on": "2027-01-10",
		"scope_unit_id": nil, "badge_id": awBadge, "committee_ids": []string{sdJunho, rrMember},
	}
	for k, v := range change {
		body[k] = v
	}
	return body
}

func TestAwardProgramsCheckTheCaller(t *testing.T) {
	env := newAwardEnv(t)
	p := env.addProgram(nil)
	call := func(caller string) []int {
		return []int{
			env.do(http.MethodGet, programsPath(rrTeam), caller, nil).Code,
			env.do(http.MethodPost, programsPath(rrTeam), caller, programBody(nil)).Code,
			env.do(http.MethodPut, programPath(p.ID), caller, programBody(nil)).Code,
			env.do(http.MethodPost, "/award_programs/"+p.ID+"/end?team_id="+rrTeam, caller, nil).Code,
		}
	}
	for name, caller := range map[string]string{
		"committee member": sdJunho, "member": rrMember, "guest": sdGuest, "outsider": rrOutsider, "left the team": rrLeftMember,
	} {
		require.Equal(t, []int{403, 403, 403, 403}, call(caller), name)
	}
	require.Len(t, env.mem.awards.programs, 1)
	require.Equal(t, []int{200, 201, 200, 204}, call(rrSysadmin), "a system admin outside the team may manage")
	require.Equal(t, http.StatusBadRequest, env.do(http.MethodGet, "/award_programs", rrAdmin, nil).Code)
	requireRecognitionError(t, env.do(http.MethodGet, programsPath(rrOtherTeamID), rrAdmin, nil), http.StatusForbidden, "rr.forbidden", "")
}

func TestCreateAwardProgram(t *testing.T) {
	env := newAwardEnv(t)
	rec := env.do(http.MethodPost, programsPath(rrTeam), rrAdmin, programBody(nil))
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	body := decodeJSON(t, rec)
	require.Equal(t, "이달의 동료", body["name"])
	require.Equal(t, true, body["active"])
	require.Equal(t, map[string]any{"start_on": "2027-02-01", "end_on": "2027-02-10"}, body["next"])
	require.Nil(t, body["scope_unit"])
	require.Equal(t, map[string]any{"id": awBadge, "name": "이달의 동료", "image": "trophy", "image_type": "emoji"}, body["badge"])
	require.Len(t, body["committee"], 2)
	cycles := body["cycles"].([]any)
	require.Len(t, cycles, 1, "a program that starts today opens at once")
	cycle := cycles[0].(map[string]any)
	require.Equal(t, "nominating", cycle["status"])
	require.Equal(t, "2027-01-01", cycle["starts_on"])
	require.EqualValues(t, 0, cycle["nominations"])
	require.Equal(t, []string{awStarted}, env.awardPosts(chPublic))

	stored := env.mem.awards.programs[0]
	require.Equal(t, rrAdmin, stored.CreatedBy)
	require.Equal(t, []string{sdJunho, rrMember}, stored.CommitteeIDs)
	env.runAwards()
	require.Len(t, env.awardPosts(chPublic), 1, "the day's job does not repeat it")
}

func TestCreateAwardProgramForLater(t *testing.T) {
	env := newAwardEnv(t)
	body := decodeJSON(t, env.do(http.MethodPost, programsPath(rrTeam), rrAdmin,
		programBody(map[string]any{"cadence": "once", "start_on": "2027-01-05", "end_on": "2027-01-05"})))
	require.Equal(t, map[string]any{"start_on": "2027-01-05", "end_on": "2027-01-05"}, body["next"])
	require.Empty(t, body["cycles"])
	env.at("2027-01-05", 9)
	env.runAwards()
	list := decodeJSON(t, env.do(http.MethodGet, programsPath(rrTeam), rrAdmin, nil))
	program := list["programs"].([]any)[0].(map[string]any)
	require.Nil(t, program["next"], "a program that runs once has no next cycle")
	require.Len(t, program["cycles"], 1)
}

func TestAwardProgramChecksValues(t *testing.T) {
	env := newAwardEnv(t)
	env.mem.org = awardUnitsOrg()
	eleven := []string{}
	for i := 0; i < 11; i++ {
		id := strings.Repeat(string(rune('b'+i)), 26)
		env.addTeamUser(id, "m"+id[:3], "ko", nil)
		eleven = append(eleven, id)
	}
	for name, tc := range map[string]struct {
		change    map[string]any
		id, field string
	}{
		"blank name":            {map[string]any{"name": "  "}, "rr.awards.name_length", "name"},
		"long name":             {map[string]any{"name": strings.Repeat("가", 41)}, "rr.awards.name_length", "name"},
		"long description":      {map[string]any{"description": strings.Repeat("가", 301)}, "rr.awards.description_length", "description"},
		"unknown cadence":       {map[string]any{"cadence": "weekly"}, "rr.request.invalid", "cadence"},
		"no dates":              {map[string]any{"start_on": nil, "end_on": nil}, "rr.awards.period_invalid", "start_on"},
		"bad date":              {map[string]any{"start_on": "2027-02-30"}, "rr.awards.period_invalid", "start_on"},
		"bad last date":         {map[string]any{"end_on": "soon"}, "rr.awards.period_invalid", "end_on"},
		"past":                  {map[string]any{"start_on": "2026-12-31"}, "rr.awards.start_past", "start_on"},
		"backwards":             {map[string]any{"start_on": "2027-01-11"}, "rr.awards.period_invalid", "end_on"},
		"runs into the next":    {map[string]any{"end_on": "2027-02-01"}, "rr.awards.period_invalid", "end_on"},
		"unknown unit":          {map[string]any{"scope_unit_id": "nope"}, "rr.awards.scope_invalid", "scope_unit_id"},
		"no badge":              {map[string]any{"badge_id": ""}, "rr.awards.badge_invalid", "badge_id"},
		"a badge of others":     {map[string]any{"badge_id": awOtherBadge}, "rr.awards.badge_invalid", "badge_id"},
		"no committee":          {map[string]any{"committee_ids": []string{}}, "rr.awards.committee_invalid", "committee_ids"},
		"eleven":                {map[string]any{"committee_ids": eleven}, "rr.awards.committee_invalid", "committee_ids"},
		"twice":                 {map[string]any{"committee_ids": []string{sdJunho, sdJunho}}, "rr.awards.committee_invalid", "committee_ids"},
		"guest on committee":    {map[string]any{"committee_ids": []string{sdGuest}}, "rr.awards.committee_invalid", "committee_ids"},
		"outsider on committee": {map[string]any{"committee_ids": []string{rrOutsider}}, "rr.awards.committee_invalid", "committee_ids"},
	} {
		t.Run(name, func(t *testing.T) {
			requireRecognitionError(t, env.do(http.MethodPost, programsPath(rrTeam), rrAdmin, programBody(tc.change)), http.StatusBadRequest, tc.id, tc.field)
		})
	}
	require.Empty(t, env.mem.awards.programs)
	require.Equal(t, http.StatusCreated, env.do(http.MethodPost, programsPath(rrTeam), rrAdmin,
		programBody(map[string]any{"committee_ids": eleven[:10], "scope_unit_id": awUnit})).Code)
}

func TestUpdateAwardProgramKeepsTheSchedule(t *testing.T) {
	env := newAwardEnv(t)
	p := env.addProgram(nil)
	env.runAwards()
	env.at("2027-01-05", 9)
	for name, dates := range map[string]map[string]any{
		"no dates":       {"start_on": nil, "end_on": nil, "name": "새 이름"},
		"the same dates": {"start_on": "2027-02-01", "end_on": "2027-02-10", "name": "새 이름"},
	} {
		t.Run(name, func(t *testing.T) {
			env.mem.awards.changes = 1
			rec := env.do(http.MethodPut, programPath(p.ID), rrAdmin, programBody(dates))
			require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
			body := decodeJSON(t, rec)
			require.Equal(t, map[string]any{"start_on": "2027-02-01", "end_on": "2027-02-10"}, body["next"])
			stored := env.mem.awards.programs[0]
			require.Equal(t, []any{"2027-01-01", 1}, []any{stored.StartOn, stored.Opened})
			require.Equal(t, "이달의 동료", env.mem.awards.cycles[0].Name, "the open cycle keeps its name (FR-004)")
		})
	}
}

func TestUpdateAwardProgramMovesTheSchedule(t *testing.T) {
	env := newAwardEnv(t)
	p := env.addProgram(nil)
	env.runAwards()
	env.at("2027-01-05", 9)
	put := func(change map[string]any) map[string]any {
		return decodeJSON(t, env.do(http.MethodPut, programPath(p.ID), rrAdmin, programBody(change)))
	}
	requireRecognitionError(t, env.do(http.MethodPut, programPath(p.ID), rrAdmin, programBody(map[string]any{"start_on": "2027-01-08", "end_on": "2027-01-20"})),
		http.StatusBadRequest, "rr.awards.period_invalid", "start_on")
	body := put(map[string]any{"start_on": "2027-01-20", "end_on": "2027-01-25"})
	require.Equal(t, map[string]any{"start_on": "2027-01-20", "end_on": "2027-01-25"}, body["next"])

	body = put(map[string]any{"start_on": nil, "end_on": nil, "cadence": "quarterly"})
	require.Equal(t, map[string]any{"start_on": "2027-01-20", "end_on": "2027-01-25"}, body["next"])
	env.at("2027-01-20", 9)
	env.runAwards()
	body = decodeJSON(t, env.do(http.MethodGet, programsPath(rrTeam), rrAdmin, nil))["programs"].([]any)[0].(map[string]any)
	require.Equal(t, map[string]any{"start_on": "2027-04-20", "end_on": "2027-04-25"}, body["next"], "three months on")
	require.Len(t, body["cycles"], 2)
}

// A program that ran once can run again.
func TestUpdateAwardProgramRunsAgain(t *testing.T) {
	env := newAwardEnv(t)
	p := env.addProgram(func(p *sqlstore.AwardProgram) { p.Cadence = sqlstore.AwardOnce })
	env.runAwards()
	env.at("2027-01-05", 9)
	body := decodeJSON(t, env.do(http.MethodPut, programPath(p.ID), rrAdmin, programBody(map[string]any{"start_on": nil, "end_on": nil, "cadence": "once"})))
	require.Nil(t, body["next"])
	body = decodeJSON(t, env.do(http.MethodPut, programPath(p.ID), rrAdmin, programBody(map[string]any{"start_on": nil, "end_on": nil})))
	require.Equal(t, map[string]any{"start_on": "2027-02-01", "end_on": "2027-02-10"}, body["next"], "monthly from its first run on")
}

// Values that were fine when saved do not block other changes.
func TestUpdateAwardProgramKeepsOldValues(t *testing.T) {
	env := newAwardEnv(t)
	gone := "goneunitaaaaaaaaaaaaaaaaaa"
	p := env.addProgram(func(p *sqlstore.AwardProgram) {
		p.BadgeID, p.ScopeUnitID, p.CommitteeIDs = awOtherBadge, &gone, []string{sdInactive}
	})
	change := map[string]any{"badge_id": awOtherBadge, "scope_unit_id": gone, "committee_ids": []string{sdInactive, sdJunho}, "start_on": nil, "end_on": nil}
	rec := env.do(http.MethodPut, programPath(p.ID), rrAdmin, programBody(change))
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	body := decodeJSON(t, rec)
	require.Equal(t, map[string]any{"id": gone, "name": ""}, body["scope_unit"])
	active := map[string]bool{}
	for _, m := range body["committee"].([]any) {
		active[m.(map[string]any)["id"].(string)] = m.(map[string]any)["active"].(bool)
	}
	require.Equal(t, map[string]bool{sdInactive: false, sdJunho: true}, active)
}

func TestAwardProgramRefusals(t *testing.T) {
	env := newAwardEnv(t)
	p := env.addProgram(nil)
	other := env.addProgram(func(p *sqlstore.AwardProgram) { p.TeamID = rrOtherTeamID })
	requireRecognitionError(t, env.do(http.MethodPut, programPath(other.ID), rrAdmin, programBody(nil)), http.StatusNotFound, "rr.awards.not_found", "")
	requireRecognitionError(t, env.do(http.MethodPost, "/award_programs/"+other.ID+"/end?team_id="+rrTeam, rrAdmin, nil), http.StatusNotFound, "rr.awards.not_found", "")
	end := func() int {
		return env.do(http.MethodPost, "/award_programs/"+p.ID+"/end?team_id="+rrTeam, rrAdmin, nil).Code
	}
	require.Equal(t, []int{204, 204}, []int{end(), end()})
	requireRecognitionError(t, env.do(http.MethodPut, programPath(p.ID), rrAdmin, programBody(nil)), http.StatusConflict, "rr.awards.ended", "")
	program := decodeJSON(t, env.do(http.MethodGet, programsPath(rrTeam), rrAdmin, nil))["programs"].([]any)[0].(map[string]any)
	require.Equal(t, false, program["active"])
	require.Nil(t, program["next"])
}

func TestListAwardPrograms(t *testing.T) {
	env := newAwardEnv(t)
	env.mem.org = awardUnitsOrg()
	body := decodeJSON(t, env.do(http.MethodGet, programsPath(rrTeam), rrAdmin, nil))
	require.Equal(t, "2027-01-01", body["today"])
	require.Equal(t, true, body["channel_ready"])
	require.Empty(t, body["programs"])
	names := []string{}
	for _, u := range body["units"].([]any) {
		names = append(names, u.(map[string]any)["name"].(string))
	}
	require.Equal(t, []string{"개발본부", "영업팀", "플랫폼팀"}, names)
	require.Equal(t, []any{map[string]any{"id": awBadge, "name": "이달의 동료", "image": "trophy", "image_type": "emoji"}}, body["badges"],
		"only badges the admin may give (FR-006)")

	env.saveChannel(chArchived)
	env.addProgram(nil)
	env.runAwards()
	env.at("2027-01-11", 9)
	body = decodeJSON(t, env.do(http.MethodGet, programsPath(rrTeam), rrAdmin, nil))
	require.Equal(t, false, body["channel_ready"])
	cycle := body["programs"].([]any)[0].(map[string]any)["cycles"].([]any)[0].(map[string]any)
	require.Equal(t, "selecting", cycle["status"], "nominations are over")
}

// An ended program with a cycle still open lets the admin change the committee, and nothing else,
// so the cycle can be decided (review T018).
func TestEndedAwardKeepsTheCommitteeChangeable(t *testing.T) {
	env := newAwardEnv(t)
	c := env.openCycle(nil)
	require.Equal(t, http.StatusNoContent, env.do(http.MethodPost, "/award_programs/"+c.ProgramID+"/end?team_id="+rrTeam, rrAdmin, nil).Code)
	keep := map[string]any{"name": "이달의 동료", "start_on": nil, "end_on": nil}
	for name, change := range map[string]map[string]any{
		"name": {"name": "새 이름"}, "dates": {"start_on": "2027-02-01", "end_on": "2027-02-10"}, "cadence": {"cadence": "once"},
		"badge": {"badge_id": "otherbadgeaaaaaaaaaaaaaaaa"}, "description": {"description": "다른 소개"},
	} {
		body := programBody(keep)
		for k, v := range change {
			body[k] = v
		}
		rec := env.do(http.MethodPut, programPath(c.ProgramID), rrAdmin, body)
		require.Equal(t, http.StatusConflict, rec.Code, name)
		requireRecognitionError(t, rec, http.StatusConflict, "rr.awards.ended", "")
	}
	body := programBody(keep)
	body["committee_ids"] = []string{sdSora}
	rec := env.do(http.MethodPut, programPath(c.ProgramID), rrAdmin, body)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	program := decodeJSON(t, rec)
	require.Equal(t, false, program["active"])
	require.Equal(t, sdSora, program["committee"].([]any)[0].(map[string]any)["id"])
	body["committee_ids"] = []string{}
	requireRecognitionError(t, env.do(http.MethodPut, programPath(c.ProgramID), rrAdmin, body), http.StatusBadRequest, "rr.awards.committee_invalid", "committee_ids")

	// The new member reads the nominations and decides once they end.
	require.Equal(t, http.StatusOK, env.nominate(c.ID, rrMember, sdJunho, awReason).Code)
	env.at("2027-01-11", 10)
	require.Equal(t, http.StatusOK, env.nominations(c.ID, sdSora).Code)
	require.Equal(t, http.StatusForbidden, env.nominations(c.ID, sdJunho).Code, "no longer on the committee")
	require.Len(t, env.mem.awards.cycles, 1, "no new cycle opens")
}
