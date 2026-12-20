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
			if tc.status == http.StatusNotFound {
				requireRecognitionError(t, rec, tc.status, tc.id, "")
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
	for who, want := range map[string]bool{sdJunho: true, sdGuest: false, rrMember: false, rrAdmin: false} {
		require.Equal(t, want, decodeJSON(t, env.do(http.MethodGet, cyclePath(c.ID), who, nil))["is_committee"], who)
	}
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
