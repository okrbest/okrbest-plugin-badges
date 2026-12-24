package main

import (
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/mattermost/mattermost/server/public/model"

	"github.com/larkox/mattermost-plugin-badges/badgesmodel"
	"github.com/larkox/mattermost-plugin-badges/server/i18n"
	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// Limits on what a recognition holds (spec FR-003, FR-004, FR-005).
const (
	maxRecipients    = 10
	minMessageLength = 10
	maxMessageLength = 1000
	maxValues        = 3
)

// Dialog fields a send issue can belong to. An issue without a field is about the request as a whole.
const (
	sendFieldRecipients = "recipients"
	sendFieldMessage    = "message"
	sendFieldValues     = "values"
	sendFieldPoints     = "points"
)

// sendIssue is one reason a recognition cannot be sent: a message key, its arguments, and the
// dialog field it belongs to (specs/008-recognition-send/contracts/command.md).
type sendIssue struct {
	field string
	key   string
	args  []any
}

// renderSendIssues translates issues into one text per dialog field and a list of texts that
// belong to no field.
func renderSendIssues(tr i18n.Func, issues []sendIssue) (fields map[string]string, general []string) {
	fields = map[string]string{}
	for _, issue := range issues {
		text := tr(issue.key, issue.args...)
		if issue.field == "" {
			general = append(general, text)
			continue
		}
		if fields[issue.field] != "" {
			text = fields[issue.field] + " " + text
		}
		fields[issue.field] = text
	}
	return fields, general
}

// isActiveTeamMember reports whether the user belongs to the team, has not left it, and their
// account is not deactivated.
func (p *Plugin) isActiveTeamMember(teamID, userID string) bool {
	return p.accountInUse(userID) && p.hasTeamRow(teamID, userID)
}

// hasTeamRow reports whether the user belongs to the team and has not left it.
func (p *Plugin) hasTeamRow(teamID, userID string) bool {
	if teamID == "" {
		return false
	}
	tm, appErr := p.API.GetTeamMember(teamID, userID)
	return appErr == nil && tm != nil && tm.DeleteAt == 0
}

// canTakePart reports whether the user may send or receive recognitions in the team
// (research R9). Guests are checked by the caller, which reports them differently.
func (p *Plugin) canTakePart(teamID string, u *model.User) bool {
	return u != nil && u.DeleteAt == 0 && !u.IsBot && !u.IsGuest() && p.hasTeamRow(teamID, u.Id)
}

// checkSender loads the sender and checks that they may send recognitions in the team (FR-006, FR-017).
func (p *Plugin) checkSender(teamID, senderID string) (*model.User, *sendIssue) {
	sender, err := p.mm.User.Get(senderID)
	if err != nil {
		return nil, &sendIssue{key: "badges.server.rr.send.sender_not_allowed"}
	}
	if sender.IsGuest() {
		return nil, &sendIssue{key: "badges.server.rr.send.guest"}
	}
	if !p.canTakePart(teamID, sender) {
		return nil, &sendIssue{key: "badges.server.rr.send.sender_not_allowed"}
	}
	return sender, nil
}

// normalizeUsername turns "@Name " into "name".
func normalizeUsername(s string) string {
	return strings.ToLower(strings.TrimPrefix(strings.TrimSpace(s), "@"))
}

// checkRecipients resolves usernames to the recipients of a recognition, counting each person
// once (FR-003). It returns the users only when every one of them may be recognized.
func (p *Plugin) checkRecipients(teamID, senderID string, usernames []string) ([]*model.User, []sendIssue) {
	names := []string{}
	seen := map[string]bool{}
	for _, raw := range usernames {
		name := normalizeUsername(raw)
		if name == "" || seen[name] {
			continue
		}
		seen[name] = true
		names = append(names, name)
	}
	if len(names) == 0 {
		return nil, []sendIssue{{field: sendFieldRecipients, key: "badges.server.rr.send.recipients_required"}}
	}
	if len(names) > maxRecipients {
		return nil, []sendIssue{{field: sendFieldRecipients, key: "badges.server.rr.send.recipients_too_many", args: []any{maxRecipients}}}
	}

	users := make([]*model.User, 0, len(names))
	self := false
	refused := []string{}
	for _, name := range names {
		u, err := p.mm.User.GetByUsername(name)
		switch {
		case err == nil && u.Id == senderID:
			self = true
		case err != nil || !p.canTakePart(teamID, u):
			refused = append(refused, "@"+name)
		default:
			users = append(users, u)
		}
	}

	var issues []sendIssue
	if self {
		issues = append(issues, sendIssue{field: sendFieldRecipients, key: "badges.server.rr.send.recipient_self"})
	}
	if len(refused) > 0 {
		issues = append(issues, sendIssue{
			field: sendFieldRecipients, key: "badges.server.rr.send.recipient_not_allowed",
			args: []any{strings.Join(refused, ", ")},
		})
	}
	if len(issues) > 0 {
		return nil, issues
	}
	return users, nil
}

// checkMessage trims the message and checks its length in characters (FR-004).
func checkMessage(message string) (string, *sendIssue) {
	message = strings.TrimSpace(message)
	n := utf8.RuneCountInString(message)
	if n < minMessageLength {
		return message, &sendIssue{field: sendFieldMessage, key: "badges.server.rr.send.message_too_short", args: []any{minMessageLength}}
	}
	if n > maxMessageLength {
		return message, &sendIssue{field: sendFieldMessage, key: "badges.server.rr.send.message_too_long", args: []any{maxMessageLength}}
	}
	return message, nil
}

// Values of the dialog's destination field.
const (
	destinationOrg  = "org"
	destinationHere = "here"
)

// sendDestination is the channel a public recognition is posted in.
type sendDestination struct {
	channel *model.Channel
	// joinSender is set when the sender must join the recognition channel before posting.
	joinSender bool
	// restricted is set when people outside the channel cannot see the post.
	restricted bool
}

// recognitionChannel returns the team's recognition channel when it can be used (research R7).
func (p *Plugin) recognitionChannel(teamID string) *model.Channel {
	settings, err := p.store.GetTeamRecognitionSettings(teamID)
	if err != nil {
		p.mm.Log.Warn("Failed to get team recognition settings", "team_id", teamID, "error", err.Error())
		return nil
	}
	if settings.RecognitionChannelID == nil || *settings.RecognitionChannelID == "" {
		return nil
	}
	if !p.describeRecognitionChannel(teamID, *settings.RecognitionChannelID).Valid {
		return nil
	}
	ch, appErr := p.API.GetChannel(*settings.RecognitionChannelID)
	if appErr != nil {
		return nil
	}
	return ch
}

// writableChannel returns the channel when the sender may post in it: it exists, is not
// archived, belongs to the team or is a direct or group message, and the sender has create_post.
func (p *Plugin) writableChannel(teamID, senderID, channelID string) *model.Channel {
	if channelID == "" {
		return nil
	}
	ch, appErr := p.API.GetChannel(channelID)
	if appErr != nil || ch == nil || ch.DeleteAt != 0 {
		return nil
	}
	if ch.TeamId != teamID && !ch.IsGroupOrDirect() {
		return nil
	}
	if !p.API.HasPermissionToChannel(senderID, channelID, model.PermissionCreatePost) {
		return nil
	}
	return ch
}

func (p *Plugin) isChannelMember(channelID, userID string) bool {
	member, appErr := p.API.GetChannelMember(channelID, userID)
	return appErr == nil && member != nil
}

// chooseDestination picks the channel of a public recognition (FR-008, FR-009). hereID is the
// channel the sender started from; choice is the dialog's destination field.
func (p *Plugin) chooseDestination(teamID, senderID, hereID, choice string) (*sendDestination, *sendIssue) {
	if choice != destinationHere {
		if org := p.recognitionChannel(teamID); org != nil {
			return &sendDestination{channel: org, joinSender: !p.isChannelMember(org.Id, senderID)}, nil
		}
	}
	here := p.writableChannel(teamID, senderID, hereID)
	if here == nil {
		return nil, &sendIssue{key: "badges.server.rr.send.channel_not_writable"}
	}
	return &sendDestination{channel: here, restricted: here.Type != model.ChannelTypeOpen}, nil
}

// canChooseDestination reports whether the dialog offers a choice between the recognition
// channel and the current channel (FR-008).
func (p *Plugin) canChooseDestination(teamID, senderID, hereID string) bool {
	org := p.recognitionChannel(teamID)
	return org != nil && org.Id != hereID && p.writableChannel(teamID, senderID, hereID) != nil
}

// checkSourcePost loads the message being recognized and checks that the sender can read it
// and that it belongs to the team or to a direct or group message (FR-018, research R10).
func (p *Plugin) checkSourcePost(teamID, senderID, postID string) (*model.Post, *sendIssue) {
	notReadable := &sendIssue{key: "badges.server.rr.send.source_not_readable"}
	if postID == "" {
		return nil, notReadable
	}
	post, appErr := p.API.GetPost(postID)
	if appErr != nil || post == nil || post.DeleteAt != 0 {
		return nil, notReadable
	}
	ch, appErr := p.API.GetChannel(post.ChannelId)
	if appErr != nil || ch == nil {
		return nil, notReadable
	}
	if ch.TeamId != teamID && !ch.IsGroupOrDirect() {
		return nil, notReadable
	}
	if !p.API.HasPermissionToChannel(senderID, ch.Id, model.PermissionReadChannel) {
		return nil, notReadable
	}
	return post, nil
}

// sendRequest is a checked recognition, ready to be stored and delivered.
type sendRequest struct {
	teamID     string
	sender     *model.User
	recipients []*model.User
	message    string
	values     []*sqlstore.CompanyValue
	private    bool
	// hereChannelID is the channel the sender started from; the confirmation goes there.
	hereChannelID string
	// destination is the dialog's destination field: destinationOrg or destinationHere.
	destination string
	// sourcePost is the message being recognized, if any.
	sourcePost *model.Post
	// badge is given to every recipient of a public recognition, if any (009 FR-018).
	badge *badgesmodel.Badge
	// points go to each recipient; pointsLimit is set when the team has points on
	// (specs/017-points-foundation).
	points      int
	pointsLimit *sqlstore.PointsLimit
	// recognitionID is set once a public recognition is sent, for a caller that links to it
	// (specs/025-peer-feedback research R9).
	recognitionID string
}

func (req *sendRequest) recipientIDs() []string {
	ids := make([]string, 0, len(req.recipients))
	for _, u := range req.recipients {
		ids = append(ids, u.Id)
	}
	return ids
}

func (req *sendRequest) valueIDs() []string {
	ids := make([]string, 0, len(req.values))
	for _, v := range req.values {
		ids = append(ids, v.ID)
	}
	return ids
}

// storeRecognition saves the recognition with its recipients and values (FR-020).
func (p *Plugin) storeRecognition(req *sendRequest, visibility string) (*sqlstore.Recognition, *sendIssue) {
	r := sqlstore.Recognition{
		ID: model.NewId(), TeamID: req.teamID, SenderID: req.sender.Id, Message: req.message,
		Visibility: visibility, CreatedAt: model.GetMillis(),
	}
	if req.sourcePost != nil {
		r.SourcePostID = model.NewPointer(req.sourcePost.Id)
	}
	if req.badge != nil {
		r.BadgeID = model.NewPointer(string(req.badge.ID))
	}
	r.RecipientIDs = req.recipientIDs()
	r.RecipientOrg = p.recipientOrgRecords(req.teamID, req.sender.Id, r.RecipientIDs)
	r.Points, r.PointsLimit = req.points, req.pointsLimit
	err := p.store.CreateRecognition(r, r.RecipientIDs, req.valueIDs())
	var overAllowance *sqlstore.PointsAllowanceError
	if errors.As(err, &overAllowance) {
		return nil, &sendIssue{
			field: sendFieldPoints, key: "badges.server.rr.send.points_over_allowance",
			args: []any{overAllowance.Remaining, req.points * len(r.RecipientIDs)},
		}
	}
	if errors.Is(err, sqlstore.ErrPointsOverMax) && req.pointsLimit != nil {
		return nil, &sendIssue{field: sendFieldPoints, key: "badges.server.rr.send.points_over_max", args: []any{req.pointsLimit.PerRecipientMax}}
	}
	var notUsable *sqlstore.ValueNotUsableError
	if errors.As(err, &notUsable) {
		// A value was switched off after the sender chose it.
		name := "?"
		for _, v := range req.values {
			if v.ID == notUsable.ValueID {
				name = v.Name
			}
		}
		return nil, &sendIssue{field: sendFieldValues, key: "badges.server.rr.send.value_not_usable", args: []any{name}}
	}
	if err != nil {
		p.mm.Log.Error("Failed to store recognition", "team_id", req.teamID, "error", err.Error())
		return nil, &sendIssue{key: "badges.server.rr.send.post_failed"}
	}
	return &r, nil
}

// undoRecognition removes a recognition whose post could not be completed, with the post if
// one was made (FR-021, research R8).
func (p *Plugin) undoRecognition(recognitionID, postID string) {
	if postID != "" {
		if err := p.mm.Post.DeletePost(postID); err != nil {
			p.mm.Log.Error("Failed to delete the post of an undone recognition",
				"recognition_id", recognitionID, "post_id", postID, "error", err.Error())
		}
	}
	if err := p.store.DeleteRecognition(recognitionID, recognitionEditWindow); err != nil {
		p.mm.Log.Error("Failed to delete an undone recognition",
			"recognition_id", recognitionID, "post_id", postID, "error", err.Error())
	}
}

// lockNewRecognition holds a just-stored recognition until its posts are made, so a cancel, an
// edit or the delete hook waits for the sending to finish (SC-004). When the lock cannot be had
// the recognition is undone.
func (p *Plugin) lockNewRecognition(r *sqlstore.Recognition) (func(), *sendIssue) {
	unlock, err := p.lockRecognition(r.ID)
	if err != nil {
		p.mm.Log.Error("Failed to lock a new recognition", "recognition_id", r.ID, "error", err.Error())
		p.undoRecognition(r.ID, "")
		return nil, &sendIssue{key: "badges.server.rr.send.post_failed"}
	}
	return unlock, nil
}

// sendRecognition stores a checked recognition and delivers it. On success it confirms to the
// sender; on failure it returns the issue for the caller to show and leaves nothing behind.
func (p *Plugin) sendRecognition(req sendRequest) *sendIssue {
	if req.private {
		return p.sendPrivateRecognition(&req)
	}
	return p.sendPublicRecognition(&req)
}

func (p *Plugin) sendPublicRecognition(req *sendRequest) *sendIssue {
	dest, issue := p.chooseDestination(req.teamID, req.sender.Id, req.hereChannelID, req.destination)
	if issue != nil {
		return issue
	}
	if dest.joinSender {
		if _, appErr := p.API.AddChannelMember(dest.channel.Id, req.sender.Id); appErr != nil {
			p.mm.Log.Warn("Failed to add the sender to the recognition channel",
				"channel_id", dest.channel.Id, "user_id", req.sender.Id, "error", appErr.Error())
			return &sendIssue{key: "badges.server.rr.send.join_failed"}
		}
	}

	r, issue := p.storeRecognition(req, sqlstore.RecognitionPublic)
	if issue != nil {
		return issue
	}
	unlock, issue := p.lockNewRecognition(r)
	if issue != nil {
		return issue
	}
	defer unlock()

	usernames := make([]string, 0, len(req.recipients))
	for _, u := range req.recipients {
		usernames = append(usernames, u.Username)
	}
	sourceLink := ""
	if req.sourcePost != nil {
		sourceLink = p.permalink(req.teamID, req.sourcePost.Id)
	}
	onPost, _ := p.pointsShown(req.teamID, req.points)
	message := publicPostMessage(p.serverT(), usernames, req.message, req.values, sourceLink, onPost)
	if req.badge != nil {
		message += "\n" + p.badgeLine(req.badge)
	}
	post := &model.Post{
		UserId:    req.sender.Id,
		ChannelId: dest.channel.Id,
		Message:   message,
		Type:      recognitionPostType,
	}
	post.AddProp("from_plugin", true)
	post.AddProp("rr_recognition_id", r.ID)
	if err := p.mm.Post.CreatePost(post); err != nil {
		p.mm.Log.Error("Failed to post recognition", "recognition_id", r.ID, "channel_id", dest.channel.Id, "error", err.Error())
		p.undoRecognition(r.ID, "")
		return &sendIssue{key: "badges.server.rr.send.post_failed"}
	}
	if err := p.store.SetRecognitionPost(r.ID, dest.channel.Id, post.Id); err != nil {
		p.mm.Log.Error("Failed to link recognition to its post", "recognition_id", r.ID, "post_id", post.Id, "error", err.Error())
		p.undoRecognition(r.ID, post.Id)
		return &sendIssue{key: "badges.server.rr.send.post_failed"}
	}

	r.ChannelID, r.PostID = model.NewPointer(dest.channel.Id), model.NewPointer(post.Id)
	p.recordRecognitionPost(r.ID, post.Id, sqlstore.RecognitionPostCard, "")
	p.grantRecognitionBadge(r, req)

	postLink := p.permalink(req.teamID, post.Id)
	if req.sourcePost != nil {
		if replyID := p.replyInSourceThread(req, r.ID, postLink, dest.channel.Id); replyID != "" {
			p.recordRecognitionPost(r.ID, replyID, sqlstore.RecognitionPostReply, "")
		}
	}
	senderName := p.displayName(req.sender)
	_, inDM := p.pointsShown(req.teamID, req.points)
	partial := false
	for _, u := range req.recipients {
		if p.isChannelMember(dest.channel.Id, u.Id) {
			continue // The mention notifies them (FR-011).
		}
		dm := &model.Post{Message: publicRecipientDM(p.tForUser(u), senderName, postLink, req.message, dest.restricted, inDM)}
		if err := p.mm.Post.DM(p.BotUserID, u.Id, dm); err != nil {
			p.mm.Log.Error("Failed to notify recognition recipient", "recognition_id", r.ID, "user_id", u.Id, "error", err.Error())
			partial = true
			continue
		}
		p.recordRecognitionPost(r.ID, dm.Id, sqlstore.RecognitionPostNoticeDM, u.Id)
	}

	// A card that fetched its state before the post was linked found nothing; it fetches again.
	p.publishRecognitionChanged(r)
	p.confirmToSender(req, publicConfirmation(p.tForUser(req.sender), postLink, partial))
	req.recognitionID = r.ID
	return nil
}

// replyInSourceThread leaves one reply in the thread of the recognized message, by the sender.
// It names the recipients without mentioning them, so it notifies no one twice (FR-013, SC-002).
// There is no reply where it would notify again or where the sender cannot post: in the channel
// that has the recognition, in a direct or group message, or in a channel the sender cannot
// write in. It returns the reply's ID, or "" when there is none.
func (p *Plugin) replyInSourceThread(req *sendRequest, recognitionID, postLink, recognitionChannelID string) string {
	if req.sourcePost.ChannelId == recognitionChannelID {
		return ""
	}
	channel := p.writableChannel(req.teamID, req.sender.Id, req.sourcePost.ChannelId)
	if channel == nil || channel.Type == model.ChannelTypeDirect || channel.Type == model.ChannelTypeGroup {
		return ""
	}
	names := make([]string, 0, len(req.recipients))
	for _, u := range req.recipients {
		names = append(names, p.displayName(u))
	}
	rootID := req.sourcePost.RootId
	if rootID == "" {
		rootID = req.sourcePost.Id
	}
	reply := &model.Post{
		UserId:    req.sender.Id,
		ChannelId: req.sourcePost.ChannelId,
		RootId:    rootID,
		Message:   p.serverT()("badges.server.rr.post.thread_reply", strings.Join(names, ", "), postLink),
	}
	reply.AddProp("from_plugin", true)
	reply.AddProp("rr_recognition_id", recognitionID)
	if err := p.mm.Post.CreatePost(reply); err != nil {
		p.mm.Log.Error("Failed to reply in the thread of the recognized message",
			"recognition_id", recognitionID, "post_id", req.sourcePost.Id, "error", err.Error())
		return ""
	}
	return reply.Id
}

// recordRecognitionPost remembers a post made for a recognition so later changes can find it
// (data-model.md RecognitionPost). A failure keeps the recognition: the post is out already.
func (p *Plugin) recordRecognitionPost(recognitionID, postID, kind, userID string) {
	if err := p.store.AddRecognitionPost(recognitionID, postID, kind, userID); err != nil {
		p.mm.Log.Error("Failed to record a post of a recognition",
			"recognition_id", recognitionID, "post_id", postID, "kind", kind, "error", err.Error())
	}
}

// sendPrivateRecognition sends a thank-you message: one DM per recipient and nothing in any
// channel or thread (FR-012).
func (p *Plugin) sendPrivateRecognition(req *sendRequest) *sendIssue {
	r, issue := p.storeRecognition(req, sqlstore.RecognitionPrivate)
	if issue != nil {
		return issue
	}
	unlock, issue := p.lockNewRecognition(r)
	if issue != nil {
		return issue
	}
	defer unlock()
	sourceLink := ""
	if req.sourcePost != nil {
		sourceLink = p.permalink(req.teamID, req.sourcePost.Id)
	}
	senderName := p.displayName(req.sender)
	_, inDM := p.pointsShown(req.teamID, req.points)
	partial := false
	for _, u := range req.recipients {
		dm := thankYouCard(r.ID, privateRecipientDM(p.tForUser(u), senderName, req.message, req.values, sourceLink, inDM))
		if err := p.mm.Post.DM(p.BotUserID, u.Id, dm); err != nil {
			// No person in a log line about a thank-you message: with the line for the sender's
			// copy it would say who thanked whom (030).
			p.mm.Log.Error("Failed to deliver thank-you message", "recognition_id", r.ID, "error", err.Error())
			partial = true
			continue
		}
		p.recordRecognitionPost(r.ID, dm.Id, sqlstore.RecognitionPostPrivateCard, u.Id)
	}
	p.sendSenderCopy(r, req.sender, req.recipients, req.values, sourceLink)
	p.publishRecognitionChanged(r)
	p.confirmToSender(req, privateConfirmation(p.tForUser(req.sender), len(req.recipients), partial))
	return nil
}

// thankYouCard is a bot DM that the web app draws as the card of a thank-you message.
func thankYouCard(recognitionID, message string) *model.Post {
	post := &model.Post{Message: message, Type: recognitionPostType}
	post.AddProp("from_plugin", true)
	post.AddProp("rr_recognition_id", recognitionID)
	return post
}

// sendSenderCopy puts a copy of a thank-you message in the sender's bot DM, where the sender can
// edit or cancel it (FR-021). A failure is logged; the recipients have their cards.
func (p *Plugin) sendSenderCopy(r *sqlstore.Recognition, sender *model.User, recipients []*model.User, values []*sqlstore.CompanyValue, sourceLink string) {
	tr := p.tForUser(sender)
	names := make([]string, 0, len(recipients))
	for _, u := range recipients {
		names = append(names, p.displayName(u))
	}
	_, inDM := p.pointsShown(r.TeamID, r.Points)
	copyPost := thankYouCard(r.ID, privateSenderCopy(tr, names, r.Message, values, sourceLink, inDM))
	if err := p.mm.Post.DM(p.BotUserID, sender.Id, copyPost); err != nil {
		p.mm.Log.Error("Failed to send the sender's copy of a thank-you message", "recognition_id", r.ID, "error", err.Error())
		return
	}
	p.recordRecognitionPost(r.ID, copyPost.Id, sqlstore.RecognitionPostSenderCopy, sender.Id)
}

func (p *Plugin) confirmToSender(req *sendRequest, text string) {
	p.mm.Post.SendEphemeralPost(req.sender.Id, &model.Post{
		UserId:    p.BotUserID,
		ChannelId: req.hereChannelID,
		Message:   text,
	})
}

// checkValues resolves value IDs to active values of the team, counting each once (FR-005).
func (p *Plugin) checkValues(teamID string, valueIDs []string) ([]*sqlstore.CompanyValue, []sendIssue) {
	ids := []string{}
	seen := map[string]bool{}
	for _, id := range valueIDs {
		id = strings.TrimSpace(id)
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		ids = append(ids, id)
	}
	if len(ids) > maxValues {
		return nil, []sendIssue{{field: sendFieldValues, key: "badges.server.rr.send.values_too_many", args: []any{maxValues}}}
	}
	if len(ids) == 0 {
		return []*sqlstore.CompanyValue{}, nil
	}

	active, err := p.store.ListCompanyValues(teamID, false)
	if err != nil {
		p.mm.Log.Error("Failed to list company values", "team_id", teamID, "error", err.Error())
		return nil, []sendIssue{{key: "badges.server.rr.send.post_failed"}}
	}
	byID := make(map[string]*sqlstore.CompanyValue, len(active))
	for _, v := range active {
		byID[v.ID] = v
	}

	values := make([]*sqlstore.CompanyValue, 0, len(ids))
	unusable := []string{}
	for _, id := range ids {
		if v, ok := byID[id]; ok {
			values = append(values, v)
			continue
		}
		// Name a value of the team that was switched off; values of other teams stay unnamed.
		name := "?"
		if v, err := p.store.GetCompanyValue(id); err == nil && v.TeamID == teamID {
			name = v.Name
		}
		unusable = append(unusable, name)
	}
	if len(unusable) > 0 {
		return nil, []sendIssue{{
			field: sendFieldValues, key: "badges.server.rr.send.value_not_usable",
			args: []any{strings.Join(unusable, ", ")},
		}}
	}
	return values, nil
}
