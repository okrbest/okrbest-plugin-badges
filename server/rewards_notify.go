package main

import (
	"strings"

	"github.com/mattermost/mattermost/server/public/model"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// Redemption DMs (specs/018-reward-redemption/contracts/messages.md). They skip the notification
// gate and its daily cap: the person started the exchange (research R11). A failed DM changes
// nothing and logs only the request ID and the kind of message, never an item, price or points.

// redemptionDM sends text to userID, logging a failure.
func (p *Plugin) redemptionDM(userID, text, redemptionID, kind string) {
	if err := p.mm.Post.DM(p.BotUserID, userID, &model.Post{Message: text}); err != nil {
		p.mm.Log.Warn("Failed to send a redemption DM", "redemption_id", redemptionID, "kind", kind, "error", err.Error())
	}
}

// redemptionsTabLink is the address of the requests tab of the team's recognition admin screen.
func (p *Plugin) redemptionsTabLink(teamID string) string {
	teamName := teamID
	if team, appErr := p.API.GetTeam(teamID); appErr == nil && team != nil {
		teamName = team.Name
	}
	siteURL := ""
	if cfg := p.API.GetConfig(); cfg != nil && cfg.ServiceSettings.SiteURL != nil {
		siteURL = strings.TrimRight(*cfg.ServiceSettings.SiteURL, "/")
	}
	return siteURL + "/" + teamName + "/" + manifest.Id + "/admin?tab=redemptions"
}

// notifyRedemptionRequested tells the requester what they asked for and what is left, and each
// handler who asked for what (FR-021, FR-022).
func (p *Plugin) notifyRedemptionRequested(r *sqlstore.Redemption, redeemable int, handlers []string) {
	requester, appErr := p.API.GetUser(r.UserID)
	if appErr != nil || requester == nil {
		p.mm.Log.Warn("Failed to get the requester of a redemption", "redemption_id", r.ID)
		return
	}
	p.redemptionDM(r.UserID, p.tForUser(requester)("badges.server.rr.reward.dm.requested", r.RewardName, r.Price, redeemable),
		r.ID, "requested")

	name := p.displayName(requester)
	link := p.redemptionsTabLink(r.TeamID)
	for _, id := range handlers {
		tr := p.userT(id)
		p.redemptionDM(id, tr("badges.server.rr.reward.dm.new_request", name, r.RewardName, r.Price, link), r.ID, "new_request")
	}
}

// notifyRedemptionHandled tells the requester their request was approved, rejected, fulfilled or
// canceled,
// quoting the note, the reason or how to get the item under the message (FR-021).
func (p *Plugin) notifyRedemptionHandled(r *sqlstore.Redemption) {
	tr := p.userT(r.UserID)
	var lines []string
	switch r.Status {
	case sqlstore.RedemptionApproved:
		lines = append(lines, tr("badges.server.rr.reward.dm.approved", r.RewardName))
		if r.DecisionNote != nil {
			lines = append(lines, quote(tr("badges.server.rr.reward.dm.note", *r.DecisionNote)))
		}
	case sqlstore.RedemptionRejected:
		lines = append(lines, tr("badges.server.rr.reward.dm.rejected", r.RewardName, r.Price))
		if r.DecisionNote != nil {
			lines = append(lines, quote(tr("badges.server.rr.reward.dm.reason", *r.DecisionNote)))
		}
	case sqlstore.RedemptionFulfilled:
		lines = append(lines, tr("badges.server.rr.reward.dm.fulfilled", r.RewardName))
		if r.FulfillMemo != nil {
			lines = append(lines, quote(tr("badges.server.rr.reward.dm.note", *r.FulfillMemo)))
		}
		if reward, err := p.store.GetReward(r.TeamID, r.RewardID); err == nil && strings.TrimSpace(reward.FulfillNote) != "" {
			lines = append(lines, quote(tr("badges.server.rr.reward.dm.fulfill_note", reward.FulfillNote)))
		}
	case sqlstore.RedemptionCancelled:
		lines = append(lines, tr("badges.server.rr.reward.dm.cancelled", r.RewardName, r.Price))
	default:
		return
	}
	p.redemptionDM(r.UserID, strings.Join(lines, "\n"), r.ID, r.Status)
}
