package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/gorilla/mux"
	"github.com/mattermost/mattermost/server/public/model"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// Team admins see and settle the points left by people whose account is off or who left the team
// (specs/022-departed-points/contracts/api.md).
const (
	departedPage          = 50
	maxDepartedNoteLength = 500
)

const (
	// rrErrDepartedReturned: the person has not left, or came back.
	rrErrDepartedReturned = "rr.departed.returned"
	// rrErrDepartedChanged: the balance is not what the admin saw, or someone settled it already.
	rrErrDepartedChanged = "rr.departed.changed"
	// rrErrDepartedRecent: some points can still be taken back by their sender.
	rrErrDepartedRecent     = "rr.departed.recent"
	rrErrDepartedSelf       = "rr.departed.self"
	rrErrDepartedNoteLength = "rr.departed.note_length"
)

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

// settleDeparted closes all the points of someone who left, paid or not. The admin sends the
// balance they saw, and no one settles their own points, a system admin included
// (FR-006~FR-011). No one is told: the person has left.
func (p *Plugin) settleDeparted(w http.ResponseWriter, r *http.Request, userID string) {
	teamID := r.URL.Query().Get("team_id")
	targetID := mux.Vars(r)["user_id"]
	if !model.IsValidId(teamID) || !model.IsValidId(targetID) {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrRequestInvalid, status: http.StatusBadRequest})
		return
	}
	if !p.adminAccess(w, userID, teamID) {
		return
	}
	var in struct {
		Outcome string `json:"outcome"`
		Points  int    `json:"points"`
		Note    string `json:"note"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil || in.Points < 1 ||
		(in.Outcome != sqlstore.DepartedPaid && in.Outcome != sqlstore.DepartedNotPaid) {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrRequestInvalid, status: http.StatusBadRequest})
		return
	}
	note := strings.TrimSpace(in.Note)
	if utf8.RuneCountInString(note) > maxDepartedNoteLength {
		p.writeRecognitionError(w, userID, *badField(rrErrDepartedNoteLength, "note"))
		return
	}
	if targetID == userID {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrDepartedSelf, status: http.StatusForbidden})
		return
	}
	err := p.store.SettleDeparted(sqlstore.DepartedSettlementRequest{
		TeamID: teamID, UserID: targetID, ActorID: userID, Outcome: in.Outcome, Points: in.Points, Note: note,
		RecentWindow: recognitionEditWindow,
	})
	switch {
	case err == nil:
		w.WriteHeader(http.StatusNoContent)
	case errors.Is(err, sqlstore.ErrDepartedReturned):
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrDepartedReturned, status: http.StatusConflict})
	case errors.Is(err, sqlstore.ErrDepartedChanged):
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrDepartedChanged, status: http.StatusConflict})
	case errors.Is(err, sqlstore.ErrDepartedRecent):
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrDepartedRecent, status: http.StatusConflict})
	default:
		p.writeRecognitionInternalError(w, userID, err)
	}
}
