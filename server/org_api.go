package main

import (
	"net/http"

	"github.com/gorilla/mux"
	"github.com/mattermost/mattermost/server/public/model"
)

// initializeOrgAPI registers the viewer's org lookup (specs/012-org-adapter/contracts/api.md).
func (p *Plugin) initializeOrgAPI(apiRouter *mux.Router) {
	apiRouter.HandleFunc("/org/me", p.extractUserMiddleWare(p.getOrgMe, ResponseTypeJSON)).Methods(http.MethodGet)
}

type orgUnitResponse struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"`
}

type orgMeResponse struct {
	Available bool             `json:"available"`
	Unit      *orgUnitResponse `json:"unit"`
}

// getOrgMe tells the webapp whether org data exists and which active unit the viewer belongs to,
// which decides whether the department tab shows (research R10).
func (p *Plugin) getOrgMe(w http.ResponseWriter, r *http.Request, userID string) {
	teamID := r.URL.Query().Get("team_id")
	if !model.IsValidId(teamID) {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrRequestInvalid, status: http.StatusBadRequest})
		return
	}
	if !p.isActiveTeamMember(teamID, userID) {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrForbidden, status: http.StatusForbidden})
		return
	}
	org, err := p.viewerOrg(teamID, userID)
	if err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return
	}
	resp := orgMeResponse{Available: org != nil}
	if unitID := org.unitOf(userID); unitID != "" {
		u := org.units[unitID]
		resp.Unit = &orgUnitResponse{ID: u.ID, Name: u.Name, Type: u.Type}
	}
	writeRecognitionJSON(w, http.StatusOK, resp)
}
