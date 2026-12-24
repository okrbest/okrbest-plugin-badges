package main

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/larkox/mattermost-plugin-badges/badgesmodel"
	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// Users of the send tests, on top of addRecognitionUsers. rrMember ("member") sends.
const (
	sdJunho    = "junhoaaaaaaaaaaaaaaaaaaaaa"
	sdSora     = "soraaaaaaaaaaaaaaaaaaaaaaa"
	sdBot      = "helperbotaaaaaaaaaaaaaaaaa"
	sdGuest    = "guestaaaaaaaaaaaaaaaaaaaaa"
	sdInactive = "goneaaaaaaaaaaaaaaaaaaaaaa"
)

type sendEnv struct {
	*recognitionEnv
}

func newSendEnv(t *testing.T) *sendEnv {
	t.Helper()
	env := &sendEnv{newRecognitionEnv(t)}
	env.addTeamUser(sdJunho, "junho", "ko", nil)
	env.addTeamUser(sdSora, "sora", "en", nil)
	env.addTeamUser(sdBot, "helperbot", "ko", func(u *model.User) { u.IsBot = true })
	env.addTeamUser(sdGuest, "guest", "ko", func(u *model.User) { u.Roles = model.SystemGuestRoleId })
	env.addTeamUser(sdInactive, "gone", "ko", func(u *model.User) { u.DeleteAt = 5 })
	env.missingUsername("nobody")
	// No badges unless a test gives some (009 badge field).
	env.store.getRawBadges = func() ([]*badgesmodel.Badge, error) { return nil, nil }
	env.store.getRawTypes = func() (badgesmodel.BadgeTypeList, error) { return nil, nil }
	return env
}

// addTeamUser registers an active member of rrTeam, changed by edit when given.
func (e *sendEnv) addTeamUser(id, username, locale string, edit func(*model.User)) *model.User {
	u := &model.User{Id: id, Username: username, Locale: locale, Roles: model.SystemUserRoleId, FirstName: strings.ToUpper(username[:1]) + username[1:]}
	if edit != nil {
		edit(u)
	}
	e.api.On("GetUser", id).Return(u, nil).Maybe()
	e.api.On("GetUserByUsername", username).Return(u, nil).Maybe()
	e.api.On("GetTeamMember", rrTeam, id).Return(&model.TeamMember{TeamId: rrTeam, UserId: id}, nil).Maybe()
	e.api.On("GetTeamMember", rrOtherTeamID, id).
		Return(nil, model.NewAppError("GetTeamMember", "app.team.get_member.missing.app_error", nil, "", http.StatusNotFound)).Maybe()
	return u
}

func issueKeys(issues []sendIssue) []string {
	keys := []string{}
	for _, i := range issues {
		keys = append(keys, i.field+":"+i.key)
	}
	return keys
}

func TestCheckSender(t *testing.T) {
	env := newSendEnv(t)

	user, issue := env.p.checkSender(rrTeam, rrMember)
	require.Nil(t, issue)
	require.Equal(t, rrMember, user.Id)

	cases := map[string]struct {
		userID, teamID, key string
	}{
		"guest":           {sdGuest, rrTeam, "badges.server.rr.send.guest"},
		"not a member":    {rrOutsider, rrTeam, "badges.server.rr.send.sender_not_allowed"},
		"left the team":   {rrLeftMember, rrTeam, "badges.server.rr.send.sender_not_allowed"},
		"inactive":        {sdInactive, rrTeam, "badges.server.rr.send.sender_not_allowed"},
		"bot":             {sdBot, rrTeam, "badges.server.rr.send.sender_not_allowed"},
		"other team":      {sdJunho, rrOtherTeamID, "badges.server.rr.send.sender_not_allowed"},
		"no team in call": {rrMember, "", "badges.server.rr.send.sender_not_allowed"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			_, issue := env.p.checkSender(c.teamID, c.userID)
			require.NotNil(t, issue)
			require.Equal(t, c.key, issue.key)
			require.Empty(t, issue.field)
		})
	}
}

func TestCheckRecipientsAcceptsTeamMembers(t *testing.T) {
	env := newSendEnv(t)

	users, issues := env.p.checkRecipients(rrTeam, rrMember, []string{"@junho", "sora", "JUNHO", " junho "})
	require.Empty(t, issues)
	require.Len(t, users, 2, "duplicates count once, ignoring @, case and spaces")
	require.Equal(t, sdJunho, users[0].Id)
	require.Equal(t, sdSora, users[1].Id)
}

func TestCheckRecipientsRejects(t *testing.T) {
	env := newSendEnv(t)

	cases := map[string]struct {
		usernames []string
		want      []string
		args      []any
	}{
		"none":      {nil, []string{"recipients:badges.server.rr.send.recipients_required"}, nil},
		"blank":     {[]string{" ", "@"}, []string{"recipients:badges.server.rr.send.recipients_required"}, nil},
		"self":      {[]string{"member"}, []string{"recipients:badges.server.rr.send.recipient_self"}, nil},
		"bot":       {[]string{"helperbot"}, []string{"recipients:badges.server.rr.send.recipient_not_allowed"}, []any{"@helperbot"}},
		"guest":     {[]string{"guest"}, []string{"recipients:badges.server.rr.send.recipient_not_allowed"}, []any{"@guest"}},
		"inactive":  {[]string{"gone"}, []string{"recipients:badges.server.rr.send.recipient_not_allowed"}, []any{"@gone"}},
		"outsider":  {[]string{"outsider"}, []string{"recipients:badges.server.rr.send.recipient_not_allowed"}, []any{"@outsider"}},
		"left team": {[]string{"left"}, []string{"recipients:badges.server.rr.send.recipient_not_allowed"}, []any{"@left"}},
		"unknown":   {[]string{"nobody"}, []string{"recipients:badges.server.rr.send.recipient_not_allowed"}, []any{"@nobody"}},
		"several":   {[]string{"junho", "nobody", "guest"}, []string{"recipients:badges.server.rr.send.recipient_not_allowed"}, []any{"@nobody, @guest"}},
		"self and bot": {[]string{"member", "helperbot"}, []string{
			"recipients:badges.server.rr.send.recipient_self",
			"recipients:badges.server.rr.send.recipient_not_allowed",
		}, nil},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			users, issues := env.p.checkRecipients(rrTeam, rrMember, c.usernames)
			require.Nil(t, users)
			require.Equal(t, c.want, issueKeys(issues))
			if c.args != nil {
				require.Equal(t, c.args, issues[len(issues)-1].args)
			}
		})
	}
}

func TestCheckRecipientsLimit(t *testing.T) {
	env := newSendEnv(t)
	names := []string{}
	for i := 0; i <= maxRecipients; i++ {
		name := fmt.Sprintf("user%02d", i)
		env.addTeamUser(fmt.Sprintf("user%02daaaaaaaaaaaaaaaaaaaa", i), name, "ko", nil)
		names = append(names, name)
	}

	users, issues := env.p.checkRecipients(rrTeam, rrMember, names[:maxRecipients])
	require.Empty(t, issues)
	require.Len(t, users, 10)

	_, issues = env.p.checkRecipients(rrTeam, rrMember, names)
	require.Equal(t, []string{"recipients:badges.server.rr.send.recipients_too_many"}, issueKeys(issues))
	require.Equal(t, []any{maxRecipients}, issues[0].args)

	// Duplicates do not count toward the limit.
	_, issues = env.p.checkRecipients(rrTeam, rrMember, append(names[:maxRecipients:maxRecipients], "user00"))
	require.Empty(t, issues)
}

func TestCheckMessage(t *testing.T) {
	ten := strings.Repeat("가", 10)
	msg, issue := checkMessage("  " + ten + "\n")
	require.Nil(t, issue)
	require.Equal(t, ten, msg, "outer spaces are trimmed and characters, not bytes, are counted")

	_, issue = checkMessage(" " + strings.Repeat("가", 9) + "   ")
	require.Equal(t, "message:badges.server.rr.send.message_too_short", issue.field+":"+issue.key)
	require.Equal(t, []any{minMessageLength}, issue.args)

	msg, issue = checkMessage(strings.Repeat("가", 1000))
	require.Nil(t, issue)
	require.Len(t, []rune(msg), 1000)

	_, issue = checkMessage(strings.Repeat("가", 1001))
	require.Equal(t, "message:badges.server.rr.send.message_too_long", issue.field+":"+issue.key)
	require.Equal(t, []any{maxMessageLength}, issue.args)
}

func TestCheckValues(t *testing.T) {
	env := newSendEnv(t)
	ids := []string{}
	for _, name := range []string{"Ownership", "Customer focus", "Candor", "Speed"} {
		v, err := env.mem.AddCompanyValue(&sqlstore.CompanyValue{TeamID: rrTeam, Name: name, CreatedBy: rrAdmin, CreatedAt: 1})
		require.NoError(t, err)
		ids = append(ids, v.ID)
	}
	off, err := env.mem.AddCompanyValue(&sqlstore.CompanyValue{TeamID: rrTeam, Name: "Retired", CreatedBy: rrAdmin, CreatedAt: 1})
	require.NoError(t, err)
	_, err = env.mem.UpdateCompanyValue(rrTeam, off.ID, sqlstore.CompanyValuePatch{Active: model.NewPointer(false)}, rrAdmin, 2)
	require.NoError(t, err)
	other, err := env.mem.AddCompanyValue(&sqlstore.CompanyValue{TeamID: rrOtherTeamID, Name: "Elsewhere", CreatedBy: rrAdmin, CreatedAt: 1})
	require.NoError(t, err)

	values, issues := env.p.checkValues(rrTeam, nil)
	require.Empty(t, issues)
	require.Empty(t, values)

	values, issues = env.p.checkValues(rrTeam, []string{ids[2], ids[0], ids[2]})
	require.Empty(t, issues)
	require.Len(t, values, 2, "a value chosen twice counts once")
	require.Equal(t, "Candor", values[0].Name)
	require.Equal(t, "Ownership", values[1].Name)

	_, issues = env.p.checkValues(rrTeam, ids)
	require.Equal(t, []string{"values:badges.server.rr.send.values_too_many"}, issueKeys(issues))
	require.Equal(t, []any{maxValues}, issues[0].args)

	_, issues = env.p.checkValues(rrTeam, []string{ids[0], off.ID})
	require.Equal(t, []string{"values:badges.server.rr.send.value_not_usable"}, issueKeys(issues))
	require.Equal(t, []any{"Retired"}, issues[0].args, "a value of the team is named")

	_, issues = env.p.checkValues(rrTeam, []string{other.ID, "missingvalueaaaaaaaaaaaaaa"})
	require.Equal(t, []string{"values:badges.server.rr.send.value_not_usable"}, issueKeys(issues))
	require.Equal(t, []any{"?, ?"}, issues[0].args, "values of other teams are not named")
}

func TestSendIssuesTranslate(t *testing.T) {
	env := newSendEnv(t)
	tr := env.p.i18n.For("ko")

	fields, general := renderSendIssues(tr, []sendIssue{
		{field: sendFieldRecipients, key: "badges.server.rr.send.recipient_self"},
		{field: sendFieldRecipients, key: "badges.server.rr.send.recipient_not_allowed", args: []any{"@guest"}},
		{field: sendFieldMessage, key: "badges.server.rr.send.message_too_short", args: []any{10}},
		{key: "badges.server.rr.send.guest"},
	})
	require.Contains(t, fields[sendFieldRecipients], tr("badges.server.rr.send.recipient_self"))
	require.Contains(t, fields[sendFieldRecipients], "@guest")
	require.Contains(t, fields[sendFieldMessage], "10")
	require.Equal(t, []string{tr("badges.server.rr.send.guest")}, general)
	for _, text := range fields {
		require.NotContains(t, text, "badges.server", "every key has a message")
		require.NotContains(t, text, "%!", "every argument fills a verb")
	}
}

const (
	chDM    = "chdmaaaaaaaaaaaaaaaaaaaaaa"
	chGroup = "chgroupaaaaaaaaaaaaaaaaaaa"
)

var errNotMember = model.NewAppError("GetChannelMember", "app.channel.get_member.missing.app_error", nil, "", http.StatusNotFound)

// channelAccess sets whether userID is a member of channelID and may post in it.
func (e *sendEnv) channelAccess(channelID, userID string, member, canPost bool) {
	e.api.ExpectedCalls = removeCallsWith(e.api.ExpectedCalls, "GetChannelMember", channelID, userID)
	e.api.ExpectedCalls = removeCallsWith(e.api.ExpectedCalls, "HasPermissionToChannel", userID, channelID, model.PermissionCreatePost)
	if member {
		e.api.On("GetChannelMember", channelID, userID).Return(&model.ChannelMember{ChannelId: channelID, UserId: userID}, nil).Maybe()
	} else {
		e.api.On("GetChannelMember", channelID, userID).Return(nil, errNotMember).Maybe()
	}
	e.api.On("HasPermissionToChannel", userID, channelID, model.PermissionCreatePost).Return(canPost).Maybe()
}

// removeCallsWith drops expectations of method whose first arguments equal args.
func removeCallsWith(calls []*mock.Call, method string, args ...any) []*mock.Call {
	kept := calls[:0]
	for _, c := range calls {
		match := c.Method == method && len(c.Arguments) >= len(args)
		for i := 0; match && i < len(args); i++ {
			match = c.Arguments[i] == args[i]
		}
		if !match {
			kept = append(kept, c)
		}
	}
	return kept
}

func (e *sendEnv) addDirectChannels() {
	e.api.On("GetChannel", chDM).Return(&model.Channel{Id: chDM, Type: model.ChannelTypeDirect, Name: rrMember + "__" + sdJunho}, nil).Maybe()
	e.api.On("GetChannel", chGroup).Return(&model.Channel{Id: chGroup, Type: model.ChannelTypeGroup, Name: "group"}, nil).Maybe()
}

func TestChooseDestinationHere(t *testing.T) {
	env := newSendEnv(t)
	env.addDirectChannels()
	for _, ch := range []string{chPublic, chPrivate, chDM, chGroup} {
		env.channelAccess(ch, rrMember, true, true)
	}

	cases := map[string]struct {
		here       string
		restricted bool
	}{
		"public":  {chPublic, false},
		"private": {chPrivate, true},
		"direct":  {chDM, true},
		"group":   {chGroup, true},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			dest, issue := env.p.chooseDestination(rrTeam, rrMember, c.here, destinationOrg)
			require.Nil(t, issue)
			require.Equal(t, c.here, dest.channel.Id, "no recognition channel, so the current channel")
			require.Equal(t, c.restricted, dest.restricted)
			require.False(t, dest.joinSender)
		})
	}
}

func TestChooseDestinationRecognitionChannel(t *testing.T) {
	env := newSendEnv(t)
	env.saveChannel(chPublic2)
	env.channelAccess(chPublic, rrMember, true, true)
	env.channelAccess(chPublic2, rrMember, true, true)

	for _, choice := range []string{destinationOrg, ""} {
		dest, issue := env.p.chooseDestination(rrTeam, rrMember, chPublic, choice)
		require.Nil(t, issue)
		require.Equal(t, chPublic2, dest.channel.Id)
		require.False(t, dest.restricted)
		require.False(t, dest.joinSender)
	}

	dest, issue := env.p.chooseDestination(rrTeam, rrMember, chPublic, destinationHere)
	require.Nil(t, issue)
	require.Equal(t, chPublic, dest.channel.Id, "the sender chose this channel")

	env.channelAccess(chPublic2, rrMember, false, false)
	env.channelAccess(chPublic, rrMember, false, false)
	dest, issue = env.p.chooseDestination(rrTeam, rrMember, chPublic, destinationOrg)
	require.Nil(t, issue, "the current channel does not matter when posting to the recognition channel")
	require.Equal(t, chPublic2, dest.channel.Id)
	require.True(t, dest.joinSender, "a sender who is not a member joins first")
}

func TestChooseDestinationIgnoresUnusableRecognitionChannel(t *testing.T) {
	for _, saved := range []string{chPrivate, chArchived, chOther, chMissing} {
		t.Run(saved, func(t *testing.T) {
			env := newSendEnv(t)
			env.saveChannel(saved)
			env.channelAccess(chPublic, rrMember, true, true)
			dest, issue := env.p.chooseDestination(rrTeam, rrMember, chPublic, destinationOrg)
			require.Nil(t, issue)
			require.Equal(t, chPublic, dest.channel.Id)
		})
	}
}

func TestChooseDestinationRefusesUnwritableChannel(t *testing.T) {
	env := newSendEnv(t)
	env.channelAccess(chPublic, rrMember, true, false)
	env.channelAccess(chArchived, rrMember, true, true)
	env.channelAccess(chOther, rrMember, true, true)

	for _, here := range []string{chPublic, chArchived, chOther, chMissing} {
		_, issue := env.p.chooseDestination(rrTeam, rrMember, here, destinationOrg)
		require.NotNil(t, issue, here)
		require.Equal(t, "badges.server.rr.send.channel_not_writable", issue.key, here)
		require.Empty(t, issue.field)
	}
}

func TestCanChooseDestination(t *testing.T) {
	env := newSendEnv(t)
	env.channelAccess(chPublic, rrMember, true, true)
	env.channelAccess(chPublic2, rrMember, true, true)
	require.False(t, env.p.canChooseDestination(rrTeam, rrMember, chPublic), "no recognition channel")

	env.saveChannel(chPublic2)
	require.True(t, env.p.canChooseDestination(rrTeam, rrMember, chPublic))
	require.False(t, env.p.canChooseDestination(rrTeam, rrMember, chPublic2), "already in the recognition channel")

	env.channelAccess(chPublic, rrMember, true, false)
	require.False(t, env.p.canChooseDestination(rrTeam, rrMember, chPublic), "cannot post here")
}

// memSendStore adds stored recognitions to the in-memory recognition store.
type memSendStore struct {
	*memRecognitionStore

	recognitions map[string]*sqlstore.Recognition
	// pointEntries and balances are what tests put in a person's ledger, keyed by team and user.
	pointEntries map[string][]*sqlstore.PointEntry
	balances     map[string]int
	failCreate   error
	failSetPost  error
	failDelete   error
	// adjustments are the balance adjustments of 019.
	adjustments memAdjustments
	// mutual is the review list of 021.
	mutual memMutual
	// departed is who left in 022.
	departed memDeparted
}

func (m *memSendStore) CreateRecognition(r sqlstore.Recognition, recipientIDs, valueIDs []string) error {
	if m.failCreate != nil {
		return m.failCreate
	}
	active, _ := m.ListCompanyValues(r.TeamID, false)
	for _, id := range valueIDs {
		found := false
		for _, v := range active {
			found = found || v.ID == id
		}
		if !found {
			return &sqlstore.ValueNotUsableError{ValueID: id}
		}
	}
	if r.Points > 0 {
		// Like the SQL store: the per-person maximum, then what is left of the month.
		if r.Points > r.PointsLimit.PerRecipientMax {
			return sqlstore.ErrPointsOverMax
		}
		used := 0
		for _, o := range m.recognitions {
			if o.TeamID == r.TeamID && o.SenderID == r.SenderID && o.CreatedAt >= r.PointsLimit.MonthStart {
				used += o.Points * len(o.RecipientIDs)
			}
		}
		if remaining := max(0, r.PointsLimit.Allowance-used); r.Points*len(recipientIDs) > remaining {
			return &sqlstore.PointsAllowanceError{Remaining: remaining}
		}
	}
	r.RecipientIDs = append([]string{}, recipientIDs...)
	r.ValueIDs = append([]string{}, valueIDs...)
	m.recognitions[r.ID] = &r
	return nil
}

// PointsSummary counts what the sender gave from monthStart on in the stored recognitions.
// Balances are not kept here.
func (m *memSendStore) PointsSummary(teamID, userID string, monthStart int64) (*sqlstore.PointsSummary, error) {
	out := &sqlstore.PointsSummary{Balance: m.balances[teamID+":"+userID]}
	for _, r := range m.recognitions {
		if r.TeamID == teamID && r.SenderID == userID && r.CreatedAt >= monthStart {
			out.Used += r.Points * len(r.RecipientIDs)
		}
	}
	return out, nil
}

// ListPointEntries pages through the entries a test put in, kept newest first.
func (m *memSendStore) ListPointEntries(teamID, userID string, before *sqlstore.PointCursor, limit int) ([]*sqlstore.PointEntry, error) {
	out := []*sqlstore.PointEntry{}
	for _, e := range m.pointEntries[teamID+":"+userID] {
		if before != nil && (e.CreatedAt > before.CreatedAt || (e.CreatedAt == before.CreatedAt && e.ID >= before.ID)) {
			continue
		}
		if len(out) == limit {
			break
		}
		out = append(out, e)
	}
	return out, nil
}

func (m *memSendStore) SetRecognitionPost(id, channelID, postID string) error {
	if m.failSetPost != nil {
		return m.failSetPost
	}
	r, ok := m.recognitions[id]
	if !ok {
		return sqlstore.ErrRecognitionNotFound
	}
	r.ChannelID, r.PostID = &channelID, &postID
	return nil
}

func (m *memSendStore) DeleteRecognition(id string, _ int64) error {
	if m.failDelete != nil {
		return m.failDelete
	}
	delete(m.recognitions, id)
	return nil
}

func (m *memSendStore) GetRecognition(id string) (*sqlstore.Recognition, error) {
	r, ok := m.recognitions[id]
	if !ok {
		return nil, sqlstore.ErrRecognitionNotFound
	}
	return r, nil
}

func (m *memSendStore) only(t *testing.T) *sqlstore.Recognition {
	t.Helper()
	require.Len(t, m.recognitions, 1)
	for _, r := range m.recognitions {
		return r
	}
	return nil
}

// flowSetup wires a store for recognitions and records the posts, DMs and ephemeral messages
// the plugin makes. Posts get IDs; a DM goes to channel "dm-<user ID>".
type flowSetup struct {
	store     *memSendStore
	cards     *memCardStore
	posts     *[]*model.Post
	ephemeral *[]*model.Post
	deleted   *[]string

	// culture lists the teams told that their public recognitions changed (028).
	culture *[]string

	// trace lists, in order, locks taken ("lock <key>") and released ("unlock <key>"), posts
	// made ("post <channel>") and change events ("event channel:<id>" or "event user:<id>").
	trace *[]string
}

func (e *sendEnv) setupFlow(t *testing.T) *flowSetup {
	t.Helper()
	store := &memSendStore{memRecognitionStore: e.mem, recognitions: map[string]*sqlstore.Recognition{}}
	cards := newMemCardStore(store)
	e.p.store = cards
	f := &flowSetup{store: store, cards: cards, posts: &[]*model.Post{}, deleted: &[]string{}, trace: &[]string{}}
	f.culture = watchCultureEvents(e.api)
	e.api.On("CreatePost", mock.Anything).Return(func(post *model.Post) *model.Post {
		e.mu.Lock()
		defer e.mu.Unlock()
		created := post.Clone()
		created.Id = model.NewId()
		*f.posts = append(*f.posts, created)
		*f.trace = append(*f.trace, "post "+created.ChannelId)
		return created
	}, nil).Maybe()
	e.api.On("KVSetWithOptions", mock.Anything, mock.Anything, mock.Anything).Run(func(a mock.Arguments) {
		e.mu.Lock()
		defer e.mu.Unlock()
		if value, _ := a.Get(1).([]byte); len(value) > 0 {
			*f.trace = append(*f.trace, "lock "+a.String(0))
		} else {
			*f.trace = append(*f.trace, "unlock "+a.String(0))
		}
	}).Return(true, nil).Maybe()
	e.api.On("PublishWebSocketEvent", recognitionChangedEvent, mock.Anything, mock.Anything).Run(func(a mock.Arguments) {
		e.mu.Lock()
		defer e.mu.Unlock()
		b := a.Get(2).(*model.WebsocketBroadcast)
		if b.ChannelId != "" {
			*f.trace = append(*f.trace, "event channel:"+b.ChannelId)
		} else {
			*f.trace = append(*f.trace, "event user:"+b.UserId)
		}
	}).Return().Maybe()
	e.api.On("DeletePost", mock.Anything).Run(func(a mock.Arguments) {
		*f.deleted = append(*f.deleted, a.String(0))
	}).Return(nil).Maybe()
	e.api.On("GetDirectChannel", "bot", mock.Anything).Return(func(_, other string) *model.Channel {
		return &model.Channel{Id: "dm-" + other}
	}, nil).Maybe()
	e.api.On("GetTeam", rrTeam).Return(&model.Team{Id: rrTeam, Name: "dev"}, nil).Maybe()
	f.ephemeral = e.captureEphemeral()
	return f
}

func (f *flowSetup) postsIn(channelID string) []*model.Post {
	out := []*model.Post{}
	for _, p := range *f.posts {
		if p.ChannelId == channelID {
			out = append(out, p)
		}
	}
	return out
}

// publicSendEnv: rrMember sends from chPublic; junho is a member of chPublic, sora is not.
func publicSendEnv(t *testing.T) (*sendEnv, *flowSetup, sendRequest) {
	t.Helper()
	env := newSendEnv(t)
	env.channelAccess(chPublic, rrMember, true, true)
	env.channelAccess(chPublic, sdJunho, true, true)
	env.channelAccess(chPublic, sdSora, false, false)
	f := env.setupFlow(t)
	v, err := env.mem.AddCompanyValue(&sqlstore.CompanyValue{TeamID: rrTeam, Name: "주도성", Emoji: "fire", CreatedBy: rrAdmin, CreatedAt: 1})
	require.NoError(t, err)

	sender, _ := env.p.mm.User.Get(rrMember)
	junho, _ := env.p.mm.User.Get(sdJunho)
	sora, _ := env.p.mm.User.Get(sdSora)
	req := sendRequest{
		teamID: rrTeam, sender: sender, recipients: []*model.User{junho, sora},
		message: "배포 장애를 밤새 막아 줘서 고마워요", values: []*sqlstore.CompanyValue{v},
		hereChannelID: chPublic, destination: destinationOrg,
	}
	return env, f, req
}

func TestSendPublicRecognition(t *testing.T) {
	env, f, req := publicSendEnv(t)

	require.Nil(t, env.p.sendRecognition(req))

	r := f.store.only(t)
	require.Equal(t, rrTeam, r.TeamID)
	require.Equal(t, rrMember, r.SenderID)
	require.Equal(t, sqlstore.RecognitionPublic, r.Visibility)
	require.Equal(t, req.message, r.Message)
	require.Equal(t, []string{sdJunho, sdSora}, r.RecipientIDs)
	require.Equal(t, []string{req.values[0].ID}, r.ValueIDs)
	require.Nil(t, r.SourcePostID)

	channelPosts := f.postsIn(chPublic)
	require.Len(t, channelPosts, 1)
	post := channelPosts[0]
	require.Equal(t, rrMember, post.UserId, "the sender authors the post")
	require.Equal(t, true, post.GetProp("from_plugin"))
	require.Equal(t, r.ID, post.GetProp("rr_recognition_id"))
	require.Equal(t, "@junho @sora 님을 칭찬했어요\n> 배포 장애를 밤새 막아 줘서 고마워요\n:fire: 주도성", post.Message, "server language")
	require.Equal(t, chPublic, *r.ChannelID)
	require.Equal(t, post.Id, *r.PostID)

	require.Empty(t, f.postsIn("dm-"+sdJunho), "a member is notified by the mention")
	dms := f.postsIn("dm-" + sdSora)
	require.Len(t, dms, 1, "a recipient outside the channel gets one DM")
	require.Equal(t, "bot", dms[0].UserId)
	require.Equal(t, "member recognized you: /dev/pl/"+post.Id+"\n> 배포 장애를 밤새 막아 줘서 고마워요", dms[0].Message, "recipient language")

	require.Len(t, *f.ephemeral, 1)
	confirm := (*f.ephemeral)[0]
	require.Equal(t, chPublic, confirm.ChannelId)
	require.Equal(t, "칭찬을 보냈어요: /dev/pl/"+post.Id, confirm.Message)
	require.Empty(t, env.loggedErrors())
}

func TestSendPublicRecognitionJoinsRecognitionChannel(t *testing.T) {
	env, f, req := publicSendEnv(t)
	env.saveChannel(chPublic2)
	env.channelAccess(chPublic2, rrMember, false, false)
	env.channelAccess(chPublic2, sdJunho, true, true)
	env.channelAccess(chPublic2, sdSora, true, true)
	joined := []string{}
	env.api.On("AddChannelMember", chPublic2, rrMember).Run(func(mock.Arguments) {
		joined = append(joined, rrMember)
		require.Empty(t, *f.posts, "the sender joins before posting")
	}).Return(&model.ChannelMember{}, nil).Once()

	require.Nil(t, env.p.sendRecognition(req))
	require.Equal(t, []string{rrMember}, joined)
	require.Len(t, f.postsIn(chPublic2), 1)
	require.Empty(t, f.postsIn(chPublic))
	require.Equal(t, chPublic, (*f.ephemeral)[0].ChannelId, "the confirmation shows where the sender is")
}

func TestSendPublicRecognitionJoinFailure(t *testing.T) {
	env, f, req := publicSendEnv(t)
	env.saveChannel(chPublic2)
	env.channelAccess(chPublic2, rrMember, false, false)
	env.api.On("AddChannelMember", chPublic2, rrMember).
		Return(nil, model.NewAppError("AddChannelMember", "x", nil, "", http.StatusForbidden)).Once()

	issue := env.p.sendRecognition(req)
	require.NotNil(t, issue)
	require.Equal(t, "badges.server.rr.send.join_failed", issue.key)
	require.Empty(t, f.store.recognitions)
	require.Empty(t, *f.posts)
}

func TestSendPublicRecognitionPostFailure(t *testing.T) {
	env, f, req := publicSendEnv(t)
	env.api.ExpectedCalls = removeCalls(env.api.ExpectedCalls, "CreatePost")
	env.api.On("CreatePost", mock.Anything).Return(nil, model.NewAppError("CreatePost", "x", nil, "", http.StatusInternalServerError))

	issue := env.p.sendRecognition(req)
	require.NotNil(t, issue)
	require.Equal(t, "badges.server.rr.send.post_failed", issue.key)
	require.Empty(t, f.store.recognitions, "the recognition is undone")
	require.Empty(t, *f.ephemeral, "the caller shows the issue")
}

func TestSendPublicRecognitionLinkFailure(t *testing.T) {
	env, f, req := publicSendEnv(t)
	f.store.failSetPost = fmt.Errorf("db down")

	issue := env.p.sendRecognition(req)
	require.NotNil(t, issue)
	require.Equal(t, "badges.server.rr.send.post_failed", issue.key)
	require.Len(t, f.postsIn(chPublic), 1)
	require.Equal(t, []string{f.postsIn(chPublic)[0].Id}, *f.deleted, "the post is removed")
	require.Empty(t, f.store.recognitions, "the recognition is undone")
	require.Empty(t, f.postsIn("dm-"+sdSora))
}

func TestSendPublicRecognitionUndoFailureIsLogged(t *testing.T) {
	env, f, req := publicSendEnv(t)
	f.store.failSetPost = fmt.Errorf("db down")
	f.store.failDelete = fmt.Errorf("still down")

	require.NotNil(t, env.p.sendRecognition(req))
	logged := strings.Join(env.loggedErrors(), "\n")
	require.Contains(t, logged, "recognition_id")
	require.Contains(t, logged, f.postsIn(chPublic)[0].Id)
}

func TestSendPublicRecognitionPartialNotify(t *testing.T) {
	env, f, req := publicSendEnv(t)
	env.api.ExpectedCalls = removeCalls(env.api.ExpectedCalls, "GetDirectChannel")
	env.api.On("GetDirectChannel", "bot", sdSora).Return(nil, model.NewAppError("GetDirectChannel", "x", nil, "", http.StatusInternalServerError))

	require.Nil(t, env.p.sendRecognition(req))
	require.Len(t, f.store.recognitions, 1, "the recognition stays")
	require.NotEmpty(t, env.loggedErrors())
	require.Equal(t, "칭찬을 보냈어요: /dev/pl/"+f.postsIn(chPublic)[0].Id+" 일부 알림을 보내지 못했어요.", (*f.ephemeral)[0].Message)
}

func TestSendPublicRecognitionPostsACard(t *testing.T) {
	env, f, req := publicSendEnv(t)
	env.addSourcePosts()
	env.channelAccess(chPublic2, rrMember, true, true)
	source, _ := env.p.API.GetPost(srcPost)
	req.sourcePost = source

	require.Nil(t, env.p.sendRecognition(req))

	r := f.store.only(t)
	card := f.postsIn(chPublic)[0]
	require.Equal(t, recognitionPostType, card.Type)
	require.Equal(t, true, card.GetProp("from_plugin"))
	require.Equal(t, r.ID, card.GetProp("rr_recognition_id"))
	reply := f.postsIn(chPublic2)[0]
	require.Equal(t, "", reply.Type, "the thread reply stays a plain post")
	notice := f.postsIn("dm-" + sdSora)
	require.Len(t, notice, 1, "sora is not in the channel")

	require.Equal(t, map[string]*sqlstore.RecognitionPost{
		card.Id:      {PostID: card.Id, RecognitionID: r.ID, Kind: sqlstore.RecognitionPostCard},
		reply.Id:     {PostID: reply.Id, RecognitionID: r.ID, Kind: sqlstore.RecognitionPostReply},
		notice[0].Id: {PostID: notice[0].Id, RecognitionID: r.ID, Kind: sqlstore.RecognitionPostNoticeDM, UserID: model.NewPointer(sdSora)},
	}, f.cards.posts)
}

func TestSendPublicRecognitionKeepsItWhenRecordingFails(t *testing.T) {
	env, f, req := publicSendEnv(t)
	f.cards.failAddPost = errors.New("db down")

	require.Nil(t, env.p.sendRecognition(req))
	require.Len(t, f.store.recognitions, 1, "the recognition stays")
	require.Empty(t, f.deleted)
	require.Contains(t, strings.Join(env.loggedErrors(), "\n"), "recognition_id")
}

func TestSendPublicRecognitionValueSwitchedOff(t *testing.T) {
	env, f, req := publicSendEnv(t)
	_, err := env.mem.UpdateCompanyValue(rrTeam, req.values[0].ID, sqlstore.CompanyValuePatch{Active: model.NewPointer(false)}, rrAdmin, 3)
	require.NoError(t, err)

	issue := env.p.sendRecognition(req)
	require.NotNil(t, issue)
	require.Equal(t, sendFieldValues, issue.field)
	require.Equal(t, "badges.server.rr.send.value_not_usable", issue.key)
	require.Equal(t, []any{"주도성"}, issue.args)
	require.Empty(t, *f.posts)
}

func TestSendPublicRecognitionUnwritableChannel(t *testing.T) {
	env, f, req := publicSendEnv(t)
	env.channelAccess(chPublic, rrMember, true, false)

	issue := env.p.sendRecognition(req)
	require.NotNil(t, issue)
	require.Equal(t, "badges.server.rr.send.channel_not_writable", issue.key)
	require.Empty(t, f.store.recognitions)
}

func TestSendPrivateRecognition(t *testing.T) {
	env, f, req := publicSendEnv(t)
	req.private = true
	// A private message is not posted anywhere, so the current channel does not matter.
	env.channelAccess(chPublic, rrMember, true, false)

	require.Nil(t, env.p.sendRecognition(req))

	r := f.store.only(t)
	require.Equal(t, sqlstore.RecognitionPrivate, r.Visibility)
	require.Nil(t, r.ChannelID)
	require.Nil(t, r.PostID)
	require.Equal(t, []string{sdJunho, sdSora}, r.RecipientIDs)

	require.Empty(t, f.postsIn(chPublic), "nothing in the channel")
	junho := f.postsIn("dm-" + sdJunho)
	sora := f.postsIn("dm-" + sdSora)
	require.Len(t, junho, 1, "every recipient gets one DM, members of the channel too")
	require.Len(t, sora, 1)
	require.Len(t, *f.posts, 3, "the two DMs and the sender's copy (009 FR-021)")
	require.Equal(t, "bot", junho[0].UserId)
	require.Equal(t, "member 님이 감사 메시지를 보냈어요(채널에는 올라가지 않아요)\n> 배포 장애를 밤새 막아 줘서 고마워요\n:fire: 주도성", junho[0].Message)
	require.Equal(t, "member sent you a thank-you message (it isn't posted in any channel)\n> 배포 장애를 밤새 막아 줘서 고마워요\n:fire: 주도성", sora[0].Message)
	require.NotContains(t, junho[0].Message, "sora", "other recipients are not named")
	require.NotContains(t, sora[0].Message, "junho")

	require.Len(t, *f.ephemeral, 1)
	require.Equal(t, chPublic, (*f.ephemeral)[0].ChannelId)
	require.Equal(t, "2명에게 감사 메시지를 보냈어요.", (*f.ephemeral)[0].Message)
}

func TestSendPrivateRecognitionPartialNotify(t *testing.T) {
	env, f, req := publicSendEnv(t)
	req.private = true
	env.api.ExpectedCalls = removeCalls(env.api.ExpectedCalls, "GetDirectChannel")
	env.api.On("GetDirectChannel", "bot", sdJunho).Return(&model.Channel{Id: "dm-" + sdJunho}, nil)
	env.api.On("GetDirectChannel", "bot", sdSora).Return(nil, model.NewAppError("GetDirectChannel", "x", nil, "", http.StatusInternalServerError))
	env.api.On("GetDirectChannel", "bot", rrMember).Return(&model.Channel{Id: "dm-" + rrMember}, nil) // the sender's copy

	require.Nil(t, env.p.sendRecognition(req))
	require.Len(t, f.store.recognitions, 1, "the recognition stays")
	require.NotEmpty(t, env.loggedErrors())
	require.Equal(t, "2명에게 감사 메시지를 보냈어요. 일부 알림을 보내지 못했어요.", (*f.ephemeral)[0].Message)
}

func TestRecognitionDialogSubmitPrivate(t *testing.T) {
	env, f, req := publicSendEnv(t)

	resp := env.submit(t, rrMember, submitState(rrTeam, chPublic), map[string]any{
		"recipients": []any{"junho"}, "message": req.message, "visibility": "private",
	})
	require.Empty(t, resp.Error)
	require.Empty(t, resp.Errors)
	require.Equal(t, sqlstore.RecognitionPrivate, f.store.only(t).Visibility)
	require.Empty(t, f.postsIn(chPublic))
	require.Len(t, f.postsIn("dm-"+sdJunho), 1)
}

// badgeSendEnv: publicSendEnv with the badge 위기 해결사, whose type posts to chSub.
func badgeSendEnv(t *testing.T) (*sendEnv, *flowSetup, sendRequest) {
	t.Helper()
	env, f, req := publicSendEnv(t)
	badge := &badgesmodel.Badge{ID: "badgeopenaaaaaaaaaaaaaaaaa", Name: "위기 해결사", Image: "rescue", ImageType: badgesmodel.ImageTypeEmoji, Type: "open"}
	env.giveBadges(badge)
	env.store.getTypeSubscriptions = func(id badgesmodel.BadgeType) ([]string, error) {
		require.Equal(t, badgesmodel.BadgeType("open"), id)
		return []string{chSub}, nil
	}
	req.badge = badge
	return env, f, req
}

const chSub = "chsubaaaaaaaaaaaaaaaaaaaaa"

func TestSendRecognitionWithBadge(t *testing.T) {
	env, f, req := badgeSendEnv(t)

	require.Nil(t, env.p.sendRecognition(req))

	r := f.store.only(t)
	card := f.postsIn(chPublic)[0]
	require.True(t, strings.HasSuffix(card.Message, "\n🏅 배지: :rescue: 위기 해결사"), card.Message)
	require.Equal(t, []recognitionGrant{
		{"badgeopenaaaaaaaaaaaaaaaaa", sdJunho, rrMember, r.ID},
		{"badgeopenaaaaaaaaaaaaaaaaa", sdSora, rrMember, r.ID},
	}, f.cards.grants)

	notices := f.postsIn(chSub)
	require.Len(t, notices, 2, "one subscription post per recipient")
	require.Equal(t, "bot", notices[0].UserId)
	attachments := notices[0].Attachments()
	require.Len(t, attachments, 1)
	require.Contains(t, attachments[0].Text, "@junho")
	for _, n := range notices {
		require.Equal(t, sqlstore.RecognitionPostBadgeNotice, f.cards.posts[n.Id].Kind)
	}
	require.Empty(t, f.postsIn("dm-"+sdJunho), "no badge DM: the card is the news (FR-019)")
	require.Len(t, f.postsIn("dm-"+sdSora), 1, "only the notice that she was recognized")
}

func TestSendRecognitionWithBadgeSkipsOwners(t *testing.T) {
	env, f, req := badgeSendEnv(t)
	f.cards.owned = map[string]bool{sdJunho: true}

	require.Nil(t, env.p.sendRecognition(req))
	require.Len(t, f.cards.grants, 1)
	require.Len(t, f.postsIn(chSub), 1)
}

func TestSendRecognitionKeepsItWhenTheBadgeFails(t *testing.T) {
	env, f, req := badgeSendEnv(t)
	f.cards.failGrant = map[string]error{sdSora: errors.New("db down")}

	require.Nil(t, env.p.sendRecognition(req))
	require.Len(t, f.store.recognitions, 1, "the recognition stays")
	require.Len(t, f.cards.grants, 1, "junho still gets it")
	require.Contains(t, strings.Join(env.loggedErrors(), "\n"), sdSora)
	require.Len(t, *f.ephemeral, 1, "the sender is told it was sent")
}

func TestSendPrivateRecognitionAsCards(t *testing.T) {
	env, f, req := publicSendEnv(t)
	req.private = true

	require.Nil(t, env.p.sendRecognition(req))

	r := f.store.only(t)
	junho := f.postsIn("dm-" + sdJunho)[0]
	sora := f.postsIn("dm-" + sdSora)[0]
	copies := f.postsIn("dm-" + rrMember)
	require.Len(t, copies, 1, "one copy for the sender")
	cp := copies[0]
	for _, p := range []*model.Post{junho, sora, cp} {
		require.Equal(t, recognitionPostType, p.Type)
		require.Equal(t, true, p.GetProp("from_plugin"))
		require.Equal(t, r.ID, p.GetProp("rr_recognition_id"))
		require.Equal(t, "bot", p.UserId)
	}
	require.Equal(t, "junho님, sora님에게 감사 메시지를 보냈어요(채널에는 올라가지 않아요)\n> 배포 장애를 밤새 막아 줘서 고마워요\n:fire: 주도성", cp.Message,
		"the sender's language, display names without @")

	require.Equal(t, map[string]*sqlstore.RecognitionPost{
		junho.Id: {PostID: junho.Id, RecognitionID: r.ID, Kind: sqlstore.RecognitionPostPrivateCard, UserID: model.NewPointer(sdJunho)},
		sora.Id:  {PostID: sora.Id, RecognitionID: r.ID, Kind: sqlstore.RecognitionPostPrivateCard, UserID: model.NewPointer(sdSora)},
		cp.Id:    {PostID: cp.Id, RecognitionID: r.ID, Kind: sqlstore.RecognitionPostSenderCopy, UserID: model.NewPointer(rrMember)},
	}, f.cards.posts)
	require.Empty(t, f.postsIn(chPublic))
	require.Equal(t, "2명에게 감사 메시지를 보냈어요.", (*f.ephemeral)[0].Message, "the 008 confirmation stays")
}

// failLocks makes every lock attempt fail quickly.
func (e *sendEnv) failLocks(t *testing.T) {
	t.Helper()
	wait := recognitionLockWait
	recognitionLockWait = 50 * time.Millisecond
	t.Cleanup(func() { recognitionLockWait = wait })
	e.api.ExpectedCalls = removeCalls(e.api.ExpectedCalls, "KVSetWithOptions")
	e.api.On("KVSetWithOptions", mock.Anything, mock.Anything, mock.Anything).Return(false, nil)
}

// A recognition is locked from before its card appears until the last post is made, so a cancel,
// an edit or the delete hook cannot run in the middle of sending (SC-004).
func TestSendRecognitionHoldsItsLock(t *testing.T) {
	for name, private := range map[string]bool{"public": false, "private": true} {
		t.Run(name, func(t *testing.T) {
			env, f, req := badgeSendEnv(t)
			if private {
				req.private, req.badge = true, nil
			}

			require.Nil(t, env.p.sendRecognition(req))

			r := f.store.only(t)
			key := "mutex_rr_recognition_" + r.ID
			trace := *f.trace
			require.Equal(t, "lock "+key, trace[0], trace)
			require.Equal(t, "unlock "+key, trace[len(trace)-1], trace)
			posts := 0
			for _, step := range trace {
				if strings.HasPrefix(step, "post ") {
					posts++
				}
			}
			require.Equal(t, len(*f.posts), posts, "every post is made inside the lock")

			events := []string{}
			for _, step := range trace {
				if strings.HasPrefix(step, "event ") {
					events = append(events, step)
				}
			}
			if private {
				require.Equal(t, []string{"event user:" + rrMember, "event user:" + sdJunho, "event user:" + sdSora}, events)
			} else {
				require.Equal(t, []string{"event channel:" + *r.ChannelID}, events, "cards fetched before the post was linked fetch again")
			}
		})
	}
}

func TestSendRecognitionWhenItCannotLock(t *testing.T) {
	env, f, req := publicSendEnv(t)
	env.failLocks(t)

	issue := env.p.sendRecognition(req)

	require.NotNil(t, issue)
	require.Equal(t, "badges.server.rr.send.post_failed", issue.key)
	require.Empty(t, f.store.recognitions, "nothing is left behind")
	require.Empty(t, *f.posts)
}

// sendOrg gives rrMember the lead duty of "dev", junho a place in "dev" and sora one in "sales".
func sendOrg() memOrg {
	return memOrg{
		available: true,
		profiles: []sqlstore.OrgProfile{
			{UserID: rrMember, UnitID: "dev", PositionID: "middle", DutyID: "lead"},
			{UserID: sdJunho, UnitID: "dev", PositionID: "junior"},
			{UserID: sdSora, UnitID: "sales", PositionID: "senior"},
		},
		units: []sqlstore.OrgUnit{{ID: "dev", Type: "team"}, {ID: "sales", Type: "team"}},
		positions: []sqlstore.OrgPosition{
			{ID: "senior", Rank: 1, Kind: sqlstore.OrgKindPosition},
			{ID: "middle", Rank: 2, Kind: sqlstore.OrgKindPosition},
			{ID: "junior", Rank: 3, Kind: sqlstore.OrgKindPosition},
			{ID: "lead", Kind: sqlstore.OrgKindDuty},
		},
		leaderDuties: map[string][]string{rrTeam: {"lead"}},
	}
}

func TestSendRecordsEachRecipientsOrg(t *testing.T) {
	for _, private := range []bool{false, true} {
		env, f, req := publicSendEnv(t)
		env.mem.org = sendOrg()
		req.private = private

		require.Nil(t, env.p.sendRecognition(req))

		r := f.store.only(t)
		yes, no := true, false
		dev, sales := "dev", "sales"
		require.Equal(t, map[string]sqlstore.RecipientOrg{
			sdJunho: {Relation: sqlstore.RelationDown, SameUnit: &yes, SenderUnitID: &dev, RecipientUnitID: &dev},
			sdSora:  {Relation: sqlstore.RelationUp, SameUnit: &no, SenderUnitID: &dev, RecipientUnitID: &sales},
		}, r.RecipientOrg, "private=%v", private)
	}
}

// Every way of sending reaches storeRecognition, so each one records the relation (US1 AC8).
func TestEverySendPathRecordsTheRelation(t *testing.T) {
	down := sqlstore.RelationDown

	t.Run("one-line command", func(t *testing.T) {
		env, f, req := publicSendEnv(t)
		env.mem.org = sendOrg()
		env.runRecognitionCommand(t, rrMember, "/칭찬 @junho "+req.message)
		require.Equal(t, down, f.store.only(t).RecipientOrg[sdJunho].Relation)
	})

	t.Run("dialog", func(t *testing.T) {
		env, f, req := publicSendEnv(t)
		env.mem.org = sendOrg()
		resp := env.submit(t, rrMember, submitState(rrTeam, chPublic), map[string]any{
			"recipients": []any{"junho"}, "message": req.message, "visibility": "public",
		})
		require.Empty(t, resp.Errors)
		require.Equal(t, down, f.store.only(t).RecipientOrg[sdJunho].Relation)
	})

	t.Run("message menu", func(t *testing.T) {
		env, f, req := publicSendEnv(t)
		env.mem.org = sendOrg()
		env.addSourcePosts()
		env.channelAccess(chPublic2, rrMember, true, true)
		env.channelAccess(chPublic2, sdJunho, true, true)
		resp := env.submit(t, rrMember, sourceState(chPublic2, srcReply), map[string]any{
			"recipients": []any{"junho"}, "message": req.message, "visibility": "private",
		})
		require.Empty(t, resp.Errors)
		r := f.store.only(t)
		require.Equal(t, srcReply, *r.SourcePostID)
		require.Equal(t, down, r.RecipientOrg[sdJunho].Relation)
	})
}

// Without org data — no host tables, or the host flag off — sending, the settings, the unit lookup
// and the department tab all keep working (US4, SC-004).
func TestEverythingWorksWithoutOrgData(t *testing.T) {
	for name, setup := range map[string]func(t *testing.T, env *sendEnv){
		"no host tables": func(*testing.T, *sendEnv) {},
		"host flag off": func(t *testing.T, env *sendEnv) {
			t.Setenv(orgFeatureFlagEnv, "false")
			env.mem.org = sendOrg()
		},
	} {
		t.Run(name, func(t *testing.T) {
			env, f, req := publicSendEnv(t)
			setup(t, env)

			require.Nil(t, env.p.sendRecognition(req))
			r := f.store.only(t)
			require.Equal(t, sqlstore.RecipientOrg{Relation: sqlstore.RelationUnknown}, r.RecipientOrg[sdJunho])

			body := decodeJSON(t, env.do(http.MethodGet, "/settings?team_id="+rrTeam, rrAdmin, nil))
			require.Equal(t, map[string]any{"available": false, "duties": []any{}}, body["org"])
			require.Equal(t, []any{}, body["leader_duty_ids"])
			rec := env.do(http.MethodPut, "/settings?team_id="+rrTeam, rrAdmin, map[string]any{"timezone": "UTC"})
			require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

			rec = env.do(http.MethodGet, "/org/me?team_id="+rrTeam, rrMember, nil)
			require.JSONEq(t, `{"available": false, "unit": null}`, rec.Body.String())

			rec = env.do(http.MethodGet, panelPath(rrTeam, "department", ""), rrMember, nil)
			require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
			require.JSONEq(t, `{"items": [], "next_cursor": ""}`, rec.Body.String())
		})
	}
}

func TestSendWithoutOrgDataRecordsUnknown(t *testing.T) {
	env, f, req := publicSendEnv(t)

	require.Nil(t, env.p.sendRecognition(req))

	r := f.store.only(t)
	require.Equal(t, map[string]sqlstore.RecipientOrg{
		sdJunho: {Relation: sqlstore.RelationUnknown},
		sdSora:  {Relation: sqlstore.RelationUnknown},
	}, r.RecipientOrg)
}

func TestSendKeepsTheRecognitionWhenOrgReadFails(t *testing.T) {
	env, f, req := publicSendEnv(t)
	env.allowLogs()
	org := sendOrg()
	org.readErr = errors.New("connection lost")
	env.mem.org = org

	require.Nil(t, env.p.sendRecognition(req))

	r := f.store.only(t)
	require.Equal(t, sqlstore.RelationUnknown, r.RecipientOrg[sdJunho].Relation)
	require.Nil(t, r.RecipientOrg[sdJunho].RecipientUnitID)
	logged := env.loggedErrors()
	require.Len(t, logged, 1)
	require.Contains(t, logged[0], "connection lost")
}
