package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"strings"
	"time"
	_ "time/tzdata" // bundle zones so time zone checks do not depend on the host image
	"unicode/utf8"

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
	apiRouter.HandleFunc("/values", p.extractUserMiddleWare(p.listCompanyValues, ResponseTypeJSON)).Methods(http.MethodGet)
	apiRouter.HandleFunc("/values", p.extractUserMiddleWare(p.addCompanyValue, ResponseTypeJSON)).Methods(http.MethodPost)
	apiRouter.HandleFunc("/values/order", p.extractUserMiddleWare(p.reorderCompanyValues, ResponseTypeJSON)).Methods(http.MethodPut)
	apiRouter.HandleFunc("/values/{id}", p.extractUserMiddleWare(p.updateCompanyValue, ResponseTypeJSON)).Methods(http.MethodPatch)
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
	// LeaderDutyIDs and Org are the leader duty setting (specs/012-org-adapter/contracts/api.md).
	LeaderDutyIDs []string             `json:"leader_duty_ids"`
	Org           recognitionOrgDuties `json:"org"`
	// ThanksTime and WeeklySummary are the weekly settings (specs/014-weekly-thanks/contracts/api.md).
	ThanksTime    thanksTimeBody `json:"thanks_time"`
	WeeklySummary enabledBody    `json:"weekly_summary"`
	// LeaderNudge is the leader nudge setting (specs/015-leader-nudge/contracts/api.md).
	LeaderNudge enabledBody `json:"leader_nudge"`
	// Celebrations is the team's celebration card setting (specs/016-celebrations/contracts/api.md §1).
	Celebrations celebrationsBody `json:"celebrations"`
	// CelebrationManagers and CanManageCelebrations are the HR managers
	// (specs/016-celebrations/contracts/api.md §1).
	CelebrationManagers   []celebrationManagerBody `json:"celebration_managers"`
	CanManageCelebrations bool                     `json:"can_manage_celebrations"`
	// Points is the team's point setting (specs/017-points-foundation/contracts/api.md §1).
	Points pointsBody `json:"points"`
	// CanManageRewards says whether the requester handles rewards; RewardManagers, for team admins
	// only, are the named reward managers (specs/018-reward-redemption/contracts/api.md).
	CanManageRewards bool                 `json:"can_manage_rewards"`
	RewardManagers   *[]rewardManagerBody `json:"reward_managers,omitempty"`
	// CanViewSettlement says whether the requester reads the settlement
	// (specs/020-krw-settlement/contracts/api.md).
	// SettlementManagers, for team admins only, are the named settlement managers.
	CanViewSettlement  bool                 `json:"can_view_settlement"`
	SettlementManagers *[]rewardManagerBody `json:"settlement_managers,omitempty"`
	// CanViewAnalytics says whether the requester sees the analytics tab: team admins, and
	// leaders for their own scope (specs/027-leader-analytics/contracts/api.md).
	CanViewAnalytics bool `json:"can_view_analytics"`
}

type pointsBody struct {
	Enabled          bool `json:"enabled"`
	MonthlyAllowance int  `json:"monthly_allowance"`
	PerRecipientMax  int  `json:"per_recipient_max"`
	KRWValue         *int `json:"krw_value"`
	ShowOnCard       bool `json:"show_on_card"`
}

// pointsRequest must carry all five fields when sent; krw_value may be null.
type pointsRequest struct {
	Enabled          *bool       `json:"enabled"`
	MonthlyAllowance *int        `json:"monthly_allowance"`
	PerRecipientMax  *int        `json:"per_recipient_max"`
	KRWValue         optionalInt `json:"krw_value"`
	ShowOnCard       *bool       `json:"show_on_card"`
}

// optionalInt tells a field left out from one sent as null.
type optionalInt struct {
	sent  bool
	value *int
}

func (o *optionalInt) UnmarshalJSON(data []byte) error {
	o.sent = true
	return json.Unmarshal(data, &o.value)
}

// Point setting limits (data-model.md, rr_team_settings points_*).
const (
	maxPointsAllowance = 10000
	maxPointsKRWValue  = 1000000
)

// pointSettingsFrom checks a sent point setting and returns it, or false when a field is missing
// or out of range.
func pointSettingsFrom(req *pointsRequest) (sqlstore.PointSettings, bool) {
	if req.Enabled == nil || req.MonthlyAllowance == nil || req.PerRecipientMax == nil || !req.KRWValue.sent || req.ShowOnCard == nil {
		return sqlstore.PointSettings{}, false
	}
	allowance, perMax, krw := *req.MonthlyAllowance, *req.PerRecipientMax, req.KRWValue.value
	if allowance < 1 || allowance > maxPointsAllowance || perMax < 1 || perMax > allowance ||
		(krw != nil && (*krw < 1 || *krw > maxPointsKRWValue)) {
		return sqlstore.PointSettings{}, false
	}
	return sqlstore.PointSettings{
		Enabled: *req.Enabled, MonthlyAllowance: allowance, PerRecipientMax: perMax, KRWValue: krw, ShowOnCard: *req.ShowOnCard,
	}, true
}

type thanksTimeBody struct {
	Enabled     bool `json:"enabled"`
	Weekday     int  `json:"weekday"`
	StartMinute int  `json:"start_minute"`
	EndMinute   int  `json:"end_minute"`
}

// enabledBody is an on/off setting: the weekly summary and the leader nudge.
type enabledBody struct {
	Enabled bool `json:"enabled"`
}

// celebrationsBody is whether the team posts celebration cards and which work anniversaries it marks.
type celebrationsBody struct {
	Enabled          bool   `json:"enabled"`
	AnniversaryYears string `json:"anniversary_years"`
}

// celebrationsRequest must carry both fields when sent.
type celebrationsRequest struct {
	Enabled          *bool   `json:"enabled"`
	AnniversaryYears *string `json:"anniversary_years"`
}

// thanksTimeRequest must carry all four fields when sent.
type thanksTimeRequest struct {
	Enabled     *bool `json:"enabled"`
	Weekday     *int  `json:"weekday"`
	StartMinute *int  `json:"start_minute"`
	EndMinute   *int  `json:"end_minute"`
}

// enabledRequest must carry enabled when sent.
type enabledRequest struct {
	Enabled *bool `json:"enabled"`
}

type recognitionOrgDuty struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type recognitionOrgDuties struct {
	Available bool                 `json:"available"`
	Duties    []recognitionOrgDuty `json:"duties"`
}

type recognitionSettingsRequest struct {
	RecognitionChannelID *string `json:"recognition_channel_id"`
	Timezone             string  `json:"timezone"`
	// LeaderDutyIDs replaces the leader duties; nil keeps them (research R9).
	LeaderDutyIDs *[]string `json:"leader_duty_ids"`
	// ThanksTime and WeeklySummary replace the weekly settings; nil keeps them (FR-014).
	ThanksTime    *thanksTimeRequest `json:"thanks_time"`
	WeeklySummary *enabledRequest    `json:"weekly_summary"`
	// LeaderNudge replaces the leader nudge setting; nil keeps it (015 FR-012).
	LeaderNudge *enabledRequest `json:"leader_nudge"`
	// Celebrations replaces the celebration card setting; nil keeps it (016 FR-017).
	Celebrations *celebrationsRequest `json:"celebrations"`
	// CelebrationManagerIDs replaces the HR managers; nil keeps them (016 research R6).
	CelebrationManagerIDs *[]string `json:"celebration_manager_ids"`
	// RewardManagers replaces the reward managers; nil keeps them (018 contracts/api.md).
	RewardManagers *[]string `json:"reward_managers"`
	// SettlementManagers replaces the settlement managers; nil keeps them (020 contracts/api.md).
	SettlementManagers *[]string `json:"settlement_managers"`
	// Points replaces the point setting; nil keeps it (017 contracts/api.md §1).
	Points *pointsRequest `json:"points"`
}

// applyWeeklyRequest returns the weekly settings with the request's changes, whether it changed
// any, and the error to report when a sent object is incomplete or out of range.
func applyWeeklyRequest(saved sqlstore.WeeklySettings, req recognitionSettingsRequest) (sqlstore.WeeklySettings, bool, *recognitionError) {
	next := saved
	if t := req.ThanksTime; t != nil {
		invalid := &recognitionError{id: rrErrThanksTimeInvalid, status: http.StatusBadRequest, field: "thanks_time"}
		if t.Enabled == nil || t.Weekday == nil || t.StartMinute == nil || t.EndMinute == nil {
			return saved, false, invalid
		}
		if *t.Weekday < 0 || *t.Weekday > 6 || !validDayMinute(*t.StartMinute) || !validDayMinute(*t.EndMinute) {
			return saved, false, invalid
		}
		if *t.EndMinute <= *t.StartMinute {
			return saved, false, &recognitionError{id: rrErrThanksTimeOrder, status: http.StatusBadRequest, field: "thanks_time"}
		}
		next.ThanksTimeEnabled = *t.Enabled
		next.ThanksTimeWeekday = *t.Weekday
		next.ThanksTimeStartMinute = *t.StartMinute
		next.ThanksTimeEndMinute = *t.EndMinute
	}
	if s := req.WeeklySummary; s != nil {
		if s.Enabled == nil {
			return saved, false, &recognitionError{id: rrErrRequestInvalid, status: http.StatusBadRequest}
		}
		next.WeeklySummaryEnabled = *s.Enabled
	}
	if n := req.LeaderNudge; n != nil {
		if n.Enabled == nil {
			return saved, false, &recognitionError{id: rrErrRequestInvalid, status: http.StatusBadRequest}
		}
		next.LeaderNudgeEnabled = *n.Enabled
	}
	if c := req.Celebrations; c != nil {
		if c.Enabled == nil || c.AnniversaryYears == nil ||
			(*c.AnniversaryYears != sqlstore.AnniversaryYearsDefault && *c.AnniversaryYears != sqlstore.AnniversaryYearsEvery) {
			return saved, false, &recognitionError{id: rrErrRequestInvalid, status: http.StatusBadRequest, field: "celebrations"}
		}
		next.CelebrationsEnabled = *c.Enabled
		next.AnniversaryYears = *c.AnniversaryYears
	}
	changed := req.ThanksTime != nil || req.WeeklySummary != nil || req.LeaderNudge != nil || req.Celebrations != nil
	return next, changed, nil
}

func validDayMinute(m int) bool {
	return m >= 0 && m < minutesPerDay
}

// teamDuties returns the team's active duties by name, and whether org data exists.
func (p *Plugin) teamDuties(teamID string) (recognitionOrgDuties, error) {
	out := recognitionOrgDuties{Duties: []recognitionOrgDuty{}}
	if orgFlagOff() {
		return out, nil
	}
	positions, err := p.store.OrgPositions(teamID)
	if err != nil {
		return out, orgUnavailableIsNil(err)
	}
	out.Available = true
	for _, pos := range positions {
		if pos.Kind == sqlstore.OrgKindDuty {
			out.Duties = append(out.Duties, recognitionOrgDuty{ID: pos.ID, Name: pos.Name})
		}
	}
	return out, nil
}

// withLeaderDuties adds the leader duty setting to a settings body: the saved duties that are
// still active duties of the team.
func (p *Plugin) withLeaderDuties(body recognitionSettingsResponse, duties recognitionOrgDuties) (recognitionSettingsResponse, error) {
	body.Org = duties
	body.LeaderDutyIDs = []string{}
	saved, err := p.store.LeaderDutyIDs(body.TeamID)
	if err != nil {
		return body, err
	}
	for _, id := range saved {
		for _, d := range duties.Duties {
			if d.ID == id {
				body.LeaderDutyIDs = append(body.LeaderDutyIDs, id)
				break
			}
		}
	}
	return body, nil
}

// validLeaderDuties reports whether every id is an active duty of the team.
func validLeaderDuties(ids []string, duties recognitionOrgDuties) bool {
	for _, id := range ids {
		found := false
		for _, d := range duties.Duties {
			found = found || d.ID == id
		}
		if !found {
			return false
		}
	}
	return true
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
	w := weeklySettings(s)
	body.ThanksTime = thanksTimeBody{
		Enabled: w.ThanksTimeEnabled, Weekday: w.ThanksTimeWeekday,
		StartMinute: w.ThanksTimeStartMinute, EndMinute: w.ThanksTimeEndMinute,
	}
	body.WeeklySummary = enabledBody{Enabled: w.WeeklySummaryEnabled}
	body.LeaderNudge = enabledBody{Enabled: w.LeaderNudgeEnabled}
	body.Celebrations = celebrationsBody{Enabled: w.CelebrationsEnabled, AnniversaryYears: w.AnniversaryYears}
	points := sqlstore.DefaultPointSettings()
	if s.Points != nil {
		points = *s.Points
	}
	body.Points = pointsBody{
		Enabled: points.Enabled, MonthlyAllowance: points.MonthlyAllowance, PerRecipientMax: points.PerRecipientMax,
		KRWValue: points.KRWValue, ShowOnCard: points.ShowOnCard,
	}
	if s.RecognitionChannelID != nil && *s.RecognitionChannelID != "" {
		ch := p.describeRecognitionChannel(s.TeamID, *s.RecognitionChannelID)
		// The lookup ignores the requester's permissions. A channel that is now private or in
		// another team keeps its name from members; admins need it to fix the setting.
		if !canManage && !ch.Valid {
			ch.DisplayName, ch.Name = "", ""
		}
		body.RecognitionChannel = ch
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
	duties, err := p.teamDuties(teamID)
	if err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return
	}
	body, err := p.withLeaderDuties(p.recognitionSettingsBody(settings, access.admin), duties)
	if err == nil {
		body, err = p.withCelebrationManagers(body, userID, access.admin)
	}
	if err == nil {
		body, err = p.withRewardManagers(body, userID, access.admin)
	}
	if err == nil {
		body, err = p.withSettlementManagers(body, userID, access.admin)
	}
	if err == nil {
		body.CanViewAnalytics, err = p.canViewAnalytics(body.TeamID, userID, access.admin)
	}
	if err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return
	}
	writeRecognitionJSON(w, http.StatusOK, body)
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
	weekly, weeklyChanged, weeklyErr := applyWeeklyRequest(weeklySettings(current), req)
	if weeklyErr != nil {
		p.writeRecognitionError(w, userID, *weeklyErr)
		return
	}
	points := current.Points
	var sentPoints *sqlstore.PointSettings
	if req.Points != nil {
		next, ok := pointSettingsFrom(req.Points)
		if !ok {
			p.writeRecognitionError(w, userID, recognitionError{id: rrErrRequestInvalid, status: http.StatusBadRequest, field: "points"})
			return
		}
		sentPoints, points = &next, &next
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

	duties, err := p.teamDuties(teamID)
	if err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return
	}
	if req.LeaderDutyIDs != nil && !validLeaderDuties(*req.LeaderDutyIDs, duties) {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrLeaderDutyInvalid, status: http.StatusBadRequest, field: "leader_duty_ids"})
		return
	}
	if req.CelebrationManagerIDs != nil {
		ok, err := p.validCelebrationManagers(teamID, *req.CelebrationManagerIDs)
		if err != nil {
			p.writeRecognitionInternalError(w, userID, err)
			return
		}
		if !ok {
			p.writeRecognitionError(w, userID, errCelebrationManagersInvalid)
			return
		}
	}
	if req.RewardManagers != nil {
		ok, err := p.validRewardManagers(teamID, *req.RewardManagers)
		if err != nil {
			p.writeRecognitionInternalError(w, userID, err)
			return
		}
		if !ok {
			p.writeRecognitionError(w, userID, recognitionError{id: rrErrRewardManagersInvalid, status: http.StatusBadRequest, field: "reward_managers"})
			return
		}
	}
	if req.SettlementManagers != nil {
		ok, err := p.validSettlementManagers(teamID, *req.SettlementManagers)
		if err != nil {
			p.writeRecognitionInternalError(w, userID, err)
			return
		}
		if !ok {
			p.writeRecognitionError(w, userID, recognitionError{id: rrErrSettlementManagersInvalid, status: http.StatusBadRequest, field: "settlement_managers"})
			return
		}
	}

	next := &sqlstore.TeamRecognitionSettings{
		TeamID:                teamID,
		RecognitionChannelID:  channelID,
		Timezone:              req.Timezone,
		UpdatedBy:             userID,
		UpdatedAt:             model.GetMillis(),
		CelebrationManagerIDs: req.CelebrationManagerIDs,
		RewardManagerIDs:      req.RewardManagers,
		SettlementManagerIDs:  req.SettlementManagers,
		Points:                sentPoints,
	}
	if weeklyChanged {
		next.Weekly = &weekly
	}
	if err := p.store.SaveTeamRecognitionSettingsWithLeaders(next, req.LeaderDutyIDs); err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return
	}
	saved := *next
	saved.Weekly = &weekly
	saved.Points = points
	body, err := p.withLeaderDuties(p.recognitionSettingsBody(&saved, true), duties)
	if err == nil {
		body, err = p.withCelebrationManagers(body, userID, true)
	}
	if err == nil {
		body, err = p.withRewardManagers(body, userID, true)
	}
	if err == nil {
		body, err = p.withSettlementManagers(body, userID, true)
	}
	body.CanViewAnalytics = true
	if err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return
	}
	writeRecognitionJSON(w, http.StatusOK, body)
}

// Field limits of a company value (data-model.md, rr_values).
const (
	maxValueNameLength        = 30
	maxValueDescriptionLength = 200
)

var valueEmojiPattern = regexp.MustCompile(`^[a-z0-9_+-]{1,64}$`)

type companyValueList struct {
	Values      []*sqlstore.CompanyValue `json:"values"`
	ActiveCount int                      `json:"active_count"`
	TotalCount  int                      `json:"total_count"`
	ActiveLimit int                      `json:"active_limit"`
	TotalLimit  int                      `json:"total_limit"`
}

type companyValueRequest struct {
	TeamID      string  `json:"team_id"`
	Name        *string `json:"name"`
	Description *string `json:"description"`
	Emoji       *string `json:"emoji"`
	Active      *bool   `json:"active"`
}

type valueOrderRequest struct {
	IDs []string `json:"ids"`
}

func badField(id, field string) *recognitionError {
	return &recognitionError{id: id, status: http.StatusBadRequest, field: field}
}

// validateValueFields checks the fields present in a value request.
func validateValueFields(req *companyValueRequest) *recognitionError {
	if req.Name != nil {
		n := utf8.RuneCountInString(strings.TrimSpace(*req.Name))
		if n < 1 || n > maxValueNameLength {
			return badField(rrErrNameLength, "name")
		}
	}
	if req.Description != nil && utf8.RuneCountInString(*req.Description) > maxValueDescriptionLength {
		return badField(rrErrDescriptionLength, "description")
	}
	if req.Emoji != nil && *req.Emoji != "" && !valueEmojiPattern.MatchString(*req.Emoji) {
		return badField(rrErrEmojiFormat, "emoji")
	}
	return nil
}

// writeValueStoreError answers a failed value change: an expected conflict, or an internal error.
func (p *Plugin) writeValueStoreError(w http.ResponseWriter, userID string, err error) {
	var taken *sqlstore.ValueNameTakenError
	switch {
	case errors.As(err, &taken):
		p.writeRecognitionError(w, userID, recognitionError{
			id: rrErrNameTaken, status: http.StatusConflict, field: "name",
			existing: map[string]any{"id": taken.Existing.ID, "name": taken.Existing.Name, "active": taken.Existing.Active},
		})
	case errors.Is(err, sqlstore.ErrActiveValueLimit):
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrActiveLimit, status: http.StatusConflict})
	case errors.Is(err, sqlstore.ErrTotalValueLimit):
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrTotalLimit, status: http.StatusConflict})
	case errors.Is(err, sqlstore.ErrValueOrderMismatch):
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrOrderMismatch, status: http.StatusConflict})
	case errors.Is(err, sqlstore.ErrValueNotFound):
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrValueNotFound, status: http.StatusNotFound})
	default:
		p.writeRecognitionInternalError(w, userID, err)
	}
}

// valueList lists the team's values. Members see only active ones, and their total is
// the active count.
func (p *Plugin) valueList(teamID string, includeInactive bool) (*companyValueList, error) {
	all, err := p.store.ListCompanyValues(teamID, true)
	if err != nil {
		return nil, err
	}
	out := &companyValueList{Values: []*sqlstore.CompanyValue{}, ActiveLimit: sqlstore.MaxActiveCompanyValues, TotalLimit: sqlstore.MaxTotalCompanyValues}
	for _, v := range all {
		if v.Active {
			out.ActiveCount++
		}
		if v.Active || includeInactive {
			out.Values = append(out.Values, v)
		}
	}
	out.TotalCount = out.ActiveCount
	if includeInactive {
		out.TotalCount = len(all)
	}
	return out, nil
}

func (p *Plugin) writeValueList(w http.ResponseWriter, userID, teamID string, includeInactive bool) {
	list, err := p.valueList(teamID, includeInactive)
	if err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return
	}
	writeRecognitionJSON(w, http.StatusOK, list)
}

func (p *Plugin) listCompanyValues(w http.ResponseWriter, r *http.Request, userID string) {
	teamID := r.URL.Query().Get("team_id")
	if teamID == "" {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrRequestInvalid, status: http.StatusBadRequest})
		return
	}
	includeInactive := r.URL.Query().Get("include_inactive") == "true"
	access := p.recognitionAccessFor(userID, teamID)
	if !access.member || (includeInactive && !access.admin) {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrForbidden, status: http.StatusForbidden})
		return
	}
	p.writeValueList(w, userID, teamID, includeInactive)
}

func (p *Plugin) addCompanyValue(w http.ResponseWriter, r *http.Request, userID string) {
	var req companyValueRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.TeamID == "" {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrRequestInvalid, status: http.StatusBadRequest})
		return
	}
	if !p.recognitionAccessFor(userID, req.TeamID).admin {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrForbidden, status: http.StatusForbidden})
		return
	}
	if req.Name == nil {
		req.Name = new(string)
	}
	if e := validateValueFields(&req); e != nil {
		p.writeRecognitionError(w, userID, *e)
		return
	}
	v := &sqlstore.CompanyValue{
		TeamID:    req.TeamID,
		Name:      *req.Name,
		CreatedBy: userID,
		CreatedAt: model.GetMillis(),
	}
	if req.Description != nil {
		v.Description = *req.Description
	}
	if req.Emoji != nil {
		v.Emoji = *req.Emoji
	}
	added, err := p.store.AddCompanyValue(v)
	if err != nil {
		p.writeValueStoreError(w, userID, err)
		return
	}
	writeRecognitionJSON(w, http.StatusCreated, added)
}

func (p *Plugin) updateCompanyValue(w http.ResponseWriter, r *http.Request, userID string) {
	id := mux.Vars(r)["id"]
	var req companyValueRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrRequestInvalid, status: http.StatusBadRequest})
		return
	}
	current, err := p.store.GetCompanyValue(id)
	if err != nil {
		p.writeValueStoreError(w, userID, err)
		return
	}
	// The value's own team decides. Someone outside that team is not told the value exists.
	access := p.recognitionAccessFor(userID, current.TeamID)
	if !access.member {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrValueNotFound, status: http.StatusNotFound})
		return
	}
	if !access.admin {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrForbidden, status: http.StatusForbidden})
		return
	}
	if e := validateValueFields(&req); e != nil {
		p.writeRecognitionError(w, userID, *e)
		return
	}
	updated, err := p.store.UpdateCompanyValue(current.TeamID, id, sqlstore.CompanyValuePatch{
		Name: req.Name, Description: req.Description, Emoji: req.Emoji, Active: req.Active,
	}, userID, model.GetMillis())
	if err != nil {
		p.writeValueStoreError(w, userID, err)
		return
	}
	writeRecognitionJSON(w, http.StatusOK, updated)
}

func (p *Plugin) reorderCompanyValues(w http.ResponseWriter, r *http.Request, userID string) {
	teamID := r.URL.Query().Get("team_id")
	var req valueOrderRequest
	if teamID == "" {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrRequestInvalid, status: http.StatusBadRequest})
		return
	}
	if !p.recognitionAccessFor(userID, teamID).admin {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrForbidden, status: http.StatusForbidden})
		return
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrRequestInvalid, status: http.StatusBadRequest})
		return
	}
	if err := p.store.ReorderCompanyValues(teamID, req.IDs); err != nil {
		p.writeValueStoreError(w, userID, err)
		return
	}
	p.writeValueList(w, userID, teamID, true)
}
