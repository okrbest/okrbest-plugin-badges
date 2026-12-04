package main

import (
	"net/http"
	"testing"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/mattermost/mattermost/server/public/plugin/plugintest"
	"github.com/mattermost/mattermost/server/public/pluginapi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/larkox/mattermost-plugin-badges/server/i18n"
)

func newLocaleTestPlugin(t *testing.T, serverLocale *string) (*Plugin, *plugintest.API) {
	t.Helper()
	api := &plugintest.API{}
	t.Cleanup(func() { api.AssertExpectations(t) })
	api.On("GetConfig").Return(&model.Config{
		LocalizationSettings: model.LocalizationSettings{DefaultServerLocale: serverLocale},
	}).Maybe()

	tr, err := i18n.New()
	require.NoError(t, err)

	p := &Plugin{}
	p.SetAPI(api)
	p.mm = pluginapi.NewClient(api, nil)
	p.i18n = tr
	return p, api
}

func TestServerLocale(t *testing.T) {
	p, _ := newLocaleTestPlugin(t, model.NewPointer("ko"))
	assert.Equal(t, "ko", p.serverLocale())

	p, _ = newLocaleTestPlugin(t, model.NewPointer(""))
	assert.Equal(t, "en", p.serverLocale())

	p, _ = newLocaleTestPlugin(t, nil)
	assert.Equal(t, "en", p.serverLocale())
}

func TestUserLocale(t *testing.T) {
	p, api := newLocaleTestPlugin(t, model.NewPointer("ko"))
	api.On("GetUser", "korean").Return(&model.User{Id: "korean", Locale: "ko"}, nil)
	api.On("GetUser", "english").Return(&model.User{Id: "english", Locale: "en"}, nil)
	api.On("GetUser", "unset").Return(&model.User{Id: "unset", Locale: ""}, nil)
	api.On("GetUser", "missing").Return(nil, model.NewAppError("GetUser", "not_found", nil, "", http.StatusNotFound))

	assert.Equal(t, "ko", p.userLocale("korean"))
	assert.Equal(t, "en", p.userLocale("english"))
	assert.Equal(t, "ko", p.userLocale("unset"), "empty user locale uses the server default")
	assert.Equal(t, "ko", p.userLocale("missing"), "unknown user uses the server default")
}

func TestLocaleOfUser(t *testing.T) {
	p, _ := newLocaleTestPlugin(t, model.NewPointer(""))
	assert.Equal(t, "ko", p.localeOf(&model.User{Locale: "ko"}))
	assert.Equal(t, "en", p.localeOf(&model.User{Locale: ""}), "no user or server locale falls back to English")
	assert.Equal(t, "en", p.localeOf(nil))
}

func TestBotProfileUsesGivenLanguage(t *testing.T) {
	en, ko := testTranslators(t)

	enBot := botProfile(en)
	assert.Equal(t, "badges", enBot.Username)
	assert.Equal(t, "Badges Bot", enBot.DisplayName)
	assert.Equal(t, "Created by the Badges plugin.", enBot.Description)

	koBot := botProfile(ko)
	assert.Equal(t, "badges", koBot.Username)
	assert.Equal(t, "뱃지 봇", koBot.DisplayName)
	assert.Equal(t, "뱃지 플러그인이 만든 봇입니다.", koBot.Description)
}
