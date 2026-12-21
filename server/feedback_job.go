package main

import (
	"time"

	"github.com/mattermost/mattermost/server/public/model"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// The daily job of peer feedback (specs/025-peer-feedback/research.md R5, R6): on the due day it
// reminds the people who have not answered, and the day after it closes the request and tells the
// requester. Each request is claimed before its messages go out, so they go out once. A DM that
// fails is not sent again (R6). Logs carry the request ID only (FR-021).

// feedbackKind is the scheduled job's kind. Its DMs are event notices about requests people made
// or were asked, not personal notifications, so they do not go through the notification gate.
const feedbackKind = "feedback"

func feedbackJob() NotificationJob {
	return NotificationJob{
		Kind:     feedbackKind,
		Schedule: Daily{Hour: 9},
		Run:      func(p *Plugin, teamID, _ string) error { return p.runFeedback(teamID) },
	}
}

// runFeedback reminds, then closes. A claim that fails returns an error, which makes the runner
// try the day again; what was claimed is not claimed again.
func (p *Plugin) runFeedback(teamID string) error {
	settings, err := p.store.GetTeamRecognitionSettings(teamID)
	if err != nil {
		return err
	}
	clock, err := newAwardClock(settings)
	if err != nil {
		return err
	}
	startOfToday := time.Date(clock.today.Year, clock.today.Month, clock.today.Day, 0, 0, 0, 0, clock.loc).UnixMilli()
	reminders, err := p.store.ClaimFeedbackReminders(teamID, clock.today.String(), startOfToday, clock.now)
	if err != nil {
		return err
	}
	p.remindFeedback(reminders)
	closed, err := p.store.ClaimFeedbackClosing(teamID, clock.now)
	if err != nil {
		return err
	}
	p.notifyFeedbackClosed(closed)
	return nil
}

// feedbackAsksOf groups the asks of the requests by request. On an error it logs and returns nil:
// the requests are claimed, and their messages are not tried again (R6).
func (p *Plugin) feedbackAsksOf(requests []*sqlstore.FeedbackRequest) map[string][]sqlstore.FeedbackAsk {
	if len(requests) == 0 {
		return nil
	}
	ids := make([]string, 0, len(requests))
	for _, r := range requests {
		ids = append(ids, r.ID)
	}
	asks, err := p.store.FeedbackAsks(ids)
	if err != nil {
		p.mm.Log.Warn("Failed to read who was asked for feedback", "request_id", ids[0], "error", err.Error())
		return nil
	}
	out := map[string][]sqlstore.FeedbackAsk{}
	for _, a := range asks {
		out[a.RequestID] = append(out[a.RequestID], a)
	}
	return out
}

// remindFeedback sends each active person who has not answered a reminder card.
func (p *Plugin) remindFeedback(requests []*sqlstore.FeedbackRequest) {
	asks := p.feedbackAsksOf(requests)
	for _, r := range requests {
		if !p.activeCelebrationMember(r.TeamID, r.RequesterID) {
			continue
		}
		requester, appErr := p.API.GetUser(r.RequesterID)
		if appErr != nil || requester == nil {
			p.mm.Log.Warn("Failed to read the requester of a feedback request", "request_id", r.ID)
			continue
		}
		for _, a := range asks[r.ID] {
			if a.Answered || !p.activeCelebrationMember(r.TeamID, a.UserID) {
				continue
			}
			user, appErr := p.API.GetUser(a.UserID)
			if appErr != nil || user == nil {
				p.mm.Log.Warn("Failed to read a person asked for feedback", "request_id", r.ID)
				continue
			}
			message := p.tForUser(user)("badges.server.rr.feedback.dm.reminder", requester.Username, quietMentions(r.Topic))
			p.sendFeedbackRequestPost(r, a.UserID, feedbackKindReminder, message)
		}
	}
}

// notifyFeedbackClosed tells each active requester how many of the people asked answered.
func (p *Plugin) notifyFeedbackClosed(requests []*sqlstore.FeedbackRequest) {
	asks := p.feedbackAsksOf(requests)
	for _, r := range requests {
		list, ok := asks[r.ID]
		if !ok || !p.activeCelebrationMember(r.TeamID, r.RequesterID) {
			continue
		}
		requester, appErr := p.API.GetUser(r.RequesterID)
		if appErr != nil || requester == nil {
			p.mm.Log.Warn("Failed to read the requester of a feedback request", "request_id", r.ID)
			continue
		}
		answered := 0
		for _, a := range list {
			if a.Answered {
				answered++
			}
		}
		message := p.tForUser(requester)("badges.server.rr.feedback.dm.closed", quietMentions(r.Topic), len(list), answered)
		if err := p.mm.Post.DM(p.BotUserID, r.RequesterID, &model.Post{Message: message}); err != nil {
			p.mm.Log.Warn("Failed to send a feedback result DM", "request_id", r.ID, "error", err.Error())
		}
	}
}
