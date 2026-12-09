package main

import (
	"strings"
	"unicode/utf8"

	"github.com/mattermost/mattermost/server/public/model"

	"github.com/larkox/mattermost-plugin-badges/server/i18n"
	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// Limits on what a recognition holds (spec FR-003, FR-004, FR-005).
const (
	maxRecipients    = 10
	minMessageLength = 10
	maxMessageLength = 1000
	maxValues        = 3
)

// Dialog fields a send issue can belong to. An issue without a field is about the request as a whole.
const (
	sendFieldRecipients = "recipients"
	sendFieldMessage    = "message"
	sendFieldValues     = "values"
)

// sendIssue is one reason a recognition cannot be sent: a message key, its arguments, and the
// dialog field it belongs to (specs/008-recognition-send/contracts/command.md).
type sendIssue struct {
	field string
	key   string
	args  []any
}

// renderSendIssues translates issues into one text per dialog field and a list of texts that
// belong to no field.
func renderSendIssues(tr i18n.Func, issues []sendIssue) (fields map[string]string, general []string) {
	fields = map[string]string{}
	for _, issue := range issues {
		text := tr(issue.key, issue.args...)
		if issue.field == "" {
			general = append(general, text)
			continue
		}
		if fields[issue.field] != "" {
			text = fields[issue.field] + " " + text
		}
		fields[issue.field] = text
	}
	return fields, general
}

// isActiveTeamMember reports whether the user belongs to the team and has not left it.
func (p *Plugin) isActiveTeamMember(teamID, userID string) bool {
	if teamID == "" {
		return false
	}
	tm, appErr := p.API.GetTeamMember(teamID, userID)
	return appErr == nil && tm != nil && tm.DeleteAt == 0
}

// canTakePart reports whether the user may send or receive recognitions in the team
// (research R9). Guests are checked by the caller, which reports them differently.
func (p *Plugin) canTakePart(teamID string, u *model.User) bool {
	return u != nil && u.DeleteAt == 0 && !u.IsBot && !u.IsGuest() && p.isActiveTeamMember(teamID, u.Id)
}

// checkSender loads the sender and checks that they may send recognitions in the team (FR-006, FR-017).
func (p *Plugin) checkSender(teamID, senderID string) (*model.User, *sendIssue) {
	sender, err := p.mm.User.Get(senderID)
	if err != nil {
		return nil, &sendIssue{key: "badges.server.rr.send.sender_not_allowed"}
	}
	if sender.IsGuest() {
		return nil, &sendIssue{key: "badges.server.rr.send.guest"}
	}
	if !p.canTakePart(teamID, sender) {
		return nil, &sendIssue{key: "badges.server.rr.send.sender_not_allowed"}
	}
	return sender, nil
}

// normalizeUsername turns "@Name " into "name".
func normalizeUsername(s string) string {
	return strings.ToLower(strings.TrimPrefix(strings.TrimSpace(s), "@"))
}

// checkRecipients resolves usernames to the recipients of a recognition, counting each person
// once (FR-003). It returns the users only when every one of them may be recognized.
func (p *Plugin) checkRecipients(teamID, senderID string, usernames []string) ([]*model.User, []sendIssue) {
	names := []string{}
	seen := map[string]bool{}
	for _, raw := range usernames {
		name := normalizeUsername(raw)
		if name == "" || seen[name] {
			continue
		}
		seen[name] = true
		names = append(names, name)
	}
	if len(names) == 0 {
		return nil, []sendIssue{{field: sendFieldRecipients, key: "badges.server.rr.send.recipients_required"}}
	}
	if len(names) > maxRecipients {
		return nil, []sendIssue{{field: sendFieldRecipients, key: "badges.server.rr.send.recipients_too_many", args: []any{maxRecipients}}}
	}

	users := make([]*model.User, 0, len(names))
	self := false
	refused := []string{}
	for _, name := range names {
		u, err := p.mm.User.GetByUsername(name)
		switch {
		case err == nil && u.Id == senderID:
			self = true
		case err != nil || !p.canTakePart(teamID, u):
			refused = append(refused, "@"+name)
		default:
			users = append(users, u)
		}
	}

	var issues []sendIssue
	if self {
		issues = append(issues, sendIssue{field: sendFieldRecipients, key: "badges.server.rr.send.recipient_self"})
	}
	if len(refused) > 0 {
		issues = append(issues, sendIssue{
			field: sendFieldRecipients, key: "badges.server.rr.send.recipient_not_allowed",
			args: []any{strings.Join(refused, ", ")},
		})
	}
	if len(issues) > 0 {
		return nil, issues
	}
	return users, nil
}

// checkMessage trims the message and checks its length in characters (FR-004).
func checkMessage(message string) (string, *sendIssue) {
	message = strings.TrimSpace(message)
	n := utf8.RuneCountInString(message)
	if n < minMessageLength {
		return message, &sendIssue{field: sendFieldMessage, key: "badges.server.rr.send.message_too_short", args: []any{minMessageLength}}
	}
	if n > maxMessageLength {
		return message, &sendIssue{field: sendFieldMessage, key: "badges.server.rr.send.message_too_long", args: []any{maxMessageLength}}
	}
	return message, nil
}

// Values of the dialog's destination field.
const (
	destinationOrg  = "org"
	destinationHere = "here"
)

// sendDestination is the channel a public recognition is posted in.
type sendDestination struct {
	channel *model.Channel
	// joinSender is set when the sender must join the recognition channel before posting.
	joinSender bool
	// restricted is set when people outside the channel cannot see the post.
	restricted bool
}

// recognitionChannel returns the team's recognition channel when it can be used (research R7).
func (p *Plugin) recognitionChannel(teamID string) *model.Channel {
	settings, err := p.store.GetTeamRecognitionSettings(teamID)
	if err != nil {
		p.mm.Log.Warn("Failed to get team recognition settings", "team_id", teamID, "error", err.Error())
		return nil
	}
	if settings.RecognitionChannelID == nil || *settings.RecognitionChannelID == "" {
		return nil
	}
	if !p.describeRecognitionChannel(teamID, *settings.RecognitionChannelID).Valid {
		return nil
	}
	ch, appErr := p.API.GetChannel(*settings.RecognitionChannelID)
	if appErr != nil {
		return nil
	}
	return ch
}

// writableChannel returns the channel when the sender may post in it: it exists, is not
// archived, belongs to the team or is a direct or group message, and the sender has create_post.
func (p *Plugin) writableChannel(teamID, senderID, channelID string) *model.Channel {
	if channelID == "" {
		return nil
	}
	ch, appErr := p.API.GetChannel(channelID)
	if appErr != nil || ch == nil || ch.DeleteAt != 0 {
		return nil
	}
	if ch.TeamId != teamID && !ch.IsGroupOrDirect() {
		return nil
	}
	if !p.API.HasPermissionToChannel(senderID, channelID, model.PermissionCreatePost) {
		return nil
	}
	return ch
}

func (p *Plugin) isChannelMember(channelID, userID string) bool {
	member, appErr := p.API.GetChannelMember(channelID, userID)
	return appErr == nil && member != nil
}

// chooseDestination picks the channel of a public recognition (FR-008, FR-009). hereID is the
// channel the sender started from; choice is the dialog's destination field.
func (p *Plugin) chooseDestination(teamID, senderID, hereID, choice string) (*sendDestination, *sendIssue) {
	if choice != destinationHere {
		if org := p.recognitionChannel(teamID); org != nil {
			return &sendDestination{channel: org, joinSender: !p.isChannelMember(org.Id, senderID)}, nil
		}
	}
	here := p.writableChannel(teamID, senderID, hereID)
	if here == nil {
		return nil, &sendIssue{key: "badges.server.rr.send.channel_not_writable"}
	}
	return &sendDestination{channel: here, restricted: here.Type != model.ChannelTypeOpen}, nil
}

// canChooseDestination reports whether the dialog offers a choice between the recognition
// channel and the current channel (FR-008).
func (p *Plugin) canChooseDestination(teamID, senderID, hereID string) bool {
	org := p.recognitionChannel(teamID)
	return org != nil && org.Id != hereID && p.writableChannel(teamID, senderID, hereID) != nil
}

// checkValues resolves value IDs to active values of the team, counting each once (FR-005).
func (p *Plugin) checkValues(teamID string, valueIDs []string) ([]*sqlstore.CompanyValue, []sendIssue) {
	ids := []string{}
	seen := map[string]bool{}
	for _, id := range valueIDs {
		id = strings.TrimSpace(id)
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		ids = append(ids, id)
	}
	if len(ids) > maxValues {
		return nil, []sendIssue{{field: sendFieldValues, key: "badges.server.rr.send.values_too_many", args: []any{maxValues}}}
	}
	if len(ids) == 0 {
		return []*sqlstore.CompanyValue{}, nil
	}

	active, err := p.store.ListCompanyValues(teamID, false)
	if err != nil {
		p.mm.Log.Error("Failed to list company values", "team_id", teamID, "error", err.Error())
		return nil, []sendIssue{{key: "badges.server.rr.send.post_failed"}}
	}
	byID := make(map[string]*sqlstore.CompanyValue, len(active))
	for _, v := range active {
		byID[v.ID] = v
	}

	values := make([]*sqlstore.CompanyValue, 0, len(ids))
	unusable := []string{}
	for _, id := range ids {
		if v, ok := byID[id]; ok {
			values = append(values, v)
			continue
		}
		// Name a value of the team that was switched off; values of other teams stay unnamed.
		name := "?"
		if v, err := p.store.GetCompanyValue(id); err == nil && v.TeamID == teamID {
			name = v.Name
		}
		unusable = append(unusable, name)
	}
	if len(unusable) > 0 {
		return nil, []sendIssue{{
			field: sendFieldValues, key: "badges.server.rr.send.value_not_usable",
			args: []any{strings.Join(unusable, ", ")},
		}}
	}
	return values, nil
}
