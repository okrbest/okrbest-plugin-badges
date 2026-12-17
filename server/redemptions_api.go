package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"time"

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
	points, err := p.store.RedeemablePoints(teamID, userID, recognitionEditWindow)
	if err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return
	}
	status := http.StatusOK
	if created {
		status = http.StatusCreated
		p.notifyRedemptionRequested(redemption, points.Redeemable, handlers)
	}
	writeRecognitionJSON(w, status, requestRedemptionBody{
		Redemption: newRedemptionBody(redemption, userID), Redeemable: points.Redeemable,
	})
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

func (p *Plugin) listRedemptions(w http.ResponseWriter, r *http.Request, userID string) {
	teamID, _, ok := p.rewardTeam(w, r, userID)
	if !ok {
		return
	}
	q := r.URL.Query()
	cursor, err := decodeRecognitionCursor(q.Get("cursor"))
	if err != nil || q.Get("mine") != "1" {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrRequestInvalid, status: http.StatusBadRequest})
		return
	}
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
