package main

import (
	"encoding/json"
	"net/http"
	"runtime/debug"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/mux"
	"github.com/mattermost/mattermost/server/public/model"
	"github.com/pkg/errors"

	"github.com/larkox/mattermost-plugin-badges/badgesmodel"
	"github.com/larkox/mattermost-plugin-badges/server/i18n"
)

// HTTPHandlerFuncWithUser is http.HandleFunc but userID is already exported
type HTTPHandlerFuncWithUser func(w http.ResponseWriter, r *http.Request, userID string)

// ResponseType indicates type of response returned by api
type ResponseType string

const (
	// ResponseTypeJSON indicates that response type is json
	ResponseTypeJSON ResponseType = "JSON_RESPONSE"
	// ResponseTypePlain indicates that response type is text plain
	ResponseTypePlain ResponseType = "TEXT_RESPONSE"
	// ResponseTypeDialog indicates that response type is a dialog response
	ResponseTypeDialog ResponseType = "DIALOG"
)

type APIErrorResponse struct {
	ID         string `json:"id"`
	Message    string `json:"message"`
	StatusCode int    `json:"status_code"`
	// Field and ExistingValue are set only by the recognition API.
	Field         string `json:"field,omitempty"`
	ExistingValue any    `json:"existing_value,omitempty"`
}

func (p *Plugin) initializeAPI() {
	p.router = mux.NewRouter()
	p.router.Use(p.withRecovery)

	apiRouter := p.router.PathPrefix("/api/v1").Subrouter()
	pluginAPIRouter := p.router.PathPrefix(badgesmodel.PluginAPIPath).Subrouter()
	autocompleteRouter := p.router.PathPrefix(AutocompletePath).Subrouter()
	dialogRouter := p.router.PathPrefix(DialogPath).Subrouter()

	apiRouter.HandleFunc("/getUserBadges/{userID}", p.extractUserMiddleWare(p.getUserBadges, ResponseTypeJSON)).Methods(http.MethodGet)
	apiRouter.HandleFunc("/getBadgeDetails/{badgeID}", p.extractUserMiddleWare(p.getBadgeDetails, ResponseTypeJSON)).Methods(http.MethodGet)
	apiRouter.HandleFunc("/getAllBadges", p.extractUserMiddleWare(p.getAllBadges, ResponseTypeJSON)).Methods(http.MethodGet)
	apiRouter.HandleFunc("/ungrantBadge", p.extractUserMiddleWare(p.ungrantBadge, ResponseTypeJSON)).Methods(http.MethodPost)
	p.initializeRecognitionAPI(apiRouter)
	p.initializeRecognitionCardAPI(apiRouter)
	p.initializeRecognitionPanelAPI(apiRouter)
	p.initializeOrgAPI(apiRouter)
	p.initializeCelebrationAPI(apiRouter)
	p.initializeRewardAPI(apiRouter)
	p.initializePointsAPI(apiRouter)
	p.initializePointsAdminAPI(apiRouter)
	p.initializeSettlementAPI(apiRouter)

	pluginAPIRouter.HandleFunc(badgesmodel.PluginAPIPathEnsure, checkPluginRequest(p.ensureBadges)).Methods(http.MethodPost)
	pluginAPIRouter.HandleFunc(badgesmodel.PluginAPIPathGrant, checkPluginRequest(p.grantBadge)).Methods(http.MethodPost)
	pluginAPIRouter.HandleFunc(badgesmodel.PluginAPIPathBadgeCount, checkPluginRequest(p.handleGetBadgeCount)).Methods(http.MethodGet)

	autocompleteRouter.HandleFunc(AutocompletePathBadgeSuggestions, p.extractUserMiddleWare(p.getBadgeSuggestions, ResponseTypeJSON)).Methods(http.MethodGet)
	autocompleteRouter.HandleFunc(AutocompletePathEditBadgeSuggestions, p.extractUserMiddleWare(p.getEditBadgeSuggestions, ResponseTypeJSON)).Methods(http.MethodGet)
	autocompleteRouter.HandleFunc(AutocompletePathTypeSuggestions, p.extractUserMiddleWare(p.getBadgeTypeSuggestions, ResponseTypeJSON)).Methods(http.MethodGet)
	autocompleteRouter.HandleFunc(AutocompletePathEditTypeSuggestions, p.extractUserMiddleWare(p.getEditBadgeTypeSuggestions, ResponseTypeJSON)).Methods(http.MethodGet)

	dialogRouter.HandleFunc(DialogPathCreateBadge, p.extractUserMiddleWare(p.dialogCreateBadge, ResponseTypeDialog)).Methods(http.MethodPost)
	dialogRouter.HandleFunc(DialogPathCreateType, p.extractUserMiddleWare(p.dialogCreateType, ResponseTypeDialog)).Methods(http.MethodPost)
	dialogRouter.HandleFunc(DialogPathGrant, p.extractUserMiddleWare(p.dialogGrant, ResponseTypeDialog)).Methods(http.MethodPost)
	dialogRouter.HandleFunc(DialogPathSelectBadge, p.extractUserMiddleWare(p.dialogSelectBadge, ResponseTypeDialog)).Methods(http.MethodPost)
	dialogRouter.HandleFunc(DialogPathSelectType, p.extractUserMiddleWare(p.dialogSelectType, ResponseTypeDialog)).Methods(http.MethodPost)
	dialogRouter.HandleFunc(DialogPathEditBadge, p.extractUserMiddleWare(p.dialogEditBadge, ResponseTypeDialog)).Methods(http.MethodPost)
	dialogRouter.HandleFunc(DialogPathEditType, p.extractUserMiddleWare(p.dialogEditType, ResponseTypeDialog)).Methods(http.MethodPost)
	dialogRouter.HandleFunc(DialogPathCreateSubscription, p.extractUserMiddleWare(p.dialogCreateSubscription, ResponseTypeDialog)).Methods(http.MethodPost)
	dialogRouter.HandleFunc(DialogPathDeleteSubscription, p.extractUserMiddleWare(p.dialogDeleteSubscription, ResponseTypeDialog)).Methods(http.MethodPost)
	dialogRouter.HandleFunc(DialogPathUngrant, p.extractUserMiddleWare(p.dialogUngrant, ResponseTypeDialog)).Methods(http.MethodPost)
	dialogRouter.HandleFunc(dialogPathRecognitionSend, p.extractUserMiddleWare(p.dialogRecognitionSend, ResponseTypeDialog)).Methods(http.MethodPost)
	dialogRouter.HandleFunc(dialogPathRecognitionEdit, p.extractUserMiddleWare(p.dialogRecognitionEdit, ResponseTypeDialog)).Methods(http.MethodPost)
	dialogRouter.HandleFunc(dialogPathRecognitionBadges, p.extractUserMiddleWare(p.dialogRecognitionBadges, ResponseTypeJSON)).Methods(http.MethodPost)
	dialogRouter.HandleFunc(dialogPathRecognitionRecipients, p.extractUserMiddleWare(p.dialogRecognitionRecipients, ResponseTypeJSON)).Methods(http.MethodPost)

	p.router.PathPrefix("/").HandlerFunc(p.defaultHandler)
}

func (p *Plugin) defaultHandler(w http.ResponseWriter, r *http.Request) {
	p.mm.Log.Debug("Unexpected call", "url", r.URL)
	w.WriteHeader(http.StatusNotFound)
}

func dialogError(w http.ResponseWriter, tr i18n.Func, text string, errs map[string]string) {
	resp := &model.SubmitDialogResponse{
		Error:  tr("badges.server.dialog.common.error", text),
		Errors: errs,
	}
	b, _ := json.Marshal(resp)
	_, _ = w.Write(b)
}

func dialogOK(w http.ResponseWriter) {
	resp := &model.SubmitDialogResponse{}
	b, _ := json.Marshal(resp)
	_, _ = w.Write(b)
}

func dialogKeepOpen(w http.ResponseWriter) {
	resp := &model.SubmitDialogResponse{
		Error: "_",
	}
	b, _ := json.Marshal(resp)
	_, _ = w.Write(b)
}

// dialogStoreError reports an error from the store or the server. Known errors
// are translated; others are logged and reported as unknown.
func (p *Plugin) dialogStoreError(w http.ResponseWriter, tr i18n.Func, err error) {
	if text, ok := knownErrorText(tr, err); ok {
		dialogError(w, tr, text, nil)
		return
	}
	p.mm.Log.Error("dialog submission failed", "error", err.Error())
	dialogError(w, tr, tr("badges.server.error.unknown"), nil)
}

// dialogUserLookupError reports an allowlist username that cannot be found.
// The raw lookup error goes to the log only.
func (p *Plugin) dialogUserLookupError(w http.ResponseWriter, tr i18n.Func, field, username string, err error) {
	p.mm.Log.Warn("failed to get user by username", "username", username, "error", err.Error())
	dialogError(w, tr, tr("badges.server.dialog.common.cannot_find_user"), map[string]string{
		field: tr("badges.server.error.user_not_found", username),
	})
}

func (p *Plugin) dialogCreateBadge(w http.ResponseWriter, r *http.Request, userID string) {
	tr := p.userT(userID)
	var req *model.SubmitDialogRequest
	_ = json.NewDecoder(r.Body).Decode(&req)
	if req == nil {
		dialogError(w, tr, tr("badges.server.dialog.common.no_request"), nil)
		return
	}

	user, err := p.mm.User.Get(userID)
	if err != nil {
		dialogError(w, tr, tr("badges.server.dialog.create_badge.could_not_get_user"), nil)
		return
	}

	toCreate := &badgesmodel.Badge{}
	toCreate.CreatedBy = userID
	toCreate.ImageType = badgesmodel.ImageTypeEmoji
	name, errText, errors := getDialogSubmissionTextField(tr, req, DialogFieldBadgeName)
	if errors != nil {
		dialogError(w, tr, errText, errors)
		return
	}
	toCreate.Name = name

	description, errText, errors := getDialogSubmissionTextField(tr, req, DialogFieldBadgeDescription)
	if errors != nil {
		dialogError(w, tr, errText, errors)
		return
	}
	toCreate.Description = description

	image, errText, errors := getDialogSubmissionTextField(tr, req, DialogFieldBadgeImage)
	if errors != nil {
		dialogError(w, tr, errText, errors)
		return
	}

	if length := len(image); length > 1 && image[0] == ':' && image[length-1] == ':' {
		image = image[1 : len(image)-1]
	}
	if image == "" {
		dialogError(w, tr, tr("badges.server.dialog.common.invalid_field"), map[string]string{"image": tr("badges.server.dialog.common.empty_emoji")})
		return
	}
	toCreate.Image = image

	badgeTypeStr, errText, errors := getDialogSubmissionTextField(tr, req, DialogFieldBadgeType)
	if errors != nil {
		dialogError(w, tr, errText, errors)
		return
	}

	toCreate.Type = badgesmodel.BadgeType(badgeTypeStr)
	toCreate.Multiple = getDialogSubmissionBoolField(req, DialogFieldBadgeMultiple)

	t, err := p.store.GetType(badgesmodel.BadgeType(badgeTypeStr))
	if err != nil {
		dialogError(w, tr, tr("badges.server.dialog.create_badge.type_not_exist"), nil)
		return
	}

	if !canCreateBadge(user, p.badgeAdminUserID, t) {
		dialogError(w, tr, tr("badges.server.dialog.create_badge.no_permission"), nil)
		return
	}

	_, err = p.store.AddBadge(toCreate)
	if err != nil {
		p.dialogStoreError(w, tr, err)
		return
	}

	p.mm.Post.SendEphemeralPost(userID, &model.Post{
		UserId:    p.BotUserID,
		ChannelId: req.ChannelId,
		Message:   tr("badges.server.dialog.create_badge.done", toCreate.Name),
	})

	dialogOK(w)
}

func (p *Plugin) dialogCreateType(w http.ResponseWriter, r *http.Request, userID string) {
	tr := p.userT(userID)
	var req *model.SubmitDialogRequest
	_ = json.NewDecoder(r.Body).Decode(&req)
	if req == nil {
		dialogError(w, tr, tr("badges.server.dialog.common.no_request"), nil)
		return
	}

	u, err := p.mm.User.Get(userID)
	if err != nil {
		dialogError(w, tr, tr("badges.server.dialog.common.cannot_get_user"), nil)
		return
	}

	if !canCreateType(u, p.badgeAdminUserID, false) {
		dialogError(w, tr, tr("badges.server.dialog.create_type.no_permission"), nil)
		return
	}

	toCreate := &badgesmodel.BadgeTypeDefinition{}
	toCreate.CreatedBy = userID
	toCreate.CanCreate.Everyone = getDialogSubmissionBoolField(req, DialogFieldTypeEveryoneCanCreate)
	toCreate.CanGrant.Everyone = getDialogSubmissionBoolField(req, DialogFieldTypeEveryoneCanGrant)
	name, errText, errors := getDialogSubmissionTextField(tr, req, DialogFieldTypeName)
	if errors != nil {
		dialogError(w, tr, errText, errors)
		return
	}
	toCreate.Name = name

	createAllowList, _ := req.Submission[DialogFieldTypeAllowlistCanCreate].(string)
	grantAllowList, _ := req.Submission[DialogFieldTypeAllowlistCanGrant].(string)

	if createAllowList != "" {
		toCreate.CanCreate.AllowList = map[string]bool{}
		usernames := strings.Split(createAllowList, ",")
		for _, username := range usernames {
			username = strings.TrimSpace(username)
			if username == "" {
				continue
			}
			u, err := p.mm.User.GetByUsername(username)
			if err != nil {
				p.dialogUserLookupError(w, tr, DialogFieldTypeAllowlistCanCreate, username, err)
				return
			}
			toCreate.CanCreate.AllowList[u.Id] = true
		}
	}

	if grantAllowList != "" {
		toCreate.CanGrant.AllowList = map[string]bool{}
		usernames := strings.Split(grantAllowList, ",")
		for _, username := range usernames {
			username = strings.TrimSpace(username)
			if username == "" {
				continue
			}
			u, err := p.mm.User.GetByUsername(username)
			if err != nil {
				p.dialogUserLookupError(w, tr, DialogFieldTypeAllowlistCanGrant, username, err)
				return
			}
			toCreate.CanGrant.AllowList[u.Id] = true
		}
	}

	_, err = p.store.AddType(toCreate)
	if err != nil {
		p.dialogStoreError(w, tr, err)
		return
	}

	p.mm.Post.SendEphemeralPost(userID, &model.Post{
		UserId:    p.BotUserID,
		ChannelId: req.ChannelId,
		Message:   tr("badges.server.dialog.create_type.done", toCreate.Name),
	})

	dialogOK(w)
}

// This is not working on the current webapp architecture. A similar approach should be handled using Apps.
func (p *Plugin) dialogSelectType(w http.ResponseWriter, r *http.Request, userID string) {
	tr := p.userT(userID)
	var req *model.SubmitDialogRequest
	_ = json.NewDecoder(r.Body).Decode(&req)
	if req == nil {
		dialogError(w, tr, tr("badges.server.dialog.common.no_request"), nil)
		return
	}

	badgeTypeStr, errText, errors := getDialogSubmissionTextField(tr, req, DialogFieldBadgeType)
	if errors != nil {
		dialogError(w, tr, errText, errors)
		return
	}

	t, err := p.store.GetType(badgesmodel.BadgeType(badgeTypeStr))
	if err != nil {
		dialogError(w, tr, tr("badges.server.dialog.select_type.cannot_get"), map[string]string{DialogFieldBadgeType: tr("badges.server.dialog.select_type.cannot_get_field")})
		return
	}

	u, err := p.mm.User.Get(userID)
	if err != nil {
		dialogError(w, tr, tr("badges.server.dialog.common.cannot_find_user"), nil)
		return
	}

	if !canEditType(u, p.badgeAdminUserID, t) {
		dialogError(w, tr, tr("badges.server.dialog.select_type.cannot_edit"), nil)
		return
	}

	_, _ = p.mm.SlashCommand.Execute(&model.CommandArgs{
		UserId:    userID,
		ChannelId: req.ChannelId,
		TeamId:    req.TeamId,
		Command:   "/badges edit type --type " + badgeTypeStr,
	})

	dialogKeepOpen(w)
}

func (p *Plugin) dialogEditType(w http.ResponseWriter, r *http.Request, userID string) {
	tr := p.userT(userID)
	var req *model.SubmitDialogRequest
	_ = json.NewDecoder(r.Body).Decode(&req)
	if req == nil {
		dialogError(w, tr, tr("badges.server.dialog.common.no_request"), nil)
		return
	}

	u, err := p.mm.User.Get(userID)
	if err != nil {
		dialogError(w, tr, tr("badges.server.dialog.common.cannot_find_user"), nil)
		return
	}

	originalTypeID := req.State

	originalType, err := p.store.GetType(badgesmodel.BadgeType(originalTypeID))
	if err != nil {
		dialogError(w, tr, tr("badges.server.dialog.edit_type.could_not_get"), nil)
		return
	}

	if !canEditType(u, p.badgeAdminUserID, originalType) {
		dialogError(w, tr, tr("badges.server.dialog.edit_type.no_permission"), nil)
		return
	}

	if getDialogSubmissionBoolField(req, DialogFieldTypeDelete) {
		err = p.store.DeleteType(badgesmodel.BadgeType(originalTypeID))
		if err != nil {
			p.dialogStoreError(w, tr, err)
		}
		return
	}
	originalType.CanCreate.Everyone = getDialogSubmissionBoolField(req, DialogFieldTypeEveryoneCanCreate)
	originalType.CanGrant.Everyone = getDialogSubmissionBoolField(req, DialogFieldTypeEveryoneCanGrant)
	name, errText, errors := getDialogSubmissionTextField(tr, req, DialogFieldTypeName)
	if errors != nil {
		dialogError(w, tr, errText, errors)
		return
	}
	originalType.Name = name

	createAllowList, _ := req.Submission[DialogFieldTypeAllowlistCanCreate].(string)
	grantAllowList, _ := req.Submission[DialogFieldTypeAllowlistCanGrant].(string)

	originalType.CanCreate.AllowList = map[string]bool{}
	usernames := strings.Split(createAllowList, ",")
	for _, username := range usernames {
		username = strings.TrimSpace(username)
		if username == "" {
			continue
		}
		var allowedUser *model.User
		allowedUser, err = p.mm.User.GetByUsername(username)
		if err != nil {
			p.dialogUserLookupError(w, tr, DialogFieldTypeAllowlistCanCreate, username, err)
			return
		}
		originalType.CanCreate.AllowList[allowedUser.Id] = true
	}

	originalType.CanGrant.AllowList = map[string]bool{}
	usernames = strings.Split(grantAllowList, ",")
	for _, username := range usernames {
		username = strings.TrimSpace(username)
		if username == "" {
			continue
		}
		var allowedUser *model.User
		allowedUser, err = p.mm.User.GetByUsername(username)
		if err != nil {
			p.dialogUserLookupError(w, tr, DialogFieldTypeAllowlistCanGrant, username, err)
			return
		}
		originalType.CanGrant.AllowList[allowedUser.Id] = true
	}

	err = p.store.UpdateType(originalType)
	if err != nil {
		p.dialogStoreError(w, tr, err)
		return
	}

	p.mm.Post.SendEphemeralPost(userID, &model.Post{
		UserId:    p.BotUserID,
		ChannelId: req.ChannelId,
		Message:   tr("badges.server.dialog.edit_type.done", originalType.Name),
	})

	dialogOK(w)
}

// This is not working on the current webapp architecture. A similar approach should be handled using Apps.
func (p *Plugin) dialogSelectBadge(w http.ResponseWriter, r *http.Request, userID string) {
	tr := p.userT(userID)
	var req *model.SubmitDialogRequest
	_ = json.NewDecoder(r.Body).Decode(&req)
	if req == nil {
		dialogError(w, tr, tr("badges.server.dialog.common.no_request"), nil)
		return
	}

	badgeIDStr, errText, errors := getDialogSubmissionTextField(tr, req, DialogFieldBadge)
	if errors != nil {
		dialogError(w, tr, errText, errors)
		return
	}

	b, err := p.store.GetBadge(badgesmodel.BadgeID(badgeIDStr))
	if err != nil {
		dialogError(w, tr, tr("badges.server.dialog.select_badge.cannot_get"), map[string]string{DialogFieldBadge: tr("badges.server.dialog.select_badge.cannot_get_field")})
		return
	}

	u, err := p.mm.User.Get(userID)
	if err != nil {
		dialogError(w, tr, tr("badges.server.dialog.common.cannot_find_user"), nil)
		return
	}

	if !canEditBadge(u, p.badgeAdminUserID, b) {
		dialogError(w, tr, tr("badges.server.dialog.select_badge.cannot_edit"), nil)
		return
	}

	_, _ = p.mm.SlashCommand.Execute(&model.CommandArgs{
		UserId:    userID,
		ChannelId: req.ChannelId,
		TeamId:    req.TeamId,
		Command:   "/badges edit badge --id " + badgeIDStr,
	})

	dialogKeepOpen(w)
}

func (p *Plugin) dialogEditBadge(w http.ResponseWriter, r *http.Request, userID string) {
	tr := p.userT(userID)
	var req *model.SubmitDialogRequest
	_ = json.NewDecoder(r.Body).Decode(&req)
	if req == nil {
		dialogError(w, tr, tr("badges.server.dialog.common.no_request"), nil)
		return
	}

	u, err := p.mm.User.Get(userID)
	if err != nil {
		dialogError(w, tr, tr("badges.server.dialog.common.cannot_find_user"), nil)
		return
	}

	originalBadgeID := req.State

	originalBadge, err := p.store.GetBadge(badgesmodel.BadgeID(originalBadgeID))
	if err != nil {
		dialogError(w, tr, tr("badges.server.dialog.edit_badge.could_not_get"), nil)
		return
	}

	if !canEditBadge(u, p.badgeAdminUserID, originalBadge) {
		dialogError(w, tr, tr("badges.server.dialog.edit_badge.no_permission"), nil)
		return
	}

	if getDialogSubmissionBoolField(req, DialogFieldBadgeDelete) {
		err = p.store.DeleteBadge(badgesmodel.BadgeID(originalBadgeID))
		if err != nil {
			p.dialogStoreError(w, tr, err)
			return
		}
		return
	}
	name, errText, errors := getDialogSubmissionTextField(tr, req, DialogFieldBadgeName)
	if errors != nil {
		dialogError(w, tr, errText, errors)
		return
	}
	originalBadge.Name = name

	description, errText, errors := getDialogSubmissionTextField(tr, req, DialogFieldBadgeDescription)
	if errors != nil {
		dialogError(w, tr, errText, errors)
		return
	}
	originalBadge.Description = description

	image, errText, errors := getDialogSubmissionTextField(tr, req, DialogFieldBadgeImage)
	if errors != nil {
		dialogError(w, tr, errText, errors)
		return
	}

	if length := len(image); length > 1 && image[0] == ':' && image[length-1] == ':' {
		image = image[1 : len(image)-1]
	}
	if image == "" {
		dialogError(w, tr, tr("badges.server.dialog.common.invalid_field"), map[string]string{"image": tr("badges.server.dialog.common.empty_emoji")})
		return
	}
	originalBadge.Image = image

	badgeTypeStr, errText, errors := getDialogSubmissionTextField(tr, req, DialogFieldBadgeType)
	if errors != nil {
		dialogError(w, tr, errText, errors)
		return
	}

	originalBadge.Type = badgesmodel.BadgeType(badgeTypeStr)

	originalBadge.Multiple = getDialogSubmissionBoolField(req, DialogFieldBadgeMultiple)

	err = p.store.UpdateBadge(originalBadge)
	if err != nil {
		p.dialogStoreError(w, tr, err)
		return
	}

	p.mm.Post.SendEphemeralPost(userID, &model.Post{
		UserId:    p.BotUserID,
		ChannelId: req.ChannelId,
		Message:   tr("badges.server.dialog.edit_badge.done", originalBadge.Name),
	})

	dialogOK(w)
}

func (p *Plugin) dialogGrant(w http.ResponseWriter, r *http.Request, userID string) {
	tr := p.userT(userID)
	var req *model.SubmitDialogRequest
	_ = json.NewDecoder(r.Body).Decode(&req)
	if req == nil {
		dialogError(w, tr, tr("badges.server.dialog.common.no_request"), nil)
		return
	}

	badgeIDStr, errText, errors := getDialogSubmissionTextField(tr, req, DialogFieldBadge)
	if errors != nil {
		dialogError(w, tr, errText, errors)
		return
	}

	notifyHere := getDialogSubmissionBoolField(req, DialogFieldNotifyHere)

	badge, err := p.store.GetBadge(badgesmodel.BadgeID(badgeIDStr))
	if err != nil {
		dialogError(w, tr, tr("badges.server.error.badge_not_found"), nil)
		return
	}

	granter, err := p.mm.User.Get(userID)
	if err != nil {
		p.dialogStoreError(w, tr, err)
		return
	}

	badgeType, err := p.store.GetType(badge.Type)
	if err != nil {
		p.dialogStoreError(w, tr, err)
		return
	}

	if !canGrantBadge(granter, p.badgeAdminUserID, badge, badgeType) {
		dialogError(w, tr, tr("badges.server.dialog.grant.no_permission"), nil)
		return
	}

	grantToID := req.State
	if grantToID == "" {
		grantToID, errText, errors = getDialogSubmissionTextField(tr, req, DialogFieldUser)
		if errors != nil {
			dialogError(w, tr, errText, errors)
			return
		}
	}

	grantToUser, err := p.mm.User.Get(grantToID)
	if err != nil {
		dialogError(w, tr, tr("badges.server.dialog.grant.user_not_found"), nil)
		return
	}

	reason, _ := req.Submission[DialogFieldGrantReason].(string)

	shouldNotify, err := p.store.GrantBadge(badgesmodel.BadgeID(badgeIDStr), grantToID, userID, reason)
	if err != nil {
		p.dialogStoreError(w, tr, err)
		return
	}

	if shouldNotify {
		p.notifyGrant(badgesmodel.BadgeID(badgeIDStr), userID, grantToUser, notifyHere, req.ChannelId, reason)
	}

	p.mm.Post.SendEphemeralPost(userID, &model.Post{
		UserId:    p.BotUserID,
		ChannelId: req.ChannelId,
		Message:   tr("badges.server.dialog.grant.done", badge.Name, grantToUser.Username),
	})

	dialogOK(w)
}

type ungrantRequest struct {
	BadgeID   badgesmodel.BadgeID `json:"badge_id"`
	UserID    string              `json:"user_id"`
	GrantTime time.Time           `json:"grant_time"`
}

func (p *Plugin) ungrantBadge(w http.ResponseWriter, r *http.Request, actingUserID string) {
	var req ungrantRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		p.writeAPIError(w, &APIErrorResponse{
			ID:         "cannot unmarshal request",
			Message:    err.Error(),
			StatusCode: http.StatusBadRequest,
		})
		return
	}

	badge, err := p.store.GetBadge(req.BadgeID)
	if err != nil {
		p.writeAPIError(w, &APIErrorResponse{
			ID:         "badge not found",
			Message:    err.Error(),
			StatusCode: http.StatusNotFound,
		})
		return
	}

	if actingUserID == req.UserID {
		// Self-remove: verify the user actually owns this badge
		userBadges, err := p.store.GetUserBadges(actingUserID)
		if err != nil {
			p.writeAPIError(w, &APIErrorResponse{
				ID:         "cannot get user badges",
				Message:    err.Error(),
				StatusCode: http.StatusInternalServerError,
			})
			return
		}

		owned := false
		for _, ub := range userBadges {
			if ub.ID == req.BadgeID && ub.Time.Equal(req.GrantTime) {
				owned = true
				break
			}
		}

		if !owned {
			p.writeAPIError(w, &APIErrorResponse{
				ID:         "badge not owned",
				Message:    "you do not own this badge",
				StatusCode: http.StatusBadRequest,
			})
			return
		}
	} else {
		// Granter ungrant: check grant permissions
		actingUser, err := p.mm.User.Get(actingUserID)
		if err != nil {
			p.writeAPIError(w, &APIErrorResponse{
				ID:         "cannot get user",
				Message:    err.Error(),
				StatusCode: http.StatusInternalServerError,
			})
			return
		}

		badgeType, err := p.store.GetType(badge.Type)
		if err != nil {
			p.writeAPIError(w, &APIErrorResponse{
				ID:         "cannot get type",
				Message:    err.Error(),
				StatusCode: http.StatusInternalServerError,
			})
			return
		}

		if !canGrantBadge(actingUser, p.badgeAdminUserID, badge, badgeType) {
			p.writeAPIError(w, &APIErrorResponse{
				ID:         "no permission",
				Message:    "you have no permissions to remove this badge",
				StatusCode: http.StatusForbidden,
			})
			return
		}
	}

	err = p.store.UngrantBadge(req.BadgeID, req.UserID, req.GrantTime)
	if err != nil {
		p.writeAPIError(w, &APIErrorResponse{
			ID:         "cannot ungrant badge",
			Message:    err.Error(),
			StatusCode: http.StatusInternalServerError,
		})
		return
	}

	// Notify the user if someone else removed their badge
	if actingUserID != req.UserID {
		revokedUser, err := p.mm.User.Get(req.UserID)
		if err == nil {
			p.notifyUngrant(req.BadgeID, actingUserID, revokedUser)
		}
	}

	_, _ = w.Write([]byte(`{"success": true}`))
}

func (p *Plugin) dialogUngrant(w http.ResponseWriter, r *http.Request, userID string) {
	tr := p.userT(userID)
	var req *model.SubmitDialogRequest
	_ = json.NewDecoder(r.Body).Decode(&req)
	if req == nil {
		dialogError(w, tr, tr("badges.server.dialog.common.no_request"), nil)
		return
	}

	// State = "badgeID|targetUserID"
	parts := strings.SplitN(req.State, "|", 2)
	if len(parts) != 2 {
		dialogError(w, tr, tr("badges.server.dialog.ungrant.invalid_state"), nil)
		return
	}
	badgeIDStr, targetUserID := parts[0], parts[1]

	grantTimeStr, errText, fieldErrors := getDialogSubmissionTextField(tr, req, DialogFieldUngrantGrant)
	if fieldErrors != nil {
		dialogError(w, tr, errText, nil)
		return
	}

	grantTime, err := time.Parse(time.RFC3339Nano, grantTimeStr)
	if err != nil {
		p.dialogStoreError(w, tr, errors.Wrapf(err, "invalid grant time %q in ungrant dialog", grantTimeStr))
		return
	}

	actingUser, err := p.mm.User.Get(userID)
	if err != nil {
		dialogError(w, tr, tr("badges.server.dialog.common.cannot_get_user"), nil)
		return
	}

	badge, err := p.store.GetBadge(badgesmodel.BadgeID(badgeIDStr))
	if err != nil {
		dialogError(w, tr, tr("badges.server.error.badge_not_found"), nil)
		return
	}

	badgeType, err := p.store.GetType(badge.Type)
	if err != nil {
		dialogError(w, tr, tr("badges.server.dialog.ungrant.type_not_found"), nil)
		return
	}

	if !canGrantBadge(actingUser, p.badgeAdminUserID, badge, badgeType) {
		dialogError(w, tr, tr("badges.server.dialog.ungrant.no_permission"), nil)
		return
	}

	if err := p.store.UngrantBadge(badgesmodel.BadgeID(badgeIDStr), targetUserID, grantTime); err != nil {
		p.dialogStoreError(w, tr, err)
		return
	}

	targetUser, _ := p.mm.User.Get(targetUserID)
	if targetUser != nil && userID != targetUserID {
		p.notifyUngrant(badgesmodel.BadgeID(badgeIDStr), userID, targetUser)
	}

	dialogOK(w)
}

func (p *Plugin) dialogCreateSubscription(w http.ResponseWriter, r *http.Request, userID string) {
	tr := p.userT(userID)
	var req *model.SubmitDialogRequest
	_ = json.NewDecoder(r.Body).Decode(&req)
	if req == nil {
		dialogError(w, tr, tr("badges.server.dialog.common.no_request"), nil)
		return
	}

	u, err := p.mm.User.Get(userID)
	if err != nil {
		p.dialogStoreError(w, tr, err)
		return
	}

	if !canCreateSubscription(u, p.badgeAdminUserID, req.ChannelId) {
		dialogError(w, tr, tr("badges.server.dialog.create_subscription.no_permission"), nil)
		return
	}

	typeIDStr, errText, errors := getDialogSubmissionTextField(tr, req, DialogFieldBadgeType)
	if errors != nil {
		dialogError(w, tr, errText, errors)
		return
	}

	err = p.store.AddSubscription(badgesmodel.BadgeType(typeIDStr), req.ChannelId)
	if err != nil {
		p.dialogStoreError(w, tr, err)
	}

	p.mm.Post.SendEphemeralPost(userID, &model.Post{
		UserId:    p.BotUserID,
		ChannelId: req.ChannelId,
		Message:   tr("badges.server.dialog.create_subscription.done"),
	})

	dialogOK(w)
}

func (p *Plugin) dialogDeleteSubscription(w http.ResponseWriter, r *http.Request, userID string) {
	tr := p.userT(userID)
	var req *model.SubmitDialogRequest
	_ = json.NewDecoder(r.Body).Decode(&req)
	if req == nil {
		dialogError(w, tr, tr("badges.server.dialog.common.no_request"), nil)
		return
	}

	u, err := p.mm.User.Get(userID)
	if err != nil {
		p.dialogStoreError(w, tr, err)
		return
	}

	if !canCreateSubscription(u, p.badgeAdminUserID, req.ChannelId) {
		dialogError(w, tr, tr("badges.server.dialog.delete_subscription.no_permission"), nil)
		return
	}

	typeIDStr, errText, errors := getDialogSubmissionTextField(tr, req, DialogFieldBadgeType)
	if errors != nil {
		dialogError(w, tr, errText, errors)
		return
	}

	err = p.store.RemoveSubscriptions(badgesmodel.BadgeType(typeIDStr), req.ChannelId)
	if err != nil {
		p.dialogStoreError(w, tr, err)
	}

	p.mm.Post.SendEphemeralPost(userID, &model.Post{
		UserId:    p.BotUserID,
		ChannelId: req.ChannelId,
		Message:   tr("badges.server.dialog.delete_subscription.done"),
	})

	dialogOK(w)
}

func getDialogSubmissionTextField(tr i18n.Func, req *model.SubmitDialogRequest, fieldName string) (value string, errText string, errors map[string]string) {
	value, ok := req.Submission[fieldName].(string)
	value = strings.TrimSpace(value)
	if !ok || value == "" {
		return "", tr("badges.server.dialog.common.invalid_argument"), map[string]string{fieldName: tr("badges.server.dialog.common.field_empty")}
	}

	return value, "", nil
}

func getDialogSubmissionBoolField(req *model.SubmitDialogRequest, fieldName string) bool {
	value, _ := req.Submission[fieldName].(bool)
	return value
}

func (p *Plugin) grantBadge(w http.ResponseWriter, r *http.Request, pluginID string) {
	var req *badgesmodel.GrantBadgeRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		p.writeAPIError(w, &APIErrorResponse{
			ID:         "cannot unmarshal request",
			Message:    err.Error(),
			StatusCode: http.StatusInternalServerError,
		})
		return
	}
	p.mm.Log.Debug("Granting badge", "req", req)

	if req == nil {
		p.writeAPIError(w, &APIErrorResponse{
			ID:         "missing request",
			Message:    "Missing grant request on request body",
			StatusCode: http.StatusInternalServerError,
		})
		return
	}

	granter, err := p.mm.User.Get(req.BotID)
	if err != nil {
		p.writeAPIError(w, &APIErrorResponse{
			ID:         "cannot get user",
			Message:    err.Error(),
			StatusCode: http.StatusInternalServerError,
		})
		return
	}

	badge, err := p.store.GetBadge(req.BadgeID)
	if err != nil {
		p.writeAPIError(w, &APIErrorResponse{
			ID:         "cannot get badge",
			Message:    err.Error(),
			StatusCode: http.StatusInternalServerError,
		})
		return
	}

	badgeType, err := p.store.GetType(badge.Type)
	if err != nil {
		p.writeAPIError(w, &APIErrorResponse{
			ID:         "cannot get type",
			Message:    err.Error(),
			StatusCode: http.StatusInternalServerError,
		})
		return
	}

	if !canGrantBadge(granter, p.badgeAdminUserID, badge, badgeType) {
		p.writeAPIError(w, &APIErrorResponse{
			ID:         "cannot grant badge",
			Message:    "you have no permissions to grant this badge",
			StatusCode: http.StatusUnauthorized,
		})
		return
	}

	shouldNotify, err := p.store.GrantBadge(req.BadgeID, req.UserID, req.BotID, req.Reason)
	if err != nil {
		p.writeAPIError(w, &APIErrorResponse{
			ID:         "cannot grant badge",
			Message:    err.Error(),
			StatusCode: http.StatusInternalServerError,
		})
		return
	}
	if shouldNotify {
		u, err := p.mm.User.Get(req.UserID)
		if err == nil {
			p.notifyGrant(req.BadgeID, req.BotID, u, false, "", req.Reason)
		}
	}

	_, _ = w.Write([]byte(`{"success": true}`))
}

func (p *Plugin) ensureBadges(w http.ResponseWriter, r *http.Request, pluginID string) {
	var req *badgesmodel.EnsureBadgesRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		p.writeAPIError(w, &APIErrorResponse{
			ID:         "cannot unmarshal request",
			Message:    err.Error(),
			StatusCode: http.StatusInternalServerError,
		})
		return
	}
	if req == nil {
		p.writeAPIError(w, &APIErrorResponse{
			ID:         "missing request",
			Message:    "Missing ensure request on request body",
			StatusCode: http.StatusInternalServerError,
		})
		return
	}

	badges, err := p.store.EnsureBadges(req.Badges, pluginID, req.BotID)
	if err != nil {
		p.writeAPIError(w, &APIErrorResponse{
			ID:         "cannot ensure",
			Message:    err.Error(),
			StatusCode: http.StatusInternalServerError,
		})
		return
	}

	b, err := json.Marshal(badges)
	if err != nil {
		p.writeAPIError(w, &APIErrorResponse{
			ID:         "cannot marshal",
			Message:    err.Error(),
			StatusCode: http.StatusInternalServerError,
		})
		return
	}

	_, _ = w.Write(b)
}

func (p *Plugin) getBadgeSuggestions(w http.ResponseWriter, r *http.Request, actingUserID string) {
	out := []model.AutocompleteListItem{}
	u, err := p.mm.User.Get(actingUserID)
	if err != nil {
		p.mm.Log.Debug("Error getting user", "error", err)
		b, _ := json.Marshal(out)
		_, _ = w.Write(b)
		return
	}

	bb, err := p.filterGrantBadges(u)
	if err != nil {
		p.mm.Log.Debug("Error getting suggestions", "error", err)
		b, _ := json.Marshal(out)
		_, _ = w.Write(b)
		return
	}

	for _, b := range bb {
		s := model.AutocompleteListItem{
			Item:     string(b.ID),
			Hint:     b.Name,
			HelpText: b.Description,
		}

		out = append(out, s)
	}
	b, _ := json.Marshal(out)
	_, _ = w.Write(b)
}

func (p *Plugin) getEditBadgeSuggestions(w http.ResponseWriter, r *http.Request, actingUserID string) {
	out := []model.AutocompleteListItem{}
	u, err := p.mm.User.Get(actingUserID)
	if err != nil {
		p.mm.Log.Debug("Error getting user", "error", err)
		b, _ := json.Marshal(out)
		_, _ = w.Write(b)
		return
	}

	bb, err := p.filterEditBadges(u)
	if err != nil {
		p.mm.Log.Debug("Error getting suggestions", "error", err)
		b, _ := json.Marshal(out)
		_, _ = w.Write(b)
		return
	}

	for _, b := range bb {
		s := model.AutocompleteListItem{
			Item:     string(b.ID),
			Hint:     b.Name,
			HelpText: b.Description,
		}

		out = append(out, s)
	}
	b, _ := json.Marshal(out)
	_, _ = w.Write(b)
}

func (p *Plugin) getBadgeTypeSuggestions(w http.ResponseWriter, r *http.Request, actingUserID string) {
	out := []model.AutocompleteListItem{}
	u, err := p.mm.User.Get(actingUserID)
	if err != nil {
		p.mm.Log.Debug("Error getting user", "error", err)
		b, _ := json.Marshal(out)
		_, _ = w.Write(b)
		return
	}

	types, err := p.filterCreateBadgeTypes(u)
	if err != nil {
		p.mm.Log.Debug("Error getting suggestions", "error", err)
		b, _ := json.Marshal(out)
		_, _ = w.Write(b)
		return
	}

	for _, t := range types {
		s := model.AutocompleteListItem{
			Item: string(t.ID),
			Hint: t.Name,
		}

		out = append(out, s)
	}
	b, _ := json.Marshal(out)
	_, _ = w.Write(b)
}

func (p *Plugin) getEditBadgeTypeSuggestions(w http.ResponseWriter, r *http.Request, actingUserID string) {
	out := []model.AutocompleteListItem{}
	u, err := p.mm.User.Get(actingUserID)
	if err != nil {
		p.mm.Log.Debug("Error getting user", "error", err)
		b, _ := json.Marshal(out)
		_, _ = w.Write(b)
		return
	}

	types, err := p.filterEditTypes(u)
	if err != nil {
		p.mm.Log.Debug("Error getting suggestions", "error", err)
		b, _ := json.Marshal(out)
		_, _ = w.Write(b)
		return
	}

	for _, t := range types {
		s := model.AutocompleteListItem{
			Item: string(t.ID),
			Hint: t.Name,
		}

		out = append(out, s)
	}
	b, _ := json.Marshal(out)
	_, _ = w.Write(b)
}

func (p *Plugin) getUserBadges(w http.ResponseWriter, r *http.Request, actingUserID string) {
	userID, ok := mux.Vars(r)["userID"]
	if !ok {
		userID = actingUserID
	}

	badges, err := p.store.GetUserBadges(userID)
	if err != nil {
		p.mm.Log.Debug("Error getting the badges for user", "error", err, "user", userID)
	}

	b, _ := json.Marshal(badges)
	_, _ = w.Write(b)
}

func (p *Plugin) getBadgeDetails(w http.ResponseWriter, r *http.Request, actingUserID string) {
	badgeIDString, ok := mux.Vars(r)["badgeID"]
	if !ok {
		errMessage := "Missing badge id"
		p.mm.Log.Debug(errMessage)
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(errMessage))
		return
	}

	badgeID := badgesmodel.BadgeID(badgeIDString)

	badge, err := p.store.GetBadgeDetails(badgeID)
	if err != nil {
		p.mm.Log.Debug("Cannot get badge details", "badgeID", badgeID, "error", err)
	}

	if badge != nil {
		actingUser, userErr := p.mm.User.Get(actingUserID)
		if userErr == nil {
			badgeType, typeErr := p.store.GetType(badge.Type)
			if typeErr == nil {
				badge.CanUngrant = canGrantBadge(actingUser, p.badgeAdminUserID, &badge.Badge, badgeType)
			}
		}
	}

	b, _ := json.Marshal(badge)
	_, _ = w.Write(b)
}

func (p *Plugin) getAllBadges(w http.ResponseWriter, r *http.Request, actingUserID string) {
	badge, err := p.store.GetAllBadges()
	if err != nil {
		p.mm.Log.Debug("Cannot get all badges", "error", err)
	}

	b, _ := json.Marshal(badge)
	_, _ = w.Write(b)
}

func (p *Plugin) extractUserMiddleWare(handler HTTPHandlerFuncWithUser, responseType ResponseType) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID := r.Header.Get("Mattermost-User-ID")
		if userID == "" {
			switch responseType {
			case ResponseTypeJSON:
				p.writeAPIError(w, &APIErrorResponse{ID: "", Message: "Not authorized.", StatusCode: http.StatusUnauthorized})
			case ResponseTypePlain:
				http.Error(w, "Not authorized", http.StatusUnauthorized)
			case ResponseTypeDialog:
				tr := p.serverT()
				dialogError(w, tr, tr("badges.server.dialog.common.not_authorized"), nil)
			default:
				p.mm.Log.Error("Unknown ResponseType detected")
			}
			return
		}

		handler(w, r, userID)
	}
}

func (p *Plugin) withRecovery(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if x := recover(); x != nil {
				p.mm.Log.Error("Recovered from a panic",
					"url", r.URL.String(),
					"error", x,
					"stack", string(debug.Stack()))
			}
		}()

		next.ServeHTTP(w, r)
	})
}

func checkPluginRequest(next HTTPHandlerFuncWithUser) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// All other plugins are allowed
		pluginID := r.Header.Get("Mattermost-Plugin-ID")
		if pluginID == "" {
			http.Error(w, "Not authorized", http.StatusUnauthorized)
			return
		}

		next(w, r, pluginID)
	}
}

func (p *Plugin) writeAPIError(w http.ResponseWriter, apiErr *APIErrorResponse) {
	b, err := json.Marshal(apiErr)
	if err != nil {
		p.mm.Log.Warn("Failed to marshal API error", "error", err.Error())
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(apiErr.StatusCode)

	_, err = w.Write(b)
	if err != nil {
		p.mm.Log.Warn("Failed to write JSON response", "error", err.Error())
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
}

func (p *Plugin) getPluginURL() string {
	urlP := p.mm.Configuration.GetConfig().ServiceSettings.SiteURL
	url := "/"
	if urlP != nil {
		url = *urlP
	}
	if url[len(url)-1] == '/' {
		url = url[0 : len(url)-1]
	}
	return url + "/plugins/" + manifest.Id
}

func (p *Plugin) getDialogURL() string {
	return p.getPluginURL() + DialogPath
}

// handleGetBadgeCount exposes badge count for inter-plugin communication.
// GET /papi/v1/badge-count?user_id=xxx&start_ms=xxx&end_ms=xxx
func (p *Plugin) handleGetBadgeCount(w http.ResponseWriter, r *http.Request, _ string) {
	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		p.writeAPIError(w, &APIErrorResponse{ID: "bad_request", Message: "user_id is required", StatusCode: http.StatusBadRequest})
		return
	}
	startMs, err := strconv.ParseInt(r.URL.Query().Get("start_ms"), 10, 64)
	if err != nil {
		p.writeAPIError(w, &APIErrorResponse{ID: "bad_request", Message: "invalid start_ms", StatusCode: http.StatusBadRequest})
		return
	}
	endMs, err := strconv.ParseInt(r.URL.Query().Get("end_ms"), 10, 64)
	if err != nil {
		p.writeAPIError(w, &APIErrorResponse{ID: "bad_request", Message: "invalid end_ms", StatusCode: http.StatusBadRequest})
		return
	}

	count, err := p.sqlStore.GetBadgeCountByUser(userID, startMs, endMs)
	if err != nil {
		p.writeAPIError(w, &APIErrorResponse{ID: "store_error", Message: err.Error(), StatusCode: http.StatusInternalServerError})
		return
	}

	resp := map[string]interface{}{"count": count}
	b, _ := json.Marshal(resp)
	_, _ = w.Write(b)
}
