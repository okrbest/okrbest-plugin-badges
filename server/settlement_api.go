package main

import (
	"errors"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/gorilla/mux"
	"github.com/mattermost/mattermost/server/public/model"

	"github.com/larkox/mattermost-plugin-badges/server/i18n"
	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// settlementPage is how many payouts one answer carries (contracts/api.md).
const settlementPage = 50

// Won states of a payout (contracts/api.md): the value kept at delivery, no value set at
// delivery, and delivered before values were kept.
const (
	krwRecorded = "recorded"
	krwNone     = "none"
	krwUnknown  = "unknown"
)

// rrErrSettlementEmpty: there is nothing to put in the month's file.
const rrErrSettlementEmpty = "rr.settlement.empty"

// initializeSettlementAPI registers the settlement calls
// (specs/020-krw-settlement/contracts/api.md).
func (p *Plugin) initializeSettlementAPI(apiRouter *mux.Router) {
	apiRouter.HandleFunc("/settlement", p.extractUserMiddleWare(p.getSettlement, ResponseTypeJSON)).Methods(http.MethodGet)
	apiRouter.HandleFunc("/settlement/payouts", p.extractUserMiddleWare(p.getSettlementPayouts, ResponseTypeJSON)).Methods(http.MethodGet)
	apiRouter.HandleFunc("/settlement/payouts.csv", p.extractUserMiddleWare(p.getSettlementCSV, ResponseTypeJSON)).Methods(http.MethodGet)
}

// settlementSumBody is points with what they are worth in won, null when the value is unset.
type settlementSumBody struct {
	Points    int64  `json:"points"`
	KRWAmount *int64 `json:"krw_amount"`
}

type settlementCountBody struct {
	Count int `json:"count"`
	settlementSumBody
}

type settlementPendingBody struct {
	Requested settlementCountBody `json:"requested"`
	Approved  settlementCountBody `json:"approved"`
}

type settlementPaidBody struct {
	settlementCountBody
	UnknownCount int `json:"unknown_count"`
	NoneCount    int `json:"none_count"`
}

// settlementUserBody is who was paid. The names are empty when the account is gone.
type settlementUserBody struct {
	ID          string  `json:"id"`
	Username    string  `json:"username"`
	DisplayName string  `json:"display_name"`
	OrgUnitName *string `json:"org_unit_name"`
}

// payoutBody is a delivery as settlement people see it. Email and who handled it are only in the
// CSV file (FR-016).
type payoutBody struct {
	ID            string             `json:"id"`
	FulfilledDate string             `json:"fulfilled_date"`
	User          settlementUserBody `json:"user"`
	RewardName    string             `json:"reward_name"`
	Price         int                `json:"price"`
	KRWStatus     string             `json:"krw_status"`
	KRWValue      *int64             `json:"krw_value"`
	KRWAmount     *int64             `json:"krw_amount"`
	// Departed is set on points paid to someone who left; such a payout has no reward name (022).
	Departed bool `json:"departed,omitempty"`
}

type payoutsBody struct {
	Items      []payoutBody `json:"items"`
	NextCursor string       `json:"next_cursor"`
}

type settlementBody struct {
	Month        string            `json:"month"`
	FirstMonth   *string           `json:"first_month"`
	CurrentMonth string            `json:"current_month"`
	KRWValue     *int              `json:"krw_value"`
	Outstanding  settlementSumBody `json:"outstanding"`
	// Departed is the part of Outstanding of people who left, only when there is some (022).
	Departed *settlementSumBody    `json:"departed,omitempty"`
	Pending  settlementPendingBody `json:"pending"`
	Paid     settlementPaidBody    `json:"paid"`
	payoutsBody
}

// settlementRequest is a checked settlement call.
type settlementRequest struct {
	teamID string
	month  settlementMonth
	loc    *time.Location
}

// readSettlementRequest checks the team, the month and the caller, and answers when one of them
// is wrong. An empty month is this month where optionalMonth allows it.
func (p *Plugin) readSettlementRequest(w http.ResponseWriter, r *http.Request, userID string, optionalMonth bool) (settlementRequest, bool) {
	req := settlementRequest{teamID: r.URL.Query().Get("team_id")}
	raw := r.URL.Query().Get("month")
	thisMonth := raw == "" && optionalMonth
	month, ok := parseSettlementMonth(raw)
	if !model.IsValidId(req.teamID) || (!ok && !thisMonth) {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrRequestInvalid, status: http.StatusBadRequest})
		return req, false
	}
	allowed, err := p.settlementAccess(userID, req.teamID)
	if err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return req, false
	}
	if !allowed {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrForbidden, status: http.StatusForbidden})
		return req, false
	}
	if _, req.loc, ok = p.pointsSettings(req.teamID); !ok {
		p.writeRecognitionInternalError(w, userID, errors.New("failed to read the team's time zone"))
		return req, false
	}
	if thisMonth {
		month = settlementMonthAt(model.GetMillis(), req.loc)
	}
	req.month = month
	return req, true
}

// getSettlement answers with what the team owes now and what it paid in a month (FR-008 to FR-011).
// It answers also with points off: what was earned is still owed (FR-015).
func (p *Plugin) getSettlement(w http.ResponseWriter, r *http.Request, userID string) {
	req, ok := p.readSettlementRequest(w, r, userID, true)
	if !ok {
		return
	}
	start, end := req.month.bounds(req.loc)
	s, err := p.store.GetSettlement(req.teamID, start, end, settlementPage+1)
	if err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return
	}
	departed, err := p.store.DepartedOutstanding(req.teamID)
	if err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return
	}
	page, err := p.payoutsPage(req, s.Payouts)
	if err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return
	}
	body := settlementBody{
		Month:        req.month.String(),
		CurrentMonth: settlementMonthAt(model.GetMillis(), req.loc).String(),
		KRWValue:     s.KRWValue,
		Outstanding:  worthNow(s.Outstanding, s.KRWValue),
		Pending: settlementPendingBody{
			Requested: settlementCountBody{Count: s.Requested.Count, settlementSumBody: worthNow(s.Requested.Points, s.KRWValue)},
			Approved:  settlementCountBody{Count: s.Approved.Count, settlementSumBody: worthNow(s.Approved.Points, s.KRWValue)},
		},
		Paid: settlementPaidBody{
			settlementCountBody: settlementCountBody{
				Count:             s.Paid.Count,
				settlementSumBody: settlementSumBody{Points: s.Paid.Points, KRWAmount: s.Paid.KRWAmount},
			},
			UnknownCount: s.Paid.UnknownCount,
			NoneCount:    s.Paid.NoneCount,
		},
		payoutsBody: page,
	}
	if departed > 0 {
		sum := worthNow(departed, s.KRWValue)
		body.Departed = &sum
	}
	if s.FirstFulfilledAt != nil {
		first := settlementMonthAt(*s.FirstFulfilledAt, req.loc).String()
		body.FirstMonth = &first
	}
	writeRecognitionJSON(w, http.StatusOK, body)
}

// getSettlementPayouts answers with the next page of a month's payouts.
func (p *Plugin) getSettlementPayouts(w http.ResponseWriter, r *http.Request, userID string) {
	cursor, err := decodeRecognitionCursor(r.URL.Query().Get("cursor"))
	if err != nil || cursor == nil {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrRequestInvalid, status: http.StatusBadRequest})
		return
	}
	req, ok := p.readSettlementRequest(w, r, userID, false)
	if !ok {
		return
	}
	start, end := req.month.bounds(req.loc)
	before := &sqlstore.PayoutCursor{FulfilledAt: cursor.CreatedAt, ID: cursor.ID}
	payouts, err := p.store.ListPayouts(req.teamID, start, end, before, settlementPage+1)
	if err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return
	}
	page, err := p.payoutsPage(req, payouts)
	if err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return
	}
	writeRecognitionJSON(w, http.StatusOK, page)
}

// getSettlementCSV answers with every payout of a month as a file for payroll, emails included
// (FR-016, FR-019). When people cannot be read there is no file, rather than one without emails.
func (p *Plugin) getSettlementCSV(w http.ResponseWriter, r *http.Request, userID string) {
	req, ok := p.readSettlementRequest(w, r, userID, false)
	if !ok {
		return
	}
	start, end := req.month.bounds(req.loc)
	payouts, err := p.store.ListPayouts(req.teamID, start, end, nil, 0)
	if err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return
	}
	if len(payouts) == 0 {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrSettlementEmpty, status: http.StatusNotFound})
		return
	}
	team, appErr := p.API.GetTeam(req.teamID)
	if appErr != nil {
		p.writeRecognitionInternalError(w, userID, appErr)
		return
	}
	tr := p.userT(userID)
	rows, err := p.payoutCSVRows(tr, req, payouts)
	if err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return
	}
	data, err := settlementCSV(tr, rows)
	if err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return
	}
	h := w.Header()
	h.Set("Content-Type", "text/csv; charset=utf-8")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Cache-Control", "no-store")
	h.Set("Content-Disposition", fmt.Sprintf(`attachment; filename="rewards-payouts-%s-%s.csv"`, team.Name, req.month))
	_, _ = w.Write(data)
}

// payoutCSVRows names the people of the payouts. Someone deleted for good leaves their ID.
func (p *Plugin) payoutCSVRows(tr i18n.Func, req settlementRequest, payouts []*sqlstore.Payout) ([]payoutCSVRow, error) {
	recipients := make([]string, 0, len(payouts))
	people := make([]string, 0, 2*len(payouts))
	for _, payout := range payouts {
		recipients = append(recipients, payout.UserID)
		people = append(people, payout.UserID, payout.FulfilledBy)
	}
	users, err := p.settlementUsers(people)
	if err != nil {
		return nil, err
	}
	units := p.orgUnitNames(req.teamID, recipients)
	rows := make([]payoutCSVRow, 0, len(payouts))
	for _, payout := range payouts {
		row := payoutCSVRow{
			Date: settlementDate(payout.FulfilledAt, req.loc), Username: payout.UserID, Department: units[payout.UserID],
			Reward: payout.RewardName, Points: payout.Price, KRWValue: payout.KRWValue, KRWAmount: payout.KRWAmount,
			Handler: payout.FulfilledBy,
		}
		if payout.Departed {
			row.Reward = tr("badges.server.rr.settlement_csv_departed")
		}
		if u := users[payout.UserID]; u != nil {
			row.Name, row.Username, row.Email = p.displayName(u), u.Username, u.Email
		}
		if u := users[payout.FulfilledBy]; u != nil {
			row.Handler = p.displayName(u)
		}
		rows = append(rows, row)
	}
	return rows, nil
}

// worthNow is points at the team's value of today.
func worthNow(points int64, krwValue *int) settlementSumBody {
	body := settlementSumBody{Points: points}
	if krwValue != nil {
		amount := points * int64(*krwValue)
		body.KRWAmount = &amount
	}
	return body
}

// payoutsPage turns up to settlementPage+1 payouts into a page.
func (p *Plugin) payoutsPage(req settlementRequest, payouts []*sqlstore.Payout) (payoutsBody, error) {
	body := payoutsBody{Items: []payoutBody{}}
	if len(payouts) > settlementPage {
		payouts = payouts[:settlementPage]
		last := payouts[len(payouts)-1]
		body.NextCursor = encodeRecognitionCursor(sqlstore.RecognitionCursor{CreatedAt: last.FulfilledAt, ID: last.ID})
	}
	ids := make([]string, 0, len(payouts))
	for _, payout := range payouts {
		ids = append(ids, payout.UserID)
	}
	users, err := p.settlementUsers(ids)
	if err != nil {
		return body, err
	}
	units := p.orgUnitNames(req.teamID, ids)
	for _, payout := range payouts {
		item := payoutBody{
			ID: payout.ID, FulfilledDate: settlementDate(payout.FulfilledAt, req.loc),
			User:       settlementUserBody{ID: payout.UserID},
			RewardName: payout.RewardName, Price: payout.Price,
			KRWStatus: krwStatus(payout), KRWValue: payout.KRWValue, KRWAmount: payout.KRWAmount,
			Departed: payout.Departed,
		}
		if u := users[payout.UserID]; u != nil {
			item.User.Username, item.User.DisplayName = u.Username, p.displayName(u)
		}
		if name, ok := units[payout.UserID]; ok {
			item.User.OrgUnitName = &name
		}
		body.Items = append(body.Items, item)
	}
	return body, nil
}

// settlementUsers reads people in one call, deactivated ones too. People deleted for good are
// left out; a failed read is an error, so that no answer silently lacks names.
func (p *Plugin) settlementUsers(ids []string) (map[string]*model.User, error) {
	users := map[string]*model.User{}
	ids = slices.Clone(ids)
	slices.Sort(ids)
	ids = slices.Compact(ids)
	if len(ids) == 0 {
		return users, nil
	}
	found, appErr := p.API.GetUsersByIds(ids)
	if appErr != nil {
		return nil, appErr
	}
	for _, u := range found {
		users[u.Id] = u
	}
	return users, nil
}

func krwStatus(payout *sqlstore.Payout) string {
	switch {
	case payout.KRWValue != nil:
		return krwRecorded
	case payout.KRWRecorded:
		return krwNone
	default:
		return krwUnknown
	}
}
