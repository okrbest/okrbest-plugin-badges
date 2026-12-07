package main

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"github.com/mattermost/mattermost/server/public/model"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// maxTimezoneLength matches rr_team_settings.timezone.
const maxTimezoneLength = 64

// Reasons a saved recognition channel can no longer be used.
const (
	channelInvalidNotFound  = "not_found"
	channelInvalidOtherTeam = "other_team"
	channelInvalidNotPublic = "not_public"
	channelInvalidArchived  = "archived"
)

func (p *Plugin) initializeRecognitionAPI(apiRouter *mux.Router) {
	apiRouter.HandleFunc("/settings", p.extractUserMiddleWare(p.getRecognitionSettings, ResponseTypeJSON)).Methods(http.MethodGet)
	apiRouter.HandleFunc("/settings", p.extractUserMiddleWare(p.putRecognitionSettings, ResponseTypeJSON)).Methods(http.MethodPut)
}

type recognitionChannelResponse struct {
	ID            string `json:"id"`
	DisplayName   string `json:"display_name"`
	Name          string `json:"name"`
	Valid         bool   `json:"valid"`
	InvalidReason string `json:"invalid_reason"`
}

type recognitionSettingsResponse struct {
	TeamID             string                      `json:"team_id"`
	RecognitionChannel *recognitionChannelResponse `json:"recognition_channel"`
	Timezone           string                      `json:"timezone"`
	UpdatedBy          string                      `json:"updated_by"`
	UpdatedAt          int64                       `json:"updated_at"`
	CanManage          bool                        `json:"can_manage"`
}

type recognitionSettingsRequest struct {
	RecognitionChannelID *string `json:"recognition_channel_id"`
	Timezone             string  `json:"timezone"`
}

// describeRecognitionChannel looks the channel up and says whether the team can use it
// as its recognition channel.
func (p *Plugin) describeRecognitionChannel(teamID, channelID string) *recognitionChannelResponse {
	out := &recognitionChannelResponse{ID: channelID}
	ch, appErr := p.API.GetChannel(channelID)
	if appErr != nil || ch == nil {
		out.InvalidReason = channelInvalidNotFound
		return out
	}
	out.DisplayName = ch.DisplayName
	out.Name = ch.Name
	switch {
	case ch.TeamId != teamID:
		out.InvalidReason = channelInvalidOtherTeam
	case ch.Type != model.ChannelTypeOpen:
		out.InvalidReason = channelInvalidNotPublic
	case ch.DeleteAt != 0:
		out.InvalidReason = channelInvalidArchived
	default:
		out.Valid = true
	}
	return out
}

func (p *Plugin) recognitionSettingsBody(s *sqlstore.TeamRecognitionSettings, canManage bool) recognitionSettingsResponse {
	body := recognitionSettingsResponse{
		TeamID:    s.TeamID,
		Timezone:  s.Timezone,
		UpdatedBy: s.UpdatedBy,
		UpdatedAt: s.UpdatedAt,
		CanManage: canManage,
	}
	if s.RecognitionChannelID != nil && *s.RecognitionChannelID != "" {
		body.RecognitionChannel = p.describeRecognitionChannel(s.TeamID, *s.RecognitionChannelID)
	}
	return body
}

func validTimezone(name string) bool {
	if name == "" || name == "Local" || len(name) > maxTimezoneLength {
		return false
	}
	_, err := time.LoadLocation(name)
	return err == nil
}

func writeRecognitionJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func (p *Plugin) getRecognitionSettings(w http.ResponseWriter, r *http.Request, userID string) {
	teamID := r.URL.Query().Get("team_id")
	if teamID == "" {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrRequestInvalid, status: http.StatusBadRequest})
		return
	}
	access := p.recognitionAccessFor(userID, teamID)
	if !access.member {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrForbidden, status: http.StatusForbidden})
		return
	}
	settings, err := p.store.GetTeamRecognitionSettings(teamID)
	if err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return
	}
	writeRecognitionJSON(w, http.StatusOK, p.recognitionSettingsBody(settings, access.admin))
}

func (p *Plugin) putRecognitionSettings(w http.ResponseWriter, r *http.Request, userID string) {
	teamID := r.URL.Query().Get("team_id")
	if teamID == "" {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrRequestInvalid, status: http.StatusBadRequest})
		return
	}
	if !p.recognitionAccessFor(userID, teamID).admin {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrForbidden, status: http.StatusForbidden})
		return
	}
	var req recognitionSettingsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrRequestInvalid, status: http.StatusBadRequest})
		return
	}
	if !validTimezone(req.Timezone) {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrTimezoneInvalid, status: http.StatusBadRequest, field: "timezone"})
		return
	}

	current, err := p.store.GetTeamRecognitionSettings(teamID)
	if err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return
	}

	var channelID *string
	if req.RecognitionChannelID != nil && *req.RecognitionChannelID != "" {
		id := *req.RecognitionChannelID
		unchanged := current.RecognitionChannelID != nil && *current.RecognitionChannelID == id
		// A channel saved earlier may have become unusable; keeping it must not block
		// changing the time zone. A newly chosen channel is checked.
		if !unchanged && !p.describeRecognitionChannel(teamID, id).Valid {
			p.writeRecognitionError(w, userID, recognitionError{id: rrErrChannelInvalid, status: http.StatusBadRequest, field: "recognition_channel_id"})
			return
		}
		channelID = &id
	}

	next := &sqlstore.TeamRecognitionSettings{
		TeamID:               teamID,
		RecognitionChannelID: channelID,
		Timezone:             req.Timezone,
		UpdatedBy:            userID,
		UpdatedAt:            model.GetMillis(),
	}
	if err := p.store.SaveTeamRecognitionSettings(next); err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return
	}
	writeRecognitionJSON(w, http.StatusOK, p.recognitionSettingsBody(next, true))
}
