package main

import (
	"fmt"

	"github.com/mattermost/mattermost/server/public/model"

	"github.com/larkox/mattermost-plugin-badges/badgesmodel"
)

func areRolesAllowed(userRoles []string, allowedRoles map[string]bool) bool {
	for ar, b := range allowedRoles {
		if !b {
			continue
		}
		for _, ur := range userRoles {
			if ar == ur {
				return true
			}
		}
	}

	return false
}

func canGrantBadge(user *model.User, badgeAdminID string, badge *badgesmodel.Badge, badgeType *badgesmodel.BadgeTypeDefinition) bool {
	if badgeAdminID != "" && user.Id == badgeAdminID {
		return true
	}

	if user.IsSystemAdmin() {
		return true
	}

	if badgeType.CreatedBy == user.Id {
		return true
	}

	if badge.CreatedBy == user.Id {
		return true
	}

	blocked := badgeType.CanGrant.BlockList[user.Id]
	if blocked {
		return false
	}

	if areRolesAllowed(user.GetRoles(), badgeType.CanGrant.Roles) {
		return true
	}

	allowed := badgeType.CanGrant.AllowList[user.Id]
	if allowed {
		return true
	}

	return badgeType.CanGrant.Everyone
}

func canCreateBadge(user *model.User, badgeAdminID string, badgeType *badgesmodel.BadgeTypeDefinition) bool {
	if badgeAdminID != "" && user.Id == badgeAdminID {
		return true
	}

	if user.IsSystemAdmin() {
		return true
	}

	if badgeType.CreatedBy == user.Id {
		return true
	}

	blocked := badgeType.CanCreate.BlockList[user.Id]
	if blocked {
		return false
	}

	if areRolesAllowed(user.GetRoles(), badgeType.CanCreate.Roles) {
		return true
	}

	allowed := badgeType.CanCreate.AllowList[user.Id]
	if allowed {
		return true
	}

	return badgeType.CanCreate.Everyone
}

func canEditType(user *model.User, badgeAdminID string, badgeType *badgesmodel.BadgeTypeDefinition) bool {
	if badgeAdminID != "" && user.Id == badgeAdminID {
		return true
	}

	return user.IsSystemAdmin()
}

func canEditBadge(user *model.User, badgeAdminID string, badge *badgesmodel.Badge) bool {
	if badgeAdminID != "" && user.Id == badgeAdminID {
		return true
	}

	return user.IsSystemAdmin() || user.Id == badge.CreatedBy
}

func canCreateType(user *model.User, badgeAdminID string, isPlugin bool) bool {
	if isPlugin {
		return true
	}

	if badgeAdminID != "" && user.Id == badgeAdminID {
		return true
	}

	return user.IsSystemAdmin()
}

func canCreateSubscription(user *model.User, badgeAdminID string, channelID string) bool {
	if badgeAdminID != "" && user.Id == badgeAdminID {
		return true
	}

	return user.IsSystemAdmin()
}

func (p *Plugin) notifyGrant(badgeID badgesmodel.BadgeID, granter string, granted *model.User, inChannel bool, channelID string, reason string) {
	b, errBadge := p.store.GetBadgeDetails(badgeID)
	granterUser, errUser := p.mm.User.Get(granter)
	if errBadge != nil {
		p.mm.Log.Debug("badge error", "err", errBadge)
	}
	if errUser != nil {
		p.mm.Log.Debug("user error", "err", errUser)
	}

	subs, _ := p.store.GetTypeSubscriptions(b.Type)

	if errBadge == nil && errUser == nil {
		image := ""
		switch b.ImageType {
		case badgesmodel.ImageTypeEmoji:
			image = fmt.Sprintf(":%s: ", b.Image)
		case badgesmodel.ImageTypeAbsoluteURL:
			image = fmt.Sprintf("![icon](%s) ", b.Image)
		}

		dmT := p.tForUser(granted)
		dmPost := &model.Post{}
		dmText := dmT("badges.server.notify.grant_dm.text", granterUser.Username, image, b.Name)
		if reason != "" {
			dmText += dmT("badges.server.notify.reason", reason)
		}
		dmAttachment := model.MessageAttachment{
			Title: dmT("badges.server.notify.grant_dm.title", image),
			Text:  dmText,
		}
		model.ParseMessageAttachment(dmPost, []*model.MessageAttachment{&dmAttachment})
		err := p.mm.Post.DM(p.BotUserID, granted.Id, dmPost)
		if err != nil {
			p.mm.Log.Debug("dm error", "err", err)
		}

		basePost := model.Post{
			UserId:    p.BotUserID,
			ChannelId: channelID,
		}
		// Channel posts are read by many people, so they use the server default language.
		channelT := p.serverT()
		text := channelT("badges.server.notify.channel.text", granterUser.Username, granted.Username, image, b.Name)
		if reason != "" {
			text += channelT("badges.server.notify.reason", reason)
		}
		attachment := model.MessageAttachment{
			Title: channelT("badges.server.notify.channel.title", image),
			Text:  text,
		}
		model.ParseMessageAttachment(&basePost, []*model.MessageAttachment{&attachment})
		for _, sub := range subs {
			post := basePost.Clone()
			post.ChannelId = sub
			err := p.mm.Post.CreatePost(post)
			if err != nil {
				p.mm.Log.Debug("notify subscription error", "err", err)
			}
		}
		if inChannel {
			if !p.API.HasPermissionToChannel(granter, channelID, model.PermissionCreatePost) {
				p.mm.Post.SendEphemeralPost(granter, &model.Post{Message: p.tForUser(granterUser)("badges.server.notify.here_no_permission"), ChannelId: channelID})
			} else {
				post := basePost.Clone()
				post.ChannelId = channelID
				err := p.mm.Post.CreatePost(post)
				if err != nil {
					p.mm.Log.Debug("notify here error", "err", err)
				}
			}
		}
	}
}

func (p *Plugin) notifyUngrant(badgeID badgesmodel.BadgeID, revoker string, revokedUser *model.User) {
	b, errBadge := p.store.GetBadgeDetails(badgeID)
	revokerUser, errUser := p.mm.User.Get(revoker)
	if errBadge != nil {
		p.mm.Log.Debug("badge error", "err", errBadge)
	}
	if errUser != nil {
		p.mm.Log.Debug("user error", "err", errUser)
	}

	if errBadge == nil && errUser == nil {
		image := ""
		switch b.ImageType {
		case badgesmodel.ImageTypeEmoji:
			image = fmt.Sprintf(":%s: ", b.Image)
		case badgesmodel.ImageTypeAbsoluteURL:
			image = fmt.Sprintf("![icon](%s) ", b.Image)
		}

		dmT := p.tForUser(revokedUser)
		dmPost := &model.Post{}
		dmText := dmT("badges.server.notify.ungrant_dm.text", revokerUser.Username, image, b.Name)
		dmAttachment := model.MessageAttachment{
			Title: dmT("badges.server.notify.ungrant_dm.title", image),
			Text:  dmText,
		}
		model.ParseMessageAttachment(dmPost, []*model.MessageAttachment{&dmAttachment})
		err := p.mm.Post.DM(p.BotUserID, revokedUser.Id, dmPost)
		if err != nil {
			p.mm.Log.Debug("dm error", "err", err)
		}
	}
}

func getBooleanString(in bool) string {
	if in {
		return TrueString
	}
	return FalseString
}
