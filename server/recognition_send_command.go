package main

import (
	"strings"
	"unicode"

	"github.com/mattermost/mattermost/server/public/model"

	"github.com/larkox/mattermost-plugin-badges/server/i18n"
)

// Triggers of the recognition command (research R4). They behave the same.
const (
	recognitionTriggerKo = "칭찬"
	recognitionTriggerEn = "kudos"
)

// registerCommands registers /badges and the recognition commands. Commands are registered
// once for the whole server, so their texts are in the server default language.
func (p *Plugin) registerCommands() error {
	tr := p.serverT()
	if err := p.mm.SlashCommand.Register(p.getCommand(tr)); err != nil {
		return err
	}
	for _, trigger := range []string{recognitionTriggerKo, recognitionTriggerEn} {
		if err := p.mm.SlashCommand.Register(recognitionCommand(tr, trigger)); err != nil {
			return err
		}
	}
	return nil
}

func recognitionCommand(tr i18n.Func, trigger string) *model.Command {
	return &model.Command{
		Trigger:          trigger,
		DisplayName:      tr("badges.server.rr.command.display_name"),
		Description:      tr("badges.server.rr.command.description"),
		AutoComplete:     true,
		AutoCompleteDesc: tr("badges.server.rr.command.autocomplete_desc"),
		AutoCompleteHint: tr("badges.server.rr.command.autocomplete_hint"),
	}
}

// recognitionCommandText returns the text after a recognition trigger, and whether the command
// is a recognition command at all.
func recognitionCommandText(command string) (string, bool) {
	// The host routes triggers case-insensitively but passes the command as typed.
	command = strings.TrimSpace(command)
	end := strings.IndexFunc(command, unicode.IsSpace)
	if end < 0 {
		end = len(command)
	}
	first := command[:end]
	for _, trigger := range []string{recognitionTriggerKo, recognitionTriggerEn} {
		if strings.EqualFold(first, "/"+trigger) {
			return strings.TrimSpace(command[end:]), true
		}
	}
	return "", false
}

// executeRecognitionCommand handles /칭찬 and /kudos. Apart from --edit, only people who may send
// recognitions in the team get further than the first check (FR-006, FR-017).
func (p *Plugin) executeRecognitionCommand(args *model.CommandArgs, text string) *model.CommandResponse {
	// The card's Edit button runs --edit in whatever team the sender is looking at. Whether the
	// edit is allowed depends only on the recognition, which openEditDialog checks.
	if fields := strings.Fields(text); len(fields) > 0 && fields[0] == editFlag {
		sender, err := p.mm.User.Get(args.UserId)
		if err != nil {
			p.mm.Log.Error("Failed to load the user editing a recognition", "user_id", args.UserId, "error", err.Error())
			p.postCommandResponse(args, p.userT(args.UserId)("badges.server.error.unknown"))
			return &model.CommandResponse{}
		}
		p.openEditDialog(args, sender, fields[1:])
		return &model.CommandResponse{}
	}
	sender, issue := p.checkSender(args.TeamId, args.UserId)
	if issue != nil {
		p.postCommandResponse(args, p.userT(args.UserId)(issue.key, issue.args...))
		return &model.CommandResponse{}
	}
	values, err := p.store.ListCompanyValues(args.TeamId, false)
	if err != nil {
		p.mm.Log.Warn("Failed to list company values for a recognition command", "team_id", args.TeamId, "error", err.Error())
		values = nil
	}
	line := parseOneLine(text, values)
	if fields := strings.Fields(text); len(fields) > 0 && fields[0] == sourcePostFlag {
		p.recognizeMessage(args, sender, line)
		return &model.CommandResponse{}
	}
	if line.message == "" && len(line.unknownValues) == 0 {
		p.openRecognitionDialog(args, sender, args.ChannelId, dialogPrefill{usernames: line.usernames, valueIDs: line.valueIDs})
		return &model.CommandResponse{}
	}
	p.sendOneLine(args, sender, line)
	return &model.CommandResponse{}
}

// sendOneLine sends a public recognition written on one line (FR-016). Input issues are all
// shown in one ephemeral message with an example; nothing is stored.
func (p *Plugin) sendOneLine(args *model.CommandArgs, sender *model.User, line oneLine) {
	tr := p.tForUser(sender)
	var issues []sendIssue
	recipients, more := p.checkRecipients(args.TeamId, sender.Id, line.usernames)
	issues = append(issues, more...)
	message, msgIssue := checkMessage(line.message)
	if msgIssue != nil {
		issues = append(issues, *msgIssue)
	}
	values, more := p.checkValues(args.TeamId, line.valueIDs)
	issues = append(issues, more...)
	for _, name := range line.unknownValues {
		issues = append(issues, sendIssue{field: sendFieldValues, key: "badges.server.rr.send.value_not_usable", args: []any{name}})
	}
	points, pointsLimit, pointIssue := p.checkPoints(args.TeamId, line.points, line.pointsTwice)
	if pointIssue != nil {
		issues = append(issues, *pointIssue)
	}
	if len(issues) > 0 {
		texts := make([]string, 0, len(issues)+1)
		for _, issue := range issues {
			texts = append(texts, tr(issue.key, issue.args...))
		}
		texts = append(texts, tr("badges.server.rr.send.usage"))
		p.postCommandResponse(args, strings.Join(texts, "\n"))
		return
	}

	issue := p.sendRecognition(sendRequest{
		teamID:        args.TeamId,
		sender:        sender,
		recipients:    recipients,
		message:       message,
		values:        values,
		hereChannelID: args.ChannelId,
		destination:   destinationOrg,
		points:        points,
		pointsLimit:   pointsLimit,
	})
	if issue != nil {
		p.postCommandResponse(args, tr(issue.key, issue.args...))
	}
}

// recognizeMessage opens the dialog for a message chosen from its menu (FR-015, research R3).
// The author is the first recipient unless they are the sender, a bot, or cannot be recognized.
func (p *Plugin) recognizeMessage(args *model.CommandArgs, sender *model.User, line oneLine) {
	tr := p.tForUser(sender)
	source, issue := p.checkSourcePost(args.TeamId, sender.Id, line.sourcePostID)
	if issue != nil {
		p.postCommandResponse(args, tr(issue.key, issue.args...))
		return
	}
	usernames := line.usernames
	if len(usernames) == 0 && source.Type == "" && source.UserId != sender.Id {
		if author, err := p.mm.User.Get(source.UserId); err == nil && p.canTakePart(args.TeamId, author) {
			usernames = []string{author.Username}
		}
	}
	p.openRecognitionDialog(args, sender, source.ChannelId, dialogPrefill{
		usernames:    usernames,
		valueIDs:     line.valueIDs,
		sourcePostID: source.Id,
		introduction: tr("badges.server.rr.dialog.source_intro", sourceQuote(source.Message)),
	})
}
