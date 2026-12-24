package main

import (
	"errors"

	"github.com/mattermost/mattermost/server/public/model"

	"github.com/larkox/mattermost-plugin-badges/badgesmodel"
	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// Recognition cards: who can see and act on a recognition, and the state a card shows
// (specs/009-recognition-cards/contracts/api.md).

// recognitionPostType is the post type the webapp renders as a recognition card (research R1).
const recognitionPostType = "custom_rr_recognition"

// recognitionChangedEvent tells cards to fetch a recognition again. Its data carries only the
// recognition ID (contracts/api.md).
const recognitionChangedEvent = "rr_recognition_changed"

// recognitionEditWindow is how long after sending the sender may edit or cancel (FR-009).
const recognitionEditWindow = int64(15 * 60 * 1000)

// recognitionVisible reports whether a recognition can be shown at all. A public recognition
// needs its card: one stored but never posted, or whose card was deleted after the edit window,
// is hidden (FR-005, data-model.md).
func recognitionVisible(r *sqlstore.Recognition) bool {
	if r.Visibility == sqlstore.RecognitionPrivate {
		return true
	}
	return r.PostID != nil && *r.PostID != "" && r.PostMissingAt == nil
}

// withinEditWindow reports whether now is less than 15 minutes after the recognition was sent.
// Editing does not extend the window.
func withinEditWindow(r *sqlstore.Recognition, now int64) bool {
	return now-r.CreatedAt < recognitionEditWindow
}

func isRecognitionRecipient(r *sqlstore.Recognition, userID string) bool {
	for _, id := range r.RecipientIDs {
		if id == userID {
			return true
		}
	}
	return false
}

// cardViewer is what the host says about the person looking at a card.
type cardViewer struct {
	user *model.User
	// canReadChannel is whether they may read the channel of a public recognition.
	canReadChannel bool
	// activeTeamMember is whether they belong to the recognition's team and have not left it.
	activeTeamMember bool
}

// canSeeRecognition decides who may read a recognition: anyone who can read the channel of a
// public one, and only the sender and recipients of a thank-you message (FR-005). A deactivated
// account reads nothing, its own included (specs/030-security-privacy).
func canSeeRecognition(r *sqlstore.Recognition, v cardViewer) bool {
	if !recognitionVisible(r) || v.user == nil || v.user.DeleteAt != 0 {
		return false
	}
	if r.Visibility == sqlstore.RecognitionPrivate {
		return v.user.Id == r.SenderID || isRecognitionRecipient(r, v.user.Id)
	}
	return v.canReadChannel
}

// canCosignRecognition decides who may cosign: active members of the team who can see a public
// recognition and are not its sender, a recipient, a guest or a bot (FR-006).
func canCosignRecognition(r *sqlstore.Recognition, v cardViewer) bool {
	if r.Visibility != sqlstore.RecognitionPublic || !canSeeRecognition(r, v) || !v.activeTeamMember {
		return false
	}
	u := v.user
	if u.IsBot || u.IsGuest() || u.DeleteAt != 0 {
		return false
	}
	return u.Id != r.SenderID && !isRecognitionRecipient(r, u.Id)
}

// editableUntil is when the sender's edit window ends, or 0 when the viewer cannot edit or
// cancel now (FR-009).
func editableUntil(r *sqlstore.Recognition, v cardViewer, now int64) int64 {
	if v.user == nil || v.user.Id != r.SenderID || !recognitionVisible(r) || !withinEditWindow(r, now) {
		return 0
	}
	return r.CreatedAt + recognitionEditWindow
}

// loadCardViewer asks the host about the user looking at the recognition.
func (p *Plugin) loadCardViewer(r *sqlstore.Recognition, userID string) (cardViewer, error) {
	u, err := p.mm.User.Get(userID)
	if err != nil {
		return cardViewer{}, err
	}
	v := cardViewer{user: u, activeTeamMember: p.isActiveTeamMember(r.TeamID, userID)}
	if r.Visibility == sqlstore.RecognitionPublic && r.ChannelID != nil && *r.ChannelID != "" {
		v.canReadChannel = p.canReadRecognitionChannel(userID, *r.ChannelID)
	}
	return v, nil
}

// canReadRecognitionChannel reports whether the user may read the channel of a public recognition.
// It follows the host's rule for reading a channel: anyone with read_channel (its members), and on
// a public channel anyone with read_public_channel in its team unless compliance mode is on. Team
// members have that permission and guests do not (specs/010-recognition-panel research R1).
func (p *Plugin) canReadRecognitionChannel(userID, channelID string) bool {
	if p.API.HasPermissionToChannel(userID, channelID, model.PermissionReadChannel) {
		return true
	}
	ch, appErr := p.API.GetChannel(channelID)
	if appErr != nil || ch == nil || ch.Type != model.ChannelTypeOpen {
		return false
	}
	if cfg := p.API.GetConfig(); cfg == nil || (cfg.ComplianceSettings.Enable != nil && *cfg.ComplianceSettings.Enable) {
		return false
	}
	return p.API.HasPermissionToTeam(userID, ch.TeamId, model.PermissionReadPublicChannel)
}

type recognitionStateUser struct {
	ID          string `json:"id"`
	Username    string `json:"username"`
	DisplayName string `json:"display_name"`
}

// recognitionStateRecipient is a recipient with the points the card shows: a number only when
// the team has points and card display on and the recognition gave points, null otherwise
// (specs/017-points-foundation research R9).
type recognitionStateRecipient struct {
	recognitionStateUser
	Points *int `json:"points"`
}

type recognitionStateValue struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Emoji string `json:"emoji"`
}

type recognitionStateBadge struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Image     string `json:"image"`
	ImageType string `json:"image_type"`
}

type recognitionStateViewer struct {
	Cosigned      bool  `json:"cosigned"`
	CanCosign     bool  `json:"can_cosign"`
	EditableUntil int64 `json:"editable_until"`
}

// recognitionStateAward is the award a recognition is the card of (specs/023-award-programs).
type recognitionStateAward struct {
	Name string `json:"name"`
	// BonusPoints is the bonus paid with it, when the team shows points on cards (024 R8).
	BonusPoints int `json:"bonus_points,omitempty"`
}

// recognitionStateResponse is the body of GET /recognitions/{id} (contracts/api.md).
type recognitionStateResponse struct {
	ID             string                      `json:"id"`
	Visibility     string                      `json:"visibility"`
	TeamID         string                      `json:"team_id"`
	ChannelID      string                      `json:"channel_id"`
	PostID         string                      `json:"post_id"`
	Sender         recognitionStateUser        `json:"sender"`
	Recipients     []recognitionStateRecipient `json:"recipients"`
	Message        string                      `json:"message"`
	Values         []recognitionStateValue     `json:"values"`
	Badge          *recognitionStateBadge      `json:"badge"`
	SourcePostLink string                      `json:"source_post_link"`
	CreatedAt      int64                       `json:"created_at"`
	CosignCount    int                         `json:"cosign_count"`
	Viewer         recognitionStateViewer      `json:"viewer"`
	Award          *recognitionStateAward      `json:"award,omitempty"`
}

func (p *Plugin) stateUser(userID string) recognitionStateUser {
	u, err := p.mm.User.Get(userID)
	if err != nil {
		p.mm.Log.Warn("Failed to get a user of a recognition", "user_id", userID, "error", err.Error())
		return recognitionStateUser{ID: userID}
	}
	return recognitionStateUser{ID: u.Id, Username: u.Username, DisplayName: p.displayName(u)}
}

// stateLookups remembers what building several states in one request reads again and again:
// people, a team's values and team names (specs/010-recognition-panel research R6).
type stateLookups struct {
	users     map[string]recognitionStateUser
	values    map[string][]*sqlstore.CompanyValue
	teamNames map[string]string
	// cardPoints says whether a team shows points on cards now (017 research R9).
	cardPoints map[string]bool
}

func newStateLookups() *stateLookups {
	return &stateLookups{
		users: map[string]recognitionStateUser{}, values: map[string][]*sqlstore.CompanyValue{}, teamNames: map[string]string{},
		cardPoints: map[string]bool{},
	}
}

// lookupCardPoints returns the points each recipient's card shows, or nil.
func (p *Plugin) lookupCardPoints(l *stateLookups, r *sqlstore.Recognition) *int {
	if r.Points <= 0 {
		return nil
	}
	shown, ok := l.cardPoints[r.TeamID]
	if !ok {
		onPost, _ := p.pointsShown(r.TeamID, r.Points)
		shown = onPost > 0
		l.cardPoints[r.TeamID] = shown
	}
	if !shown {
		return nil
	}
	points := r.Points
	return &points
}

func (p *Plugin) lookupUser(l *stateLookups, userID string) recognitionStateUser {
	if u, ok := l.users[userID]; ok {
		return u
	}
	u := p.stateUser(userID)
	l.users[userID] = u
	return u
}

func (p *Plugin) lookupValues(l *stateLookups, teamID string) ([]*sqlstore.CompanyValue, error) {
	if all, ok := l.values[teamID]; ok {
		return all, nil
	}
	all, err := p.store.ListCompanyValues(teamID, true)
	if err != nil {
		return nil, err
	}
	l.values[teamID] = all
	return all, nil
}

// lookupPermalink is permalink with the team's name remembered.
func (p *Plugin) lookupPermalink(l *stateLookups, teamID, postID string) string {
	name, ok := l.teamNames[teamID]
	if !ok {
		name = teamID
		if team, appErr := p.API.GetTeam(teamID); appErr == nil && team != nil {
			name = team.Name
		}
		l.teamNames[teamID] = name
	}
	return p.permalinkInTeam(name, postID)
}

// stateValues returns the values attached to the recognition in the team's order, including
// values switched off since (008 FR-020).
func (p *Plugin) stateValues(r *sqlstore.Recognition, l *stateLookups) ([]recognitionStateValue, error) {
	out := []recognitionStateValue{}
	if len(r.ValueIDs) == 0 {
		return out, nil
	}
	attached := map[string]bool{}
	for _, id := range r.ValueIDs {
		attached[id] = true
	}
	all, err := p.lookupValues(l, r.TeamID)
	if err != nil {
		return nil, err
	}
	for _, v := range all {
		if attached[v.ID] {
			out = append(out, recognitionStateValue{ID: v.ID, Name: v.Name, Emoji: v.Emoji})
		}
	}
	return out, nil
}

// stateBadge returns the recognition's badge, or nil when it has none or the badge is gone.
func (p *Plugin) stateBadge(r *sqlstore.Recognition) *recognitionStateBadge {
	if r.BadgeID == nil || *r.BadgeID == "" {
		return nil
	}
	b, err := p.store.GetBadge(badgesmodel.BadgeID(*r.BadgeID))
	if err != nil {
		if !errors.Is(err, sqlstore.ErrBadgeNotFound) {
			p.mm.Log.Warn("Failed to get the badge of a recognition", "recognition_id", r.ID, "error", err.Error())
		}
		return nil
	}
	return &recognitionStateBadge{ID: string(b.ID), Name: b.Name, Image: b.Image, ImageType: string(b.ImageType)}
}

func derefString(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// recognitionState builds what the viewer's card shows. The caller has checked that the viewer
// may see the recognition.
func (p *Plugin) recognitionState(r *sqlstore.Recognition, v cardViewer, now int64) (*recognitionStateResponse, error) {
	return p.recognitionStateWith(r, v, now, newStateLookups())
}

// recognitionStateWith is recognitionState reading through l.
func (p *Plugin) recognitionStateWith(r *sqlstore.Recognition, v cardViewer, now int64, l *stateLookups) (*recognitionStateResponse, error) {
	values, err := p.stateValues(r, l)
	if err != nil {
		return nil, err
	}
	state := &recognitionStateResponse{
		ID: r.ID, Visibility: r.Visibility, TeamID: r.TeamID,
		ChannelID: derefString(r.ChannelID), PostID: derefString(r.PostID),
		Sender: p.lookupUser(l, r.SenderID), Recipients: []recognitionStateRecipient{},
		Message: r.Message, Values: values, CreatedAt: r.CreatedAt,
	}
	// Only the bot sends award cards, so an ordinary card needs no lookup.
	if r.SenderID == p.BotUserID {
		name, err := p.store.RecognitionAward(r.ID)
		if err != nil {
			return nil, err
		}
		if name != "" {
			bonus, err := p.store.RecognitionAwardBonus(r.ID)
			if err != nil {
				return nil, err
			}
			onPost, _ := p.pointsShown(r.TeamID, bonus)
			state.Award = &recognitionStateAward{Name: name, BonusPoints: onPost}
		}
	}
	points := p.lookupCardPoints(l, r)
	for _, id := range r.RecipientIDs {
		// Who else got a thank-you message is the sender's to know: a recipient is shown as its
		// only recipient (specs/008-recognition-send/contracts/messages.md, 030).
		if r.Visibility == sqlstore.RecognitionPrivate && (v.user == nil || (v.user.Id != r.SenderID && v.user.Id != id)) {
			continue
		}
		state.Recipients = append(state.Recipients, recognitionStateRecipient{recognitionStateUser: p.lookupUser(l, id), Points: points})
	}
	if r.SourcePostID != nil && *r.SourcePostID != "" {
		state.SourcePostLink = p.lookupPermalink(l, r.TeamID, *r.SourcePostID)
	}
	if r.Visibility == sqlstore.RecognitionPublic {
		state.Badge = p.stateBadge(r)
		summary, err := p.store.GetCosignSummary(r.ID)
		if err != nil {
			return nil, err
		}
		state.CosignCount = summary.Count
		if v.user != nil {
			if state.Viewer.Cosigned, err = p.store.HasCosigned(r.ID, v.user.Id); err != nil {
				return nil, err
			}
		}
		state.Viewer.CanCosign = canCosignRecognition(r, v)
	}
	state.Viewer.EditableUntil = editableUntil(r, v, now)
	return state, nil
}

// publishRecognitionChanged tells everyone who may see the recognition that it changed: the
// card's channel for a public recognition, the sender and each recipient for a thank-you message.
func (p *Plugin) publishRecognitionChanged(r *sqlstore.Recognition) {
	data := map[string]any{"recognition_id": r.ID}
	if r.Visibility == sqlstore.RecognitionPublic {
		if r.ChannelID != nil && *r.ChannelID != "" {
			p.API.PublishWebSocketEvent(recognitionChangedEvent, data, &model.WebsocketBroadcast{ChannelId: *r.ChannelID})
		}
		// The team's dashboards count public recognitions; a thank-you message tells them nothing
		// (specs/028-culture-signals).
		p.publishCultureChanged(r.TeamID)
		return
	}
	for _, userID := range append([]string{r.SenderID}, r.RecipientIDs...) {
		p.API.PublishWebSocketEvent(recognitionChangedEvent, data, &model.WebsocketBroadcast{UserId: userID})
	}
}

// syncCosignNotices makes each recipient's cosign notice match the cosigners in the store: one
// bot DM per recipient, made at the first cosign, edited after, deleted when no one is left
// (FR-007, research R6). Failures are logged; the next sync repairs them.
func (p *Plugin) syncCosignNotices(r *sqlstore.Recognition) {
	summary, err := p.store.GetCosignSummary(r.ID)
	if err != nil {
		p.mm.Log.Error("Failed to count cosigns", "recognition_id", r.ID, "error", err.Error())
		return
	}
	latestName := ""
	if summary.Count > 0 {
		latestName = p.stateUser(summary.LatestUserID).DisplayName
	}
	cardLink := p.permalink(r.TeamID, derefString(r.PostID))
	for _, userID := range r.RecipientIDs {
		rec, err := p.store.FindRecognitionPost(r.ID, sqlstore.RecognitionPostCosignDM, userID)
		if err != nil {
			p.mm.Log.Error("Failed to find a cosign notice", "recognition_id", r.ID, "user_id", userID, "error", err.Error())
			continue
		}
		if summary.Count == 0 {
			if rec != nil {
				p.removeRecognitionPost(r.ID, rec.PostID)
			}
			continue
		}
		u, err := p.mm.User.Get(userID)
		if err != nil {
			p.mm.Log.Warn("Failed to get a recipient for a cosign notice", "recognition_id", r.ID, "user_id", userID, "error", err.Error())
			continue
		}
		text := cosignNotice(p.tForUser(u), latestName, summary.Count-1, cardLink)
		if rec != nil && p.editPostMessage(rec.PostID, text) {
			continue
		}
		dm := &model.Post{Message: text}
		if err := p.mm.Post.DM(p.BotUserID, userID, dm); err != nil {
			p.mm.Log.Error("Failed to send a cosign notice", "recognition_id", r.ID, "user_id", userID, "error", err.Error())
			continue
		}
		if rec != nil {
			// The old notice was gone; the new one takes its place.
			p.forgetRecognitionPost(r.ID, rec.PostID)
		}
		p.recordRecognitionPost(r.ID, dm.Id, sqlstore.RecognitionPostCosignDM, userID)
	}
}

// editPostMessage replaces the message of a post the plugin made. It reports false when the
// post is gone or cannot be changed.
func (p *Plugin) editPostMessage(postID, message string) bool {
	post, err := p.mm.Post.GetPost(postID)
	if err != nil {
		return false
	}
	post.Message = message
	allowCardEdit(postID, message)
	defer forgetCardEdit(postID)
	if err := p.mm.Post.UpdatePost(post); err != nil {
		p.mm.Log.Error("Failed to edit a post", "post_id", postID, "error", err.Error())
		return false
	}
	return true
}

// removeRecognitionPost deletes a post made for a recognition and its record.
func (p *Plugin) removeRecognitionPost(recognitionID, postID string) {
	if err := p.mm.Post.DeletePost(postID); err != nil {
		p.mm.Log.Error("Failed to delete a post of a recognition", "recognition_id", recognitionID, "post_id", postID, "error", err.Error())
		return
	}
	p.forgetRecognitionPost(recognitionID, postID)
}

func (p *Plugin) forgetRecognitionPost(recognitionID, postID string) {
	if err := p.store.DeleteRecognitionPost(postID); err != nil {
		p.mm.Log.Error("Failed to forget a post of a recognition", "recognition_id", recognitionID, "post_id", postID, "error", err.Error())
	}
}
