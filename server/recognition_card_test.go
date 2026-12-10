package main

import (
	"sort"
	"testing"

	"github.com/mattermost/mattermost/server/public/model"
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

	failAddPost error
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
