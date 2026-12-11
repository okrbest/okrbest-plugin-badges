package main

import (
	"errors"
	"strconv"
	"strings"

	"github.com/mattermost/mattermost/server/public/model"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// Pages of the recognition panel (specs/010-recognition-panel/contracts/api.md, research R4·R6).

const (
	// recognitionPageSize is how many recognitions one page shows.
	recognitionPageSize = 20
	// recognitionCandidateBatch is how many candidates one store read returns.
	recognitionCandidateBatch = 50
	// recognitionCandidateCap is how many candidates one request looks at before it stops.
	recognitionCandidateCap = 200
)

var errInvalidRecognitionCursor = errors.New("invalid recognition cursor")

type recognitionPanelChannel struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	DisplayName string `json:"display_name"`
}

// recognitionPanelItem is the card state with where the recognition lives.
type recognitionPanelItem struct {
	*recognitionStateResponse
	Channel  *recognitionPanelChannel `json:"channel"`
	PostLink string                   `json:"post_link"`
}

type recognitionPageResponse struct {
	Items      []recognitionPanelItem `json:"items"`
	NextCursor string                 `json:"next_cursor"`
}

// encodeRecognitionCursor writes a cursor as "<created_at>_<id>".
func encodeRecognitionCursor(c sqlstore.RecognitionCursor) string {
	return strconv.FormatInt(c.CreatedAt, 10) + "_" + c.ID
}

// decodeRecognitionCursor reads a cursor; the empty string is no cursor.
func decodeRecognitionCursor(s string) (*sqlstore.RecognitionCursor, error) {
	if s == "" {
		return nil, nil
	}
	at, id, ok := strings.Cut(s, "_")
	if !ok || !model.IsValidId(id) {
		return nil, errInvalidRecognitionCursor
	}
	createdAt, err := strconv.ParseInt(at, 10, 64)
	if err != nil || createdAt < 0 {
		return nil, errInvalidRecognitionCursor
	}
	return &sqlstore.RecognitionCursor{CreatedAt: createdAt, ID: id}, nil
}

// collectRecognitionPage reads candidates after start, newest first, and keeps those canSee
// allows until the page is full, the candidates run out or it has looked at
// recognitionCandidateCap of them. next is the last candidate it looked at, or nil when there are
// no more; hidden candidates count, so the next page does not read them again.
func collectRecognitionPage(
	read func(before *sqlstore.RecognitionCursor, limit int) ([]*sqlstore.Recognition, error),
	canSee func(*sqlstore.Recognition) bool,
	start *sqlstore.RecognitionCursor,
) (items []*sqlstore.Recognition, next *sqlstore.RecognitionCursor, err error) {
	items = []*sqlstore.Recognition{}
	cursor := start
	looked := 0
	for {
		batch, err := read(cursor, recognitionCandidateBatch)
		if err != nil {
			return nil, nil, err
		}
		for _, r := range batch {
			looked++
			cursor = &sqlstore.RecognitionCursor{CreatedAt: r.CreatedAt, ID: r.ID}
			if canSee(r) {
				items = append(items, r)
			}
			if len(items) == recognitionPageSize || looked == recognitionCandidateCap {
				return items, cursor, nil
			}
		}
		if len(batch) < recognitionCandidateBatch {
			return items, nil, nil
		}
	}
}

// panelViewer judges recognitions for one viewer, asking the host about each channel once.
type panelViewer struct {
	p        *Plugin
	base     cardViewer
	channels map[string]bool
}

func (v *panelViewer) forRecognition(r *sqlstore.Recognition) cardViewer {
	viewer := v.base
	if r.Visibility == sqlstore.RecognitionPublic && r.ChannelID != nil && *r.ChannelID != "" {
		id := *r.ChannelID
		canRead, ok := v.channels[id]
		if !ok {
			canRead = v.p.canReadRecognitionChannel(v.base.user.Id, id)
			v.channels[id] = canRead
		}
		viewer.canReadChannel = canRead
	}
	return viewer
}

// recognitionPage builds one page of a panel tab for userID in teamID. The caller has checked
// that the user is an active member of the team.
func (p *Plugin) recognitionPage(teamID, tab, userID, cursor string) (*recognitionPageResponse, error) {
	start, err := decodeRecognitionCursor(cursor)
	if err != nil {
		return nil, err
	}
	u, err := p.mm.User.Get(userID)
	if err != nil {
		return nil, err
	}
	viewer := &panelViewer{p: p, base: cardViewer{user: u, activeTeamMember: p.isActiveTeamMember(teamID, userID)}, channels: map[string]bool{}}
	filter := sqlstore.RecognitionPageFilter{TeamID: teamID, Tab: tab}
	switch tab {
	case sqlstore.RecognitionTabAll:
	case sqlstore.RecognitionTabDepartment:
		scope, err := p.viewerUnitScope(teamID, userID)
		if err != nil {
			return nil, err
		}
		if len(scope) == 0 {
			// No unit or no org data: the tab is hidden and its list is empty (spec FR-017).
			return &recognitionPageResponse{Items: []recognitionPanelItem{}}, nil
		}
		filter.UnitIDs = scope
	default:
		filter.UserID = userID
	}
	read := func(before *sqlstore.RecognitionCursor, limit int) ([]*sqlstore.Recognition, error) {
		f := filter
		f.Before, f.Limit = before, limit
		return p.store.ListRecognitionPage(f)
	}
	list, next, err := collectRecognitionPage(read, func(r *sqlstore.Recognition) bool {
		return canSeeRecognition(r, viewer.forRecognition(r))
	}, start)
	if err != nil {
		return nil, err
	}

	page := &recognitionPageResponse{Items: []recognitionPanelItem{}}
	if next != nil {
		page.NextCursor = encodeRecognitionCursor(*next)
	}
	lookups := newStateLookups()
	channels := map[string]*recognitionPanelChannel{}
	now := model.GetMillis()
	for _, r := range list {
		state, err := p.recognitionStateWith(r, viewer.forRecognition(r), now, lookups)
		if err != nil {
			return nil, err
		}
		item := recognitionPanelItem{recognitionStateResponse: state}
		if r.Visibility == sqlstore.RecognitionPublic {
			item.Channel = p.panelChannel(channels, derefString(r.ChannelID))
			item.PostLink = p.lookupPermalink(lookups, r.TeamID, derefString(r.PostID))
		} else {
			item.PostLink = p.thankYouLink(r, userID, lookups)
		}
		page.Items = append(page.Items, item)
	}
	return page, nil
}

// panelChannel names a recognition's channel. A channel the host cannot return keeps only its ID,
// so one missing channel does not fail the page.
func (p *Plugin) panelChannel(cache map[string]*recognitionPanelChannel, channelID string) *recognitionPanelChannel {
	if ch, ok := cache[channelID]; ok {
		return ch
	}
	out := &recognitionPanelChannel{ID: channelID}
	if ch, appErr := p.API.GetChannel(channelID); appErr == nil && ch != nil {
		out.Name, out.DisplayName = ch.Name, ch.DisplayName
	} else if appErr != nil {
		p.mm.Log.Warn("Failed to get the channel of a recognition", "channel_id", channelID, "error", appErr.Error())
	}
	cache[channelID] = out
	return out
}

// thankYouLink is the viewer's own copy of a thank-you message: the sender's copy for the
// sender, the recipient's card for a recipient, or "" when none was recorded (research R6).
func (p *Plugin) thankYouLink(r *sqlstore.Recognition, userID string, l *stateLookups) string {
	kind := sqlstore.RecognitionPostPrivateCard
	if r.SenderID == userID {
		kind = sqlstore.RecognitionPostSenderCopy
	}
	rec, err := p.store.FindRecognitionPost(r.ID, kind, userID)
	if err != nil {
		p.API.LogWarn("Could not find the viewer's copy of a thank-you message", "recognition_id", r.ID, "error", err.Error())
		return ""
	}
	if rec == nil {
		return ""
	}
	return p.lookupPermalink(l, r.TeamID, rec.PostID)
}
