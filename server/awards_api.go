package main

import (
	"encoding/json"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/gorilla/mux"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// Award cycles as members see them (specs/023-award-programs/contracts/api.md). A nomination is
// only ever shown to its author and to the committee (FR-010).

// Limits of a nomination's reason (data-model.md Nomination.reason).
const (
	minAwardReason = 10
	maxAwardReason = 500
)

type awardNominationBody struct {
	Nominee recognitionStateUser `json:"nominee"`
	Reason  string               `json:"reason"`
}

type awardCycleBody struct {
	ID           string                `json:"id"`
	Name         string                `json:"name"`
	Description  string                `json:"description"`
	StartsOn     string                `json:"starts_on"`
	EndsOn       string                `json:"ends_on"`
	Status       string                `json:"status"`
	ScopeUnit    *awardUnitBody        `json:"scope_unit"`
	Badge        recognitionStateBadge `json:"badge"`
	CanNominate  bool                  `json:"can_nominate"`
	IsCommittee  bool                  `json:"is_committee"`
	MyNomination *awardNominationBody  `json:"my_nomination"`
}

// awardVisit is a member's request about one cycle.
type awardVisit struct {
	cycle   *sqlstore.AwardCycle
	program *sqlstore.AwardProgram
	member  awardMember
}

// visitAward reads the cycle a request names. A cycle of a team the caller is not in is not found.
func (p *Plugin) visitAward(r *http.Request, userID string) (*awardVisit, error) {
	c, err := p.store.AwardCycle(mux.Vars(r)["id"])
	if err != nil {
		return nil, err
	}
	if !p.recognitionAccessFor(userID, c.TeamID).member {
		return nil, sqlstore.ErrAwardNotFound
	}
	v := &awardVisit{cycle: c}
	if v.program, err = p.store.AwardProgram(c.TeamID, c.ProgramID); err != nil {
		return nil, err
	}
	v.member, err = p.readAwardMember(c.TeamID, userID, c.ScopeUnitID != nil)
	return v, err
}

func (p *Plugin) awardCycleBody(ctx *awardContext, v *awardVisit, mine *sqlstore.Nomination) (awardCycleBody, error) {
	c := v.cycle
	body := awardCycleBody{
		ID: c.ID, Name: c.Name, Description: c.Description, StartsOn: c.StartsOn, EndsOn: c.EndsOn, Status: awardStatus(c, ctx.clock.now),
		ScopeUnit: ctx.unitBody(c.ScopeUnitID), IsCommittee: v.member.onCommittee(v.program),
	}
	body.CanNominate = body.Status == awardNominating && v.member.takesPart(c)
	if mine != nil {
		body.MyNomination = &awardNominationBody{Nominee: p.stateUser(mine.NomineeID), Reason: mine.Reason}
	}
	var err error
	body.Badge, err = p.awardBadge(c.BadgeID)
	return body, err
}

// writeAwardCycle answers with the cycle as the visitor sees it now.
func (p *Plugin) writeAwardCycle(w http.ResponseWriter, v *awardVisit) {
	ctx, err := p.newAwardContext(v.cycle.TeamID)
	if err != nil {
		p.writeRecognitionInternalError(w, v.member.id, err)
		return
	}
	mine, err := p.store.NominationsBy(v.member.id, []string{v.cycle.ID})
	if err != nil {
		p.writeRecognitionInternalError(w, v.member.id, err)
		return
	}
	body, err := p.awardCycleBody(ctx, v, mine[v.cycle.ID])
	if err != nil {
		p.writeRecognitionInternalError(w, v.member.id, err)
		return
	}
	writeRecognitionJSON(w, http.StatusOK, body)
}

func (p *Plugin) getAwardCycle(w http.ResponseWriter, r *http.Request, userID string) {
	v, err := p.visitAward(r, userID)
	if err != nil {
		p.writeAwardError(w, userID, err)
		return
	}
	p.writeAwardCycle(w, v)
}

// nominatingVisit reads the cycle of a nomination request, answering when it is closed or not open
// to the caller.
func (p *Plugin) nominatingVisit(w http.ResponseWriter, r *http.Request, userID string) (*awardVisit, bool) {
	v, err := p.visitAward(r, userID)
	if err == nil && awardStatus(v.cycle, notificationNow().UnixMilli()) != awardNominating {
		err = sqlstore.ErrAwardClosed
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

func (p *Plugin) saveNomination(w http.ResponseWriter, r *http.Request, userID string) {
	var req struct {
		NomineeID string `json:"nominee_id"`
		Reason    string `json:"reason"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrRequestInvalid, status: http.StatusBadRequest})
		return
	}
	v, ok := p.nominatingVisit(w, r, userID)
	if !ok {
		return
	}
	if req.NomineeID == userID {
		p.writeRecognitionError(w, userID, *badField(rrErrAwardNomineeSelf, "nominee_id"))
		return
	}
	nominee, err := p.readAwardMember(v.cycle.TeamID, req.NomineeID, v.cycle.ScopeUnitID != nil)
	if err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return
	}
	if !nominee.takesPart(v.cycle) {
		p.writeRecognitionError(w, userID, *badField(rrErrAwardNomineeInvalid, "nominee_id"))
		return
	}
	reason := strings.TrimSpace(req.Reason)
	if n := utf8.RuneCountInString(reason); n < minAwardReason || n > maxAwardReason {
		p.writeRecognitionError(w, userID, *badField(rrErrAwardReasonLength, "reason"))
		return
	}
	if err := p.store.SaveNomination(sqlstore.Nomination{
		CycleID: v.cycle.ID, NominatorID: userID, NomineeID: req.NomineeID, Reason: reason, UpdatedAt: notificationNow().UnixMilli(),
	}); err != nil {
		p.writeAwardError(w, userID, err)
		return
	}
	p.writeAwardCycle(w, v)
}

func (p *Plugin) deleteNomination(w http.ResponseWriter, r *http.Request, userID string) {
	v, ok := p.nominatingVisit(w, r, userID)
	if !ok {
		return
	}
	if err := p.store.DeleteNomination(v.cycle.ID, userID); err != nil {
		p.writeAwardError(w, userID, err)
		return
	}
	p.writeAwardCycle(w, v)
}
