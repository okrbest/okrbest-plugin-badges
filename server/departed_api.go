package main

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gorilla/mux"
	"github.com/mattermost/mattermost/server/public/model"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// Team admins see the points left by people whose account is off or who left the team
// (specs/022-departed-points/contracts/api.md).
const departedPage = 50

// rrErrDepartedReturned: the person has not left, or came back.
const rrErrDepartedReturned = "rr.departed.returned"

type departedBody struct {
	UserID       string `json:"user_id"`
	Balance      int    `json:"balance"`
	KRWAmount    *int64 `json:"krw_amount"`
	LeftAt       *int64 `json:"left_at"`
	OpenRequests int    `json:"open_requests"`
	CanSettle    bool   `json:"can_settle"`
}

type departedListBody struct {
	KRWValue   *int           `json:"krw_value"`
	Items      []departedBody `json:"items"`
	NextCursor string         `json:"next_cursor"`
}

// encodeDepartedCursor writes a cursor as "<left_at>_<user_id>".
func encodeDepartedCursor(d *sqlstore.DepartedBalance) string {
	return strconv.FormatInt(d.LeftAt, 10) + "_" + d.UserID
}

// decodeDepartedCursor reads a cursor; the empty string is no cursor.
func decodeDepartedCursor(s string) (cursor *sqlstore.DepartedCursor, ok bool) {
	if s == "" {
		return nil, true
	}
	left, id, _ := strings.Cut(s, "_")
	at, err := strconv.ParseInt(left, 10, 64)
	if err != nil || at < 0 || !model.IsValidId(id) {
		return nil, false
	}
	return &sqlstore.DepartedCursor{LeftAt: at, UserID: id}, true
}

// getDeparted answers a team admin with the people who left with points, the latest to leave
// first, also with points off (FR-001~FR-004).
func (p *Plugin) getDeparted(w http.ResponseWriter, r *http.Request, userID string) {
	teamID := r.URL.Query().Get("team_id")
	after, ok := decodeDepartedCursor(r.URL.Query().Get("cursor"))
	if !model.IsValidId(teamID) || !ok {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrRequestInvalid, status: http.StatusBadRequest})
		return
	}
	if !p.adminAccess(w, userID, teamID) {
		return
	}
	settings, _, ok := p.pointsSettings(teamID)
	if !ok {
		p.writeRecognitionInternalError(w, userID, errors.New("failed to read the team's point settings"))
		return
	}
	list, err := p.store.ListDeparted(teamID, after, departedPage+1)
	if err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return
	}
	body := departedListBody{KRWValue: settings.KRWValue, Items: []departedBody{}}
	if len(list) > departedPage {
		list = list[:departedPage]
		body.NextCursor = encodeDepartedCursor(list[len(list)-1])
	}
	for _, d := range list {
		item := departedBody{
			UserID: d.UserID, Balance: d.Balance, KRWAmount: worthNow(int64(d.Balance), settings.KRWValue).KRWAmount,
			OpenRequests: d.OpenRequests, CanSettle: d.UserID != userID,
		}
		if d.LeftAt > 0 {
			item.LeftAt = &d.LeftAt
		}
		body.Items = append(body.Items, item)
	}
	writeRecognitionJSON(w, http.StatusOK, body)
}

// getDepartedPoints answers a team admin with the balance and ledger lines of someone who left, in
// the same shape as getPersonPoints (FR-005).
func (p *Plugin) getDepartedPoints(w http.ResponseWriter, r *http.Request, userID string) {
	teamID := r.URL.Query().Get("team_id")
	targetID := mux.Vars(r)["user_id"]
	cursor, err := decodeRecognitionCursor(r.URL.Query().Get("cursor"))
	if !model.IsValidId(teamID) || !model.IsValidId(targetID) || err != nil {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrRequestInvalid, status: http.StatusBadRequest})
		return
	}
	if !p.adminAccess(w, userID, teamID) {
		return
	}
	departed, err := p.store.IsDeparted(teamID, targetID)
	if err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return
	}
	if !departed {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrDepartedReturned, status: http.StatusConflict})
		return
	}
	p.writePersonPoints(w, userID, teamID, targetID, cursor)
}
