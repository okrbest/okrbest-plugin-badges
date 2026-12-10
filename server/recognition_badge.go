package main

import (
	"fmt"

	"github.com/mattermost/mattermost/server/public/model"

	"github.com/larkox/mattermost-plugin-badges/badgesmodel"
	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// The badge of a recognition (specs/009-recognition-cards/research.md R8). The badge plugin's
// own grant path (GrantBadge, notifyGrant) stays as it is.

// grantRecognitionBadge gives the recognition's badge to every recipient once the card is out.
// Someone who already holds a badge that cannot be given twice is skipped. Failures are logged
// and the recognition stays.
func (p *Plugin) grantRecognitionBadge(r *sqlstore.Recognition, req *sendRequest) {
	if req.badge == nil {
		return
	}
	for _, u := range req.recipients {
		granted, err := p.store.GrantRecognitionBadge(req.badge.ID, u.Id, req.sender.Id, r.ID, model.GetMillis())
		if err != nil {
			p.mm.Log.Error("Failed to give the badge of a recognition", "recognition_id", r.ID, "badge_id", string(req.badge.ID), "user_id", u.Id, "error", err.Error())
			continue
		}
		if granted {
			p.notifyRecognitionBadge(r, req.badge, req.sender, u)
		}
	}
}

// badgeImageMarkdown draws a badge's image in post text, as the badge plugin's notices do.
func badgeImageMarkdown(b *badgesmodel.Badge) string {
	switch b.ImageType {
	case badgesmodel.ImageTypeEmoji:
		return fmt.Sprintf(":%s: ", b.Image)
	case badgesmodel.ImageTypeAbsoluteURL:
		return fmt.Sprintf("![icon](%s) ", b.Image)
	}
	return ""
}

// notifyRecognitionBadge posts the badge plugin's channel notice in every channel subscribed to
// the badge's type and records each post so cancelling removes it. Unlike notifyGrant it sends
// the recipient no DM: the recognition card is the news (FR-019).
func (p *Plugin) notifyRecognitionBadge(r *sqlstore.Recognition, badge *badgesmodel.Badge, granter, granted *model.User) {
	subs, err := p.store.GetTypeSubscriptions(badge.Type)
	if err != nil {
		p.mm.Log.Warn("Failed to get badge subscriptions", "badge_type", string(badge.Type), "error", err.Error())
		return
	}
	tr := p.serverT()
	image := badgeImageMarkdown(badge)
	attachment := model.MessageAttachment{
		Title: tr("badges.server.notify.channel.title", image),
		Text:  tr("badges.server.notify.channel.text", granter.Username, granted.Username, image, badge.Name),
	}
	for _, channelID := range subs {
		post := &model.Post{UserId: p.BotUserID, ChannelId: channelID}
		model.ParseMessageAttachment(post, []*model.MessageAttachment{&attachment})
		if err := p.mm.Post.CreatePost(post); err != nil {
			p.mm.Log.Error("Failed to post a recognition badge notice", "recognition_id", r.ID, "channel_id", channelID, "error", err.Error())
			continue
		}
		p.recordRecognitionPost(r.ID, post.Id, sqlstore.RecognitionPostBadgeNotice, granted.Id)
	}
}

// badgeLine is the card post's line naming the badge, in the server language.
func (p *Plugin) badgeLine(b *badgesmodel.Badge) string {
	return p.serverT()("badges.server.rr.post.badge", badgeText(&recognitionStateBadge{Name: b.Name, Image: b.Image, ImageType: string(b.ImageType)}))
}
