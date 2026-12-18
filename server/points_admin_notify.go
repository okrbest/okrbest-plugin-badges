package main

import (
	"strings"

	"github.com/mattermost/mattermost/server/public/model"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// notifyAdjustment tells the person who changed their points, by how much, why and what they
// have now (FR-009, specs/019-audit-adjustment/contracts/messages.md). It skips the notification
// gate and its daily cap like the redemption DMs. A failed DM changes nothing and logs only the
// person and the kind, never an amount, a balance or the reason (FR-019).
func (p *Plugin) notifyAdjustment(a *sqlstore.Adjustment) {
	kind, key, amount := "increased", "badges.server.rr.adjust.dm.increased", a.Delta
	if a.Delta < 0 {
		kind, key, amount = "decreased", "badges.server.rr.adjust.dm.decreased", -a.Delta
	}
	name := a.ActorID
	if actor, appErr := p.API.GetUser(a.ActorID); appErr == nil && actor != nil {
		name = p.displayName(actor)
	}
	tr := p.userT(a.UserID)
	text := strings.Join([]string{
		tr(key, name, amount, a.BalanceAfter),
		quote(tr("badges.server.rr.adjust.dm.reason", a.Reason)),
	}, "\n")
	if err := p.mm.Post.DM(p.BotUserID, a.UserID, &model.Post{Message: text}); err != nil {
		p.mm.Log.Warn("Failed to send an adjustment DM", "user_id", a.UserID, "kind", kind, "error", err.Error())
	}
}
