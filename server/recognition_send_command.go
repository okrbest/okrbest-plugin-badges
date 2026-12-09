package main

import (
	"strings"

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
	command = strings.TrimSpace(command)
	for _, trigger := range []string{recognitionTriggerKo, recognitionTriggerEn} {
		prefix := "/" + trigger
		if command == prefix {
			return "", true
		}
		if strings.HasPrefix(command, prefix+" ") || strings.HasPrefix(command, prefix+"\n") {
			return strings.TrimSpace(command[len(prefix):]), true
		}
	}
	return "", false
}

// executeRecognitionCommand handles /칭찬 and /kudos. Only people who may send recognitions in
// the team get further than the first check (FR-006, FR-017).
func (p *Plugin) executeRecognitionCommand(args *model.CommandArgs, _ string) *model.CommandResponse {
	sender, issue := p.checkSender(args.TeamId, args.UserId)
	if issue != nil {
		p.postCommandResponse(args, p.userT(args.UserId)(issue.key, issue.args...))
		return &model.CommandResponse{}
	}
	p.openRecognitionDialog(args, sender, dialogPrefill{})
	return &model.CommandResponse{}
}
