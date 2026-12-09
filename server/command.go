package main

import (
	"errors"
	"time"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/mattermost/mattermost/server/public/plugin"
	"github.com/spf13/pflag"

	"github.com/larkox/mattermost-plugin-badges/badgesmodel"
	commandparser "github.com/larkox/mattermost-plugin-badges/server/command_parser"
	"github.com/larkox/mattermost-plugin-badges/server/i18n"
)

func getHelp(tr i18n.Func) string {
	return tr("badges.server.command.help")
}

// getCommand builds the slash command. It is registered once for the whole
// server, so callers pass the server default language.
func (p *Plugin) getCommand(tr i18n.Func) *model.Command {
	return &model.Command{
		Trigger:          "badges",
		DisplayName:      tr("badges.server.command.display_name"),
		Description:      tr("badges.server.command.description"),
		AutoComplete:     true,
		AutoCompleteDesc: tr("badges.server.command.autocomplete_desc"),
		AutoCompleteHint: tr("badges.server.command.autocomplete_hint"),
		AutocompleteData: p.getAutocompleteData(tr),
	}
}

func (p *Plugin) postCommandResponse(args *model.CommandArgs, text string) {
	post := &model.Post{
		UserId:    p.BotUserID,
		ChannelId: args.ChannelId,
		Message:   text,
	}
	p.mm.Post.SendEphemeralPost(args.UserId, post)
}

func commandError(text string) (bool, *model.CommandResponse, error) {
	return true, &model.CommandResponse{}, errors.New(text)
}

// commandErr shows known errors to the user in their language. Other errors are
// returned as internal errors, which ExecuteCommand logs and reports as unknown.
func commandErr(tr i18n.Func, err error) (bool, *model.CommandResponse, error) {
	if text, ok := knownErrorText(tr, err); ok {
		return commandError(text)
	}
	return false, &model.CommandResponse{}, err
}

// userLookupError reports a username that cannot be loaded without exposing the raw error.
func (p *Plugin) userLookupError(tr i18n.Func, username string, err error) (bool, *model.CommandResponse, error) {
	p.mm.Log.Warn("failed to get user by username", "username", username, "error", err.Error())
	return commandError(tr("badges.server.error.user_not_found", username))
}

type commandHandler func(i18n.Func, []string, *model.CommandArgs) (bool, *model.CommandResponse, error)

// ExecuteCommand executes a given command and returns a command response.
func (p *Plugin) ExecuteCommand(c *plugin.Context, args *model.CommandArgs) (*model.CommandResponse, *model.AppError) {
	if text, ok := recognitionCommandText(args.Command); ok {
		return p.executeRecognitionCommand(args, text), nil
	}
	stringArgs := commandparser.Parse(args.Command)
	lengthOfArgs := len(stringArgs)
	restOfArgs := []string{}

	tr := p.userT(args.UserId)
	var handler commandHandler
	if lengthOfArgs == 1 {
		p.postCommandResponse(args, getHelp(tr))
		return &model.CommandResponse{}, nil
	}
	command := stringArgs[1]
	if lengthOfArgs > 2 {
		restOfArgs = stringArgs[2:]
	}
	switch command {
	case "test-clean":
		handler = p.runClean
	case "grant":
		handler = p.runGrant
	case "ungrant":
		handler = p.runUngrant
	case "edit":
		handler = p.runEdit
	case "create":
		handler = p.runCreate
	case "subscription":
		handler = p.runSubscription
	default:
		p.postCommandResponse(args, getHelp(tr))
		return &model.CommandResponse{}, nil
	}
	isUserError, resp, err := handler(tr, restOfArgs, args)
	if err != nil {
		if isUserError {
			p.postCommandResponse(args, tr("badges.server.command.error", err.Error()))
		} else {
			p.mm.Log.Error(err.Error())
			p.postCommandResponse(args, tr("badges.server.error.unknown"))
		}
	}

	if resp != nil {
		return resp, nil
	}

	return &model.CommandResponse{}, nil
}

func (p *Plugin) runClean(tr i18n.Func, args []string, extra *model.CommandArgs) (bool, *model.CommandResponse, error) {
	user, err := p.mm.User.Get(extra.UserId)
	if err != nil {
		return false, &model.CommandResponse{Text: tr("badges.server.command.clean.cannot_get_user")}, nil
	}
	if !user.IsSystemAdmin() {
		return false, &model.CommandResponse{Text: tr("badges.server.command.clean.not_admin")}, nil
	}
	_ = p.mm.KV.DeleteAll()
	return false, &model.CommandResponse{Text: tr("badges.server.command.clean.done")}, nil
}

func (p *Plugin) runCreate(tr i18n.Func, args []string, extra *model.CommandArgs) (bool, *model.CommandResponse, error) {
	lengthOfArgs := len(args)
	restOfArgs := []string{}
	var handler commandHandler
	if lengthOfArgs == 0 {
		return false, &model.CommandResponse{Text: tr("badges.server.command.create.missing_target")}, nil
	}
	command := args[0]
	if lengthOfArgs > 1 {
		restOfArgs = args[1:]
	}
	switch command {
	case "badge":
		handler = p.runCreateBadge
	case "type":
		handler = p.runCreateType
	default:
		return false, &model.CommandResponse{Text: tr("badges.server.command.create.invalid_target")}, nil
	}

	return handler(tr, restOfArgs, extra)
}

func (p *Plugin) runCreateBadge(tr i18n.Func, args []string, extra *model.CommandArgs) (bool, *model.CommandResponse, error) {
	u, err := p.mm.User.Get(extra.UserId)
	if err != nil {
		return commandErr(tr, err)
	}

	typeSuggestions, err := p.filterCreateBadgeTypes(u)
	if err != nil {
		return commandErr(tr, err)
	}

	typeOptions := []*model.PostActionOptions{}
	for _, typeSuggestion := range typeSuggestions {
		id := string(typeSuggestion.ID)
		typeOptions = append(typeOptions, &model.PostActionOptions{Text: typeSuggestion.Name, Value: id})
	}

	if len(typeOptions) == 0 {
		return commandError(tr("badges.server.command.badge.no_types"))
	}

	err = p.mm.Frontend.OpenInteractiveDialog(model.OpenDialogRequest{
		TriggerId: extra.TriggerId,
		URL:       p.getDialogURL() + DialogPathCreateBadge,
		Dialog: model.Dialog{
			Title:       tr("badges.server.dialog.create_badge.title"),
			SubmitLabel: tr("badges.server.dialog.common.create"),
			Elements: []model.DialogElement{
				{
					DisplayName: tr("badges.server.dialog.common.name"),
					Type:        "text",
					Name:        DialogFieldBadgeName,
					MaxLength:   badgesmodel.NameMaxLength,
				},
				{
					DisplayName: tr("badges.server.dialog.badge.description"),
					Type:        "text",
					Name:        DialogFieldBadgeDescription,
					MaxLength:   badgesmodel.DescriptionMaxLength,
				},
				{
					DisplayName: tr("badges.server.dialog.badge.image"),
					Type:        "text",
					Name:        DialogFieldBadgeImage,
					HelpText:    tr("badges.server.dialog.badge.image_help"),
				},
				{
					DisplayName: tr("badges.server.dialog.common.type"),
					Type:        "select",
					Name:        DialogFieldBadgeType,
					Options:     typeOptions,
				},
				{
					DisplayName: tr("badges.server.dialog.badge.multiple"),
					Type:        "bool",
					Name:        DialogFieldBadgeMultiple,
					HelpText:    tr("badges.server.dialog.badge.multiple_help"),
					Optional:    true,
				},
			},
		},
	})

	if err != nil {
		return commandErr(tr, err)
	}

	return false, &model.CommandResponse{}, nil
}

func (p *Plugin) runEdit(tr i18n.Func, args []string, extra *model.CommandArgs) (bool, *model.CommandResponse, error) {
	lengthOfArgs := len(args)
	restOfArgs := []string{}
	var handler commandHandler
	if lengthOfArgs == 0 {
		return false, &model.CommandResponse{Text: tr("badges.server.command.edit.missing_target")}, nil
	}
	command := args[0]
	if lengthOfArgs > 1 {
		restOfArgs = args[1:]
	}
	switch command {
	case "badge":
		handler = p.runEditBadge
	case "type":
		handler = p.runEditType
	default:
		return false, &model.CommandResponse{Text: tr("badges.server.command.edit.invalid_target")}, nil
	}

	return handler(tr, restOfArgs, extra)
}

func (p *Plugin) runEditBadge(tr i18n.Func, args []string, extra *model.CommandArgs) (bool, *model.CommandResponse, error) {
	u, err := p.mm.User.Get(extra.UserId)
	if err != nil {
		return commandErr(tr, err)
	}

	var badgeIDStr string
	fs := pflag.NewFlagSet("", pflag.ContinueOnError)
	fs.StringVar(&badgeIDStr, "id", "", "ID of the badge")
	if err = parseFlags(fs, args); err != nil {
		return commandErr(tr, err)
	}

	if badgeIDStr == "" {
		return commandError(tr("badges.server.command.edit_badge.missing_id"))
	}

	badge, err := p.store.GetBadge(badgesmodel.BadgeID(badgeIDStr))
	if err != nil {
		return commandErr(tr, err)
	}

	if !canEditBadge(u, p.badgeAdminUserID, badge) {
		return commandError(tr("badges.server.command.edit_badge.no_permission"))
	}

	typeSuggestions, err := p.filterCreateBadgeTypes(u)
	if err != nil {
		return commandErr(tr, err)
	}

	typeOptions := []*model.PostActionOptions{}
	for _, typeSuggestion := range typeSuggestions {
		id := string(typeSuggestion.ID)
		typeOptions = append(typeOptions, &model.PostActionOptions{Text: typeSuggestion.Name, Value: id})
	}

	if len(typeOptions) == 0 {
		return commandError(tr("badges.server.command.badge.no_types"))
	}

	err = p.mm.Frontend.OpenInteractiveDialog(model.OpenDialogRequest{
		TriggerId: extra.TriggerId,
		URL:       p.getDialogURL() + DialogPathEditBadge,
		Dialog: model.Dialog{
			Title:       tr("badges.server.dialog.edit_badge.title"),
			SubmitLabel: tr("badges.server.dialog.common.edit"),
			State:       string(badge.ID),
			Elements: []model.DialogElement{
				{
					DisplayName: tr("badges.server.dialog.common.name"),
					Type:        "text",
					Name:        DialogFieldBadgeName,
					MaxLength:   badgesmodel.NameMaxLength,
					Default:     badge.Name,
				},
				{
					DisplayName: tr("badges.server.dialog.badge.description"),
					Type:        "text",
					Name:        DialogFieldBadgeDescription,
					MaxLength:   badgesmodel.DescriptionMaxLength,
					Default:     badge.Description,
				},
				{
					DisplayName: tr("badges.server.dialog.badge.image"),
					Type:        "text",
					Name:        DialogFieldBadgeImage,
					HelpText:    tr("badges.server.dialog.badge.image_help"),
					Default:     badge.Image,
				},
				{
					DisplayName: tr("badges.server.dialog.common.type"),
					Type:        "select",
					Name:        DialogFieldBadgeType,
					Options:     typeOptions,
					Default:     string(badge.Type),
				},
				{
					DisplayName: tr("badges.server.dialog.badge.multiple"),
					Type:        "bool",
					Name:        DialogFieldBadgeMultiple,
					HelpText:    tr("badges.server.dialog.badge.multiple_help"),
					Optional:    true,
					Default:     getBooleanString(badge.Multiple),
				},
				{
					DisplayName: tr("badges.server.dialog.badge.delete"),
					Type:        "bool",
					Name:        DialogFieldBadgeDelete,
					HelpText:    tr("badges.server.dialog.badge.delete_help"),
					Optional:    true,
				},
			},
		},
	})

	if err != nil {
		return commandErr(tr, err)
	}

	return false, &model.CommandResponse{}, nil
}

func (p *Plugin) runEditType(tr i18n.Func, args []string, extra *model.CommandArgs) (bool, *model.CommandResponse, error) {
	u, err := p.mm.User.Get(extra.UserId)
	if err != nil {
		return commandErr(tr, err)
	}

	if !canCreateType(u, p.badgeAdminUserID, false) {
		return commandError(tr("badges.server.command.edit_type.no_permission"))
	}

	var badgeTypeStr string
	fs := pflag.NewFlagSet("", pflag.ContinueOnError)
	fs.StringVar(&badgeTypeStr, "type", "", "ID of the type")
	if err = parseFlags(fs, args); err != nil {
		return commandErr(tr, err)
	}

	if badgeTypeStr == "" {
		return commandError(tr("badges.server.command.edit_type.missing_id"))
	}

	typeDefinition, err := p.store.GetType(badgesmodel.BadgeType(badgeTypeStr))
	if err != nil {
		return commandErr(tr, err)
	}

	if !canEditType(u, p.badgeAdminUserID, typeDefinition) {
		return commandError(tr("badges.server.command.edit_type.cannot_edit"))
	}

	canGrantAllowList := ""
	for uID, allowed := range typeDefinition.CanGrant.AllowList {
		if !allowed {
			continue
		}
		var allowedUser *model.User
		allowedUser, err = p.mm.User.Get(uID)
		if err != nil {
			continue
		}
		if canGrantAllowList == "" {
			canGrantAllowList += allowedUser.Username
			continue
		}

		canGrantAllowList += ", " + allowedUser.Username
	}

	canCreateAllowList := ""
	for uID, allowed := range typeDefinition.CanCreate.AllowList {
		if !allowed {
			continue
		}
		var allowedUser *model.User
		allowedUser, err = p.mm.User.Get(uID)
		if err != nil {
			continue
		}
		if canCreateAllowList == "" {
			canCreateAllowList += allowedUser.Username
			continue
		}

		canCreateAllowList += ", " + allowedUser.Username
	}

	err = p.mm.Frontend.OpenInteractiveDialog(model.OpenDialogRequest{
		TriggerId: extra.TriggerId,
		URL:       p.getDialogURL() + DialogPathEditType,
		Dialog: model.Dialog{
			Title:       tr("badges.server.dialog.edit_type.title"),
			SubmitLabel: tr("badges.server.dialog.common.edit"),
			State:       badgeTypeStr,
			Elements: []model.DialogElement{
				{
					DisplayName: tr("badges.server.dialog.common.name"),
					Type:        "text",
					Name:        DialogFieldTypeName,
					MaxLength:   badgesmodel.NameMaxLength,
					Default:     typeDefinition.Name,
				},
				{
					DisplayName: tr("badges.server.dialog.type.everyone_can_create"),
					Type:        "bool",
					Name:        DialogFieldTypeEveryoneCanCreate,
					HelpText:    tr("badges.server.dialog.type.everyone_can_create_help"),
					Optional:    true,
					Default:     getBooleanString(typeDefinition.CanCreate.Everyone),
				},
				{
					DisplayName: tr("badges.server.dialog.type.allowlist_can_create"),
					Type:        "text",
					Name:        DialogFieldTypeAllowlistCanCreate,
					HelpText:    tr("badges.server.dialog.type.allowlist_can_create_help"),
					Placeholder: tr("badges.server.dialog.type.allowlist_placeholder"),
					Optional:    true,
					Default:     canCreateAllowList,
				},
				{
					DisplayName: tr("badges.server.dialog.type.everyone_can_grant"),
					Type:        "bool",
					Name:        DialogFieldTypeEveryoneCanGrant,
					HelpText:    tr("badges.server.dialog.type.everyone_can_grant_help"),
					Optional:    true,
					Default:     getBooleanString(typeDefinition.CanGrant.Everyone),
				},
				{
					DisplayName: tr("badges.server.dialog.type.allowlist_can_grant"),
					Type:        "text",
					Name:        DialogFieldTypeAllowlistCanGrant,
					HelpText:    tr("badges.server.dialog.type.allowlist_can_grant_help"),
					Placeholder: tr("badges.server.dialog.type.allowlist_placeholder"),
					Optional:    true,
					Default:     canGrantAllowList,
				},
				{
					DisplayName: tr("badges.server.dialog.type.delete"),
					Type:        "bool",
					Name:        DialogFieldTypeDelete,
					HelpText:    tr("badges.server.dialog.type.delete_help"),
					Optional:    true,
				},
			},
		},
	})

	if err != nil {
		return commandErr(tr, err)
	}

	return false, &model.CommandResponse{}, nil
}

func (p *Plugin) runCreateType(tr i18n.Func, args []string, extra *model.CommandArgs) (bool, *model.CommandResponse, error) {
	u, err := p.mm.User.Get(extra.UserId)
	if err != nil {
		return commandErr(tr, err)
	}

	if !canCreateType(u, p.badgeAdminUserID, false) {
		return commandError(tr("badges.server.command.create_type.no_permission"))
	}

	err = p.mm.Frontend.OpenInteractiveDialog(model.OpenDialogRequest{
		TriggerId: extra.TriggerId,
		URL:       p.getDialogURL() + DialogPathCreateType,
		Dialog: model.Dialog{
			Title:       tr("badges.server.dialog.create_type.title"),
			SubmitLabel: tr("badges.server.dialog.common.create"),
			Elements: []model.DialogElement{
				{
					DisplayName: tr("badges.server.dialog.common.name"),
					Type:        "text",
					Name:        DialogFieldTypeName,
					MaxLength:   badgesmodel.NameMaxLength,
				},
				{
					DisplayName: tr("badges.server.dialog.type.everyone_can_create"),
					Type:        "bool",
					Name:        DialogFieldTypeEveryoneCanCreate,
					HelpText:    tr("badges.server.dialog.type.everyone_can_create_help"),
					Optional:    true,
				},
				{
					DisplayName: tr("badges.server.dialog.type.allowlist_can_create"),
					Type:        "text",
					Name:        DialogFieldTypeAllowlistCanCreate,
					HelpText:    tr("badges.server.dialog.type.allowlist_can_create_help"),
					Placeholder: tr("badges.server.dialog.type.allowlist_placeholder"),
					Optional:    true,
				},
				{
					DisplayName: tr("badges.server.dialog.type.everyone_can_grant"),
					Type:        "bool",
					Name:        DialogFieldTypeEveryoneCanGrant,
					HelpText:    tr("badges.server.dialog.type.everyone_can_grant_help"),
					Optional:    true,
				},
				{
					DisplayName: tr("badges.server.dialog.type.allowlist_can_grant"),
					Type:        "text",
					Name:        DialogFieldTypeAllowlistCanGrant,
					HelpText:    tr("badges.server.dialog.type.allowlist_can_grant_help"),
					Placeholder: tr("badges.server.dialog.type.allowlist_placeholder"),
					Optional:    true,
				},
			},
		},
	})

	if err != nil {
		return commandErr(tr, err)
	}

	return false, &model.CommandResponse{}, nil
}

func (p *Plugin) runGrant(tr i18n.Func, args []string, extra *model.CommandArgs) (bool, *model.CommandResponse, error) {
	badgeStr := ""
	username := ""
	fs := pflag.NewFlagSet("", pflag.ContinueOnError)
	fs.StringVar(&badgeStr, "badge", "", "ID of the badge")
	fs.StringVar(&username, "user", "", "Username to grant to")
	if err := parseFlags(fs, args); err != nil {
		return commandErr(tr, err)
	}

	if username != "" && badgeStr != "" {
		if username[0] == '@' {
			username = username[1:]
		}

		granter, err := p.mm.User.Get(extra.UserId)
		if err != nil {
			return commandErr(tr, err)
		}

		badge, err := p.store.GetBadge(badgesmodel.BadgeID(badgeStr))
		if err != nil {
			return commandErr(tr, err)
		}

		badgeType, err := p.store.GetType(badge.Type)
		if err != nil {
			return commandErr(tr, err)
		}

		if !canGrantBadge(granter, p.badgeAdminUserID, badge, badgeType) {
			return commandError(tr("badges.server.command.grant.no_permission"))
		}

		user, err := p.mm.User.GetByUsername(username)
		if err != nil {
			return p.userLookupError(tr, username, err)
		}

		shouldNotify, err := p.store.GrantBadge(badgesmodel.BadgeID(badgeStr), user.Id, extra.UserId, "")
		if err != nil {
			return commandErr(tr, err)
		}

		if shouldNotify {
			p.notifyGrant(badgesmodel.BadgeID(badgeStr), extra.UserId, user, false, "", "")
		}

		p.postCommandResponse(extra, tr("badges.server.command.grant.done"))
		return false, &model.CommandResponse{}, nil
	}

	elements := []model.DialogElement{}

	stateText := ""
	introductionText := ""
	if username != "" {
		if username[0] == '@' {
			username = username[1:]
		}

		user, err := p.mm.User.GetByUsername(username)
		if err != nil {
			return p.userLookupError(tr, username, err)
		}

		introductionText = tr("badges.server.dialog.grant.introduction", username)
		stateText = user.Id
	}

	if stateText == "" {
		elements = append(elements, model.DialogElement{
			DisplayName: tr("badges.server.dialog.grant.user"),
			Type:        "select",
			Name:        DialogFieldUser,
			DataSource:  "users",
		})
	}

	actingUser, err := p.mm.User.Get(extra.UserId)
	if err != nil {
		return commandErr(tr, err)
	}

	options := []*model.PostActionOptions{}
	grantableBadges, err := p.filterGrantBadges(actingUser)
	if err != nil {
		return commandErr(tr, err)
	}
	for _, badge := range grantableBadges {
		options = append(options, &model.PostActionOptions{Text: badge.Name, Value: string(badge.ID)})
	}

	badgeElement := model.DialogElement{
		DisplayName: tr("badges.server.dialog.grant.badge"),
		Type:        "select",
		Name:        DialogFieldBadge,
		Options:     options,
	}

	if badgeStr != "" {
		found := false
		for _, badge := range grantableBadges {
			if badgeStr == string(badge.ID) {
				found = true
				break
			}
		}

		if !found {
			return commandError(tr("badges.server.command.grant.cannot_grant"))
		}

		badgeElement.Default = badgeStr
	}

	elements = append(elements, badgeElement)

	elements = append(elements, model.DialogElement{
		DisplayName: tr("badges.server.dialog.grant.reason"),
		Name:        DialogFieldGrantReason,
		Optional:    true,
		HelpText:    tr("badges.server.dialog.grant.reason_help"),
		Type:        "text",
	})

	elements = append(elements, model.DialogElement{
		DisplayName: tr("badges.server.dialog.grant.notify_here"),
		Name:        DialogFieldNotifyHere,
		Type:        "bool",
		HelpText:    tr("badges.server.dialog.grant.notify_here_help"),
		Optional:    true,
	})

	err = p.mm.Frontend.OpenInteractiveDialog(model.OpenDialogRequest{
		TriggerId: extra.TriggerId,
		URL:       p.getDialogURL() + DialogPathGrant,
		Dialog: model.Dialog{
			Title:            tr("badges.server.dialog.grant.title"),
			IntroductionText: introductionText,
			SubmitLabel:      tr("badges.server.dialog.grant.submit"),
			Elements:         elements,
			State:            stateText,
		},
	})

	if err != nil {
		return commandErr(tr, err)
	}

	return false, &model.CommandResponse{}, nil
}

func (p *Plugin) runUngrant(tr i18n.Func, args []string, extra *model.CommandArgs) (bool, *model.CommandResponse, error) {
	badgeStr := ""
	username := ""
	dateStr := ""
	reason := ""
	fs := pflag.NewFlagSet("", pflag.ContinueOnError)
	fs.StringVar(&badgeStr, "badge", "", "ID of the badge")
	fs.StringVar(&username, "user", "", "Username to remove badge from")
	fs.StringVar(&dateStr, "date", "", "Date of the grant to target (YYYY-MM-DD or RFC3339)")
	fs.StringVar(&reason, "reason", "", "Reason of the grant to target")
	if err := parseFlags(fs, args); err != nil {
		return commandErr(tr, err)
	}

	if username == "" || badgeStr == "" {
		return commandError(tr("badges.server.command.ungrant.missing_flags"))
	}

	if username[0] == '@' {
		username = username[1:]
	}

	actingUser, err := p.mm.User.Get(extra.UserId)
	if err != nil {
		return commandErr(tr, err)
	}

	badge, err := p.store.GetBadge(badgesmodel.BadgeID(badgeStr))
	if err != nil {
		return commandErr(tr, err)
	}

	targetUser, err := p.mm.User.GetByUsername(username)
	if err != nil {
		return p.userLookupError(tr, username, err)
	}

	// Self-remove or granter-ungrant
	if actingUser.Id != targetUser.Id {
		badgeType, err := p.store.GetType(badge.Type)
		if err != nil {
			return commandErr(tr, err)
		}

		if !canGrantBadge(actingUser, p.badgeAdminUserID, badge, badgeType) {
			return commandError(tr("badges.server.command.ungrant.no_permission"))
		}
	}

	// Get all grants for this badge+user
	details, err := p.store.GetBadgeDetails(badgesmodel.BadgeID(badgeStr))
	if err != nil {
		return commandErr(tr, err)
	}

	candidates := []badgesmodel.Ownership{}
	for _, o := range details.Owners {
		if o.User == targetUser.Id {
			candidates = append(candidates, o)
		}
	}

	// Apply --date filter
	if dateStr != "" {
		filtered := []badgesmodel.Ownership{}
		for _, o := range candidates {
			// Try date-only match (YYYY-MM-DD)
			if o.Time.Format("2006-01-02") == dateStr {
				filtered = append(filtered, o)
				continue
			}
			// Try exact RFC3339 match
			t, parseErr := time.Parse(time.RFC3339Nano, dateStr)
			if parseErr == nil && o.Time.Equal(t) {
				filtered = append(filtered, o)
			}
		}
		candidates = filtered
	}

	// Apply --reason filter
	if reason != "" {
		filtered := []badgesmodel.Ownership{}
		for _, o := range candidates {
			if o.Reason == reason {
				filtered = append(filtered, o)
			}
		}
		candidates = filtered
	}

	if len(candidates) == 0 {
		return commandError(tr("badges.server.command.ungrant.no_match"))
	}

	if len(candidates) == 1 {
		if err := p.store.UngrantBadge(badgesmodel.BadgeID(badgeStr), targetUser.Id, candidates[0].Time); err != nil {
			return commandErr(tr, err)
		}
		if actingUser.Id != targetUser.Id {
			p.notifyUngrant(badgesmodel.BadgeID(badgeStr), extra.UserId, targetUser)
		}
		p.postCommandResponse(extra, tr("badges.server.command.ungrant.done", badge.Name, targetUser.Username))
		return false, &model.CommandResponse{}, nil
	}

	// Multiple matches: open selection dialog
	options := []*model.PostActionOptions{}
	for _, o := range candidates {
		label := o.Time.Format("2006-01-02")
		if o.Reason != "" {
			label += " \u2014 " + o.Reason
		}
		options = append(options, &model.PostActionOptions{
			Text:  label,
			Value: o.Time.Format(time.RFC3339Nano),
		})
	}

	state := badgeStr + "|" + targetUser.Id
	if err := p.mm.Frontend.OpenInteractiveDialog(model.OpenDialogRequest{
		TriggerId: extra.TriggerId,
		URL:       p.getDialogURL() + DialogPathUngrant,
		Dialog: model.Dialog{
			Title:       tr("badges.server.dialog.ungrant.title"),
			SubmitLabel: tr("badges.server.dialog.ungrant.submit"),
			State:       state,
			Elements: []model.DialogElement{
				{
					DisplayName: tr("badges.server.dialog.ungrant.grant"),
					Type:        "select",
					Name:        DialogFieldUngrantGrant,
					Options:     options,
					HelpText:    tr("badges.server.dialog.ungrant.grant_help"),
				},
			},
		},
	}); err != nil {
		return commandErr(tr, err)
	}

	return false, &model.CommandResponse{}, nil
}

func (p *Plugin) runSubscription(tr i18n.Func, args []string, extra *model.CommandArgs) (bool, *model.CommandResponse, error) {
	lengthOfArgs := len(args)
	restOfArgs := []string{}
	var handler commandHandler
	if lengthOfArgs == 0 {
		return false, &model.CommandResponse{Text: tr("badges.server.command.subscription.missing_action")}, nil
	}
	command := args[0]
	if lengthOfArgs > 1 {
		restOfArgs = args[1:]
	}
	switch command {
	case "create":
		handler = p.runCreateSubscription
	case "remove":
		handler = p.runDeleteSubscription
	default:
		return false, &model.CommandResponse{Text: tr("badges.server.command.subscription.invalid_action")}, nil
	}

	return handler(tr, restOfArgs, extra)
}

func (p *Plugin) runCreateSubscription(tr i18n.Func, args []string, extra *model.CommandArgs) (bool, *model.CommandResponse, error) {
	typeStr := ""
	fs := pflag.NewFlagSet("", pflag.ContinueOnError)
	fs.StringVar(&typeStr, "type", "", "ID of the badge")
	if err := parseFlags(fs, args); err != nil {
		return commandErr(tr, err)
	}

	actingUser, err := p.mm.User.Get(extra.UserId)
	if err != nil {
		return commandErr(tr, err)
	}

	if !canCreateSubscription(actingUser, p.badgeAdminUserID, extra.ChannelId) {
		return commandError(tr("badges.server.command.subscription.create_no_permission"))
	}

	if typeStr != "" {
		err = p.store.AddSubscription(badgesmodel.BadgeType(typeStr), extra.ChannelId)
		if err != nil {
			return commandErr(tr, err)
		}

		p.postCommandResponse(extra, tr("badges.server.command.subscription.created"))
		return false, &model.CommandResponse{}, nil
	}

	options := []*model.PostActionOptions{}
	typesDefinitions, err := p.filterEditTypes(actingUser)
	if err != nil {
		return commandErr(tr, err)
	}
	for _, typeDefinition := range typesDefinitions {
		options = append(options, &model.PostActionOptions{Text: typeDefinition.Name, Value: string(typeDefinition.ID)})
	}

	err = p.mm.Frontend.OpenInteractiveDialog(model.OpenDialogRequest{
		TriggerId: extra.TriggerId,
		URL:       p.getDialogURL() + DialogPathCreateSubscription,
		Dialog: model.Dialog{
			Title:            tr("badges.server.dialog.create_subscription.title"),
			IntroductionText: tr("badges.server.dialog.create_subscription.introduction"),
			SubmitLabel:      tr("badges.server.dialog.create_subscription.submit"),
			Elements: []model.DialogElement{
				{
					DisplayName: tr("badges.server.dialog.common.type"),
					Type:        "select",
					Name:        DialogFieldBadgeType,
					Options:     options,
				},
			},
		},
	})

	if err != nil {
		return commandErr(tr, err)
	}

	return false, &model.CommandResponse{}, nil
}

func (p *Plugin) runDeleteSubscription(tr i18n.Func, args []string, extra *model.CommandArgs) (bool, *model.CommandResponse, error) {
	typeStr := ""
	fs := pflag.NewFlagSet("", pflag.ContinueOnError)
	fs.StringVar(&typeStr, "type", "", "ID of the badge")
	if err := parseFlags(fs, args); err != nil {
		return commandErr(tr, err)
	}

	actingUser, err := p.mm.User.Get(extra.UserId)
	if err != nil {
		return commandErr(tr, err)
	}

	if !canCreateSubscription(actingUser, p.badgeAdminUserID, extra.ChannelId) {
		return commandError(tr("badges.server.command.subscription.delete_no_permission"))
	}

	if typeStr != "" {
		err = p.store.RemoveSubscriptions(badgesmodel.BadgeType(typeStr), extra.ChannelId)
		if err != nil {
			return commandErr(tr, err)
		}

		p.postCommandResponse(extra, tr("badges.server.command.subscription.removed"))
		return false, &model.CommandResponse{}, nil
	}

	options := []*model.PostActionOptions{}
	typesDefinitions, err := p.store.GetChannelSubscriptions(extra.ChannelId)
	if err != nil {
		return commandErr(tr, err)
	}
	for _, typeDefinition := range typesDefinitions {
		options = append(options, &model.PostActionOptions{Text: typeDefinition.Name, Value: string(typeDefinition.ID)})
	}

	err = p.mm.Frontend.OpenInteractiveDialog(model.OpenDialogRequest{
		TriggerId: extra.TriggerId,
		URL:       p.getDialogURL() + DialogPathDeleteSubscription,
		Dialog: model.Dialog{
			Title:            tr("badges.server.dialog.delete_subscription.title"),
			IntroductionText: tr("badges.server.dialog.delete_subscription.introduction"),
			SubmitLabel:      tr("badges.server.dialog.delete_subscription.submit"),
			Elements: []model.DialogElement{
				{
					DisplayName: tr("badges.server.dialog.common.type"),
					Type:        "select",
					Name:        DialogFieldBadgeType,
					Options:     options,
				},
			},
		},
	})

	if err != nil {
		return commandErr(tr, err)
	}

	return false, &model.CommandResponse{}, nil
}

func (p *Plugin) getAutocompleteData(tr i18n.Func) *model.AutocompleteData {
	badges := model.NewAutocompleteData("badges", tr("badges.server.command.autocomplete_hint"), tr("badges.server.autocomplete.root"))

	grant := model.NewAutocompleteData("grant", "--user @username --badge id", tr("badges.server.autocomplete.grant"))
	grant.AddNamedDynamicListArgument("badge", "--badge badgeID", getAutocompletePath(AutocompletePathBadgeSuggestions), true)
	grant.AddNamedTextArgument("user", tr("badges.server.autocomplete.grant_user"), "--user @username", "", true)
	badges.AddCommand(grant)

	ungrant := model.NewAutocompleteData("ungrant", "--user @username --badge id", tr("badges.server.autocomplete.ungrant"))
	ungrant.AddNamedDynamicListArgument("badge", "--badge badgeID", getAutocompletePath(AutocompletePathBadgeSuggestions), true)
	ungrant.AddNamedTextArgument("user", tr("badges.server.autocomplete.ungrant_user"), "--user @username", "", true)
	ungrant.AddNamedTextArgument("date", tr("badges.server.autocomplete.ungrant_date"), "--date date", "", false)
	ungrant.AddNamedTextArgument("reason", tr("badges.server.autocomplete.ungrant_reason"), "--reason text", "", false)
	badges.AddCommand(ungrant)

	create := model.NewAutocompleteData("create", "badge | type", tr("badges.server.autocomplete.create"))

	badge := model.NewAutocompleteData(
		"badge",
		"",
		tr("badges.server.autocomplete.create_badge"),
	)
	create.AddCommand(badge)

	createType := model.NewAutocompleteData(
		"type",
		"",
		tr("badges.server.autocomplete.create_type"),
	)
	create.AddCommand(createType)

	badges.AddCommand(create)

	edit := model.NewAutocompleteData("edit", "badge | type", tr("badges.server.autocomplete.edit"))

	editBadge := model.NewAutocompleteData(
		"badge",
		"",
		tr("badges.server.autocomplete.edit_badge"),
	)
	editBadge.AddNamedDynamicListArgument("id", "--id badgeID", getAutocompletePath(AutocompletePathEditBadgeSuggestions), true)
	edit.AddCommand(editBadge)

	editType := model.NewAutocompleteData(
		"type",
		"",
		tr("badges.server.autocomplete.edit_type"),
	)
	editType.AddNamedDynamicListArgument("type", "--type typeID", getAutocompletePath(AutocompletePathEditTypeSuggestions), true)
	edit.AddCommand(editType)

	badges.AddCommand(edit)

	subscription := model.NewAutocompleteData("subscription", "create | remove", tr("badges.server.autocomplete.subscription"))

	createSubscription := model.NewAutocompleteData(
		"create",
		"",
		tr("badges.server.autocomplete.subscription_create"),
	)
	subscription.AddCommand(createSubscription)

	deleteSubscription := model.NewAutocompleteData(
		"remove",
		"",
		tr("badges.server.autocomplete.subscription_remove"),
	)
	subscription.AddCommand(deleteSubscription)

	badges.AddCommand(subscription)

	return badges
}

func getAutocompletePath(path string) string {
	return "plugins/" + manifest.Id + AutocompletePath + path
}
