package main

import (
	"net/http"

	"github.com/gorilla/mux"
	"github.com/mattermost/mattermost/server/public/model"
	"github.com/pkg/errors"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// initializeRecognitionPanelAPI registers the list the recognition panel reads
// (specs/010-recognition-panel/contracts/api.md).
func (p *Plugin) initializeRecognitionPanelAPI(apiRouter *mux.Router) {
	apiRouter.HandleFunc("/recognitions", p.extractUserMiddleWare(p.listRecognitionPanel, ResponseTypeJSON)).Methods(http.MethodGet)
}

func (p *Plugin) listRecognitionPanel(w http.ResponseWriter, r *http.Request, userID string) {
	q := r.URL.Query()
	teamID, tab := q.Get("team_id"), q.Get("tab")
	switch {
	case !model.IsValidId(teamID),
		tab != sqlstore.RecognitionTabAll && tab != sqlstore.RecognitionTabReceived && tab != sqlstore.RecognitionTabSent &&
			tab != sqlstore.RecognitionTabDepartment:
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrRequestInvalid, status: http.StatusBadRequest})
		return
	}
	if _, err := decodeRecognitionCursor(q.Get("cursor")); err != nil {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrRequestInvalid, status: http.StatusBadRequest})
		return
	}
	if !p.isActiveTeamMember(teamID, userID) {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrForbidden, status: http.StatusForbidden})
		return
	}
	page, err := p.recognitionPage(teamID, tab, userID, q.Get("cursor"))
	if errors.Is(err, errInvalidRecognitionCursor) {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrRequestInvalid, status: http.StatusBadRequest})
		return
	}
	if err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return
	}
	writeRecognitionJSON(w, http.StatusOK, page)
}
