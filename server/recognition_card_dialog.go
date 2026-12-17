package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/mattermost/mattermost/server/public/model"

	"github.com/larkox/mattermost-plugin-badges/badgesmodel"
	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// Editing a recognition within 15 minutes (specs/009-recognition-cards/contracts/command.md).
const (
	editFlag                  = "--edit"
	recognitionEditCallbackID = "rr_edit"
	dialogPathRecognitionEdit = "/recognition/edit"
)

// recognitionEditState travels with the edit dialog; everything is checked again on submit.
type recognitionEditState struct {
	RecognitionID string `json:"recognition_id"`
}

// checkEditable loads a recognition the user may edit or cancel now. A non-empty key is the
// reason they may not; err is an unexpected failure.
func (p *Plugin) checkEditable(id, userID string) (*sqlstore.Recognition, string, error) {
	r, _, err := p.loadVisibleRecognition(id, userID)
	if errors.Is(err, errRecognitionHidden) {
		return nil, "badges.server.rr.edit.not_found", nil
	}
	if err != nil {
		return nil, "", err
	}
	if r.SenderID != userID {
		return nil, "badges.server.rr.edit.not_sender", nil
	}
	if !withinEditWindow(r, model.GetMillis()) {
		return nil, "badges.server.rr.edit.window_closed", nil
	}
	return r, "", nil
}

// openEditDialog handles /kudos --edit <id>, which the card's Edit button runs.
func (p *Plugin) openEditDialog(args *model.CommandArgs, sender *model.User, rest []string) {
	tr := p.tForUser(sender)
	if len(rest) != 1 || !model.IsValidId(rest[0]) {
		p.postCommandResponse(args, tr("badges.server.rr.edit.usage"))
		return
	}
	r, key, err := p.checkEditable(rest[0], sender.Id)
	if err != nil {
		p.mm.Log.Error("Failed to load a recognition to edit", "recognition_id", rest[0], "error", err.Error())
		p.postCommandResponse(args, tr("badges.server.error.unknown"))
		return
	}
	if key != "" {
		p.postCommandResponse(args, tr(key))
		return
	}
	err = p.mm.Frontend.OpenInteractiveDialog(model.OpenDialogRequest{
		TriggerId: args.TriggerId,
		URL:       p.getDialogURL() + dialogPathRecognitionEdit,
		Dialog:    p.editDialog(sender, r),
	})
	if err != nil {
		p.mm.Log.Error("Failed to open the edit dialog", "recognition_id", r.ID, "error", err.Error())
		p.postCommandResponse(args, tr("badges.server.error.unknown"))
	}
}

// userLocation is the user's time zone, or UTC when it is unknown.
func userLocation(u *model.User) *time.Location {
	if loc, err := time.LoadLocation(u.GetPreferredTimezone()); err == nil && u.GetPreferredTimezone() != "" {
		return loc
	}
	return time.UTC
}

// editValueChoices lists the values an edit may choose: the team's active values, then values
// attached to the recognition that were switched off since.
func (p *Plugin) editValueChoices(r *sqlstore.Recognition) []*sqlstore.CompanyValue {
	all, err := p.store.ListCompanyValues(r.TeamID, true)
	if err != nil {
		p.mm.Log.Warn("Failed to list company values for the edit dialog", "team_id", r.TeamID, "error", err.Error())
		return nil
	}
	attached := map[string]bool{}
	for _, id := range r.ValueIDs {
		attached[id] = true
	}
	choices := []*sqlstore.CompanyValue{}
	for _, v := range all {
		if v.Active {
			choices = append(choices, v)
		}
	}
	for _, v := range all {
		if !v.Active && attached[v.ID] {
			choices = append(choices, v)
		}
	}
	return choices
}

// editDialog lets the sender change the message and values, in the sender's language.
func (p *Plugin) editDialog(sender *model.User, r *sqlstore.Recognition) model.Dialog {
	tr := p.tForUser(sender)
	deadline := time.UnixMilli(r.CreatedAt + recognitionEditWindow).In(userLocation(sender)).Format("15:04")
	elements := []model.DialogElement{{
		DisplayName: tr("badges.server.rr.dialog.message"),
		Name:        sendFieldMessage,
		Type:        "textarea",
		Placeholder: tr("badges.server.rr.dialog.message_placeholder"),
		MinLength:   minMessageLength,
		MaxLength:   maxMessageLength,
		Default:     r.Message,
	}}
	if choices := p.editValueChoices(r); len(choices) > 0 {
		options := make([]*model.PostActionOptions, 0, len(choices))
		for _, v := range choices {
			options = append(options, &model.PostActionOptions{Text: valueOptionText(v), Value: v.ID})
		}
		elements = append(elements, model.DialogElement{
			DisplayName: tr("badges.server.rr.dialog.values"),
			Name:        sendFieldValues,
			Type:        "select",
			MultiSelect: true,
			Optional:    true,
			Options:     options,
			Default:     strings.Join(r.ValueIDs, ","),
			HelpText:    tr("badges.server.rr.dialog.values_help", maxValues),
		})
	}
	state, _ := json.Marshal(recognitionEditState{RecognitionID: r.ID})
	return model.Dialog{
		CallbackId:       recognitionEditCallbackID,
		Title:            tr("badges.server.rr.edit.title"),
		IntroductionText: tr("badges.server.rr.edit.introduction", deadline),
		SubmitLabel:      tr("badges.server.rr.edit.submit"),
		Elements:         elements,
		State:            string(state),
	}
}

// checkEditValues checks the values of an edit: at most three, each either already attached
// (even if switched off since) or an active value of the team.
func (p *Plugin) checkEditValues(r *sqlstore.Recognition, valueIDs []string) ([]string, []sendIssue) {
	ids := []string{}
	seen := map[string]bool{}
	for _, id := range valueIDs {
		if id = strings.TrimSpace(id); id != "" && !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	if len(ids) > maxValues {
		return nil, []sendIssue{{field: sendFieldValues, key: "badges.server.rr.send.values_too_many", args: []any{maxValues}}}
	}
	usable := map[string]bool{}
	for _, v := range p.editValueChoices(r) {
		usable[v.ID] = true
	}
	refused := []string{}
	for _, id := range ids {
		if usable[id] {
			continue
		}
		name := "?"
		if v, err := p.store.GetCompanyValue(id); err == nil && v.TeamID == r.TeamID {
			name = v.Name
		}
		refused = append(refused, name)
	}
	if len(refused) > 0 {
		return nil, []sendIssue{{field: sendFieldValues, key: "badges.server.rr.send.value_not_usable", args: []any{strings.Join(refused, ", ")}}}
	}
	return ids, nil
}

// dialogRecognitionEdit saves an edit. Everything is checked again under the recognition's
// lock; the card post's text is rebuilt and open cards are told (contracts/command.md).
func (p *Plugin) dialogRecognitionEdit(w http.ResponseWriter, req *http.Request, userID string) {
	tr := p.userT(userID)
	var submit model.SubmitDialogRequest
	if err := json.NewDecoder(req.Body).Decode(&submit); err != nil {
		writeSendIssues(w, tr, []sendIssue{{key: "badges.server.error.unknown"}})
		return
	}
	if submit.Cancelled { //nolint:misspell // field name of the host model
		dialogOK(w)
		return
	}
	var state recognitionEditState
	_ = json.Unmarshal([]byte(submit.State), &state)
	if !model.IsValidId(state.RecognitionID) {
		writeSendIssues(w, tr, []sendIssue{{key: "badges.server.rr.edit.not_found"}})
		return
	}

	unlock, err := p.lockRecognition(state.RecognitionID)
	if err != nil {
		p.mm.Log.Error("Failed to lock a recognition to edit", "recognition_id", state.RecognitionID, "error", err.Error())
		writeSendIssues(w, tr, []sendIssue{{key: "badges.server.error.unknown"}})
		return
	}
	defer unlock()

	r, key, err := p.checkEditable(state.RecognitionID, userID)
	if err != nil {
		p.mm.Log.Error("Failed to load a recognition to edit", "recognition_id", state.RecognitionID, "error", err.Error())
		writeSendIssues(w, tr, []sendIssue{{key: "badges.server.error.unknown"}})
		return
	}
	if key != "" {
		writeSendIssues(w, tr, []sendIssue{{key: key}})
		return
	}

	var issues []sendIssue
	message, msgIssue := checkMessage(submissionText(submit.Submission, sendFieldMessage))
	if msgIssue != nil {
		issues = append(issues, *msgIssue)
	}
	valueIDs, more := p.checkEditValues(r, submissionList(submit.Submission, sendFieldValues))
	issues = append(issues, more...)
	if len(issues) > 0 {
		writeSendIssues(w, tr, issues)
		return
	}

	err = p.store.UpdateRecognitionContent(r.ID, message, valueIDs)
	var notUsable *sqlstore.ValueNotUsableError
	switch {
	case errors.As(err, &notUsable):
		writeSendIssues(w, tr, []sendIssue{{field: sendFieldValues, key: "badges.server.rr.send.value_not_usable", args: []any{"?"}}})
		return
	case errors.Is(err, sqlstore.ErrRecognitionNotFound):
		writeSendIssues(w, tr, []sendIssue{{key: "badges.server.rr.edit.not_found"}})
		return
	case err != nil:
		p.mm.Log.Error("Failed to save an edited recognition", "recognition_id", r.ID, "error", err.Error())
		writeSendIssues(w, tr, []sendIssue{{key: "badges.server.error.unknown"}})
		return
	}
	if saved, err := p.store.GetRecognition(r.ID); err == nil {
		r = saved
	}
	p.refreshRecognitionPosts(r)
	p.publishRecognitionChanged(r)
	dialogOK(w)
}

// refreshRecognitionPosts rebuilds the text of the posts that show an edited recognition, which
// mobile apps and notifications show (contracts/messages.md): the card post of a public
// recognition, or each thank-you card and the sender's copy, in its reader's language.
// Notices and thread replies keep their text.
func (p *Plugin) refreshRecognitionPosts(r *sqlstore.Recognition) {
	if r.Visibility == sqlstore.RecognitionPublic {
		if id := derefString(r.PostID); id != "" && !p.editPostMessage(id, p.cardPostMessage(r)) {
			p.mm.Log.Error("Failed to update the card post of an edited recognition", "recognition_id", r.ID, "post_id", id)
		}
		return
	}
	posts, err := p.store.ListRecognitionPosts(r.ID)
	if err != nil {
		p.mm.Log.Error("Failed to list the posts of an edited recognition", "recognition_id", r.ID, "error", err.Error())
		return
	}
	values, sourceLink := p.recognitionValues(r), p.sourceLink(r)
	// Points stored on the recognition were given while points were on, so the thank-you messages
	// keep them whatever the team's setting is now (FR-018).
	inDM := max(r.Points, 0)
	sender, err := p.mm.User.Get(r.SenderID)
	if err != nil {
		p.mm.Log.Error("Failed to get the sender of an edited recognition", "recognition_id", r.ID, "error", err.Error())
		return
	}
	for _, post := range posts {
		reader, err := p.mm.User.Get(derefString(post.UserID))
		if err != nil {
			continue
		}
		var text string
		switch post.Kind {
		case sqlstore.RecognitionPostPrivateCard:
			text = privateRecipientDM(p.tForUser(reader), p.displayName(sender), r.Message, values, sourceLink, inDM)
		case sqlstore.RecognitionPostSenderCopy:
			names := []string{}
			for _, id := range r.RecipientIDs {
				if u, err := p.mm.User.Get(id); err == nil {
					names = append(names, p.displayName(u))
				}
			}
			text = privateSenderCopy(p.tForUser(reader), names, r.Message, values, sourceLink, inDM)
		default:
			continue
		}
		if !p.editPostMessage(post.PostID, text) {
			p.mm.Log.Error("Failed to update a thank-you card", "recognition_id", r.ID, "post_id", post.PostID)
		}
	}
}

// recognitionValues returns the values attached to the recognition, in the order they were chosen.
func (p *Plugin) recognitionValues(r *sqlstore.Recognition) []*sqlstore.CompanyValue {
	values := []*sqlstore.CompanyValue{}
	all, err := p.store.ListCompanyValues(r.TeamID, true)
	if err != nil {
		p.mm.Log.Warn("Failed to list company values", "team_id", r.TeamID, "error", err.Error())
		return values
	}
	byID := map[string]*sqlstore.CompanyValue{}
	for _, v := range all {
		byID[v.ID] = v
	}
	for _, id := range r.ValueIDs {
		if v, ok := byID[id]; ok {
			values = append(values, v)
		}
	}
	return values
}

// sourceLink is the permalink of the recognized message, or "" when there is none.
func (p *Plugin) sourceLink(r *sqlstore.Recognition) string {
	if id := derefString(r.SourcePostID); id != "" {
		return p.permalink(r.TeamID, id)
	}
	return ""
}

// cardPostMessage is the text of a public recognition's card post, in the server language.
func (p *Plugin) cardPostMessage(r *sqlstore.Recognition) string {
	usernames := make([]string, 0, len(r.RecipientIDs))
	for _, id := range r.RecipientIDs {
		if u, err := p.mm.User.Get(id); err == nil {
			usernames = append(usernames, u.Username)
		}
	}
	onPost, _ := p.pointsShown(r.TeamID, r.Points)
	text := publicPostMessage(p.serverT(), usernames, r.Message, p.recognitionValues(r), p.sourceLink(r), onPost)
	if badge := p.stateBadge(r); badge != nil {
		text += "\n" + p.serverT()("badges.server.rr.post.badge", badgeText(badge))
	}
	return text
}

// badgeText names a badge in post text: ":emoji: name" for emoji badges, the name otherwise.
func badgeText(b *recognitionStateBadge) string {
	if b.ImageType == string(badgesmodel.ImageTypeEmoji) && b.Image != "" {
		return ":" + b.Image + ": " + b.Name
	}
	return b.Name
}
