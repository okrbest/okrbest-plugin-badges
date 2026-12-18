package main

import (
	"net/http"

	"github.com/gorilla/mux"
	"github.com/mattermost/mattermost/server/public/model"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// initializePointsAdminAPI registers the team admin's points and audit calls
// (specs/019-audit-adjustment/contracts/api.md).
func (p *Plugin) initializePointsAdminAPI(apiRouter *mux.Router) {
	apiRouter.HandleFunc("/points/people/{user_id}", p.extractUserMiddleWare(p.getPersonPoints, ResponseTypeJSON)).Methods(http.MethodGet)
}

// adminPointEntryBody is a ledger line as a team admin sees it. A line about a thank-you message
// keeps only its amount and time (FR-004).
type adminPointEntryBody struct {
	ID            string  `json:"id"`
	Kind          string  `json:"kind"`
	Delta         int     `json:"delta"`
	ActorID       *string `json:"actor_id"`
	RecognitionID *string `json:"recognition_id"`
	Permalink     *string `json:"permalink"`
	Private       bool    `json:"private"`
	RewardName    *string `json:"reward_name,omitempty"`
	Reason        string  `json:"reason,omitempty"`
	CreatedAt     int64   `json:"created_at"`
}

type personPointsBody struct {
	UserID        string                `json:"user_id"`
	Balance       int                   `json:"balance"`
	Redeemable    int                   `json:"redeemable"`
	PendingRecent int                   `json:"pending_recent"`
	Entries       []adminPointEntryBody `json:"entries"`
	NextCursor    string                `json:"next_cursor"`
}

// adminAccess checks that the caller is a team admin or system admin of the team, answering
// 403 otherwise. Reward managers are refused (FR-017).
func (p *Plugin) adminAccess(w http.ResponseWriter, userID, teamID string) bool {
	if !p.recognitionAccessFor(userID, teamID).admin {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrForbidden, status: http.StatusForbidden})
		return false
	}
	return true
}

// pointsPerson checks that targetID is an active member of the team who is neither a bot nor a
// guest, answering 404 otherwise (research R8).
func (p *Plugin) pointsPerson(w http.ResponseWriter, userID, teamID, targetID string) bool {
	u, appErr := p.API.GetUser(targetID)
	if appErr != nil || !p.canTakePart(teamID, u) {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrPointsPersonNotFound, status: http.StatusNotFound})
		return false
	}
	return true
}

// getPersonPoints answers a team admin with one person's balance and ledger lines, also with
// points off (FR-001~FR-004).
func (p *Plugin) getPersonPoints(w http.ResponseWriter, r *http.Request, userID string) {
	q := r.URL.Query()
	teamID := q.Get("team_id")
	targetID := mux.Vars(r)["user_id"]
	cursor, err := decodeRecognitionCursor(q.Get("cursor"))
	if !model.IsValidId(teamID) || !model.IsValidId(targetID) || err != nil {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrRequestInvalid, status: http.StatusBadRequest})
		return
	}
	if !p.adminAccess(w, userID, teamID) || !p.pointsPerson(w, userID, teamID, targetID) {
		return
	}
	redeemable, err := p.store.RedeemablePoints(teamID, targetID, recognitionEditWindow)
	if err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return
	}
	var before *sqlstore.PointCursor
	if cursor != nil {
		before = &sqlstore.PointCursor{CreatedAt: cursor.CreatedAt, ID: cursor.ID}
	}
	entries, err := p.store.ListPointEntries(teamID, targetID, before, pointEntriesPage+1)
	if err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return
	}
	body := personPointsBody{
		UserID: targetID, Balance: redeemable.Balance, Redeemable: redeemable.Redeemable,
		PendingRecent: redeemable.PendingRecent, Entries: []adminPointEntryBody{},
	}
	if len(entries) > pointEntriesPage {
		entries = entries[:pointEntriesPage]
		last := entries[len(entries)-1]
		body.NextCursor = encodeRecognitionCursor(sqlstore.RecognitionCursor{CreatedAt: last.CreatedAt, ID: last.ID})
	}
	lookups := newStateLookups()
	for _, e := range entries {
		body.Entries = append(body.Entries, p.adminPointEntry(e, userID, lookups))
	}
	writeRecognitionJSON(w, http.StatusOK, body)
}

// adminPointEntry shapes a ledger line for the admin adminID. The sender and the message of a
// thank-you message never leave the server (FR-004).
func (p *Plugin) adminPointEntry(e *sqlstore.PointEntry, adminID string, lookups *stateLookups) adminPointEntryBody {
	entry := adminPointEntryBody{ID: e.ID, Kind: e.Kind, Delta: e.Delta, Private: e.Private, CreatedAt: e.CreatedAt}
	if e.Private {
		return entry
	}
	entry.ActorID, entry.RecognitionID, entry.RewardName = e.ActorID, e.RecognitionID, e.RewardName
	if e.Kind == sqlstore.PointKindAdjustment {
		entry.Reason = e.Memo
	}
	if id := derefString(e.RecognitionID); id != "" {
		entry.Permalink = p.pointEntryLink(id, adminID, lookups)
	}
	return entry
}
