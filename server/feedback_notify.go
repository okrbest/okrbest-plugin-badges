package main

import (
	"strings"

	"github.com/mattermost/mattermost/server/public/model"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// Bot DMs of peer feedback (specs/025-peer-feedback/contracts/messages.md). They are event
// notifications and skip the notification gate (research R7). A failed DM changes nothing and
// logs only the request or feedback ID, never who wrote to whom or what (FR-021).

// feedbackRequestPostType is the post type of a request DM, drawn by the webapp as a card with an
// answer button (research R7).
const feedbackRequestPostType = "custom_rr_feedback_request"

// Kinds of a request DM.
const (
	feedbackKindRequest  = "request"
	feedbackKindReminder = "reminder"
)

// quietMentions keeps a mention in text someone wrote from notifying anyone.
func quietMentions(text string) string { return strings.ReplaceAll(text, "@", "@\u200b") }

// feedbackDateLabel writes a day without its year: "1월 8일", "Jan 8".
func (p *Plugin) feedbackDateLabel(user *model.User, d civilDate) string {
	return d.time().Format(p.tForUser(user)("badges.server.rr.feedback.date_layout"))
}

// notifyFeedbackRequest sends each person asked a request DM in their language.
func (p *Plugin) notifyFeedbackRequest(r *sqlstore.FeedbackRequest, due civilDate) {
	requester, appErr := p.API.GetUser(r.RequesterID)
	if appErr != nil || requester == nil {
		p.mm.Log.Warn("Failed to read the requester of a feedback request", "request_id", r.ID)
		return
	}
	source := ""
	if r.SourcePostID != nil {
		source = p.permalink(r.TeamID, *r.SourcePostID)
	}
	for _, id := range r.UserIDs {
		user, appErr := p.API.GetUser(id)
		if appErr != nil || user == nil {
			p.mm.Log.Warn("Failed to read a person asked for feedback", "request_id", r.ID)
			continue
		}
		t := p.tForUser(user)
		lines := []string{
			t("badges.server.rr.feedback.dm.request", requester.Username, quietMentions(r.Topic)),
			t("badges.server.rr.feedback.dm.request_due", p.feedbackDateLabel(user, due)),
		}
		if source != "" {
			lines = append(lines, t("badges.server.rr.feedback.dm.source", source))
		}
		post := &model.Post{Type: feedbackRequestPostType, Message: strings.Join(lines, "\n")}
		post.AddProp("from_plugin", true)
		post.AddProp("rr_feedback_request_id", r.ID)
		post.AddProp("rr_feedback_kind", feedbackKindRequest)
		if err := p.mm.Post.DM(p.BotUserID, id, post); err != nil {
			p.mm.Log.Warn("Failed to send a feedback request DM", "request_id", r.ID, "error", err.Error())
		}
	}
}
