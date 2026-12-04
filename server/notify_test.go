package main

import (
	"testing"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/larkox/mattermost-plugin-badges/badgesmodel"
)

// notifyEnv has a granter "alice", a recipient "bob" and an emoji badge "Helper".
func notifyEnv(t *testing.T, granterLocale, recipientLocale string) (*flowEnv, *model.User, *[]*model.Post) {
	t.Helper()
	env := newFlowEnv(t, "en")
	env.addUser("granter", "alice", granterLocale, userRoles)
	bob := env.addUser("bob", "bob", recipientLocale, userRoles)
	env.store.getBadgeDetails = func(id badgesmodel.BadgeID) (*badgesmodel.BadgeDetails, error) {
		return &badgesmodel.BadgeDetails{Badge: badgesmodel.Badge{
			ID: id, Name: "Helper", Image: "star", ImageType: badgesmodel.ImageTypeEmoji, Type: "type1",
		}}, nil
	}
	env.store.getTypeSubscriptions = func(badgesmodel.BadgeType) ([]string, error) { return nil, nil }
	env.api.On("GetDirectChannel", "bot", mock.Anything).Return(func(_, other string) *model.Channel {
		return &model.Channel{Id: "dm-" + other}
	}, nil).Maybe()
	return env, bob, env.capturePosts()
}

// capturePosts records copies of posts the plugin creates.
func (e *flowEnv) capturePosts() *[]*model.Post {
	posts := &[]*model.Post{}
	e.api.On("CreatePost", mock.Anything).Run(func(a mock.Arguments) {
		e.mu.Lock()
		defer e.mu.Unlock()
		*posts = append(*posts, a.Get(0).(*model.Post).Clone())
	}).Return(&model.Post{}, nil).Maybe()
	return posts
}

func onlyAttachment(t *testing.T, posts []*model.Post, channelID string) *model.MessageAttachment {
	t.Helper()
	var found []*model.Post
	for _, p := range posts {
		if p.ChannelId == channelID {
			found = append(found, p)
		}
	}
	require.Len(t, found, 1, channelID)
	attachments := found[0].Attachments()
	require.Len(t, attachments, 1)
	return attachments[0]
}

func TestGrantDMFollowsRecipientLanguage(t *testing.T) {
	cases := []struct {
		granter, recipient string
		title, text        string
	}{
		{"en", "en", ":star: badge granted!", "@alice granted you the :star: `Helper` badge.\nWhy? great help"},
		{"en", "ko", ":star: 뱃지를 받았습니다!", "@alice님이 :star: `Helper` 뱃지를 부여했습니다.\n사유: great help"},
		{"ko", "en", ":star: badge granted!", "@alice granted you the :star: `Helper` badge.\nWhy? great help"},
	}
	for _, c := range cases {
		env, bob, posts := notifyEnv(t, c.granter, c.recipient)
		env.p.notifyGrant("b1", "granter", bob, false, "channel", "great help")

		a := onlyAttachment(t, *posts, "dm-bob")
		assert.Equal(t, c.title, a.Title, "%s->%s", c.granter, c.recipient)
		assert.Equal(t, c.text, a.Text, "%s->%s", c.granter, c.recipient)
	}
}

func TestGrantDMWithoutReasonHasNoReasonLine(t *testing.T) {
	env, bob, posts := notifyEnv(t, "en", "ko")
	env.p.notifyGrant("b1", "granter", bob, false, "channel", "")
	a := onlyAttachment(t, *posts, "dm-bob")
	assert.Equal(t, "@alice님이 :star: `Helper` 뱃지를 부여했습니다.", a.Text)
}

func TestUngrantDMFollowsRecipientLanguage(t *testing.T) {
	for locale, want := range map[string][2]string{
		"en": {":star: badge removed", "@alice removed the :star: `Helper` badge from you."},
		"ko": {":star: 뱃지가 회수되었습니다", "@alice님이 :star: `Helper` 뱃지를 회수했습니다."},
	} {
		env, bob, posts := notifyEnv(t, "en", locale)
		env.p.notifyUngrant("b1", "granter", bob)

		a := onlyAttachment(t, *posts, "dm-bob")
		assert.Equal(t, want[0], a.Title, locale)
		assert.Equal(t, want[1], a.Text, locale)
	}
}

func TestNotifyHereWithoutPermissionTellsGranterInTheirLanguage(t *testing.T) {
	for locale, want := range map[string]string{
		"en": "You don't have permissions to notify the grant on this channel.",
		"ko": "이 채널에 부여 알림을 올릴 권한이 없습니다.",
	} {
		env, bob, _ := notifyEnv(t, locale, "en")
		env.api.On("HasPermissionToChannel", "granter", "channel", model.PermissionCreatePost).Return(false)
		ephemeral := env.captureEphemeral()

		env.p.notifyGrant("b1", "granter", bob, true, "channel", "")
		require.Len(t, *ephemeral, 1)
		assert.Equal(t, want, (*ephemeral)[0].Message, locale)
	}
}

// Channel posts are read by many people, so they use the server default
// language regardless of the granter's and recipient's languages.
func TestChannelGrantPostsUseServerLanguage(t *testing.T) {
	for serverLocale, want := range map[string][2]string{
		"en": {":star: badge granted!", "@alice granted @bob the :star: `Helper` badge.\nWhy? great help"},
		"ko": {":star: 뱃지를 부여했습니다!", "@alice님이 @bob님에게 :star: `Helper` 뱃지를 부여했습니다.\n사유: great help"},
	} {
		env, bob, posts := notifyEnv(t, "en", "en")
		env.api.ExpectedCalls = removeCalls(env.api.ExpectedCalls, "GetConfig")
		env.api.On("GetConfig").Return(&model.Config{
			LocalizationSettings: model.LocalizationSettings{DefaultServerLocale: model.NewPointer(serverLocale)},
		})
		env.store.getTypeSubscriptions = func(badgesmodel.BadgeType) ([]string, error) { return []string{"sub1"}, nil }
		env.api.On("HasPermissionToChannel", "granter", "channel", model.PermissionCreatePost).Return(true)

		env.p.notifyGrant("b1", "granter", bob, true, "channel", "great help")

		for _, channelID := range []string{"sub1", "channel"} {
			a := onlyAttachment(t, *posts, channelID)
			assert.Equal(t, want[0], a.Title, "%s %s", serverLocale, channelID)
			assert.Equal(t, want[1], a.Text, "%s %s", serverLocale, channelID)
		}
	}
}
