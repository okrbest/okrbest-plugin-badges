package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gorilla/mux"
	"github.com/mattermost/mattermost/server/public/model"

	"github.com/larkox/mattermost-plugin-badges/badgesmodel"
	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// Award programs as team admins manage them (specs/023-award-programs/contracts/api.md).

// Error IDs of the award API.
const (
	rrErrAwardNotFound          = "rr.awards.not_found"
	rrErrAwardNameLength        = "rr.awards.name_length"
	rrErrAwardDescriptionLength = "rr.awards.description_length"
	rrErrAwardPeriodInvalid     = "rr.awards.period_invalid"
	rrErrAwardStartPast         = "rr.awards.start_past"
	rrErrAwardScopeInvalid      = "rr.awards.scope_invalid"
	rrErrAwardBadgeInvalid      = "rr.awards.badge_invalid"
	rrErrAwardCommitteeInvalid  = "rr.awards.committee_invalid"
	rrErrAwardEnded             = "rr.awards.ended"
	rrErrAwardClosed            = "rr.awards.closed"
	rrErrAwardNotEligible       = "rr.awards.not_eligible"
	rrErrAwardNomineeSelf       = "rr.awards.nominee_self"
	rrErrAwardNomineeInvalid    = "rr.awards.nominee_invalid"
	rrErrAwardReasonLength      = "rr.awards.reason_length"
	rrErrAwardStillOpen         = "rr.awards.still_open"
	rrErrAwardAlreadyDecided    = "rr.awards.already_decided"
	rrErrAwardWinnerSelf        = "rr.awards.winner_self"
	rrErrAwardWinnersInvalid    = "rr.awards.winners_invalid"
	rrErrAwardChannelRequired   = "rr.awards.channel_required"
	rrErrAwardVoteDaysInvalid   = "rr.awards.vote_days_invalid"
	rrErrAwardBonusInvalid      = "rr.awards.bonus_invalid"
	rrErrAwardBonusPointsOff    = "rr.awards.bonus_points_off"
	rrErrAwardNotVoting         = "rr.awards.not_voting"
	rrErrAwardVoteSelf          = "rr.awards.vote_self"
	rrErrAwardCandidateInvalid  = "rr.awards.candidate_invalid"
)

// Limits of a program (data-model.md AwardProgram, AwardCommittee).
const (
	maxAwardName        = 40
	maxAwardDescription = 300
	maxAwardCommittee   = 10
)

// How a program picks its winners, and its limits (specs/024-award-voting/data-model.md).
const (
	awardSelectionCommittee = "committee"
	awardSelectionVote      = "vote"
	defaultAwardVoteDays    = 3
	maxAwardVoteDays        = 14
	maxAwardBonusPoints     = 10000
)

// awardSelection names how a program or cycle picks its winners.
func awardSelection(voting bool) string {
	if voting {
		return awardSelectionVote
	}
	return awardSelectionCommittee
}

func (p *Plugin) initializeAwardAPI(apiRouter *mux.Router) {
	apiRouter.HandleFunc("/award_programs", p.extractUserMiddleWare(p.getAwardPrograms, ResponseTypeJSON)).Methods(http.MethodGet)
	apiRouter.HandleFunc("/award_programs", p.extractUserMiddleWare(p.createAwardProgram, ResponseTypeJSON)).Methods(http.MethodPost)
	apiRouter.HandleFunc("/award_programs/{id}", p.extractUserMiddleWare(p.updateAwardProgram, ResponseTypeJSON)).Methods(http.MethodPut)
	apiRouter.HandleFunc("/award_programs/{id}/end", p.extractUserMiddleWare(p.endAwardProgram, ResponseTypeJSON)).Methods(http.MethodPost)
	apiRouter.HandleFunc("/awards", p.extractUserMiddleWare(p.getAwards, ResponseTypeJSON)).Methods(http.MethodGet)
	apiRouter.HandleFunc("/awards/cycles/{id}", p.extractUserMiddleWare(p.getAwardCycle, ResponseTypeJSON)).Methods(http.MethodGet)
	apiRouter.HandleFunc("/awards/cycles/{id}/nomination", p.extractUserMiddleWare(p.saveNomination, ResponseTypeJSON)).Methods(http.MethodPut)
	apiRouter.HandleFunc("/awards/cycles/{id}/nomination", p.extractUserMiddleWare(p.deleteNomination, ResponseTypeJSON)).Methods(http.MethodDelete)
	apiRouter.HandleFunc("/awards/cycles/{id}/nominations", p.extractUserMiddleWare(p.getAwardNominations, ResponseTypeJSON)).Methods(http.MethodGet)
	apiRouter.HandleFunc("/awards/cycles/{id}/decision", p.extractUserMiddleWare(p.decideAward, ResponseTypeJSON)).Methods(http.MethodPost)
	apiRouter.HandleFunc("/awards/cycles/{id}/candidates", p.extractUserMiddleWare(p.getAwardCandidates, ResponseTypeJSON)).Methods(http.MethodGet)
	apiRouter.HandleFunc("/awards/cycles/{id}/vote", p.extractUserMiddleWare(p.saveAwardVote, ResponseTypeJSON)).Methods(http.MethodPut)
	apiRouter.HandleFunc("/awards/cycles/{id}/vote", p.extractUserMiddleWare(p.deleteAwardVote, ResponseTypeJSON)).Methods(http.MethodDelete)
}

type awardUnitBody struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type awardPeriodBody struct {
	StartOn string `json:"start_on"`
	EndOn   string `json:"end_on"`
}

type awardCycleSummaryBody struct {
	ID          string `json:"id"`
	StartsOn    string `json:"starts_on"`
	EndsOn      string `json:"ends_on"`
	Status      string `json:"status"`
	Nominations int    `json:"nominations"`
	// The vote's values are there only for a cycle with a vote (specs/024-award-voting).
	*awardCycleVoteSummary
}

type awardProgramBody struct {
	ID          string                  `json:"id"`
	Name        string                  `json:"name"`
	Description string                  `json:"description"`
	Cadence     string                  `json:"cadence"`
	Active      bool                    `json:"active"`
	Next        *awardPeriodBody        `json:"next"`
	ScopeUnit   *awardUnitBody          `json:"scope_unit"`
	Badge       recognitionStateBadge   `json:"badge"`
	Committee   *[]rewardManagerBody    `json:"committee"`
	Selection   string                  `json:"selection"`
	VoteDays    int                     `json:"vote_days"`
	BonusPoints int                     `json:"bonus_points"`
	Cycles      []awardCycleSummaryBody `json:"cycles"`
}

type awardProgramsBody struct {
	Today         string                  `json:"today"`
	ChannelReady  bool                    `json:"channel_ready"`
	PointsEnabled bool                    `json:"points_enabled"`
	Programs      []awardProgramBody      `json:"programs"`
	Units         []awardUnitBody         `json:"units"`
	Badges        []recognitionStateBadge `json:"badges"`
}

// What people see of an open cycle (contracts/api.md status).
const (
	awardNominating = "nominating"
	awardVoting     = "voting"
	awardSelecting  = "selecting"
)

// awardStatus is where a cycle is for the people looking at it: an open one is nominating, then
// voting when it has a vote, then selecting.
func awardStatus(c *sqlstore.AwardCycle, now int64) string {
	switch {
	case c.Status != sqlstore.AwardOpen:
		return c.Status
	case now < c.NominateUntil:
		return awardNominating
	case now < awardDecidableAt(c):
		return awardVoting
	}
	return awardSelecting
}

// awardDecidableAt is when the committee may decide the cycle and is told to: the end of the vote,
// or of nominations without one (specs/024-award-voting research R2).
func awardDecidableAt(c *sqlstore.AwardCycle) int64 {
	if c.VoteUntil != nil {
		return *c.VoteUntil
	}
	return c.NominateUntil
}

// awardVoteLastDay is the last day of a vote that runs until voteUntil.
func awardVoteLastDayOf(voteUntil int64, loc *time.Location) civilDate {
	return civilDateOf(time.UnixMilli(voteUntil - 1).In(loc))
}

// awardContext is what answering an award request reads once: the team's settings, its clock and
// its units.
type awardContext struct {
	teamID   string
	settings *sqlstore.TeamRecognitionSettings
	clock    awardClock
	units    map[string]sqlstore.OrgUnit
}

func (p *Plugin) newAwardContext(teamID string) (*awardContext, error) {
	settings, err := p.store.GetTeamRecognitionSettings(teamID)
	if err != nil {
		return nil, err
	}
	clock, err := newAwardClock(settings)
	if err != nil {
		return nil, err
	}
	units, err := p.awardUnits(teamID)
	return &awardContext{teamID: teamID, settings: settings, clock: clock, units: units}, err
}

// unitBody names the unit a program or cycle is open to, nil for the whole team. A unit that is
// gone has no name.
func (ctx *awardContext) unitBody(id *string) *awardUnitBody {
	if id == nil {
		return nil
	}
	return &awardUnitBody{ID: *id, Name: ctx.units[*id].Name}
}

func awardBadgeBody(b *badgesmodel.Badge) recognitionStateBadge {
	return recognitionStateBadge{ID: string(b.ID), Name: b.Name, Image: b.Image, ImageType: string(b.ImageType)}
}

// awardBadge describes a badge, with no name when it was deleted.
func (p *Plugin) awardBadge(id string) (recognitionStateBadge, error) {
	b, err := p.store.GetBadge(badgesmodel.BadgeID(id))
	if errors.Is(err, sqlstore.ErrBadgeNotFound) {
		return recognitionStateBadge{ID: id}, nil
	}
	if err != nil {
		return recognitionStateBadge{}, err
	}
	return awardBadgeBody(b), nil
}

// nextOf is the program's next cycle, nil when it ended or ran its only one.
func (ctx *awardContext) nextOf(program *sqlstore.AwardProgram) (*awardPeriodBody, error) {
	base, err := awardProgramPeriod(program)
	if err != nil {
		return nil, err
	}
	next, _, ok := nextAwardPeriod(program.Cadence, base, program.Opened, ctx.clock.today)
	if !program.Active || !ok {
		return nil, nil
	}
	return &awardPeriodBody{StartOn: next.Start.String(), EndOn: next.End.String()}, nil
}

func (p *Plugin) awardProgramBody(ctx *awardContext, program *sqlstore.AwardProgram, cycles []*sqlstore.AwardCycle) (awardProgramBody, error) {
	body := awardProgramBody{
		ID: program.ID, Name: program.Name, Description: program.Description, Cadence: program.Cadence, Active: program.Active,
		ScopeUnit: ctx.unitBody(program.ScopeUnitID), Committee: p.managerBodies(program.TeamID, program.CommitteeIDs),
		Cycles: []awardCycleSummaryBody{}, Selection: awardSelection(program.VoteDays != nil), VoteDays: defaultAwardVoteDays,
		BonusPoints: program.BonusPoints,
	}
	if program.VoteDays != nil {
		body.VoteDays = *program.VoteDays
	}
	var err error
	if body.Next, err = ctx.nextOf(program); err != nil {
		return body, err
	}
	if body.Badge, err = p.awardBadge(program.BadgeID); err != nil {
		return body, err
	}
	for _, c := range cycles {
		if c.ProgramID == program.ID {
			one := awardCycleSummaryBody{
				ID: c.ID, StartsOn: c.StartsOn, EndsOn: c.EndsOn, Status: awardStatus(c, ctx.clock.now), Nominations: c.Nominations,
			}
			if c.VoteUntil != nil {
				one.awardCycleVoteSummary = &awardCycleVoteSummary{VoteEndsOn: ctx.awardCycleLastDay(c).String()}
				if one.Voters, err = p.awardVotersAfter(ctx, c); err != nil {
					return body, err
				}
			}
			body.Cycles = append(body.Cycles, one)
		}
	}
	return body, nil
}

func (p *Plugin) getAwardPrograms(w http.ResponseWriter, r *http.Request, userID string) {
	teamID, ok := p.awardAdminTeam(w, r, userID)
	if !ok {
		return
	}
	body, err := p.awardProgramsOf(teamID, userID)
	if err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return
	}
	writeRecognitionJSON(w, http.StatusOK, body)
}

func (p *Plugin) awardProgramsOf(teamID, userID string) (*awardProgramsBody, error) {
	ctx, err := p.newAwardContext(teamID)
	if err != nil {
		return nil, err
	}
	user, err := p.mm.User.Get(userID)
	if err != nil {
		return nil, err
	}
	programs, err := p.store.AwardPrograms(teamID)
	if err != nil {
		return nil, err
	}
	cycles, err := p.store.AwardProgramCycles(teamID)
	if err != nil {
		return nil, err
	}
	channelID, err := p.awardChannel(ctx.settings)
	if err != nil {
		return nil, err
	}
	body := &awardProgramsBody{
		Today: ctx.clock.today.String(), ChannelReady: channelID != "", PointsEnabled: ctx.pointsEnabled(),
		Programs: []awardProgramBody{}, Units: []awardUnitBody{}, Badges: []recognitionStateBadge{},
	}
	for _, program := range programs {
		one, err := p.awardProgramBody(ctx, program, cycles)
		if err != nil {
			return nil, err
		}
		body.Programs = append(body.Programs, one)
	}
	for _, u := range ctx.units {
		body.Units = append(body.Units, awardUnitBody{ID: u.ID, Name: u.Name})
	}
	sort.Slice(body.Units, func(i, j int) bool {
		a, b := body.Units[i], body.Units[j]
		return a.Name < b.Name || (a.Name == b.Name && a.ID < b.ID)
	})
	for _, b := range p.grantableBadges(user) {
		body.Badges = append(body.Badges, awardBadgeBody(b))
	}
	sort.SliceStable(body.Badges, func(i, j int) bool { return body.Badges[i].Name < body.Badges[j].Name })
	return body, nil
}

// awardAdminTeam reads the team of an admin's request, answering when it is not valid or the
// caller is not an admin there.
func (p *Plugin) awardAdminTeam(w http.ResponseWriter, r *http.Request, userID string) (string, bool) {
	teamID := r.URL.Query().Get("team_id")
	if !model.IsValidId(teamID) {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrRequestInvalid, status: http.StatusBadRequest})
		return "", false
	}
	return teamID, p.adminAccess(w, userID, teamID)
}

type awardProgramRequest struct {
	Name         string   `json:"name"`
	Description  string   `json:"description"`
	Cadence      string   `json:"cadence"`
	StartOn      *string  `json:"start_on"`
	EndOn        *string  `json:"end_on"`
	ScopeUnitID  *string  `json:"scope_unit_id"`
	BadgeID      string   `json:"badge_id"`
	CommitteeIDs []string `json:"committee_ids"`
	// Selection, VoteDays and BonusPoints keep the saved values when left out (specs/024-award-voting).
	Selection   *string `json:"selection"`
	VoteDays    *int    `json:"vote_days"`
	BonusPoints *int    `json:"bonus_points"`
}

func (p *Plugin) createAwardProgram(w http.ResponseWriter, r *http.Request, userID string) {
	p.saveAwardProgram(w, r, userID, "")
}

func (p *Plugin) updateAwardProgram(w http.ResponseWriter, r *http.Request, userID string) {
	p.saveAwardProgram(w, r, userID, mux.Vars(r)["id"])
}

// saveAwardProgram makes a program, or changes the one named id. A cycle whose first day has come
// opens at once and is announced, as the daily job would do (research R2).
func (p *Plugin) saveAwardProgram(w http.ResponseWriter, r *http.Request, userID, id string) {
	teamID, ok := p.awardAdminTeam(w, r, userID)
	if !ok {
		return
	}
	var req awardProgramRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrRequestInvalid, status: http.StatusBadRequest})
		return
	}
	ctx, err := p.newAwardContext(teamID)
	if err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return
	}
	var saved *sqlstore.AwardProgram
	var bad *recognitionError
	// A cycle may open between reading the program and saving it; then the dates are checked again.
	for attempt := 0; attempt < 3; attempt++ {
		saved, bad, err = p.storeAwardProgram(ctx, userID, id, &req)
		if !errors.Is(err, sqlstore.ErrAwardChanged) {
			break
		}
	}
	switch {
	case bad != nil:
		p.writeRecognitionError(w, userID, *bad)
		return
	case err != nil:
		p.writeAwardError(w, userID, err)
		return
	}
	body, err := p.startAwardProgram(ctx, saved.ID)
	if err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return
	}
	status := http.StatusOK
	if id == "" {
		status = http.StatusCreated
	}
	writeRecognitionJSON(w, status, body)
}

// storeAwardProgram checks the request and stores it. bad is the value at fault, if any.
func (p *Plugin) storeAwardProgram(ctx *awardContext, userID, id string, req *awardProgramRequest) (*sqlstore.AwardProgram, *recognitionError, error) {
	var old *sqlstore.AwardProgram
	if id != "" {
		var err error
		if old, err = p.store.AwardProgram(ctx.teamID, id); err != nil {
			return nil, nil, err
		}
		if !old.Active {
			return p.storeAwardCommittee(ctx, userID, old, req)
		}
	}
	next, bad, err := p.checkAwardProgram(ctx, userID, old, req)
	if bad != nil || err != nil {
		return nil, bad, err
	}
	next.UpdatedBy, next.UpdatedAt = userID, ctx.clock.now
	if old != nil {
		return next, nil, p.store.UpdateAwardProgram(*next, old.Opened)
	}
	next.ID, next.TeamID, next.CreatedBy, next.CreatedAt = model.NewId(), ctx.teamID, userID, ctx.clock.now
	return next, nil, p.store.CreateAwardProgram(*next)
}

// storeAwardCommittee changes only the committee of an ended program, for a cycle still open:
// anything else changed is refused as for any ended program (review T018).
func (p *Plugin) storeAwardCommittee(ctx *awardContext, userID string, old *sqlstore.AwardProgram, req *awardProgramRequest) (*sqlstore.AwardProgram, *recognitionError, error) {
	if strings.TrimSpace(req.Name) != old.Name || strings.TrimSpace(req.Description) != old.Description || req.Cadence != old.Cadence ||
		req.StartOn != nil || req.EndOn != nil || derefString(req.ScopeUnitID) != derefString(old.ScopeUnitID) || req.BadgeID != old.BadgeID ||
		!sameAwardVote(old, req) {
		return nil, nil, sqlstore.ErrAwardEnded
	}
	if n := len(req.CommitteeIDs); n < 1 || n > maxAwardCommittee || !p.validNamedPeople(ctx.teamID, req.CommitteeIDs, old.CommitteeIDs) {
		return nil, badField(rrErrAwardCommitteeInvalid, "committee_ids"), nil
	}
	if err := p.store.ChangeAwardCommittee(ctx.teamID, old.ID, req.CommitteeIDs, userID, ctx.clock.now); err != nil {
		return nil, nil, err
	}
	next := *old
	next.CommitteeIDs = req.CommitteeIDs
	return &next, nil, nil
}

// checkAwardProgram turns a request into the program to store. Values that are the same as the
// saved ones are not checked again: a badge, a unit or a person may be gone since (contracts/api.md).
func (p *Plugin) checkAwardProgram(ctx *awardContext, userID string, old *sqlstore.AwardProgram, req *awardProgramRequest) (*sqlstore.AwardProgram, *recognitionError, error) {
	next := sqlstore.AwardProgram{Active: true}
	if old != nil {
		next = *old
	}
	next.Name, next.Description = strings.TrimSpace(req.Name), strings.TrimSpace(req.Description)
	if n := utf8.RuneCountInString(next.Name); n < 1 || n > maxAwardName {
		return nil, badField(rrErrAwardNameLength, "name"), nil
	}
	if utf8.RuneCountInString(next.Description) > maxAwardDescription {
		return nil, badField(rrErrAwardDescriptionLength, "description"), nil
	}
	if req.Cadence != sqlstore.AwardMonthly && req.Cadence != sqlstore.AwardQuarterly && req.Cadence != sqlstore.AwardOnce {
		return nil, badField(rrErrRequestInvalid, "cadence"), nil
	}
	if bad := ctx.voteOfAwardProgram(&next, old, req); bad != nil {
		return nil, bad, nil
	}
	if bad, err := p.scheduleAwardProgram(ctx, &next, old, req); bad != nil || err != nil {
		return nil, bad, err
	}
	if next.VoteDays != nil {
		base, err := awardProgramPeriod(&next)
		if err != nil {
			return nil, nil, err
		}
		if !validAwardVotePeriod(next.Cadence, base, *next.VoteDays) {
			return nil, badField(rrErrAwardPeriodInvalid, "vote_days"), nil
		}
	}

	if req.ScopeUnitID != nil && (old == nil || derefString(old.ScopeUnitID) != *req.ScopeUnitID) {
		if _, ok := ctx.units[*req.ScopeUnitID]; !ok {
			return nil, badField(rrErrAwardScopeInvalid, "scope_unit_id"), nil
		}
	}
	next.ScopeUnitID = req.ScopeUnitID

	if old == nil || old.BadgeID != req.BadgeID {
		user, err := p.mm.User.Get(userID)
		if err != nil {
			return nil, nil, err
		}
		mayGive := false
		for _, b := range p.grantableBadges(user) {
			mayGive = mayGive || string(b.ID) == req.BadgeID
		}
		if !mayGive {
			return nil, badField(rrErrAwardBadgeInvalid, "badge_id"), nil
		}
	}
	next.BadgeID = req.BadgeID

	var saved []string
	if old != nil {
		saved = old.CommitteeIDs
	}
	if n := len(req.CommitteeIDs); n < 1 || n > maxAwardCommittee || !p.validNamedPeople(ctx.teamID, req.CommitteeIDs, saved) {
		return nil, badField(rrErrAwardCommitteeInvalid, "committee_ids"), nil
	}
	next.CommitteeIDs = req.CommitteeIDs
	return &next, nil, nil
}

// scheduleAwardProgram sets the program's cadence and base period. Without new dates the next
// cycle stays where it is. New dates start counting again, after any cycle already opened.
func (p *Plugin) scheduleAwardProgram(ctx *awardContext, next, old *sqlstore.AwardProgram, req *awardProgramRequest) (*recognitionError, error) {
	var due *awardPeriodBody
	if old != nil {
		var err error
		if due, err = ctx.nextOf(old); err != nil {
			return nil, err
		}
	}
	noDates := req.StartOn == nil && req.EndOn == nil
	sameDates := due != nil && derefString(req.StartOn) == due.StartOn && derefString(req.EndOn) == due.EndOn
	next.Cadence = req.Cadence
	if old != nil && (noDates || sameDates) {
		if old.Cadence == req.Cadence {
			return nil, nil
		}
		// Another cadence counts from the next cycle, or from the last one when none is left.
		if due != nil {
			next.StartOn, next.EndOn, next.Opened = due.StartOn, due.EndOn, 0
		}
		base, err := awardProgramPeriod(next)
		if err != nil {
			return nil, err
		}
		if !validAwardPeriod(req.Cadence, base) {
			return badField(rrErrAwardPeriodInvalid, "end_on"), nil
		}
		return nil, nil
	}

	start, err := parseCivilDate(derefString(req.StartOn))
	if err != nil {
		return badField(rrErrAwardPeriodInvalid, "start_on"), nil
	}
	end, err := parseCivilDate(derefString(req.EndOn))
	if err != nil {
		return badField(rrErrAwardPeriodInvalid, "end_on"), nil
	}
	if start.before(ctx.clock.today) {
		return badField(rrErrAwardStartPast, "start_on"), nil
	}
	if !validAwardPeriod(req.Cadence, awardPeriod{Start: start, End: end}) {
		return badField(rrErrAwardPeriodInvalid, "end_on"), nil
	}
	if old != nil {
		cycles, err := p.store.AwardProgramCycles(ctx.teamID)
		if err != nil {
			return nil, err
		}
		for _, c := range cycles {
			if c.ProgramID == old.ID && !ctx.awardCycleLastDay(c).before(start) {
				return badField(rrErrAwardPeriodInvalid, "start_on"), nil
			}
		}
	}
	next.StartOn, next.EndOn, next.Opened = start.String(), end.String(), 0
	return nil, nil
}

// startAwardProgram opens and announces a saved program's cycle when it is due, and answers with
// the program. A failure here is logged: the daily job does the same work.
func (p *Plugin) startAwardProgram(ctx *awardContext, id string) (*awardProgramBody, error) {
	program, err := p.store.AwardProgram(ctx.teamID, id)
	if err != nil {
		return nil, err
	}
	var failed awardFailures
	if err = p.openDueAwardCycle(program, ctx.clock); err != nil {
		failed.add("open", id, err)
	}
	if program, err = p.store.AwardProgram(ctx.teamID, id); err != nil {
		return nil, err
	}
	all, err := p.store.AwardProgramCycles(ctx.teamID)
	if err != nil {
		return nil, err
	}
	open := []*sqlstore.AwardCycle{}
	for _, c := range all {
		if c.ProgramID == id && c.Status == sqlstore.AwardOpen {
			open = append(open, c)
		}
	}
	if err = p.postAwardCycles(ctx.settings, open, ctx.clock, &failed); err != nil {
		failed.add("post", id, err)
	}
	if err = failed.err(); err != nil {
		p.mm.Log.Error("Failed to start an award program; the daily job tries again", "program_id", id, "error", err.Error())
	}
	body, err := p.awardProgramBody(ctx, program, all)
	return &body, err
}

func (p *Plugin) endAwardProgram(w http.ResponseWriter, r *http.Request, userID string) {
	teamID, ok := p.awardAdminTeam(w, r, userID)
	if !ok {
		return
	}
	if err := p.store.EndAwardProgram(teamID, mux.Vars(r)["id"], userID, model.GetMillis()); err != nil {
		p.writeAwardError(w, userID, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// writeAwardError answers a failed award call by what the store said.
func (p *Plugin) writeAwardError(w http.ResponseWriter, userID string, err error) {
	for known, e := range map[error]recognitionError{
		sqlstore.ErrAwardNotFound:         {id: rrErrAwardNotFound, status: http.StatusNotFound},
		sqlstore.ErrAwardEnded:            {id: rrErrAwardEnded, status: http.StatusConflict},
		sqlstore.ErrAwardClosed:           {id: rrErrAwardClosed, status: http.StatusConflict},
		sqlstore.ErrAwardStillOpen:        {id: rrErrAwardStillOpen, status: http.StatusConflict},
		sqlstore.ErrAwardDecided:          {id: rrErrAwardAlreadyDecided, status: http.StatusConflict},
		errAwardWinnerSelf:                {id: rrErrAwardWinnerSelf, status: http.StatusForbidden},
		errAwardChannelRequired:           {id: rrErrAwardChannelRequired, status: http.StatusConflict},
		sqlstore.ErrAwardWinnersInvalid:   *badField(rrErrAwardWinnersInvalid, "winner_ids"),
		sqlstore.ErrAwardNotVoting:        {id: rrErrAwardNotVoting, status: http.StatusConflict},
		sqlstore.ErrAwardCandidateInvalid: *badField(rrErrAwardCandidateInvalid, "nominee_id"),
	} {
		if errors.Is(err, known) {
			p.writeRecognitionError(w, userID, e)
			return
		}
	}
	p.writeRecognitionInternalError(w, userID, err)
}

// The vote and the bonus of a program (specs/024-award-voting).

// pointsEnabled says whether the team gives points now.
func (ctx *awardContext) pointsEnabled() bool {
	return ctx.settings.Points != nil && ctx.settings.Points.Enabled
}

// voteOfAwardProgram sets the program's selection, vote length and bonus from a request. A value
// left out keeps the saved one. With points off the bonus may only stay as it is (research R12).
func (ctx *awardContext) voteOfAwardProgram(next, old *sqlstore.AwardProgram, req *awardProgramRequest) *recognitionError {
	if req.Selection != nil && *req.Selection != awardSelectionCommittee && *req.Selection != awardSelectionVote {
		return badField(rrErrRequestInvalid, "selection")
	}
	if req.VoteDays != nil && (*req.VoteDays < 1 || *req.VoteDays > maxAwardVoteDays) {
		return badField(rrErrAwardVoteDaysInvalid, "vote_days")
	}
	voting := next.VoteDays != nil
	if req.Selection != nil {
		voting = *req.Selection == awardSelectionVote
	}
	switch {
	case !voting:
		next.VoteDays = nil
	case req.VoteDays != nil:
		next.VoteDays = model.NewPointer(*req.VoteDays)
	case next.VoteDays == nil:
		next.VoteDays = model.NewPointer(defaultAwardVoteDays)
	}
	if req.BonusPoints == nil {
		return nil
	}
	if *req.BonusPoints < 0 || *req.BonusPoints > maxAwardBonusPoints {
		return badField(rrErrAwardBonusInvalid, "bonus_points")
	}
	saved := 0
	if old != nil {
		saved = old.BonusPoints
	}
	if !ctx.pointsEnabled() && *req.BonusPoints != saved {
		return badField(rrErrAwardBonusPointsOff, "bonus_points")
	}
	next.BonusPoints = *req.BonusPoints
	return nil
}

// sameAwardVote says whether a request leaves the program's selection, vote length and bonus as
// they are. A vote length sent with the committee is not compared.
func sameAwardVote(old *sqlstore.AwardProgram, req *awardProgramRequest) bool {
	voting := old.VoteDays != nil
	if req.Selection != nil && (*req.Selection == awardSelectionVote) != voting {
		return false
	}
	if voting && req.VoteDays != nil && *req.VoteDays != *old.VoteDays {
		return false
	}
	return req.BonusPoints == nil || *req.BonusPoints == old.BonusPoints
}

// awardCycleLastDay is the cycle's last day of nominations, or of the vote when it has one.
func (ctx *awardContext) awardCycleLastDay(c *sqlstore.AwardCycle) civilDate {
	if c.VoteUntil != nil {
		return awardVoteLastDayOf(*c.VoteUntil, ctx.clock.loc)
	}
	end, err := parseCivilDate(c.EndsOn)
	if err != nil {
		return ctx.clock.today
	}
	return end
}
