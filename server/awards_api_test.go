package main

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// Tests for the award API of members (specs/023-award-programs/contracts/api.md).

const awReason = "장애 대응을 끝까지 도와줬어요"

// openCycle opens the January cycle of a new program.
func (e *awardEnv) openCycle(edit func(*sqlstore.AwardProgram)) *sqlstore.AwardCycle {
	e.t.Helper()
	p := e.addProgram(edit)
	e.runAwards()
	for _, c := range e.mem.awards.cycles {
		if c.ProgramID == p.ID {
			return c
		}
	}
	e.t.Fatal("the cycle did not open")
	return nil
}

func cyclePath(id string) string { return "/awards/cycles/" + id }

func (e *awardEnv) nominate(cycleID, who, whom, reason string) *httptest.ResponseRecorder {
	return e.do(http.MethodPut, cyclePath(cycleID)+"/nomination", who, map[string]any{"nominee_id": whom, "reason": reason})
}

func TestNominateChangeWithdraw(t *testing.T) {
	env := newAwardEnv(t)
	c := env.openCycle(nil)
	body := decodeJSON(t, env.do(http.MethodGet, cyclePath(c.ID), rrMember, nil))
	require.Equal(t, map[string]any{
		"id": c.ID, "name": "이달의 동료", "description": "서로 도운 동료", "starts_on": "2027-01-01", "ends_on": "2027-01-10",
		"status": "nominating", "scope_unit": nil, "can_nominate": true, "is_committee": false, "my_nomination": nil,
		"badge": map[string]any{"id": awBadge, "name": "이달의 동료", "image": "trophy", "image_type": "emoji"},
	}, body)

	rec := env.nominate(c.ID, rrMember, sdSora, "  "+awReason+"\n")
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Equal(t, map[string]any{
		"nominee": map[string]any{"id": sdSora, "username": "sora", "display_name": "sora"}, "reason": awReason,
	}, decodeJSON(t, rec)["my_nomination"])
	mine := decodeJSON(t, env.nominate(c.ID, rrMember, sdJunho, awReason))["my_nomination"].(map[string]any)
	require.Equal(t, sdJunho, mine["nominee"].(map[string]any)["id"])
	require.Len(t, env.mem.awards.nominations, 1)

	// No one else sees it, not even the one nominated (SC-006).
	for _, who := range []string{sdJunho, sdSora, rrAdmin} {
		rec = env.do(http.MethodGet, cyclePath(c.ID), who, nil)
		require.Nil(t, decodeJSON(t, rec)["my_nomination"])
		require.NotContains(t, rec.Body.String(), awReason)
	}
	rec = env.do(http.MethodDelete, cyclePath(c.ID)+"/nomination", rrMember, nil)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Nil(t, decodeJSON(t, rec)["my_nomination"])
	require.Equal(t, http.StatusOK, env.do(http.MethodDelete, cyclePath(c.ID)+"/nomination", rrMember, nil).Code)
	require.Empty(t, env.mem.awards.nominations)
}

func TestNominateChecksValues(t *testing.T) {
	env := newAwardEnv(t)
	c := env.openCycle(nil)
	for name, tc := range map[string]struct{ whom, reason, id, field string }{
		"themselves":       {rrMember, awReason, "rr.awards.nominee_self", "nominee_id"},
		"no one":           {"", awReason, "rr.awards.nominee_invalid", "nominee_id"},
		"a guest":          {sdGuest, awReason, "rr.awards.nominee_invalid", "nominee_id"},
		"a bot":            {sdBot, awReason, "rr.awards.nominee_invalid", "nominee_id"},
		"deactivated":      {sdInactive, awReason, "rr.awards.nominee_invalid", "nominee_id"},
		"outside the team": {rrOutsider, awReason, "rr.awards.nominee_invalid", "nominee_id"},
		"left the team":    {rrLeftMember, awReason, "rr.awards.nominee_invalid", "nominee_id"},
		"short reason":     {sdSora, " " + strings.Repeat("가", 9) + " ", "rr.awards.reason_length", "reason"},
		"long reason":      {sdSora, strings.Repeat("가", 501), "rr.awards.reason_length", "reason"},
	} {
		t.Run(name, func(t *testing.T) {
			requireRecognitionError(t, env.nominate(c.ID, rrMember, tc.whom, tc.reason), http.StatusBadRequest, tc.id, tc.field)
		})
	}
	require.Empty(t, env.mem.awards.nominations)
	require.Equal(t, http.StatusOK, env.nominate(c.ID, rrMember, sdSora, strings.Repeat("가", 10)).Code)
	require.Equal(t, http.StatusOK, env.nominate(c.ID, rrMember, sdSora, strings.Repeat("가", 500)).Code)
}

func TestNominateChecksTheCaller(t *testing.T) {
	env := newAwardEnv(t)
	c := env.openCycle(nil)
	for name, tc := range map[string]struct {
		who    string
		status int
		id     string
	}{
		"guest":                    {sdGuest, http.StatusForbidden, "rr.awards.not_eligible"},
		"system admin not in team": {rrSysadmin, http.StatusForbidden, "rr.awards.not_eligible"},
		"outsider":                 {rrOutsider, http.StatusNotFound, "rr.awards.not_found"},
		"left the team":            {rrLeftMember, http.StatusNotFound, "rr.awards.not_found"},
	} {
		t.Run(name, func(t *testing.T) {
			requireRecognitionError(t, env.nominate(c.ID, tc.who, sdSora, awReason), tc.status, tc.id, "")
			requireRecognitionError(t, env.do(http.MethodDelete, cyclePath(c.ID)+"/nomination", tc.who, nil), tc.status, tc.id, "")
			rec := env.do(http.MethodGet, cyclePath(c.ID), tc.who, nil)
			if tc.status == http.StatusNotFound || tc.who == sdGuest {
				// A guest is not shown the cycle by its id either, as in the list (030).
				requireRecognitionError(t, rec, http.StatusNotFound, "rr.awards.not_found", "")
				return
			}
			require.Equal(t, false, decodeJSON(t, rec)["can_nominate"])
		})
	}
	requireRecognitionError(t, env.nominate("nope", rrMember, sdSora, awReason), http.StatusNotFound, "rr.awards.not_found", "")
	require.Empty(t, env.mem.awards.nominations)
}

func TestNominationsEndWithTheLastDay(t *testing.T) {
	env := newAwardEnv(t)
	c := env.openCycle(nil)
	env.at("2027-01-10", 23)
	require.Equal(t, http.StatusOK, env.nominate(c.ID, rrMember, sdSora, awReason).Code)
	env.at("2027-01-11", 0)
	requireRecognitionError(t, env.nominate(c.ID, rrMember, sdJunho, awReason), http.StatusConflict, "rr.awards.closed", "")
	requireRecognitionError(t, env.do(http.MethodDelete, cyclePath(c.ID)+"/nomination", rrMember, nil), http.StatusConflict, "rr.awards.closed", "")
	body := decodeJSON(t, env.do(http.MethodGet, cyclePath(c.ID), rrMember, nil))
	require.Equal(t, "selecting", body["status"])
	require.Equal(t, false, body["can_nominate"])
	require.Equal(t, awReason, body["my_nomination"].(map[string]any)["reason"], "the author still sees it")
}

func TestNominationsStayInTheUnit(t *testing.T) {
	env := newAwardEnv(t)
	env.mem.org = awardUnitsOrg()
	env.mem.org.profiles = []sqlstore.OrgProfile{
		{UserID: rrMember, UnitID: awDivision}, {UserID: sdSora, UnitID: awUnit}, {UserID: sdJunho, UnitID: awElsewhere},
	}
	division, unit := awDivision, awUnit
	c := env.openCycle(func(p *sqlstore.AwardProgram) { p.ScopeUnitID = &division })
	require.Equal(t, http.StatusOK, env.nominate(c.ID, rrMember, sdSora, awReason).Code, "below the unit")
	require.Equal(t, http.StatusOK, env.nominate(c.ID, sdSora, rrMember, awReason).Code)
	requireRecognitionError(t, env.nominate(c.ID, rrMember, sdJunho, awReason), http.StatusBadRequest, "rr.awards.nominee_invalid", "nominee_id")
	requireRecognitionError(t, env.nominate(c.ID, sdJunho, sdSora, awReason), http.StatusForbidden, "rr.awards.not_eligible", "")
	requireRecognitionError(t, env.nominate(c.ID, rrAdmin, sdSora, awReason), http.StatusForbidden, "rr.awards.not_eligible", "")
	body := decodeJSON(t, env.do(http.MethodGet, cyclePath(c.ID), sdJunho, nil))
	require.Equal(t, false, body["can_nominate"])
	require.Equal(t, map[string]any{"id": awDivision, "name": "개발본부"}, body["scope_unit"])

	below := env.openCycle(func(p *sqlstore.AwardProgram) { p.ScopeUnitID = &unit })
	requireRecognitionError(t, env.nominate(below.ID, rrMember, sdSora, awReason), http.StatusForbidden, "rr.awards.not_eligible", "")

	// Without org data no one belongs to the unit (FR-008).
	env.mem.org.available = false
	requireRecognitionError(t, env.nominate(c.ID, rrMember, sdSora, awReason), http.StatusForbidden, "rr.awards.not_eligible", "")
	env.mem.org.available = true
	env.mem.org.units = nil
	requireRecognitionError(t, env.nominate(c.ID, rrMember, sdSora, awReason), http.StatusForbidden, "rr.awards.not_eligible", "")
	env.mem.org.readErr = errors.New("db down")
	require.Equal(t, http.StatusInternalServerError, env.nominate(c.ID, rrMember, sdSora, awReason).Code)
}

func TestCommitteeMemberIsTold(t *testing.T) {
	env := newAwardEnv(t)
	c := env.openCycle(func(p *sqlstore.AwardProgram) { p.CommitteeIDs = []string{sdJunho, sdGuest} })
	for who, want := range map[string]bool{sdJunho: true, rrMember: false, rrAdmin: false} {
		require.Equal(t, want, decodeJSON(t, env.do(http.MethodGet, cyclePath(c.ID), who, nil))["is_committee"], who)
	}
	// A guest named on the committee is not on it, and is not shown the cycle (030).
	requireRecognitionError(t, env.do(http.MethodGet, cyclePath(c.ID), sdGuest, nil), http.StatusNotFound, "rr.awards.not_found", "")
}

func TestUnitAncestry(t *testing.T) {
	org := newOrgSnapshot([]sqlstore.OrgProfile{{UserID: "u", UnitID: "a"}, {UserID: "lost", UnitID: "gone"}},
		[]sqlstore.OrgUnit{{ID: "a", ParentID: "b"}, {ID: "b", ParentID: "a"}, {ID: "c"}}, nil, nil)
	require.True(t, org.isUnder("u", "a"))
	require.True(t, org.isUnder("u", "b"))
	require.False(t, org.isUnder("u", "c"), "a loop in the data ends")
	require.False(t, org.isUnder("lost", "gone"))
	require.False(t, org.isUnder("nobody", ""))
	require.False(t, (*orgSnapshot)(nil).isUnder("u", "a"))
}

func (e *awardEnv) nominations(cycleID, who string) *httptest.ResponseRecorder {
	return e.do(http.MethodGet, cyclePath(cycleID)+"/nominations", who, nil)
}

func (e *awardEnv) decide(cycleID, who string, winners ...string) *httptest.ResponseRecorder {
	return e.do(http.MethodPost, cyclePath(cycleID)+"/decision", who, map[string]any{"winner_ids": append([]string{}, winners...)})
}

// selecting opens a cycle where sora has two nominations, junho one and the member one, and ends
// the nominations. junho and the admin are the committee.
func (e *awardEnv) selecting() *sqlstore.AwardCycle {
	e.t.Helper()
	c := e.openCycle(func(p *sqlstore.AwardProgram) { p.CommitteeIDs = []string{sdJunho, rrAdmin} })
	for _, n := range [][2]string{{rrAdmin, sdJunho}, {sdSora, rrMember}, {rrMember, sdSora}, {sdJunho, sdSora}} {
		require.Equal(e.t, http.StatusOK, e.nominate(c.ID, n[0], n[1], awReason+" "+n[0][:4]).Code)
	}
	e.at("2027-01-11", 10)
	return c
}

func TestCommitteeReadsNominations(t *testing.T) {
	env := newAwardEnv(t)
	c := env.selecting()
	rec := env.nominations(c.ID, sdJunho)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	body := decodeJSON(t, rec)
	require.Equal(t, "selecting", body["cycle"].(map[string]any)["status"])
	nominees := body["nominees"].([]any)
	require.Len(t, nominees, 3)
	first := nominees[0].(map[string]any)
	require.Equal(t, sdSora, first["user"].(map[string]any)["id"], "most nominated first")
	require.Equal(t, true, first["can_win"])
	require.Equal(t, []any{
		map[string]any{"nominator": map[string]any{"id": rrMember, "username": "member", "display_name": "member"}, "reason": awReason + " " + rrMember[:4]},
		map[string]any{"nominator": map[string]any{"id": sdJunho, "username": "junho", "display_name": "junho"}, "reason": awReason + " " + sdJunho[:4]},
	}, first["nominations"])
	self := nominees[1].(map[string]any)
	require.Equal(t, sdJunho, self["user"].(map[string]any)["id"])
	require.Equal(t, false, self["can_win"], "not themselves")
	require.Equal(t, true, nominees[2].(map[string]any)["can_win"])

	for who, status := range map[string]int{rrMember: 403, sdSora: 403, rrSysadmin: 403, sdGuest: 403, rrOutsider: 404, rrLeftMember: 404} {
		rec = env.nominations(c.ID, who)
		require.Equal(t, status, rec.Code, who)
		require.NotContains(t, rec.Body.String(), awReason)
	}
}

func TestCommitteeReadsNominationsWhileTheyComeIn(t *testing.T) {
	env := newAwardEnv(t)
	c := env.openCycle(nil)
	require.Empty(t, decodeJSON(t, env.nominations(c.ID, sdJunho))["nominees"])
	require.Equal(t, http.StatusOK, env.nominate(c.ID, rrMember, sdSora, awReason).Code)
	require.Len(t, decodeJSON(t, env.nominations(c.ID, sdJunho))["nominees"], 1)
	requireRecognitionError(t, env.decide(c.ID, sdJunho, sdSora), http.StatusConflict, "rr.awards.still_open", "")
	requireRecognitionError(t, env.decide(c.ID, sdJunho), http.StatusConflict, "rr.awards.still_open", "")
}

func TestDecideWinners(t *testing.T) {
	env := newAwardEnv(t)
	c := env.selecting()
	rec := env.decide(c.ID, sdJunho, sdSora, rrMember)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Equal(t, "decided", decodeJSON(t, rec)["cycle"].(map[string]any)["status"])
	require.Len(t, env.mem.awards.winners, 2)
	require.Equal(t, sdJunho, *env.mem.awards.cycles[0].DecidedBy)
	requireRecognitionError(t, env.decide(c.ID, rrAdmin, sdSora), http.StatusConflict, "rr.awards.already_decided", "")
	requireRecognitionError(t, env.decide(c.ID, rrAdmin), http.StatusConflict, "rr.awards.already_decided", "")
	require.Equal(t, http.StatusOK, env.nominations(c.ID, sdJunho).Code)
}

func TestDecideChecksWinners(t *testing.T) {
	env := newAwardEnv(t)
	c := env.selecting()
	for _, id := range []string{sdInactive, rrLeftMember} {
		env.mem.awards.nominations = append(env.mem.awards.nominations, &sqlstore.Nomination{CycleID: c.ID, NominatorID: "x" + id, NomineeID: id, Reason: awReason})
	}
	requireRecognitionError(t, env.decide(c.ID, sdJunho, sdSora, sdJunho), http.StatusForbidden, "rr.awards.winner_self", "")
	for name, winners := range map[string][]string{
		"not nominated": {rrAdmin}, "twice": {sdSora, sdSora}, "deactivated": {sdInactive}, "left the team": {sdSora, rrLeftMember},
		"six": {sdSora, rrMember, "a", "b", "c", "d"}, "no one": {""},
	} {
		t.Run(name, func(t *testing.T) {
			requireRecognitionError(t, env.decide(c.ID, sdJunho, winners...), http.StatusBadRequest, "rr.awards.winners_invalid", "winner_ids")
		})
	}
	requireRecognitionError(t, env.do(http.MethodPost, cyclePath(c.ID)+"/decision", sdJunho, map[string]any{}), http.StatusBadRequest, "rr.request.invalid", "")
	for who, want := range map[string]struct {
		status int
		id     string
	}{rrMember: {403, "rr.forbidden"}, rrSysadmin: {403, "rr.forbidden"}, rrOutsider: {404, "rr.awards.not_found"}} {
		requireRecognitionError(t, env.decide(c.ID, who, sdSora), want.status, want.id, "")
	}
	env.mem.awards.programs[0].CommitteeIDs = []string{rrAdmin}
	requireRecognitionError(t, env.decide(c.ID, sdJunho, sdSora), http.StatusForbidden, "rr.forbidden", "")
	require.Empty(t, env.mem.awards.winners)
	require.Equal(t, sqlstore.AwardOpen, env.mem.awards.cycles[0].Status)
}

func TestDecideNeedsAChannelForWinners(t *testing.T) {
	env := newAwardEnv(t)
	c := env.selecting()
	env.saveChannel("")
	requireRecognitionError(t, env.decide(c.ID, sdJunho, sdSora), http.StatusConflict, "rr.awards.channel_required", "")
	rec := env.decide(c.ID, sdJunho)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	body := decodeJSON(t, rec)
	require.Equal(t, "no_award", body["cycle"].(map[string]any)["status"])
	require.EqualValues(t, 0, body["unposted"])
	require.Len(t, env.awardPosts(chPublic), 1, "ending without a winner is not announced")
}

func (e *awardEnv) awards(who string) map[string]any {
	e.t.Helper()
	rec := e.do(http.MethodGet, "/awards?team_id="+rrTeam, who, nil)
	require.Equal(e.t, http.StatusOK, rec.Code, rec.Body.String())
	return decodeJSON(e.t, rec)
}

func TestAwardListOfMembers(t *testing.T) {
	env := newAwardEnv(t)
	require.Equal(t, map[string]any{"cycles": []any{}, "results": []any{}}, env.awards(rrMember))

	first := env.selecting()
	later := env.addProgram(func(p *sqlstore.AwardProgram) {
		p.Name, p.StartOn, p.EndOn, p.CommitteeIDs = "올해의 동료", "2027-01-11", "2027-01-20", []string{rrAdmin}
	})
	env.runAwards()
	body := env.awards(sdJunho)
	cycles := body["cycles"].([]any)
	require.Len(t, cycles, 2)
	one, two := cycles[0].(map[string]any), cycles[1].(map[string]any)
	require.Equal(t, []any{"이달의 동료", "selecting", true, false}, []any{one["name"], one["status"], one["is_committee"], one["can_nominate"]}, "the first to end first")
	require.Equal(t, []any{"올해의 동료", "nominating", false, true}, []any{two["name"], two["status"], two["is_committee"], two["can_nominate"]})
	require.Equal(t, sdSora, one["my_nomination"].(map[string]any)["nominee"].(map[string]any)["id"])
	require.Nil(t, two["my_nomination"])
	require.Empty(t, body["results"])

	require.Zero(t, env.unposted(first.ID, sdSora))
	results := env.awards(rrMember)["results"].([]any)
	require.Equal(t, []any{map[string]any{
		"id": first.ID, "name": "이달의 동료", "decided_at": float64(env.now.UnixMilli()),
		"winners": []any{map[string]any{
			"user": map[string]any{"id": sdSora, "username": "sora", "display_name": "sora"}, "permalink": "/dev/pl/" + env.cards()[0].Id,
		}},
	}}, results)
	require.NotEmpty(t, later.ID)

	// The card is gone: the winner stays, without a link.
	require.NoError(t, env.store.MarkRecognitionPostMissing(env.mem.awards.winners[0].RecognitionID, 5))
	won := env.awards(rrMember)["results"].([]any)[0].(map[string]any)["winners"].([]any)[0].(map[string]any)
	require.Equal(t, "", won["permalink"])
}

func TestAwardListHidesCyclesWithoutAWinner(t *testing.T) {
	env := newAwardEnv(t)
	c := env.selecting()
	require.Equal(t, http.StatusOK, env.decide(c.ID, sdJunho).Code)
	env.mem.awards.programs[0].CommitteeIDs = []string{sdJunho}
	for who, want := range map[string]int{sdJunho: 1, rrAdmin: 1, rrSysadmin: 1, rrMember: 0, sdSora: 0} {
		results := env.awards(who)["results"].([]any)
		require.Len(t, results, want, who)
		if want == 1 {
			require.Equal(t, []any{}, results[0].(map[string]any)["winners"])
		}
	}
}

func TestAwardListChecksTheCaller(t *testing.T) {
	env := newAwardEnv(t)
	env.openCycle(nil)
	c := env.selecting()
	require.Zero(t, env.unposted(c.ID, sdSora))
	require.Equal(t, map[string]any{"cycles": []any{}, "results": []any{}}, env.awards(sdGuest), "guests take no part")
	for _, who := range []string{rrOutsider, rrLeftMember} {
		requireRecognitionError(t, env.do(http.MethodGet, "/awards?team_id="+rrTeam, who, nil), http.StatusForbidden, "rr.forbidden", "")
	}
	requireRecognitionError(t, env.do(http.MethodGet, "/awards?team_id=x", rrMember, nil), http.StatusBadRequest, "rr.request.invalid", "")
}

// Someone who left the award's unit can still take back their nomination before it is
// published under their name (review T018); joining it again is still refused.
func TestWithdrawAfterLeavingTheUnit(t *testing.T) {
	env := newAwardEnv(t)
	env.mem.org = awardUnitsOrg()
	env.mem.org.profiles = []sqlstore.OrgProfile{{UserID: rrMember, UnitID: awDivision}, {UserID: sdSora, UnitID: awUnit}}
	division := awDivision
	c := env.openCycle(func(p *sqlstore.AwardProgram) { p.ScopeUnitID = &division })
	require.Equal(t, http.StatusOK, env.nominate(c.ID, rrMember, sdSora, awReason).Code)
	env.mem.org.profiles[0].UnitID = awElsewhere
	requireRecognitionError(t, env.nominate(c.ID, rrMember, sdSora, awReason), http.StatusForbidden, "rr.awards.not_eligible", "")
	rec := env.do(http.MethodDelete, cyclePath(c.ID)+"/nomination", rrMember, nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Empty(t, env.mem.awards.nominations)

	// A guest or someone who left the team still cannot.
	require.Equal(t, http.StatusForbidden, env.do(http.MethodDelete, cyclePath(c.ID)+"/nomination", sdGuest, nil).Code)
	require.Equal(t, http.StatusNotFound, env.do(http.MethodDelete, cyclePath(c.ID)+"/nomination", rrLeftMember, nil).Code)
}
