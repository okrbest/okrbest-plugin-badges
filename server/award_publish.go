package main

import (
	"errors"
	"strings"

	"github.com/mattermost/mattermost/server/public/model"

	"github.com/larkox/mattermost-plugin-badges/badgesmodel"
	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// Award cards: a public recognition by the bot for each winner of a cycle
// (specs/023-award-programs/research.md R7, R8). No log or error here carries a nomination.

// maxAwardCardReasons is how many reasons a card quotes.
const maxAwardCardReasons = 10

// publishAwardCycle posts the cards of the cycle's winners that are not out yet. It returns how
// many are still not out; without a recognition channel that is not an error.
func (p *Plugin) publishAwardCycle(c *sqlstore.AwardCycle, now int64) (int, error) {
	winners, err := p.store.AwardWinners([]string{c.ID})
	if err != nil {
		return 0, err
	}
	waiting := []*sqlstore.AwardWinner{}
	for _, w := range winners {
		if w.PostedAt == nil {
			waiting = append(waiting, w)
		}
	}
	if len(waiting) == 0 {
		return 0, nil
	}
	settings, err := p.store.GetTeamRecognitionSettings(c.TeamID)
	if err != nil {
		return len(waiting), err
	}
	channelID, err := p.awardChannel(settings)
	if err != nil || channelID == "" {
		return len(waiting), err
	}
	nominations, err := p.store.AwardNominations(c.ID)
	if err != nil {
		return len(waiting), err
	}
	unposted := 0
	var failed awardFailures
	for _, w := range waiting {
		if err := p.publishAwardCard(c, w, channelID, nominations, now); err != nil {
			unposted++
			failed.add("card", w.RecognitionID, err)
		}
	}
	return unposted, failed.err()
}

// publishAwardCard makes one winner's card. Each step looks at what an earlier try left, so a try
// that stopped halfway goes on from there. Only a server that stops between posting and linking
// the post can leave a second post.
func (p *Plugin) publishAwardCard(c *sqlstore.AwardCycle, w *sqlstore.AwardWinner, channelID string, nominations []*sqlstore.Nomination, now int64) error {
	unlock, err := p.lockRecognition(w.RecognitionID)
	if err != nil {
		return err
	}
	defer unlock()
	if done, err := p.awardCardOut(w); err != nil || done {
		return err
	}
	winner, err := p.mm.User.Get(w.UserID)
	if err != nil {
		return errors.New("failed to get the winner")
	}
	badge, err := p.store.GetBadge(badgesmodel.BadgeID(c.BadgeID))
	if errors.Is(err, sqlstore.ErrBadgeNotFound) {
		badge, err = nil, nil
	}
	if err != nil {
		return err
	}

	r, err := p.store.GetRecognition(w.RecognitionID)
	if errors.Is(err, sqlstore.ErrRecognitionNotFound) {
		r, err = p.storeAwardRecognition(c, w, badge, nominations, now)
	}
	if err != nil {
		return err
	}
	if r.PostID == nil {
		if err = p.postAwardCard(c, w, r, winner, badge, channelID); err != nil {
			return err
		}
	}
	if badge != nil {
		if err = p.giveAwardBadge(r, badge, winner, now); err != nil {
			return err
		}
	}
	if err = p.store.MarkAwardPosted(w.RecognitionID, now); err != nil {
		return err
	}
	p.tellAwardWinner(c, w, r, winner)
	p.publishRecognitionChanged(r)
	return nil
}

// awardCardOut reports whether another call posted the card while this one waited for the lock.
func (p *Plugin) awardCardOut(w *sqlstore.AwardWinner) (bool, error) {
	winners, err := p.store.AwardWinners([]string{w.CycleID})
	for _, one := range winners {
		if one.RecognitionID == w.RecognitionID && one.PostedAt != nil {
			return true, nil
		}
	}
	return false, err
}

func (p *Plugin) storeAwardRecognition(c *sqlstore.AwardCycle, w *sqlstore.AwardWinner, badge *badgesmodel.Badge, nominations []*sqlstore.Nomination, now int64) (*sqlstore.Recognition, error) {
	r := sqlstore.Recognition{
		ID: w.RecognitionID, TeamID: c.TeamID, SenderID: p.BotUserID, Message: p.awardReasons(nominations, w.UserID),
		Visibility: sqlstore.RecognitionPublic, CreatedAt: now, RecipientIDs: []string{w.UserID},
	}
	if badge != nil {
		r.BadgeID = model.NewPointer(string(badge.ID))
	}
	r.RecipientOrg = p.recipientOrgRecords(c.TeamID, p.BotUserID, r.RecipientIDs)
	return &r, p.store.CreateRecognition(r, r.RecipientIDs, nil)
}

// awardReasons is the card's message: why people nominated the winner, the first ones first.
func (p *Plugin) awardReasons(nominations []*sqlstore.Nomination, winnerID string) string {
	lookups := newStateLookups()
	parts := []string{}
	more := 0
	for _, n := range nominations {
		switch {
		case n.NomineeID != winnerID:
		case len(parts) == maxAwardCardReasons:
			more++
		default:
			parts = append(parts, n.Reason+"\n— "+p.lookupUser(lookups, n.NominatorID).DisplayName)
		}
	}
	if more > 0 {
		parts = append(parts, p.serverT()("badges.server.rr.awards.card.more", more))
	}
	return strings.Join(parts, "\n\n")
}

// postAwardCard posts the card and links it to the recognition. A post that cannot be linked is
// deleted, so that the next try posts a new one.
func (p *Plugin) postAwardCard(c *sqlstore.AwardCycle, w *sqlstore.AwardWinner, r *sqlstore.Recognition, winner *model.User, badge *badgesmodel.Badge, channelID string) error {
	// The bot may notify a whole channel where the author of a reason may not.
	reasons := strings.ReplaceAll(r.Message, "@", "@\u200b")
	lines := []string{p.serverT()("badges.server.rr.awards.card.post", winner.Username, c.Name)}
	if onPost, _ := p.pointsShown(c.TeamID, w.BonusPoints); onPost > 0 {
		lines = append(lines, p.serverT()("badges.server.rr.awards.card.bonus", onPost))
	}
	lines = append(lines, quote(reasons))
	if badge != nil {
		lines = append(lines, p.badgeLine(badge))
	}
	post := &model.Post{UserId: p.BotUserID, ChannelId: channelID, Type: recognitionPostType, Message: strings.Join(lines, "\n")}
	post.AddProp("from_plugin", true)
	post.AddProp("rr_recognition_id", r.ID)
	if err := p.mm.Post.CreatePost(post); err != nil {
		return err
	}
	if err := p.store.SetRecognitionPost(r.ID, channelID, post.Id); err != nil {
		if delErr := p.mm.Post.DeletePost(post.Id); delErr != nil {
			p.mm.Log.Error("Failed to delete an award card that could not be linked", "recognition_id", r.ID, "post_id", post.Id, "error", delErr.Error())
		}
		return err
	}
	r.ChannelID, r.PostID = &channelID, &post.Id
	p.recordRecognitionPost(r.ID, post.Id, sqlstore.RecognitionPostCard, "")
	return nil
}

// giveAwardBadge gives the winner the badge once. Someone who already holds a badge that cannot
// be given twice keeps the one they have.
func (p *Plugin) giveAwardBadge(r *sqlstore.Recognition, badge *badgesmodel.Badge, winner *model.User, now int64) error {
	given, err := p.store.RecognitionBadgeGiven(r.ID, winner.Id)
	if err != nil || given {
		return err
	}
	granted, err := p.store.GrantRecognitionBadge(badge.ID, winner.Id, p.BotUserID, r.ID, now)
	if err != nil || !granted {
		return err
	}
	bot, err := p.mm.User.Get(p.BotUserID)
	if err != nil {
		p.mm.Log.Warn("Failed to announce the badge of an award", "recognition_id", r.ID, "error", err.Error())
		return nil
	}
	p.notifyRecognitionBadge(r, badge, bot, winner)
	return nil
}

// tellAwardWinner sends a winner who is not in the channel a DM; the mention tells the others.
// A paid bonus is told in the DM whatever the card shows (024 FR-018).
func (p *Plugin) tellAwardWinner(c *sqlstore.AwardCycle, w *sqlstore.AwardWinner, r *sqlstore.Recognition, winner *model.User) {
	if p.isChannelMember(*r.ChannelID, winner.Id) {
		return
	}
	t := p.tForUser(winner)
	message := t("badges.server.rr.awards.dm.won", c.Name, p.permalink(c.TeamID, *r.PostID))
	if _, inDM := p.pointsShown(c.TeamID, w.BonusPoints); inDM > 0 {
		message += "\n" + t("badges.server.rr.awards.card.bonus", inDM)
	}
	dm := &model.Post{Message: message}
	if err := p.mm.Post.DM(p.BotUserID, winner.Id, dm); err != nil {
		p.mm.Log.Warn("Failed to tell a winner about their award", "recognition_id", r.ID, "error", err.Error())
		return
	}
	p.recordRecognitionPost(r.ID, dm.Id, sqlstore.RecognitionPostNoticeDM, winner.Id)
}
