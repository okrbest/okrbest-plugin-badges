package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"sort"
	"strings"

	"github.com/mattermost/mattermost/server/public/model"

	"github.com/larkox/mattermost-plugin-badges/badgesmodel"
	"github.com/larkox/mattermost-plugin-badges/server/i18n"
	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// The recognition dialog (specs/008-recognition-send/contracts/command.md).
const (
	recognitionDialogCallbackID     = "rr_send"
	dialogPathRecognitionSend       = "/recognition/send"
	dialogPathRecognitionRecipients = "/recognition/recipients"
	dialogPathRecognitionBadges     = "/recognition/badges"

	dialogFieldVisibility  = "visibility"
	dialogFieldDestination = "destination"
	dialogFieldBadge       = "badge"
)

// recognitionDialogState travels through the client with the dialog, so it is checked again
// when the dialog is submitted.
type recognitionDialogState struct {
	TeamID       string `json:"team_id"`
	ChannelID    string `json:"channel_id"`
	SourcePostID string `json:"source_post_id,omitempty"`
}

// dialogPrefill holds what the dialog opens with.
type dialogPrefill struct {
	usernames    []string
	valueIDs     []string
	sourcePostID string
	// introduction is shown above the fields, such as a quote of the recognized message.
	introduction string
}

func recipientsLookupURL() string {
	return "/plugins/" + manifest.Id + DialogPath + dialogPathRecognitionRecipients
}

func valueOptionText(v *sqlstore.CompanyValue) string {
	if v.Emoji != "" {
		return ":" + v.Emoji + ": " + v.Name
	}
	return v.Name
}

// recognitionDialog builds the dialog in the sender's language. channelID is the channel the
// sender started from.
func (p *Plugin) recognitionDialog(sender *model.User, teamID, channelID string, prefill dialogPrefill) model.Dialog {
	tr := p.tForUser(sender)

	elements := []model.DialogElement{
		{
			DisplayName:   tr("badges.server.rr.dialog.recipients"),
			Name:          sendFieldRecipients,
			Type:          "select",
			DataSource:    "dynamic",
			DataSourceURL: recipientsLookupURL(),
			MultiSelect:   true,
			Placeholder:   tr("badges.server.rr.dialog.recipients_placeholder"),
			Default:       strings.Join(prefill.usernames, ","),
		},
		{
			DisplayName: tr("badges.server.rr.dialog.message"),
			Name:        sendFieldMessage,
			Type:        "textarea",
			Placeholder: tr("badges.server.rr.dialog.message_placeholder"),
			MinLength:   minMessageLength,
			MaxLength:   maxMessageLength,
		},
	}

	values, err := p.store.ListCompanyValues(teamID, false)
	if err != nil {
		p.mm.Log.Warn("Failed to list company values for the recognition dialog", "team_id", teamID, "error", err.Error())
		values = nil
	}
	if len(values) > 0 {
		options := make([]*model.PostActionOptions, 0, len(values))
		active := map[string]bool{}
		for _, v := range values {
			options = append(options, &model.PostActionOptions{Text: valueOptionText(v), Value: v.ID})
			active[v.ID] = true
		}
		defaults := []string{}
		for _, id := range prefill.valueIDs {
			if active[id] {
				defaults = append(defaults, id)
			}
		}
		elements = append(elements, model.DialogElement{
			DisplayName: tr("badges.server.rr.dialog.values"),
			Name:        sendFieldValues,
			Type:        "select",
			MultiSelect: true,
			Optional:    true,
			Options:     options,
			Default:     strings.Join(defaults, ","),
			HelpText:    tr("badges.server.rr.dialog.values_help", maxValues),
		})
	}

	if points := p.pointsDialogElement(tr, teamID, sender.Id); points != nil {
		elements = append(elements, *points)
	}

	elements = append(elements, model.DialogElement{
		DisplayName: tr("badges.server.rr.dialog.visibility"),
		Name:        dialogFieldVisibility,
		Type:        "radio",
		Default:     sqlstore.RecognitionPublic,
		Options: []*model.PostActionOptions{
			{Text: tr("badges.server.rr.dialog.visibility_public"), Value: sqlstore.RecognitionPublic},
			{Text: tr("badges.server.rr.dialog.visibility_private"), Value: sqlstore.RecognitionPrivate},
		},
		HelpText: tr("badges.server.rr.dialog.visibility_private_help"),
	})

	if len(p.grantableBadges(sender)) > 0 {
		elements = append(elements, model.DialogElement{
			DisplayName:   tr("badges.server.rr.dialog.badge"),
			Name:          dialogFieldBadge,
			Type:          "select",
			DataSource:    "dynamic",
			DataSourceURL: "/plugins/" + manifest.Id + DialogPath + dialogPathRecognitionBadges,
			Optional:      true,
			Placeholder:   tr("badges.server.rr.dialog.badge_placeholder"),
			HelpText:      tr("badges.server.rr.dialog.badge_help"),
		})
	}

	if p.canChooseDestination(teamID, sender.Id, channelID) {
		org := p.recognitionChannel(teamID)
		help := ""
		if here, appErr := p.API.GetChannel(channelID); appErr == nil && here.Type != model.ChannelTypeOpen {
			help = tr("badges.server.rr.dialog.destination_here_restricted")
		}
		elements = append(elements, model.DialogElement{
			DisplayName: tr("badges.server.rr.dialog.destination"),
			Name:        dialogFieldDestination,
			Type:        "radio",
			Optional:    true,
			Default:     destinationOrg,
			Options: []*model.PostActionOptions{
				{Text: tr("badges.server.rr.dialog.destination_org", org.DisplayName), Value: destinationOrg},
				{Text: tr("badges.server.rr.dialog.destination_here"), Value: destinationHere},
			},
			HelpText: help,
		})
	}

	state, _ := json.Marshal(recognitionDialogState{TeamID: teamID, ChannelID: channelID, SourcePostID: prefill.sourcePostID})
	return model.Dialog{
		CallbackId:       recognitionDialogCallbackID,
		Title:            tr("badges.server.rr.dialog.title"),
		IntroductionText: prefill.introduction,
		SubmitLabel:      tr("badges.server.rr.dialog.submit"),
		Elements:         elements,
		State:            string(state),
	}
}

// maxSourceQuote is how many characters of a recognized message the dialog quotes.
const maxSourceQuote = 80

// sourceQuote shortens a message to one line of at most maxSourceQuote characters.
func sourceQuote(message string) string {
	runes := []rune(strings.Join(strings.Fields(message), " "))
	if len(runes) <= maxSourceQuote {
		return string(runes)
	}
	return string(runes[:maxSourceQuote]) + "…"
}

// openRecognitionDialog opens the dialog for the sender of a command. channelID is the channel
// the recognition starts from: the command's channel, or the recognized message's channel.
func (p *Plugin) openRecognitionDialog(args *model.CommandArgs, sender *model.User, channelID string, prefill dialogPrefill) {
	err := p.mm.Frontend.OpenInteractiveDialog(model.OpenDialogRequest{
		TriggerId: args.TriggerId,
		URL:       p.getDialogURL() + dialogPathRecognitionSend,
		Dialog:    p.recognitionDialog(sender, args.TeamId, channelID, prefill),
	})
	if err != nil {
		p.mm.Log.Error("Failed to open the recognition dialog", "user_id", sender.Id, "error", err.Error())
		p.postCommandResponse(args, p.tForUser(sender)("badges.server.error.unknown"))
	}
}

// submissionList reads a multiselect field: a list from the web app, or comma-separated text.
func submissionList(submission map[string]any, field string) []string {
	out := []string{}
	switch v := submission[field].(type) {
	case []any:
		for _, item := range v {
			if s, ok := item.(string); ok && strings.TrimSpace(s) != "" {
				out = append(out, strings.TrimSpace(s))
			}
		}
	case []string:
		for _, s := range v {
			if strings.TrimSpace(s) != "" {
				out = append(out, strings.TrimSpace(s))
			}
		}
	case string:
		for _, s := range strings.Split(v, ",") {
			if strings.TrimSpace(s) != "" {
				out = append(out, strings.TrimSpace(s))
			}
		}
	}
	return out
}

func submissionText(submission map[string]any, field string) string {
	s, _ := submission[field].(string)
	return s
}

// writeSendIssues answers a dialog submission that cannot be sent; the dialog stays open.
func writeSendIssues(w http.ResponseWriter, tr i18n.Func, issues []sendIssue) {
	fields, general := renderSendIssues(tr, issues)
	resp := model.SubmitDialogResponse{Error: strings.Join(general, " ")}
	if len(fields) > 0 {
		resp.Errors = fields
	}
	b, _ := json.Marshal(resp)
	_, _ = w.Write(b)
}

// dialogRecognitionSend handles the submitted dialog. Everything in it came through the client,
// so the sender, the team in the state and every field are checked again (FR-007).
func (p *Plugin) dialogRecognitionSend(w http.ResponseWriter, r *http.Request, userID string) {
	tr := p.userT(userID)
	var req model.SubmitDialogRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeSendIssues(w, tr, []sendIssue{{key: "badges.server.rr.send.post_failed"}})
		return
	}
	if req.Cancelled { //nolint:misspell // field name of the host model
		dialogOK(w)
		return
	}
	var state recognitionDialogState
	_ = json.Unmarshal([]byte(req.State), &state)

	sender, issue := p.checkSender(state.TeamID, userID)
	if issue != nil {
		writeSendIssues(w, tr, []sendIssue{*issue})
		return
	}

	// A recognized message decides the current channel; the state's channel is not trusted for it.
	hereChannelID := state.ChannelID
	var source *model.Post
	if state.SourcePostID != "" {
		source, issue = p.checkSourcePost(state.TeamID, sender.Id, state.SourcePostID)
		if issue != nil {
			writeSendIssues(w, tr, []sendIssue{*issue})
			return
		}
		hereChannelID = source.ChannelId
	}

	var issues []sendIssue
	recipients, more := p.checkRecipients(state.TeamID, sender.Id, submissionList(req.Submission, sendFieldRecipients))
	issues = append(issues, more...)
	message, msgIssue := checkMessage(submissionText(req.Submission, sendFieldMessage))
	if msgIssue != nil {
		issues = append(issues, *msgIssue)
	}
	values, more := p.checkValues(state.TeamID, submissionList(req.Submission, sendFieldValues))
	issues = append(issues, more...)
	private := submissionText(req.Submission, dialogFieldVisibility) == sqlstore.RecognitionPrivate
	badge, badgeIssue := p.checkRecognitionBadge(sender, strings.TrimSpace(submissionText(req.Submission, dialogFieldBadge)), private)
	if badgeIssue != nil {
		issues = append(issues, *badgeIssue)
	}
	points, pointsLimit, pointIssue := p.checkPoints(state.TeamID, submissionPoints(req.Submission), false)
	if pointIssue != nil {
		issues = append(issues, *pointIssue)
	}
	if len(issues) > 0 {
		writeSendIssues(w, tr, issues)
		return
	}

	issue = p.sendRecognition(sendRequest{
		teamID:        state.TeamID,
		sender:        sender,
		recipients:    recipients,
		message:       message,
		values:        values,
		private:       private,
		badge:         badge,
		hereChannelID: hereChannelID,
		destination:   submissionText(req.Submission, dialogFieldDestination),
		sourcePost:    source,
		points:        points,
		pointsLimit:   pointsLimit,
	})
	if issue != nil {
		writeSendIssues(w, tr, []sendIssue{*issue})
		return
	}
	dialogOK(w)
}

// maxLookupResults is the most recipients one search returns (research R2).
const maxLookupResults = 20

// lookupText labels a user in the recipient search. The username is always shown, so the label
// adds the nickname or full name when there is one.
func lookupText(u *model.User) string {
	name := u.GetDisplayName(model.ShowNicknameFullName)
	if name == "" || name == u.Username {
		return "@" + u.Username
	}
	return name + " (@" + u.Username + ")"
}

// dialogRecognitionRecipients answers the recipient search of the dialog. The team comes from
// the dialog state, which the client could change, so the requester's membership is checked.
func (p *Plugin) dialogRecognitionRecipients(w http.ResponseWriter, r *http.Request, userID string) {
	items := []model.DialogSelectOption{}
	defer func() {
		writeRecognitionJSON(w, http.StatusOK, model.LookupDialogResponse{Items: items})
	}()

	var req model.SubmitDialogRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return
	}
	var state recognitionDialogState
	if err := json.Unmarshal([]byte(req.State), &state); err != nil || state.TeamID == "" {
		return
	}
	requester, err := p.mm.User.Get(userID)
	if err != nil || requester.IsGuest() || !p.canTakePart(state.TeamID, requester) {
		return
	}

	query, _ := req.Submission["query"].(string)
	query = strings.TrimSpace(query)
	// Ask for more than we show: some results are filtered out below.
	limit := maxLookupResults * 2
	var users []*model.User
	var appErr *model.AppError
	if query == "" {
		users, appErr = p.API.GetUsersInTeam(state.TeamID, 0, limit)
	} else {
		users, appErr = p.API.SearchUsers(&model.UserSearch{Term: query, TeamId: state.TeamID, Limit: limit})
	}
	if appErr != nil {
		p.mm.Log.Warn("Failed to search recognition recipients", "team_id", state.TeamID, "error", appErr.Error())
		return
	}
	for _, u := range users {
		if len(items) == maxLookupResults {
			break
		}
		if u.Id == userID || u.IsBot || u.IsGuest() || u.DeleteAt != 0 {
			continue
		}
		items = append(items, model.DialogSelectOption{Text: lookupText(u), Value: u.Username})
	}
}

// grantableBadges lists the badges the user may give (the badge plugin's own grant rules).
func (p *Plugin) grantableBadges(user *model.User) []*badgesmodel.Badge {
	badges, err := p.filterGrantBadges(user)
	if err != nil {
		p.mm.Log.Warn("Failed to list the badges a user may give", "user_id", user.Id, "error", err.Error())
		return nil
	}
	return badges
}

// badgeOptionText labels a badge in the badge search: ":emoji: name" for emoji badges.
func badgeOptionText(b *badgesmodel.Badge) string {
	if b.ImageType == badgesmodel.ImageTypeEmoji && b.Image != "" {
		return ":" + b.Image + ": " + b.Name
	}
	return b.Name
}

// dialogRecognitionBadges answers the badge search of the dialog: badges the requester may
// give whose name contains the query, by name, at most maxLookupResults.
func (p *Plugin) dialogRecognitionBadges(w http.ResponseWriter, r *http.Request, userID string) {
	items := []model.DialogSelectOption{}
	defer func() {
		writeRecognitionJSON(w, http.StatusOK, model.LookupDialogResponse{Items: items})
	}()

	var req model.SubmitDialogRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return
	}
	var state recognitionDialogState
	if err := json.Unmarshal([]byte(req.State), &state); err != nil || state.TeamID == "" {
		return
	}
	requester, err := p.mm.User.Get(userID)
	if err != nil || requester.IsGuest() || !p.canTakePart(state.TeamID, requester) {
		return
	}

	query, _ := req.Submission["query"].(string)
	query = strings.ToLower(strings.TrimSpace(query))
	badges := []*badgesmodel.Badge{}
	for _, b := range p.grantableBadges(requester) {
		if strings.Contains(strings.ToLower(b.Name), query) {
			badges = append(badges, b)
		}
	}
	sort.SliceStable(badges, func(i, j int) bool {
		return strings.ToLower(badges[i].Name) < strings.ToLower(badges[j].Name)
	})
	for _, b := range badges {
		if len(items) == maxLookupResults {
			break
		}
		items = append(items, model.DialogSelectOption{Text: badgeOptionText(b), Value: string(b.ID)})
	}
}

// checkRecognitionBadge checks the badge chosen in the dialog, if any: it exists, the sender may
// give it, and the recognition is public (contracts/command.md).
func (p *Plugin) checkRecognitionBadge(sender *model.User, badgeID string, private bool) (*badgesmodel.Badge, *sendIssue) {
	if badgeID == "" {
		return nil, nil
	}
	if private {
		return nil, &sendIssue{field: dialogFieldBadge, key: "badges.server.rr.send.badge_private"}
	}
	badge, err := p.store.GetBadge(badgesmodel.BadgeID(badgeID))
	if errors.Is(err, sqlstore.ErrBadgeNotFound) {
		return nil, &sendIssue{field: dialogFieldBadge, key: "badges.server.rr.send.badge_not_found"}
	}
	if err != nil {
		p.mm.Log.Error("Failed to get the badge of a recognition", "badge_id", badgeID, "error", err.Error())
		return nil, &sendIssue{key: "badges.server.rr.send.post_failed"}
	}
	badgeType, err := p.store.GetType(badge.Type)
	if err != nil || !canGrantBadge(sender, p.badgeAdminUserID, badge, badgeType) {
		return nil, &sendIssue{field: dialogFieldBadge, key: "badges.server.rr.send.badge_not_allowed"}
	}
	return badge, nil
}
