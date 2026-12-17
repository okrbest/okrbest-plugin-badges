package main

import (
	"strings"

	"github.com/mattermost/mattermost/server/public/model"

	"github.com/larkox/mattermost-plugin-badges/server/i18n"
	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// Texts of recognition posts, notices and confirmations
// (specs/008-recognition-send/contracts/messages.md).

// quote turns every line of text into a Markdown quote line.
func quote(text string) string {
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		lines[i] = "> " + line
	}
	return strings.Join(lines, "\n")
}

// valuesLine lists values as ":emoji: name", separated by middle dots.
func valuesLine(values []*sqlstore.CompanyValue) string {
	parts := make([]string, 0, len(values))
	for _, v := range values {
		if v.Emoji != "" {
			parts = append(parts, ":"+v.Emoji+": "+v.Name)
		} else {
			parts = append(parts, v.Name)
		}
	}
	return strings.Join(parts, " · ")
}

func mentions(usernames []string) string {
	out := make([]string, 0, len(usernames))
	for _, u := range usernames {
		out = append(out, "@"+u)
	}
	return strings.Join(out, " ")
}

// publicPostMessage is the text of a public recognition post, in the server language. It
// mentions the recipients, which notifies those who are members of the channel.
// points adds the points each recipient got, when above 0 (specs/017-points-foundation FR-018).
func publicPostMessage(tr i18n.Func, usernames []string, message string, values []*sqlstore.CompanyValue, sourceLink string, points int) string {
	lines := []string{tr("badges.server.rr.post.headline", mentions(usernames)), quote(message)}
	if len(values) > 0 {
		lines = append(lines, valuesLine(values))
	}
	if points > 0 {
		lines = append(lines, tr("badges.server.rr.post.points", points))
	}
	if sourceLink != "" {
		lines = append(lines, tr("badges.server.rr.post.source", sourceLink))
	}
	return strings.Join(lines, "\n")
}

// publicRecipientDM tells a recipient outside the posting channel about a public recognition,
// in the recipient's language. restricted adds that the channel must be joined to see the post.
func publicRecipientDM(tr i18n.Func, senderName, postLink, message string, restricted bool, points int) string {
	lines := []string{tr("badges.server.rr.dm.public", senderName, postLink), quote(message)}
	if points > 0 {
		lines = append(lines, tr("badges.server.rr.dm.points", points))
	}
	if restricted {
		lines = append(lines, tr("badges.server.rr.dm.public_restricted"))
	}
	return strings.Join(lines, "\n")
}

// cosignNotice tells a recipient who cosigned their recognition, naming the latest cosigner
// (contracts/messages.md). others is the number of the other cosigners.
func cosignNotice(tr i18n.Func, latestName string, others int, cardLink string) string {
	if others == 0 {
		return tr("badges.server.rr.dm.cosign_one", latestName, cardLink)
	}
	return tr("badges.server.rr.dm.cosign_many", latestName, others, cardLink)
}

// publicConfirmation tells the sender where the recognition was posted.
func publicConfirmation(tr i18n.Func, postLink string, partialNotify bool) string {
	text := tr("badges.server.rr.send.done_public", postLink)
	if partialNotify {
		text += " " + tr("badges.server.rr.send.partial_notify")
	}
	return text
}

// privateRecipientDM carries a thank-you message to one recipient, in the recipient's language.
// It does not name the other recipients (contracts/messages.md).
func privateRecipientDM(tr i18n.Func, senderName, message string, values []*sqlstore.CompanyValue, sourceLink string, points int) string {
	lines := []string{tr("badges.server.rr.dm.private", senderName), quote(message)}
	if points > 0 {
		lines = append(lines, tr("badges.server.rr.dm.points", points))
	}
	if len(values) > 0 {
		lines = append(lines, valuesLine(values))
	}
	if sourceLink != "" {
		lines = append(lines, tr("badges.server.rr.post.source", sourceLink))
	}
	return strings.Join(lines, "\n")
}

// privateSenderCopy is the sender's copy of a thank-you message, in the sender's language. It
// names the recipients by display name without @, so it notifies no one (contracts/messages.md).
func privateSenderCopy(tr i18n.Func, recipientNames []string, message string, values []*sqlstore.CompanyValue, sourceLink string, points int) string {
	named := make([]string, 0, len(recipientNames))
	for _, name := range recipientNames {
		named = append(named, tr("badges.server.rr.name", name))
	}
	lines := []string{tr("badges.server.rr.dm.private_copy", strings.Join(named, ", ")), quote(message)}
	if len(values) > 0 {
		lines = append(lines, valuesLine(values))
	}
	if points > 0 {
		lines = append(lines, tr("badges.server.rr.post.points", points))
	}
	if sourceLink != "" {
		lines = append(lines, tr("badges.server.rr.post.source", sourceLink))
	}
	return strings.Join(lines, "\n")
}

// privateConfirmation tells the sender how many people got the thank-you message.
func privateConfirmation(tr i18n.Func, count int, partialNotify bool) string {
	text := tr("badges.server.rr.send.done_private", count)
	if partialNotify {
		text += " " + tr("badges.server.rr.send.partial_notify")
	}
	return text
}

// permalink returns the link to a post as seen from the team.
func (p *Plugin) permalink(teamID, postID string) string {
	teamName := teamID
	if team, appErr := p.API.GetTeam(teamID); appErr == nil && team != nil {
		teamName = team.Name
	}
	return p.permalinkInTeam(teamName, postID)
}

// permalinkInTeam returns the link to a post in the team named teamName.
func (p *Plugin) permalinkInTeam(teamName, postID string) string {
	siteURL := ""
	if cfg := p.API.GetConfig(); cfg != nil && cfg.ServiceSettings.SiteURL != nil {
		siteURL = strings.TrimRight(*cfg.ServiceSettings.SiteURL, "/")
	}
	return siteURL + "/" + teamName + "/pl/" + postID
}

// displayName names a user the way the server's teammate name display setting says.
func (p *Plugin) displayName(u *model.User) string {
	if cfg := p.API.GetConfig(); cfg != nil && cfg.TeamSettings.TeammateNameDisplay != nil {
		return u.GetDisplayName(*cfg.TeamSettings.TeammateNameDisplay)
	}
	return u.GetDisplayName(model.ShowUsername)
}
