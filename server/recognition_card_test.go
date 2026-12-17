package main

import (
	"net/http"
	"sort"
	"strings"
	"testing"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/larkox/mattermost-plugin-badges/badgesmodel"
	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// Tests for recognition cards (specs/009-recognition-cards).

const cardNow = int64(1_000_000_000)

func publicRecognition() *sqlstore.Recognition {
	return &sqlstore.Recognition{
		ID: "recaaaaaaaaaaaaaaaaaaaaaaa", TeamID: rrTeam, SenderID: rrMember, Message: "배포 장애를 밤새 막아 줘서 고마워요",
		Visibility: sqlstore.RecognitionPublic, ChannelID: model.NewPointer(chPublic), PostID: model.NewPointer("cardpost"),
		CreatedAt: cardNow - 60_000, RecipientIDs: []string{sdJunho, sdSora},
	}
}

func privateRecognition() *sqlstore.Recognition {
	r := publicRecognition()
	r.Visibility = sqlstore.RecognitionPrivate
	r.ChannelID, r.PostID = nil, nil
	return r
}

func TestRecognitionVisible(t *testing.T) {
	require.True(t, recognitionVisible(publicRecognition()))
	require.True(t, recognitionVisible(privateRecognition()), "a thank-you message has no channel post")

	noPost := publicRecognition()
	noPost.PostID = nil
	require.False(t, recognitionVisible(noPost), "stored but never posted (008 hand-over)")

	missing := publicRecognition()
	missing.PostMissingAt = model.NewPointer(int64(5))
	require.False(t, recognitionVisible(missing))
}

func TestWithinEditWindow(t *testing.T) {
	r := publicRecognition()
	r.CreatedAt = cardNow - recognitionEditWindow + 1
	require.True(t, withinEditWindow(r, cardNow), "899999 ms after sending")
	r.CreatedAt = cardNow - recognitionEditWindow
	require.False(t, withinEditWindow(r, cardNow), "900000 ms after sending")
}

func TestCardViewerDecisions(t *testing.T) {
	member := &model.User{Id: "viewer", Roles: model.SystemUserRoleId}
	guest := &model.User{Id: "viewer", Roles: model.SystemGuestRoleId}
	bot := &model.User{Id: "viewer", IsBot: true}
	sender := &model.User{Id: rrMember}
	recipient := &model.User{Id: sdJunho}

	cases := []struct {
		name        string
		r           *sqlstore.Recognition
		viewer      cardViewer
		see, cosign bool
		editable    bool
	}{
		{"public, member who can read", publicRecognition(), cardViewer{user: member, canReadChannel: true, activeTeamMember: true}, true, true, false},
		{"public, cannot read the channel", publicRecognition(), cardViewer{user: member, canReadChannel: false, activeTeamMember: true}, false, false, false},
		{"public, not on the team", publicRecognition(), cardViewer{user: member, canReadChannel: true, activeTeamMember: false}, true, false, false},
		{"public, guest", publicRecognition(), cardViewer{user: guest, canReadChannel: true, activeTeamMember: true}, true, false, false},
		{"public, bot", publicRecognition(), cardViewer{user: bot, canReadChannel: true, activeTeamMember: true}, true, false, false},
		{"public, sender", publicRecognition(), cardViewer{user: sender, canReadChannel: true, activeTeamMember: true}, true, false, true},
		{"public, recipient", publicRecognition(), cardViewer{user: recipient, canReadChannel: true, activeTeamMember: true}, true, false, false},
		{"private, sender", privateRecognition(), cardViewer{user: sender, activeTeamMember: true}, true, false, true},
		{"private, recipient", privateRecognition(), cardViewer{user: recipient, activeTeamMember: true}, true, false, false},
		{"private, someone else", privateRecognition(), cardViewer{user: member, canReadChannel: true, activeTeamMember: true}, false, false, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			require.Equal(t, c.see, canSeeRecognition(c.r, c.viewer), "see")
			require.Equal(t, c.cosign, canCosignRecognition(c.r, c.viewer), "cosign")
			until := editableUntil(c.r, c.viewer, cardNow)
			if c.editable {
				require.Equal(t, c.r.CreatedAt+recognitionEditWindow, until)
			} else {
				require.Zero(t, until)
			}
		})
	}

	hidden := publicRecognition()
	hidden.PostMissingAt = model.NewPointer(int64(1))
	full := cardViewer{user: member, canReadChannel: true, activeTeamMember: true}
	require.False(t, canSeeRecognition(hidden, full))
	require.False(t, canCosignRecognition(hidden, full))
	require.Zero(t, editableUntil(hidden, cardViewer{user: sender, canReadChannel: true}, cardNow))

	late := publicRecognition()
	late.CreatedAt = cardNow - recognitionEditWindow
	require.Zero(t, editableUntil(late, cardViewer{user: sender, canReadChannel: true}, cardNow))
	require.True(t, canCosignRecognition(late, full), "cosigning has no time limit")
}

// memCardStore adds cosigns and post records to the in-memory recognition store.
type memCardStore struct {
	*memSendStore

	posts   map[string]*sqlstore.RecognitionPost
	cosigns map[string]map[string]int64

	failAddPost   error
	failAddCosign error

	// onCancel runs when CancelRecognition is called, before it changes anything. failCancel,
	// when set, is what the cancel returns without changing anything; cancelWindow is the last
	// window it was given.
	onCancel     func(id string)
	failCancel   error
	cancelWindow int64

	// grants are the recognition badges given; owned users already hold a badge that cannot be
	// given twice; failGrant fails the grant for one user.
	grants    []recognitionGrant
	owned     map[string]bool
	failGrant map[string]error
}

type recognitionGrant struct {
	badgeID, userID, grantedBy, recognitionID string
}

func (m *memCardStore) GrantRecognitionBadge(badgeID badgesmodel.BadgeID, userID, grantedBy, recognitionID string, _ int64) (bool, error) {
	if err := m.failGrant[userID]; err != nil {
		return false, err
	}
	if m.owned[userID] {
		return false, nil
	}
	m.grants = append(m.grants, recognitionGrant{string(badgeID), userID, grantedBy, recognitionID})
	return true, nil
}

func newMemCardStore(send *memSendStore) *memCardStore {
	return &memCardStore{memSendStore: send, posts: map[string]*sqlstore.RecognitionPost{}, cosigns: map[string]map[string]int64{}}
}

func (m *memCardStore) AddRecognitionPost(recognitionID, postID, kind, userID string) error {
	if m.failAddPost != nil {
		return m.failAddPost
	}
	p := &sqlstore.RecognitionPost{PostID: postID, RecognitionID: recognitionID, Kind: kind}
	if userID != "" {
		p.UserID = &userID
	}
	m.posts[postID] = p
	return nil
}

func (m *memCardStore) DeleteRecognitionPost(postID string) error {
	delete(m.posts, postID)
	return nil
}

func (m *memCardStore) ListRecognitionPosts(recognitionID string) ([]*sqlstore.RecognitionPost, error) {
	out := []*sqlstore.RecognitionPost{}
	for _, p := range m.posts {
		if p.RecognitionID == recognitionID {
			out = append(out, p)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].PostID < out[j].PostID })
	return out, nil
}

func (m *memCardStore) FindRecognitionPost(recognitionID, kind, userID string) (*sqlstore.RecognitionPost, error) {
	posts, _ := m.ListRecognitionPosts(recognitionID)
	for _, p := range posts {
		owner := ""
		if p.UserID != nil {
			owner = *p.UserID
		}
		if p.Kind == kind && owner == userID {
			return p, nil
		}
	}
	return nil, nil
}

func (m *memCardStore) GetRecognitionPost(postID string) (*sqlstore.RecognitionPost, error) {
	return m.posts[postID], nil
}

func (m *memCardStore) AddCosign(recognitionID, userID string, at int64) (bool, error) {
	if m.failAddCosign != nil {
		return false, m.failAddCosign
	}
	if _, ok := m.recognitions[recognitionID]; !ok {
		return false, sqlstore.ErrRecognitionNotFound
	}
	if m.cosigns[recognitionID] == nil {
		m.cosigns[recognitionID] = map[string]int64{}
	}
	if _, ok := m.cosigns[recognitionID][userID]; ok {
		return false, nil
	}
	m.cosigns[recognitionID][userID] = at
	return true, nil
}

func (m *memCardStore) RemoveCosign(recognitionID, userID string) (bool, error) {
	if _, ok := m.cosigns[recognitionID][userID]; !ok {
		return false, nil
	}
	delete(m.cosigns[recognitionID], userID)
	return true, nil
}

func (m *memCardStore) HasCosigned(recognitionID, userID string) (bool, error) {
	_, ok := m.cosigns[recognitionID][userID]
	return ok, nil
}

func (m *memCardStore) GetCosignSummary(recognitionID string) (*sqlstore.CosignSummary, error) {
	s := &sqlstore.CosignSummary{}
	var latest int64 = -1
	for user, at := range m.cosigns[recognitionID] {
		s.Count++
		if at > latest || (at == latest && user < s.LatestUserID) {
			latest, s.LatestUserID = at, user
		}
	}
	return s, nil
}

func (m *memCardStore) UpdateRecognitionContent(id, message string, valueIDs []string) error {
	r, ok := m.recognitions[id]
	if !ok {
		return sqlstore.ErrRecognitionNotFound
	}
	r.Message, r.ValueIDs = message, append([]string(nil), valueIDs...)
	return nil
}

func (m *memCardStore) CancelRecognition(id string, window int64) error {
	if m.onCancel != nil {
		m.onCancel(id)
	}
	m.cancelWindow = window
	if m.failCancel != nil {
		return m.failCancel
	}
	if _, ok := m.recognitions[id]; !ok {
		return sqlstore.ErrRecognitionNotFound
	}
	delete(m.recognitions, id)
	delete(m.cosigns, id)
	kept := m.grants[:0]
	for _, g := range m.grants {
		if g.recognitionID != id {
			kept = append(kept, g)
		}
	}
	m.grants = kept
	for postID, p := range m.posts {
		if p.RecognitionID == id {
			delete(m.posts, postID)
		}
	}
	return nil
}

func (m *memCardStore) MarkRecognitionPostMissing(id string, at int64) error {
	r, ok := m.recognitions[id]
	if !ok {
		return sqlstore.ErrRecognitionNotFound
	}
	r.PostMissingAt = &at
	return nil
}

// cardEnv is a send environment whose store also keeps cosigns and post records.
type cardEnv struct {
	*sendEnv
	flow  *flowSetup
	store *memCardStore
}

func newCardEnv(t *testing.T) *cardEnv {
	t.Helper()
	env := newSendEnv(t)
	flow := env.setupFlow(t)
	return &cardEnv{sendEnv: env, flow: flow, store: flow.cards}
}

// storeRecognition saves r as it would be after sending.
func (e *cardEnv) storeRecognition(r *sqlstore.Recognition) *sqlstore.Recognition {
	e.store.recognitions[r.ID] = r
	return r
}

func TestCardViewerFromHost(t *testing.T) {
	env := newCardEnv(t)
	r := publicRecognition()
	env.api.On("HasPermissionToChannel", rrMember, chPublic, model.PermissionReadChannel).Return(true).Maybe()
	env.api.On("HasPermissionToChannel", rrOutsider, chPublic, model.PermissionReadChannel).Return(false).Maybe()
	env.publicReadAccess(rrOutsider, false) // not in the team, so not even its public channels

	v, err := env.p.loadCardViewer(r, rrMember)
	require.NoError(t, err)
	require.Equal(t, rrMember, v.user.Id)
	require.True(t, v.canReadChannel)
	require.True(t, v.activeTeamMember)

	v, err = env.p.loadCardViewer(r, rrOutsider)
	require.NoError(t, err)
	require.False(t, v.canReadChannel)
	require.False(t, v.activeTeamMember)

	private := privateRecognition()
	v, err = env.p.loadCardViewer(private, sdJunho)
	require.NoError(t, err)
	require.False(t, v.canReadChannel, "a thank-you message has no channel to read")
}

// canReadRecognitionChannel follows the host's channel read rule: members read any channel, team
// members read public ones without joining unless compliance mode is on, guests read only the
// channels they joined (specs/010-recognition-panel research R1).
func TestCanReadRecognitionChannel(t *testing.T) {
	tests := map[string]struct {
		channel    string
		member     bool
		teamPublic bool
		compliance bool
		want       bool
	}{
		"member of a public channel":            {channel: chPublic, member: true, want: true},
		"team member outside a public channel":  {channel: chPublic, teamPublic: true, want: true},
		"guest outside a public channel":        {channel: chPublic},
		"outsider under compliance mode":        {channel: chPublic, teamPublic: true, compliance: true},
		"member under compliance mode":          {channel: chPublic, member: true, compliance: true, want: true},
		"team member outside a private channel": {channel: chPrivate, teamPublic: true},
		"member of a private channel":           {channel: chPrivate, member: true, want: true},
		"channel that cannot be read":           {channel: chMissing, teamPublic: true},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			env := newCardEnv(t)
			env.readAccess(tc.channel, rrOutsider, tc.member)
			env.publicReadAccess(rrOutsider, tc.teamPublic)
			env.complianceMode(tc.compliance)
			require.Equal(t, tc.want, env.p.canReadRecognitionChannel(rrOutsider, tc.channel))
		})
	}
}

func TestRecognitionStateBody(t *testing.T) {
	env := newCardEnv(t)
	fire, err := env.mem.AddCompanyValue(&sqlstore.CompanyValue{TeamID: rrTeam, Name: "주도성", Emoji: "fire", CreatedBy: rrAdmin, CreatedAt: 1})
	require.NoError(t, err)
	old, err := env.mem.AddCompanyValue(&sqlstore.CompanyValue{TeamID: rrTeam, Name: "예전 가치", CreatedBy: rrAdmin, CreatedAt: 2})
	require.NoError(t, err)
	_, err = env.mem.UpdateCompanyValue(rrTeam, old.ID, sqlstore.CompanyValuePatch{Active: model.NewPointer(false)}, rrAdmin, 3)
	require.NoError(t, err)
	env.flowEnv.store.getBadge = func(id badgesmodel.BadgeID) (*badgesmodel.Badge, error) {
		require.Equal(t, badgesmodel.BadgeID("badgeaaaaaaaaaaaaaaaaaaaaa"), id)
		return &badgesmodel.Badge{ID: id, Name: "위기 해결사", Image: "rescue", ImageType: badgesmodel.ImageTypeEmoji}, nil
	}

	r := publicRecognition()
	r.ValueIDs = []string{fire.ID, old.ID}
	r.BadgeID = model.NewPointer("badgeaaaaaaaaaaaaaaaaaaaaa")
	r.SourcePostID = model.NewPointer("sourcepost")
	env.storeRecognition(r)
	_, err = env.store.AddCosign(r.ID, rrAdmin, 10)
	require.NoError(t, err)

	viewer := cardViewer{user: env.user(t, rrMember), canReadChannel: true, activeTeamMember: true}
	state, err := env.p.recognitionState(r, viewer, cardNow)
	require.NoError(t, err)

	require.Equal(t, r.ID, state.ID)
	require.Equal(t, sqlstore.RecognitionPublic, state.Visibility)
	require.Equal(t, chPublic, state.ChannelID)
	require.Equal(t, "cardpost", state.PostID)
	require.Equal(t, rrMember, state.Sender.ID)
	require.Equal(t, "member", state.Sender.Username)
	require.Equal(t, env.p.displayName(env.user(t, rrMember)), state.Sender.DisplayName)
	require.Len(t, state.Recipients, 2)
	require.Equal(t, sdJunho, state.Recipients[0].ID)
	require.Equal(t, env.p.displayName(env.user(t, sdJunho)), state.Recipients[0].DisplayName)
	require.Equal(t, r.Message, state.Message)
	require.Equal(t, []recognitionStateValue{{ID: fire.ID, Name: "주도성", Emoji: "fire"}, {ID: old.ID, Name: "예전 가치"}}, state.Values,
		"a value switched off later still shows")
	require.Equal(t, &recognitionStateBadge{ID: "badgeaaaaaaaaaaaaaaaaaaaaa", Name: "위기 해결사", Image: "rescue", ImageType: "emoji"}, state.Badge)
	require.Equal(t, "/dev/pl/sourcepost", state.SourcePostLink)
	require.Equal(t, r.CreatedAt, state.CreatedAt)
	require.Equal(t, 1, state.CosignCount)
	require.False(t, state.Viewer.Cosigned)
	require.False(t, state.Viewer.CanCosign, "the sender does not cosign")
	require.Equal(t, r.CreatedAt+recognitionEditWindow, state.Viewer.EditableUntil)

	admin := cardViewer{user: env.user(t, rrAdmin), canReadChannel: true, activeTeamMember: true}
	state, err = env.p.recognitionState(r, admin, cardNow)
	require.NoError(t, err)
	require.True(t, state.Viewer.Cosigned)
	require.True(t, state.Viewer.CanCosign)
	require.Zero(t, state.Viewer.EditableUntil)

	env.flowEnv.store.getBadge = func(badgesmodel.BadgeID) (*badgesmodel.Badge, error) { return nil, sqlstore.ErrBadgeNotFound }
	state, err = env.p.recognitionState(r, admin, cardNow)
	require.NoError(t, err)
	require.Nil(t, state.Badge, "a deleted badge is left out")

	private := privateRecognition()
	private.ID = "privateaaaaaaaaaaaaaaaaaaa"
	env.storeRecognition(private)
	state, err = env.p.recognitionState(private, cardViewer{user: env.user(t, sdJunho), activeTeamMember: true}, cardNow)
	require.NoError(t, err)
	require.Empty(t, state.ChannelID)
	require.Empty(t, state.PostID)
	require.Empty(t, state.SourcePostLink)
	require.Nil(t, state.Badge)
	require.Zero(t, state.CosignCount)
	require.False(t, state.Viewer.CanCosign)
}

// trackPostEdits lets the plugin read and edit the posts it made: GetPost finds them and
// UpdatePost changes them in place. It returns the IDs of edited posts, in order.
func (e *cardEnv) trackPostEdits() *[]string {
	edited := &[]string{}
	find := func(id string) *model.Post {
		for _, p := range *e.flow.posts {
			if p.Id == id {
				return p
			}
		}
		return nil
	}
	e.api.On("GetPost", mock.Anything).Return(func(id string) *model.Post {
		if p := find(id); p != nil {
			return p.Clone()
		}
		return nil
	}, func(id string) *model.AppError {
		if find(id) == nil {
			return model.NewAppError("GetPost", "app.post.get.app_error", nil, "", http.StatusNotFound)
		}
		return nil
	}).Maybe()
	e.api.On("UpdatePost", mock.Anything).Return(func(post *model.Post) *model.Post {
		if p := find(post.Id); p != nil {
			p.Message = post.Message
		}
		*edited = append(*edited, post.Id)
		return post.Clone()
	}, nil).Maybe()
	return edited
}

// cosignNoticeFor returns the cosign notice of a recipient and its record, or nils.
func (e *cardEnv) cosignNoticeFor(t *testing.T, r *sqlstore.Recognition, userID string) (*model.Post, *sqlstore.RecognitionPost) {
	t.Helper()
	rec, err := e.store.FindRecognitionPost(r.ID, sqlstore.RecognitionPostCosignDM, userID)
	require.NoError(t, err)
	if rec == nil {
		return nil, nil
	}
	for _, p := range *e.flow.posts {
		if p.Id == rec.PostID {
			return p, rec
		}
	}
	t.Fatalf("recorded cosign notice %s was never posted", rec.PostID)
	return nil, nil
}

func TestSyncCosignNotices(t *testing.T) {
	env := newCardEnv(t)
	edited := env.trackPostEdits()
	r := env.storeRecognition(publicRecognition())
	link := "/dev/pl/cardpost"
	admin := env.p.displayName(env.user(t, rrAdmin))
	outsider := env.addTeamUser("cosigner2aaaaaaaaaaaaaaaaa", "jihoon", "ko", nil)

	// 0 → 1: one notice per recipient, in the recipient's language.
	_, err := env.store.AddCosign(r.ID, rrAdmin, 10)
	require.NoError(t, err)
	env.p.syncCosignNotices(r)
	junho, _ := env.cosignNoticeFor(t, r, sdJunho)
	sora, _ := env.cosignNoticeFor(t, r, sdSora)
	require.NotNil(t, junho)
	require.NotNil(t, sora)
	require.Equal(t, "dm-"+sdJunho, junho.ChannelId)
	require.Equal(t, admin+"님이 함께 칭찬했어요: "+link, junho.Message)
	require.Equal(t, admin+" cosigned your recognition: "+link, sora.Message)
	require.Empty(t, *edited)

	// 1 → 2: the same notices are edited and name the latest cosigner.
	_, err = env.store.AddCosign(r.ID, outsider.Id, 20)
	require.NoError(t, err)
	posted := len(*env.flow.posts)
	env.p.syncCosignNotices(r)
	require.Len(t, *env.flow.posts, posted, "no new notice")
	require.ElementsMatch(t, []string{junho.Id, sora.Id}, *edited)
	latest := env.p.displayName(outsider)
	require.Equal(t, latest+"님 외 1명이 함께 칭찬했어요: "+link, junho.Message)
	require.Equal(t, latest+" and 1 more cosigned your recognition: "+link, sora.Message)

	// 2 → 0: the notices and their records go.
	_, err = env.store.RemoveCosign(r.ID, rrAdmin)
	require.NoError(t, err)
	_, err = env.store.RemoveCosign(r.ID, outsider.Id)
	require.NoError(t, err)
	env.p.syncCosignNotices(r)
	require.ElementsMatch(t, []string{junho.Id, sora.Id}, *env.flow.deleted)
	gone, rec := env.cosignNoticeFor(t, r, sdJunho)
	require.Nil(t, gone)
	require.Nil(t, rec)
}

func TestSyncCosignNoticesKeepsGoingWhenADMFails(t *testing.T) {
	env := newCardEnv(t)
	env.trackPostEdits()
	env.api.ExpectedCalls = removeCalls(env.api.ExpectedCalls, "GetDirectChannel")
	env.api.On("GetDirectChannel", "bot", sdJunho).Return(nil, model.NewAppError("GetDirectChannel", "x", nil, "", http.StatusInternalServerError))
	env.api.On("GetDirectChannel", "bot", sdSora).Return(&model.Channel{Id: "dm-" + sdSora}, nil)
	r := env.storeRecognition(publicRecognition())
	_, err := env.store.AddCosign(r.ID, rrAdmin, 10)
	require.NoError(t, err)

	env.p.syncCosignNotices(r)

	junho, _ := env.cosignNoticeFor(t, r, sdJunho)
	require.Nil(t, junho)
	sora, _ := env.cosignNoticeFor(t, r, sdSora)
	require.NotNil(t, sora, "the other recipient still hears")
	require.Contains(t, strings.Join(env.loggedErrors(), "\n"), sdJunho)
}

func TestCancelRecognitionWithBadge(t *testing.T) {
	env, f, req := badgeSendEnv(t)
	require.Nil(t, env.p.sendRecognition(req))
	r := f.store.only(t)
	notices := f.postsIn(chSub)
	require.Len(t, notices, 2)
	f.cards.grants = append(f.cards.grants, recognitionGrant{"badgeopenaaaaaaaaaaaaaaaaa", sdJunho, rrAdmin, ""})

	require.NoError(t, env.p.takeBackRecognition(r, ""))

	for _, n := range notices {
		require.Contains(t, *f.deleted, n.Id, "the badge notice goes with the recognition")
	}
	require.Contains(t, *f.deleted, f.postsIn(chPublic)[0].Id)
	require.Equal(t, []recognitionGrant{{"badgeopenaaaaaaaaaaaaaaaaa", sdJunho, rrAdmin, ""}}, f.cards.grants,
		"only the badges this recognition gave are taken back")
}
