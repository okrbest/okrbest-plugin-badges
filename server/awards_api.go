package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/gorilla/mux"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// Award cycles as members see them (specs/023-award-programs/contracts/api.md). A nomination is
// only ever shown to its author and to the committee (FR-010).

// Limits of a nomination's reason (data-model.md Nomination.reason) and of a cycle's winners.
const (
	minAwardReason  = 10
	maxAwardReason  = 500
	maxAwardWinners = 5
)

// Why a decision is refused before it reaches the store.
var (
	errAwardWinnerSelf      = errors.New("a committee member named themselves")
	errAwardChannelRequired = errors.New("no recognition channel to announce winners in")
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

// awardCycleOf describes the cycle as the visitor sees it now.
func (p *Plugin) awardCycleOf(v *awardVisit) (awardCycleBody, error) {
	ctx, err := p.newAwardContext(v.cycle.TeamID)
	if err != nil {
		return awardCycleBody{}, err
	}
	mine, err := p.store.NominationsBy(v.member.id, []string{v.cycle.ID})
	if err != nil {
		return awardCycleBody{}, err
	}
	return p.awardCycleBody(ctx, v, mine[v.cycle.ID])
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
	body, err := p.awardCycleOf(v)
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

// The committee's part: reading every nomination and deciding the winners.

type awardGivenNominationBody struct {
	Nominator recognitionStateUser `json:"nominator"`
	Reason    string               `json:"reason"`
}

type awardNomineeBody struct {
	User        recognitionStateUser       `json:"user"`
	CanWin      bool                       `json:"can_win"`
	Nominations []awardGivenNominationBody `json:"nominations"`
}

// committeeVisit reads the cycle of a committee member's request, answering anyone else.
func (p *Plugin) committeeVisit(w http.ResponseWriter, r *http.Request, userID string) (*awardVisit, bool) {
	v, err := p.visitAward(r, userID)
	if err != nil {
		p.writeAwardError(w, userID, err)
		return nil, false
	}
	if !v.member.onCommittee(v.program) {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrForbidden, status: http.StatusForbidden})
		return nil, false
	}
	return v, true
}

func (p *Plugin) getAwardNominations(w http.ResponseWriter, r *http.Request, userID string) {
	v, ok := p.committeeVisit(w, r, userID)
	if !ok {
		return
	}
	cycle, err := p.awardCycleOf(v)
	if err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return
	}
	nominations, err := p.store.AwardNominations(v.cycle.ID)
	if err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return
	}
	lookups := newStateLookups()
	nominees := []*awardNomineeBody{}
	for _, n := range nominations {
		if len(nominees) == 0 || nominees[len(nominees)-1].User.ID != n.NomineeID {
			nominees = append(nominees, &awardNomineeBody{
				User:   p.lookupUser(lookups, n.NomineeID),
				CanWin: n.NomineeID != userID && p.activeCelebrationMember(v.cycle.TeamID, n.NomineeID),
			})
		}
		last := nominees[len(nominees)-1]
		last.Nominations = append(last.Nominations, awardGivenNominationBody{Nominator: p.lookupUser(lookups, n.NominatorID), Reason: n.Reason})
	}
	writeRecognitionJSON(w, http.StatusOK, map[string]any{"cycle": cycle, "nominees": nominees})
}

// checkAwardWinners checks what the store cannot: who decides and whether the winners are still
// members of the team. The store checks that they were nominated, once each.
func (p *Plugin) checkAwardWinners(v *awardVisit, winnerIDs []string) error {
	for _, id := range winnerIDs {
		if id == v.member.id {
			return errAwardWinnerSelf
		}
	}
	if len(winnerIDs) > maxAwardWinners {
		return sqlstore.ErrAwardWinnersInvalid
	}
	for _, id := range winnerIDs {
		if !p.activeCelebrationMember(v.cycle.TeamID, id) {
			return sqlstore.ErrAwardWinnersInvalid
		}
	}
	if len(winnerIDs) == 0 {
		return nil
	}
	settings, err := p.store.GetTeamRecognitionSettings(v.cycle.TeamID)
	if err != nil {
		return err
	}
	channelID, err := p.awardChannel(settings)
	if err == nil && channelID == "" {
		return errAwardChannelRequired
	}
	return err
}

// decideAward ends a cycle with its winners, or without one when none is named.
func (p *Plugin) decideAward(w http.ResponseWriter, r *http.Request, userID string) {
	var req struct {
		WinnerIDs *[]string `json:"winner_ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.WinnerIDs == nil {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrRequestInvalid, status: http.StatusBadRequest})
		return
	}
	v, ok := p.committeeVisit(w, r, userID)
	if !ok {
		return
	}
	now := notificationNow().UnixMilli()
	var err error
	switch awardStatus(v.cycle, now) {
	case awardNominating:
		err = sqlstore.ErrAwardStillOpen
	case awardSelecting:
		if err = p.checkAwardWinners(v, *req.WinnerIDs); err == nil {
			err = p.store.DecideAwardCycle(v.cycle.ID, userID, *req.WinnerIDs, now)
		}
	default:
		err = sqlstore.ErrAwardDecided
	}
	if err != nil {
		p.writeAwardError(w, userID, err)
		return
	}
	if v.cycle, err = p.store.AwardCycle(v.cycle.ID); err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return
	}
	// The decision stands when a card fails: the daily job posts it.
	unposted, err := p.publishAwardCycle(v.cycle, now)
	if err != nil {
		p.mm.Log.Error("Failed to post award cards; the daily job tries again", "cycle_id", v.cycle.ID, "error", err.Error())
	}
	body, err := p.awardCycleOf(v)
	if err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return
	}
	writeRecognitionJSON(w, http.StatusOK, map[string]any{"cycle": body, "unposted": unposted})
}
