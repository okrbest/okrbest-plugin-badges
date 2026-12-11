package main

import (
	"net/http"
	"sync"

	"github.com/gorilla/mux"
	"github.com/mattermost/mattermost/server/public/model"
	"github.com/mattermost/mattermost/server/public/plugin"
	"github.com/mattermost/mattermost/server/public/pluginapi"
	"github.com/mattermost/mattermost/server/public/pluginapi/cluster"
	"github.com/pkg/errors"

	"github.com/larkox/mattermost-plugin-badges/server/i18n"
	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

type Plugin struct {
	plugin.MattermostPlugin

	configurationLock sync.RWMutex
	configuration     *configuration

	mm               *pluginapi.Client
	i18n             *i18n.Translator
	BotUserID        string
	store            Store
	sqlStore         *sqlstore.SQLStore
	router           *mux.Router
	badgeAdminUserID string
}

func (p *Plugin) ServeHTTP(_ *plugin.Context, w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	p.router.ServeHTTP(w, r)
}

// MessageWillBeUpdated keeps recognition cards from being edited outside the card (009).
func (p *Plugin) MessageWillBeUpdated(_ *plugin.Context, newPost, oldPost *model.Post) (*model.Post, string) {
	return p.recognitionMessageWillBeUpdated(newPost, oldPost)
}

// MessageHasBeenDeleted keeps recognitions in step with deleted recognition posts (009).
func (p *Plugin) MessageHasBeenDeleted(_ *plugin.Context, post *model.Post) {
	p.recognitionMessageHasBeenDeleted(post)
}

func (p *Plugin) OnActivate() error {
	p.mm = pluginapi.NewClient(p.API, p.Driver)
	translator, err := i18n.New()
	if err != nil {
		return errors.Wrap(err, "failed to load message catalogs")
	}
	p.i18n = translator

	botID, err := p.mm.Bot.EnsureBot(botProfile(p.serverT()))
	if err != nil {
		return errors.Wrap(err, "failed to ensure badges bot")
	}
	p.BotUserID = botID

	apiClient := sqlstore.NewClient(p.mm, p.API)
	sqlStore, err := sqlstore.New(apiClient)
	if err != nil {
		return errors.Wrap(err, "failed creating the SQL store")
	}
	p.sqlStore = sqlStore

	mutex, err := cluster.NewMutex(p.API, "Badges_dbMutex")
	if err != nil {
		return errors.Wrap(err, "failed creating cluster mutex")
	}
	if err := func() error {
		mutex.Lock()
		defer mutex.Unlock()

		if err := sqlStore.RunMigrations(); err != nil {
			return errors.Wrap(err, "failed to run migrations")
		}
		if err := sqlStore.MigrateFromKV(p.API); err != nil {
			p.API.LogWarn("KV to DB migration encountered an error", "error", err.Error())
		}
		return nil
	}(); err != nil {
		return err
	}

	p.store = NewSQLStoreAdapter(sqlStore, p.API)
	p.initializeAPI()

	// Scheduled notifications (013).
	if err := p.startNotificationRunner(notificationJobs); err != nil {
		return errors.Wrap(err, "invalid scheduled notification kinds")
	}

	return p.registerCommands()
}

// OnDeactivate stops the scheduled notification runner (013).
func (p *Plugin) OnDeactivate() error {
	p.stopNotificationRunner()
	return nil
}
