package main

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// Tests for voting (specs/024-award-voting/contracts/api.md 구성원).

func (e *awardEnv) vote(cycleID, who, whom string) int {
	return e.do(http.MethodPut, cyclePath(cycleID)+"/vote", who, map[string]any{"nominee_id": whom}).Code
}

func TestCandidatesAreNamesOnly(t *testing.T) {
	env := newAwardEnv(t)
	c := env.voteCycle()
	body := decodeJSON(t, env.do(http.MethodGet, cyclePath(c.ID)+"/candidates", sdJunho, nil))
	require.Equal(t, map[string]any{"candidates": []any{
		map[string]any{"id": rrMember, "username": "member", "display_name": "member"},
		map[string]any{"id": sdSora, "username": "sora", "display_name": "sora"},
	}}, body, "no reasons, no votes")

	body = decodeJSON(t, env.do(http.MethodGet, cyclePath(c.ID)+"/candidates", sdSora, nil))
	require.Len(t, body["candidates"], 1, "not oneself")

	rec := env.do(http.MethodGet, cyclePath(c.ID)+"/candidates", sdGuest, nil)
	require.Equal(t, http.StatusForbidden, rec.Code)
	require.Equal(t, "rr.awards.not_eligible", decodeJSON(t, rec)["id"])

	env.at("2027-01-14", 9)
	rec = env.do(http.MethodGet, cyclePath(c.ID)+"/candidates", sdJunho, nil)
	require.Equal(t, http.StatusConflict, rec.Code)
	require.Equal(t, "rr.awards.not_voting", decodeJSON(t, rec)["id"])
}

func TestVoteChangeWithdraw(t *testing.T) {
	env := newAwardEnv(t)
	c := env.voteCycle()
	body := decodeJSON(t, env.do(http.MethodGet, cyclePath(c.ID), sdJunho, nil))
	require.Equal(t, "voting", body["status"])
	require.Equal(t, "vote", body["selection"])
	require.Equal(t, "2027-01-13", body["vote_ends_on"])
	require.Equal(t, true, body["can_vote"])
	require.Nil(t, body["my_vote"])
	require.Nil(t, body["voters"], "not while voting, even for the committee")
	require.Equal(t, false, body["can_nominate"])

	rec := env.do(http.MethodPut, cyclePath(c.ID)+"/vote", sdJunho, map[string]any{"nominee_id": sdSora})
	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, map[string]any{"id": sdSora, "username": "sora", "display_name": "sora"}, decodeJSON(t, rec)["my_vote"])
	require.Equal(t, http.StatusOK, env.vote(c.ID, sdJunho, rrMember))
	mine, err := env.mem.VotesBy(sdJunho, []string{c.ID})
	require.NoError(t, err)
	require.Equal(t, rrMember, mine[c.ID])

	// Someone else's vote is in no answer (SC-004).
	require.Equal(t, http.StatusOK, env.vote(c.ID, sdSora, rrMember))
	body = decodeJSON(t, env.do(http.MethodGet, cyclePath(c.ID), sdJunho, nil))
	require.Equal(t, rrMember, body["my_vote"].(map[string]any)["id"])
	list := decodeJSON(t, env.do(http.MethodGet, "/awards?team_id="+rrTeam, rrMember, nil))
	require.Nil(t, list["cycles"].([]any)[0].(map[string]any)["my_vote"])

	rec = env.do(http.MethodDelete, cyclePath(c.ID)+"/vote", sdJunho, nil)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Nil(t, decodeJSON(t, rec)["my_vote"])
	require.Equal(t, http.StatusOK, env.do(http.MethodDelete, cyclePath(c.ID)+"/vote", sdJunho, nil).Code, "nothing to withdraw is fine")
}

func TestVoteRefusals(t *testing.T) {
	env := newAwardEnv(t)
	c := env.voteCycle()
	refused := func(who, whom string, status int, id string) {
		t.Helper()
		rec := env.do(http.MethodPut, cyclePath(c.ID)+"/vote", who, map[string]any{"nominee_id": whom})
		require.Equal(t, status, rec.Code)
		body := decodeJSON(t, rec)
		require.Equal(t, id, body["id"])
		require.NotContains(t, body["message"], sdSora)
	}
	refused(sdSora, sdSora, http.StatusBadRequest, "rr.awards.vote_self")
	refused(sdJunho, sdGuest, http.StatusBadRequest, "rr.awards.candidate_invalid")
	refused(sdJunho, rrAdmin, http.StatusBadRequest, "rr.awards.candidate_invalid")
	refused(sdGuest, sdSora, http.StatusForbidden, "rr.awards.not_eligible")
	rec := env.do(http.MethodPut, cyclePath(c.ID)+"/vote", sdJunho, map[string]any{"nominee_id": 3})
	require.Equal(t, http.StatusBadRequest, rec.Code)

	// A nominee who left or was deactivated is no candidate.
	for _, id := range []string{sdInactive, rrLeftMember} {
		env.mem.awards.nominations = append(env.mem.awards.nominations, &sqlstore.Nomination{CycleID: c.ID, NominatorID: "x" + id, NomineeID: id, Reason: awReason})
		refused(sdJunho, id, http.StatusBadRequest, "rr.awards.candidate_invalid")
	}
	body := decodeJSON(t, env.do(http.MethodGet, cyclePath(c.ID)+"/candidates", sdJunho, nil))
	require.Len(t, body["candidates"], 2)

	env.at("2027-01-14", 9)
	refused(sdJunho, rrMember, http.StatusConflict, "rr.awards.not_voting")
	rec = env.do(http.MethodDelete, cyclePath(c.ID)+"/vote", sdJunho, nil)
	require.Equal(t, http.StatusConflict, rec.Code)
	require.Equal(t, "rr.awards.not_voting", decodeJSON(t, rec)["id"])

	env = newAwardEnv(t)
	committee := env.committeeCycle()
	rec = env.do(http.MethodPut, cyclePath(committee.ID)+"/vote", sdJunho, map[string]any{"nominee_id": sdSora})
	require.Equal(t, http.StatusConflict, rec.Code, "a committee cycle has no vote")
}

func TestVotersAfterTheVote(t *testing.T) {
	env := newAwardEnv(t)
	c := env.voteCycle()
	require.Equal(t, http.StatusOK, env.vote(c.ID, sdJunho, sdSora))
	require.Equal(t, http.StatusOK, env.vote(c.ID, rrMember, sdSora))
	admin := func() map[string]any {
		body := decodeJSON(t, env.do(http.MethodGet, programsPath(rrTeam), rrAdmin, nil))
		return body["programs"].([]any)[0].(map[string]any)["cycles"].([]any)[0].(map[string]any)
	}
	require.Equal(t, "2027-01-13", admin()["vote_ends_on"])
	require.Nil(t, admin()["voters"])

	env.at("2027-01-14", 9)
	require.EqualValues(t, 2, admin()["voters"])
	for who, want := range map[string]any{sdJunho: float64(2), rrAdmin: float64(2), rrMember: nil} {
		body := decodeJSON(t, env.do(http.MethodGet, cyclePath(c.ID), who, nil))
		require.Equal(t, "selecting", body["status"])
		require.Equal(t, false, body["can_vote"])
		require.Equal(t, want, body["voters"], who)
	}
}

// A committee cycle answers as in 023: none of the vote's values.
func TestCommitteeCycleHasNoVoteValues(t *testing.T) {
	env := newAwardEnv(t)
	c := env.committeeCycle()
	body := decodeJSON(t, env.do(http.MethodGet, cyclePath(c.ID), rrMember, nil))
	for _, key := range []string{"selection", "vote_ends_on", "can_vote", "my_vote", "voters", "bonus_points"} {
		require.NotContains(t, body, key)
	}
	require.Equal(t, sqlstore.AwardOpen, c.Status)
}

func TestDecisionWaitsForTheVote(t *testing.T) {
	env := newAwardEnv(t)
	c := env.voteCycle()
	rec := env.do(http.MethodPost, cyclePath(c.ID)+"/decision", sdJunho, map[string]any{"winner_ids": []string{sdSora}})
	require.Equal(t, http.StatusConflict, rec.Code)
	require.Equal(t, "rr.awards.still_open", decodeJSON(t, rec)["id"])
	env.at("2027-01-14", 9)
	rec = env.do(http.MethodPost, cyclePath(c.ID)+"/decision", sdJunho, map[string]any{"winner_ids": []string{sdSora}})
	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, "decided", decodeJSON(t, rec)["cycle"].(map[string]any)["status"])
}

// The committee sees the votes once the vote ended, never who cast them (FR-011, SC-004).
func TestCommitteeSeesVotesAfterTheVote(t *testing.T) {
	env := newAwardEnv(t)
	c := env.voteCycle()
	// One more nominee who gets no vote.
	env.mem.awards.nominations = append(env.mem.awards.nominations, &sqlstore.Nomination{CycleID: c.ID, NominatorID: sdGuest, NomineeID: sdJunho, Reason: awReason, CreatedAt: 1 << 40})
	for _, v := range [][2]string{{sdJunho, rrMember}, {rrAdmin, rrMember}, {rrMember, sdSora}} {
		require.Equal(t, http.StatusOK, env.vote(c.ID, v[0], v[1]))
	}
	nominees := func() []any {
		return decodeJSON(t, env.do(http.MethodGet, cyclePath(c.ID)+"/nominations", sdJunho, nil))["nominees"].([]any)
	}
	for _, n := range nominees() {
		require.NotContains(t, n, "votes", "not while voting")
	}
	require.Equal(t, sdSora, nominees()[0].(map[string]any)["user"].(map[string]any)["id"], "023 order while voting")

	env.at("2027-01-14", 9)
	got := nominees()
	order := []string{}
	votes := []any{}
	for _, n := range got {
		order = append(order, n.(map[string]any)["user"].(map[string]any)["id"].(string))
		votes = append(votes, n.(map[string]any)["votes"])
	}
	require.Equal(t, []string{rrMember, sdSora, sdJunho}, order, "most votes first")
	require.Equal(t, []any{float64(2), float64(1), float64(0)}, votes)
	raw := env.do(http.MethodGet, cyclePath(c.ID)+"/nominations", sdJunho, nil).Body.String()
	require.NotContains(t, raw, rrAdmin, "no voter is named")
}

// The app's clock may pass the end before the database's clock does: no counts until both agree.
func TestCommitteeSeesNoVotesWhileTheDatabaseSaysOpen(t *testing.T) {
	env := newAwardEnv(t)
	c := env.voteCycle()
	require.Equal(t, http.StatusOK, env.vote(c.ID, sdJunho, rrMember))
	env.at("2027-01-14", 9)
	env.mem.awards.endedVoteOpen = true
	nominees := decodeJSON(t, env.do(http.MethodGet, cyclePath(c.ID)+"/nominations", sdJunho, nil))["nominees"].([]any)
	for _, n := range nominees {
		require.NotContains(t, n, "votes")
	}
}
