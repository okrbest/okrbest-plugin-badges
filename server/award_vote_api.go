package main

import (
	"encoding/json"
	"net/http"
	"sort"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// Voting in an award cycle (specs/024-award-voting/contracts/api.md 구성원). Whom someone voted for
// is only ever shown to them (FR-008); no log or error names a vote (FR-021).

// awardCycleVoteSummary is the vote of a cycle in the admins' list. Voters is how many voted, once
// the vote ended.
type awardCycleVoteSummary struct {
	VoteEndsOn string `json:"vote_ends_on"`
	Voters     *int   `json:"voters"`
}

// awardCycleVoteBody is the vote of a cycle as a member sees it. Voters is for admins and the
// committee once the vote ended.
type awardCycleVoteBody struct {
	Selection  string                `json:"selection"`
	VoteEndsOn string                `json:"vote_ends_on"`
	CanVote    bool                  `json:"can_vote"`
	MyVote     *recognitionStateUser `json:"my_vote"`
	Voters     *int                  `json:"voters"`
}

// awardVotersAfter is how many voted in the cycle once its vote ended, nil before.
func (p *Plugin) awardVotersAfter(ctx *awardContext, c *sqlstore.AwardCycle) (*int, error) {
	if c.VoteUntil == nil || ctx.clock.now < *c.VoteUntil {
		return nil, nil
	}
	counts, err := p.store.AwardVoters([]string{c.ID})
	if err != nil {
		return nil, err
	}
	n := counts[c.ID]
	return &n, nil
}

// awardCycleVote is the cycle's vote as the visitor sees it, nil for a cycle without one.
func (p *Plugin) awardCycleVote(ctx *awardContext, v *awardVisit, status, myVote string) (*awardCycleVoteBody, error) {
	c := v.cycle
	if c.VoteUntil == nil {
		return nil, nil
	}
	body := &awardCycleVoteBody{
		Selection: awardSelectionVote, VoteEndsOn: ctx.awardCycleLastDay(c).String(),
		CanVote: status == awardVoting && v.member.takesPart(c),
	}
	if myVote != "" {
		u := p.stateUser(myVote)
		body.MyVote = &u
	}
	if v.admin || v.member.onCommittee(v.program) {
		var err error
		if body.Voters, err = p.awardVotersAfter(ctx, c); err != nil {
			return nil, err
		}
	}
	return body, nil
}

// votingVisit reads the cycle of a vote request, answering when its vote is not open or not
// open to the caller.
func (p *Plugin) votingVisit(w http.ResponseWriter, r *http.Request, userID string) (*awardVisit, bool) {
	v, err := p.visitAward(r, userID)
	if err == nil && awardStatus(v.cycle, notificationNow().UnixMilli()) != awardVoting {
		err = sqlstore.ErrAwardNotVoting
	}
	if err != nil {
		p.writeAwardError(w, userID, err)
		return nil, false
	}
	if !v.member.takesPart(v.cycle) {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrAwardNotEligible, status: http.StatusForbidden})
		return nil, false
	}
	return v, true
}

// awardCandidate reports whether someone may get votes in the cycle: nominated, and still taking
// part in it.
func (p *Plugin) awardCandidate(c *sqlstore.AwardCycle, id string) (bool, error) {
	m, err := p.readAwardMember(c.TeamID, id, c.ScopeUnitID != nil)
	return err == nil && m.takesPart(c), err
}

type awardCandidatesBody struct {
	Candidates []recognitionStateUser `json:"candidates"`
}

// getAwardCandidates lists whom the caller may vote for, by name: never a reason or a count.
func (p *Plugin) getAwardCandidates(w http.ResponseWriter, r *http.Request, userID string) {
	v, ok := p.votingVisit(w, r, userID)
	if !ok {
		return
	}
	ids, err := p.store.AwardCandidates(v.cycle.ID)
	if err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return
	}
	body := awardCandidatesBody{Candidates: []recognitionStateUser{}}
	for _, id := range ids {
		if id == userID {
			continue
		}
		ok, err := p.awardCandidate(v.cycle, id)
		if err != nil {
			p.writeRecognitionInternalError(w, userID, err)
			return
		}
		if ok {
			body.Candidates = append(body.Candidates, p.stateUser(id))
		}
	}
	sort.SliceStable(body.Candidates, func(i, j int) bool {
		a, b := body.Candidates[i], body.Candidates[j]
		if a.DisplayName != b.DisplayName {
			return a.DisplayName < b.DisplayName
		}
		return a.ID < b.ID
	})
	writeRecognitionJSON(w, http.StatusOK, body)
}

func (p *Plugin) saveAwardVote(w http.ResponseWriter, r *http.Request, userID string) {
	var req struct {
		NomineeID string `json:"nominee_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrRequestInvalid, status: http.StatusBadRequest})
		return
	}
	v, ok := p.votingVisit(w, r, userID)
	if !ok {
		return
	}
	if req.NomineeID == userID {
		p.writeRecognitionError(w, userID, *badField(rrErrAwardVoteSelf, "nominee_id"))
		return
	}
	candidate, err := p.awardCandidate(v.cycle, req.NomineeID)
	if err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return
	}
	if !candidate {
		p.writeRecognitionError(w, userID, *badField(rrErrAwardCandidateInvalid, "nominee_id"))
		return
	}
	if err := p.store.SaveVote(sqlstore.AwardVote{CycleID: v.cycle.ID, VoterID: userID, NomineeID: req.NomineeID, UpdatedAt: notificationNow().UnixMilli()}); err != nil {
		p.writeAwardError(w, userID, err)
		return
	}
	p.writeAwardCycle(w, v)
}

// deleteAwardVote takes back the caller's vote while the vote is open. Like withdrawing a
// nomination it asks only for an active member.
func (p *Plugin) deleteAwardVote(w http.ResponseWriter, r *http.Request, userID string) {
	v, err := p.visitAward(r, userID)
	if err == nil && awardStatus(v.cycle, notificationNow().UnixMilli()) != awardVoting {
		err = sqlstore.ErrAwardNotVoting
	}
	if err != nil {
		p.writeAwardError(w, userID, err)
		return
	}
	if !v.member.active {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrAwardNotEligible, status: http.StatusForbidden})
		return
	}
	if err := p.store.DeleteVote(v.cycle.ID, userID); err != nil {
		p.writeAwardError(w, userID, err)
		return
	}
	p.writeAwardCycle(w, v)
}
