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
		p.sendFeedbackRequestPost(r, id, feedbackKindRequest, strings.Join(lines, "\n"))
	}
}

// sendFeedbackRequestPost sends userID a request card of the kind, with an answer button.
func (p *Plugin) sendFeedbackRequestPost(r *sqlstore.FeedbackRequest, userID, kind, message string) {
	post := &model.Post{Type: feedbackRequestPostType, Message: message}
	post.AddProp("from_plugin", true)
	post.AddProp("rr_feedback_request_id", r.ID)
	post.AddProp("rr_feedback_kind", kind)
	post.AddProp("rr_feedback_team_id", r.TeamID)
	if err := p.mm.Post.DM(p.BotUserID, userID, post); err != nil {
		p.mm.Log.Warn("Failed to send a feedback request DM", "request_id", r.ID, "kind", kind, "error", err.Error())
	}
}

// notifyFeedback sends the receiver what they got: the giver and topic in the line keyed by key,
// then the strengths and, when there are any, the suggestions. Feedback with no topic uses the
// line keyed by untitledKey, which names the giver only.
func (p *Plugin) notifyFeedback(f *sqlstore.Feedback, key, untitledKey string) {
	giver, appErr := p.API.GetUser(f.GiverID)
	receiver, appErr2 := p.API.GetUser(f.ReceiverID)
	if appErr != nil || appErr2 != nil || giver == nil || receiver == nil {
		p.mm.Log.Warn("Failed to read the people of a feedback", "feedback_id", f.ID)
		return
	}
	t := p.tForUser(receiver)
	first := t(untitledKey, giver.Username)
	if f.Topic != "" {
		first = t(key, giver.Username, quietMentions(f.Topic))
	}
	lines := []string{
		first,
		"",
		t("badges.server.rr.feedback.dm.strengths"),
		quote(quietMentions(f.Strengths)),
	}
	if f.Suggestions != "" {
		lines = append(lines, "", t("badges.server.rr.feedback.dm.suggestions"), quote(quietMentions(f.Suggestions)))
	}
	if err := p.mm.Post.DM(p.BotUserID, receiver.Id, &model.Post{Message: strings.Join(lines, "\n")}); err != nil {
		p.mm.Log.Warn("Failed to send a feedback DM", "feedback_id", f.ID, "error", err.Error())
	}
}
