package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/gorilla/mux"

	"github.com/mattermost/mattermost/server/public/model"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// redemptionPageSize is how many requests one list page holds (contracts/api.md).
const redemptionPageSize = 20

// redemptionKeyPattern: a request key the web app makes, such as a UUID or a model ID (research R5).
var redemptionKeyPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

// redemptionBody is a request as its requester sees it (contracts/api.md).
type redemptionBody struct {
	ID           string  `json:"id"`
	RewardID     string  `json:"reward_id"`
	RewardName   string  `json:"reward_name"`
	Price        int     `json:"price"`
	Status       string  `json:"status"`
	RequestedAt  int64   `json:"requested_at"`
	DecidedBy    *string `json:"decided_by"`
	DecidedAt    *int64  `json:"decided_at"`
	DecisionNote *string `json:"decision_note"`
	FulfilledBy  *string `json:"fulfilled_by"`
	FulfilledAt  *int64  `json:"fulfilled_at"`
	FulfillMemo  *string `json:"fulfill_memo"`
	CancelledAt  *int64  `json:"cancelled_at"` //nolint:misspell // API field name in contracts/api.md
	Mine         bool    `json:"mine"`
}

func newRedemptionBody(r *sqlstore.Redemption, userID string) *redemptionBody {
	return &redemptionBody{
		ID: r.ID, RewardID: r.RewardID, RewardName: r.RewardName, Price: r.Price, Status: r.Status,
		RequestedAt: r.RequestedAt, DecidedBy: r.DecidedBy, DecidedAt: r.DecidedAt, DecisionNote: r.DecisionNote,
		FulfilledBy: r.FulfilledBy, FulfilledAt: r.FulfilledAt, FulfillMemo: r.FulfillMemo,
		CancelledAt: r.CancelledAt, Mine: r.UserID == userID,
	}
}

type requestRedemptionBody struct {
	Redemption *redemptionBody `json:"redemption"`
	Redeemable int             `json:"redeemable"`
}

type redemptionListBody struct {
	Items      []*redemptionBody `json:"items"`
	NextCursor string            `json:"next_cursor"`
}

// rewardPeriodStarts is when each limit period began, now, in the team's time zone (research R7).
func rewardPeriodStarts(now time.Time, loc *time.Location) map[string]int64 {
	starts := map[string]int64{}
	for _, period := range []string{rewardPeriodMonth, rewardPeriodQuarter, rewardPeriodYear} {
		if start, ok := rewardPeriodStart(period, now, loc); ok {
			starts[period] = start
		}
	}
	return starts
}

func (p *Plugin) requestRedemption(w http.ResponseWriter, r *http.Request, userID string) {
	teamID, _, ok := p.rewardTeam(w, r, userID)
	if !ok {
		return
	}
	var in struct {
		RewardID      string `json:"reward_id"`
		ExpectedPrice int    `json:"expected_price"`
		RequestKey    string `json:"request_key"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil ||
		!model.IsValidId(in.RewardID) || !redemptionKeyPattern.MatchString(in.RequestKey) {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrRequestInvalid, status: http.StatusBadRequest})
		return
	}
	// A retry of a stored request gets it back before the checks below: its points are already
	// taken, whatever changed since.
	stored, err := p.store.RedemptionByKey(teamID, userID, in.RequestKey)
	if err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return
	}
	if stored != nil {
		p.writeRequestedRedemption(w, stored, http.StatusOK)
		return
	}
	// A system admin who left the team still gets this far, but points left behind can only be
	// settled (specs/022-departed-points FR-005).
	if !p.activeCelebrationMember(teamID, userID) {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrForbidden, status: http.StatusForbidden})
		return
	}
	ps, loc, ok := p.pointsSettings(teamID)
	if !ok {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrInternal, status: http.StatusInternalServerError})
		return
	}
	if !ps.Enabled {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrRedemptionPointsDisabled, status: http.StatusConflict})
		return
	}
	// Checked before the request is stored; a handler leaving in between is rare, and a team
	// admin can always handle it (research R9).
	handlers, err := p.redemptionHandlers(teamID, userID)
	if err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return
	}
	if len(handlers) == 0 {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrRedemptionNoHandler, status: http.StatusConflict})
		return
	}
	redemption, created, err := p.store.RequestRedemption(sqlstore.RedemptionRequest{
		TeamID: teamID, UserID: userID, RewardID: in.RewardID, ExpectedPrice: in.ExpectedPrice,
		RequestKey: in.RequestKey, PeriodStarts: rewardPeriodStarts(time.Now(), loc),
		RecentWindow: recognitionEditWindow,
	})
	if err != nil {
		p.writeRedemptionStoreError(w, userID, err)
		return
	}
	if !created {
		p.writeRequestedRedemption(w, redemption, http.StatusOK)
		return
	}
	points := p.writeRequestedRedemption(w, redemption, http.StatusCreated)
	if points != nil {
		p.notifyRedemptionRequested(redemption, points.Redeemable, handlers)
	}
}

// writeRequestedRedemption answers with the request and what the person may spend now. It
// returns the points it read, or nil after answering with an error.
func (p *Plugin) writeRequestedRedemption(w http.ResponseWriter, redemption *sqlstore.Redemption, status int) *sqlstore.RedeemablePoints {
	points, err := p.store.RedeemablePoints(redemption.TeamID, redemption.UserID, recognitionEditWindow)
	if err != nil {
		p.writeRecognitionInternalError(w, redemption.UserID, err)
		return nil
	}
	writeRecognitionJSON(w, status, requestRedemptionBody{
		Redemption: newRedemptionBody(redemption, redemption.UserID), Redeemable: points.Redeemable,
	})
	return points
}

// writeRedemptionStoreError answers a refused request. The error carries what the person may
// spend or the price now; neither goes to the log.
func (p *Plugin) writeRedemptionStoreError(w http.ResponseWriter, userID string, err error) {
	var short *sqlstore.NotEnoughPointsError
	var changed *sqlstore.PriceChangedError
	switch {
	case errors.Is(err, sqlstore.ErrRewardSoldOut):
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrRedemptionSoldOut, status: http.StatusConflict})
	case errors.Is(err, sqlstore.ErrRewardLimitReached):
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrRedemptionLimitReached, status: http.StatusConflict})
	case errors.As(err, &short):
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrRedemptionNotEnoughPoints, status: http.StatusConflict, existing: short.Redeemable})
	case errors.As(err, &changed):
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrRedemptionPriceChanged, status: http.StatusConflict, existing: changed.Price})
	default:
		p.writeRewardStoreError(w, userID, err)
	}
}

// redemptionUserBody is the requester as a handler sees them.
type redemptionUserBody struct {
	ID          string  `json:"id"`
	Username    string  `json:"username"`
	DisplayName string  `json:"display_name"`
	OrgUnitName *string `json:"org_unit_name"`
}

// handlerRedemptionBody is a request as a handler sees it: who asked, and how often they got the
// same item. Nothing about recognitions or balances (US2 AC7).
type handlerRedemptionBody struct {
	*redemptionBody
	User           redemptionUserBody `json:"user"`
	FulfilledCount int                `json:"fulfilled_count"`
}

type handlerRedemptionListBody struct {
	Items      []*handlerRedemptionBody `json:"items"`
	NextCursor string                   `json:"next_cursor"`
}

// listRedemptions lists the person's own requests (mine=1), or a view of the team's requests for
// a handler (status=open|approved|closed).
func (p *Plugin) listRedemptions(w http.ResponseWriter, r *http.Request, userID string) {
	teamID, access, ok := p.rewardTeam(w, r, userID)
	if !ok {
		return
	}
	q := r.URL.Query()
	cursor, err := decodeRecognitionCursor(q.Get("cursor"))
	if err != nil {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrRequestInvalid, status: http.StatusBadRequest})
		return
	}
	switch view := q.Get("status"); {
	case q.Get("mine") == "1":
		p.listMyRedemptions(w, teamID, userID, cursor)
	case view == sqlstore.RedemptionViewOpen || view == sqlstore.RedemptionViewApproved || view == sqlstore.RedemptionViewClosed:
		if !access.manage {
			p.writeRecognitionError(w, userID, recognitionError{id: rrErrForbidden, status: http.StatusForbidden})
			return
		}
		p.listTeamRedemptions(w, teamID, userID, view, cursor)
	default:
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrRequestInvalid, status: http.StatusBadRequest})
	}
}

func (p *Plugin) listMyRedemptions(w http.ResponseWriter, teamID, userID string, cursor *sqlstore.RecognitionCursor) {
	// One more than a page tells whether another page follows.
	items, err := p.store.ListMyRedemptions(teamID, userID, cursor, redemptionPageSize+1)
	if err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return
	}
	body := redemptionListBody{Items: []*redemptionBody{}}
	if len(items) > redemptionPageSize {
		items = items[:redemptionPageSize]
		last := items[len(items)-1]
		body.NextCursor = encodeRecognitionCursor(sqlstore.RecognitionCursor{CreatedAt: last.RequestedAt, ID: last.ID})
	}
	for _, item := range items {
		body.Items = append(body.Items, newRedemptionBody(item, userID))
	}
	writeRecognitionJSON(w, http.StatusOK, body)
}

func (p *Plugin) listTeamRedemptions(w http.ResponseWriter, teamID, userID, view string, cursor *sqlstore.RecognitionCursor) {
	items, err := p.store.ListRedemptions(teamID, view, cursor, redemptionPageSize+1)
	if err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return
	}
	body := handlerRedemptionListBody{Items: []*handlerRedemptionBody{}}
	if len(items) > redemptionPageSize {
		items = items[:redemptionPageSize]
		last := items[len(items)-1]
		body.NextCursor = encodeRecognitionCursor(sqlstore.RecognitionCursor{CreatedAt: last.RequestedAt, ID: last.ID})
	}
	requesters := []string{}
	seen := map[string]bool{}
	for _, item := range items {
		if !seen[item.UserID] {
			seen[item.UserID] = true
			requesters = append(requesters, item.UserID)
		}
	}
	units := p.orgUnitNames(teamID, requesters)
	people := map[string]redemptionUserBody{}
	for _, id := range requesters {
		person := redemptionUserBody{ID: id, Username: id, DisplayName: id}
		if u, appErr := p.API.GetUser(id); appErr == nil && u != nil {
			person.Username, person.DisplayName = u.Username, p.displayName(u)
		}
		if name, ok := units[id]; ok {
			person.OrgUnitName = &name
		}
		people[id] = person
	}
	for _, item := range items {
		body.Items = append(body.Items, &handlerRedemptionBody{
			redemptionBody: newRedemptionBody(&item.Redemption, userID),
			User:           people[item.UserID],
			FulfilledCount: item.FulfilledCount,
		})
	}
	writeRecognitionJSON(w, http.StatusOK, body)
}

// redemptionActions maps a handler action to the status it leads to.
var redemptionActions = map[string]string{
	"approve": sqlstore.RedemptionApproved,
	"reject":  sqlstore.RedemptionRejected,
	"fulfill": sqlstore.RedemptionFulfilled,
}

// handleRedemption approves, rejects or fulfills a request and tells the requester.
func (p *Plugin) handleRedemption(w http.ResponseWriter, r *http.Request, userID string) {
	teamID, access, ok := p.rewardTeam(w, r, userID)
	if !ok {
		return
	}
	if !access.manage {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrForbidden, status: http.StatusForbidden})
		return
	}
	vars := mux.Vars(r)
	to := redemptionActions[vars["action"]]
	var in struct {
		Note   *string `json:"note"`
		Reason *string `json:"reason"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrRequestInvalid, status: http.StatusBadRequest})
		return
	}
	note := in.Note
	if to == sqlstore.RedemptionRejected {
		note = in.Reason
	}
	text := ""
	if note != nil {
		text = *note
	}
	if rErr := validateRedemptionNote(text, to == sqlstore.RedemptionRejected); rErr != nil {
		p.writeRecognitionError(w, userID, *rErr)
		return
	}
	if strings.TrimSpace(text) == "" {
		note = nil
	}
	changed, err := p.store.ChangeRedemption(sqlstore.RedemptionChange{
		TeamID: teamID, ID: vars["id"], ActorID: userID, To: to, Note: note,
	})
	if err != nil {
		p.writeRedemptionChangeError(w, userID, err)
		return
	}
	p.notifyRedemptionHandled(changed)
	writeRecognitionJSON(w, http.StatusOK, map[string]any{"redemption": newRedemptionBody(changed, userID)})
}

// cancelRedemption lets the requester take back a waiting request; the store refuses anyone else
// and any request already handled (US3).
func (p *Plugin) cancelRedemption(w http.ResponseWriter, r *http.Request, userID string) {
	teamID, _, ok := p.rewardTeam(w, r, userID)
	if !ok {
		return
	}
	changed, err := p.store.ChangeRedemption(sqlstore.RedemptionChange{
		TeamID: teamID, ID: mux.Vars(r)["id"], ActorID: userID, To: sqlstore.RedemptionCancelled,
	})
	if err != nil {
		p.writeRedemptionChangeError(w, userID, err)
		return
	}
	p.notifyRedemptionHandled(changed)
	writeRecognitionJSON(w, http.StatusOK, map[string]any{"redemption": newRedemptionBody(changed, userID)})
}

// writeRedemptionChangeError answers a refused change of a request.
func (p *Plugin) writeRedemptionChangeError(w http.ResponseWriter, userID string, err error) {
	switch {
	case errors.Is(err, sqlstore.ErrRedemptionNotFound):
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrRedemptionNotFound, status: http.StatusNotFound})
	case errors.Is(err, sqlstore.ErrRedemptionDecided):
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrRedemptionAlreadyDecided, status: http.StatusConflict})
	case errors.Is(err, sqlstore.ErrRedemptionOwnRequest):
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrRedemptionOwnRequest, status: http.StatusForbidden})
	case errors.Is(err, sqlstore.ErrRedemptionNotRequester):
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrForbidden, status: http.StatusForbidden})
	default:
		p.writeRecognitionInternalError(w, userID, err)
	}
}
