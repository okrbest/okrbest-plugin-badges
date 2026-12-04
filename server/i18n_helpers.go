package main

import (
	"github.com/mattermost/mattermost/server/public/model"

	"github.com/larkox/mattermost-plugin-badges/server/i18n"
)

const fallbackLocale = "en"

// serverLocale returns the server default locale, or English when it is not set.
func (p *Plugin) serverLocale() string {
	cfg := p.API.GetConfig()
	if cfg == nil || cfg.LocalizationSettings.DefaultServerLocale == nil || *cfg.LocalizationSettings.DefaultServerLocale == "" {
		return fallbackLocale
	}
	return *cfg.LocalizationSettings.DefaultServerLocale
}

// localeOf returns the user's locale, or the server default when the user has none.
func (p *Plugin) localeOf(user *model.User) string {
	if user == nil || user.Locale == "" {
		return p.serverLocale()
	}
	return user.Locale
}

// userLocale loads the user and returns their locale, or the server default when
// the user cannot be loaded.
func (p *Plugin) userLocale(userID string) string {
	user, err := p.mm.User.Get(userID)
	if err != nil {
		return p.serverLocale()
	}
	return p.localeOf(user)
}

// serverT translates in the server default locale. Use it for text many people see.
func (p *Plugin) serverT() i18n.Func {
	return p.i18n.For(p.serverLocale())
}

// tForUser translates in the locale of a user already loaded.
func (p *Plugin) tForUser(user *model.User) i18n.Func {
	return p.i18n.For(p.localeOf(user))
}

// userT translates in the locale of the user with the given ID.
func (p *Plugin) userT(userID string) i18n.Func {
	return p.i18n.For(p.userLocale(userID))
}

// botProfile describes the bot account. The host updates the display name and
// description of an existing bot on each activation, so callers pass the
// server default language. The username stays the same.
func botProfile(tr i18n.Func) *model.Bot {
	return &model.Bot{
		Username:    "badges",
		DisplayName: tr("badges.server.bot.display_name"),
		Description: tr("badges.server.bot.description"),
	}
}
