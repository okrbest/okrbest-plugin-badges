package main

import (
	"encoding/json"
	"strings"

	"github.com/mattermost/mattermost/server/public/model"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// The recognition dialog (specs/008-recognition-send/contracts/command.md).
const (
	recognitionDialogCallbackID     = "rr_send"
	dialogPathRecognitionSend       = "/recognition/send"
	dialogPathRecognitionRecipients = "/recognition/recipients"

	dialogFieldVisibility  = "visibility"
	dialogFieldDestination = "destination"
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
