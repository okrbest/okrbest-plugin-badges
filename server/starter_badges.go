package main

import (
	"context"
	"net/http"
	"strings"

	"github.com/gorilla/mux"
	"github.com/mattermost/mattermost/server/public/model"
	"github.com/mattermost/mattermost/server/public/pluginapi/cluster"

	"github.com/larkox/mattermost-plugin-badges/badgesmodel"
)

// The starter badge set: seven badges to attach to a recognition, made in one step so a team
// that just turned the plugin on has some (specs/031-onboarding/contracts/api.md). Badges belong
// to the whole server, so there is one set, kept under the one badge type the plugin's bot makes.

// starterBadge is one badge of the set, with the catalog keys of its name and description.
type starterBadge struct {
	key, emoji, nameKey, descriptionKey string
}

// starterBadges are the set, in the order they are shown.
var starterBadges = []starterBadge{
	{"helper", "handshake", "badges.server.rr.starter.helper.name", "badges.server.rr.starter.helper.description"},
	{"solver", "hammer_and_wrench", "badges.server.rr.starter.solver.name", "badges.server.rr.starter.solver.description"},
	{"detail", "mag", "badges.server.rr.starter.detail.name", "badges.server.rr.starter.detail.description"},
	{"idea", "bulb", "badges.server.rr.starter.idea.name", "badges.server.rr.starter.idea.description"},
	{"doer", "rocket", "badges.server.rr.starter.doer.name", "badges.server.rr.starter.doer.description"},
	{"cheer", "tada", "badges.server.rr.starter.cheer.name", "badges.server.rr.starter.cheer.description"},
	{"growth", "seedling", "badges.server.rr.starter.growth.name", "badges.server.rr.starter.growth.description"},
}

const starterTypeNameKey = "badges.server.rr.starter.type_name"

// starterLocales are the languages the set can be made in. A badge made in one is the same
// badge in the other, so adding the set again in another language makes no second one.
var starterLocales = []string{"ko", "en"}

func (p *Plugin) initializeStarterAPI(apiRouter *mux.Router) {
	apiRouter.HandleFunc("/badges/starter", p.extractUserMiddleWare(p.getStarterBadges, ResponseTypeJSON)).Methods(http.MethodGet)
	apiRouter.HandleFunc("/badges/starter", p.extractUserMiddleWare(p.addStarterBadges, ResponseTypeJSON)).Methods(http.MethodPost)
}

type starterBadgeBody struct {
	Key         string `json:"key"`
	Emoji       string `json:"emoji"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Exists      bool   `json:"exists"`
}

type starterBadgesBody struct {
	Badges   []starterBadgeBody `json:"badges"`
	Existing int                `json:"existing"`
	// Created is how many badges this request made.
	Created *int `json:"created,omitempty"`
}

// starterShelf is the set as it is on the server: the type, when there is one, and which
// badges of the set are under it.
type starterShelf struct {
	kind   *badgesmodel.BadgeTypeDefinition
	exists map[string]bool
}

func sameBadgeName(a, b string) bool {
	return strings.EqualFold(strings.TrimSpace(a), strings.TrimSpace(b))
}

// readStarterShelf finds the plugin's own badge type and the badges of the set under it.
// Another plugin's type, or an admin's badge with the same name, is not part of the set.
//
// A badge under the type stands for one badge of the set: by its name in either language, else
// by its picture, else (renamed and given another picture) for whichever is still unclaimed.
// So a badge an admin edited is not made again, and the type never gets an eighth from here.
func (p *Plugin) readStarterShelf() (*starterShelf, error) {
	shelf := &starterShelf{exists: map[string]bool{}}
	types, err := p.store.GetRawTypes()
	if err != nil {
		return nil, err
	}
	for _, t := range types {
		if t.CreatedBy == p.BotUserID {
			shelf.kind = t
			break
		}
	}
	if shelf.kind == nil {
		return shelf, nil
	}
	all, err := p.store.GetRawBadges()
	if err != nil {
		return nil, err
	}
	var unclaimed []*badgesmodel.Badge
	for _, b := range all {
		if b.Type == shelf.kind.ID {
			unclaimed = append(unclaimed, b)
		}
	}
	claim := func(matches func(sb starterBadge, b *badgesmodel.Badge) bool) {
		for _, sb := range starterBadges {
			if shelf.exists[sb.key] {
				continue
			}
			for i, b := range unclaimed {
				if matches(sb, b) {
					shelf.exists[sb.key] = true
					unclaimed = append(unclaimed[:i], unclaimed[i+1:]...)
					break
				}
			}
		}
	}
	claim(p.hasStarterName)
	claim(func(sb starterBadge, b *badgesmodel.Badge) bool {
		return b.ImageType == badgesmodel.ImageTypeEmoji && b.Image == sb.emoji
	})
	claim(func(starterBadge, *badgesmodel.Badge) bool { return true })
	return shelf, nil
}

// hasStarterName reports whether the badge carries the set's name for it in either language.
func (p *Plugin) hasStarterName(sb starterBadge, b *badgesmodel.Badge) bool {
	for _, locale := range starterLocales {
		if sameBadgeName(b.Name, p.i18n.For(locale)(sb.nameKey)) {
			return true
		}
	}
	return false
}

// starterBody describes the set in the reader's language.
func (p *Plugin) starterBody(shelf *starterShelf, reader *model.User) *starterBadgesBody {
	tr := p.tForUser(reader)
	body := &starterBadgesBody{Badges: make([]starterBadgeBody, 0, len(starterBadges))}
	for _, sb := range starterBadges {
		exists := shelf.exists[sb.key]
		if exists {
			body.Existing++
		}
		body.Badges = append(body.Badges, starterBadgeBody{
			Key: sb.key, Emoji: sb.emoji, Name: tr(sb.nameKey), Description: tr(sb.descriptionKey), Exists: exists,
		})
	}
	return body
}

// starterAdmin checks that the caller manages the team the request names, and loads them.
func (p *Plugin) starterAdmin(w http.ResponseWriter, r *http.Request, userID string) (*model.User, bool) {
	teamID := r.URL.Query().Get("team_id")
	if !model.IsValidId(teamID) {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrRequestInvalid, status: http.StatusBadRequest})
		return nil, false
	}
	if !p.recognitionAccessFor(userID, teamID).admin {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrForbidden, status: http.StatusForbidden})
		return nil, false
	}
	reader, err := p.mm.User.Get(userID)
	if err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return nil, false
	}
	return reader, true
}

// getStarterBadges lists the set and which of its badges exist.
func (p *Plugin) getStarterBadges(w http.ResponseWriter, r *http.Request, userID string) {
	reader, ok := p.starterAdmin(w, r, userID)
	if !ok {
		return
	}
	shelf, err := p.readStarterShelf()
	if err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return
	}
	writeRecognitionJSON(w, http.StatusOK, p.starterBody(shelf, reader))
}

// lockStarterBadges keeps two requests, on any node, from making the set at the same time.
func (p *Plugin) lockStarterBadges() (unlock func(), err error) {
	mutex, err := cluster.NewMutex(p.API, "rr_starter_badges")
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), recognitionLockWait)
	defer cancel()
	if err := mutex.LockWithContext(ctx); err != nil {
		return nil, err
	}
	return mutex.Unlock, nil
}

// addStarterBadges makes the badges of the set that are missing, in the caller's language.
func (p *Plugin) addStarterBadges(w http.ResponseWriter, r *http.Request, userID string) {
	reader, ok := p.starterAdmin(w, r, userID)
	if !ok {
		return
	}
	unlock, err := p.lockStarterBadges()
	if err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return
	}
	defer unlock()

	shelf, err := p.readStarterShelf()
	if err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return
	}
	tr := p.tForUser(reader)
	if shelf.kind == nil {
		// The bot owns the type; anyone may give its badges, which is what attaching one to a
		// recognition needs.
		kind, err := p.store.AddType(&badgesmodel.BadgeTypeDefinition{
			Name:      tr(starterTypeNameKey),
			CreatedBy: p.BotUserID,
			CanGrant:  badgesmodel.PermissionScheme{Everyone: true},
		})
		if err != nil {
			p.writeRecognitionInternalError(w, userID, err)
			return
		}
		shelf.kind = kind
	}
	created := 0
	for _, sb := range starterBadges {
		if shelf.exists[sb.key] {
			continue
		}
		if _, err := p.store.AddBadge(&badgesmodel.Badge{
			Name: tr(sb.nameKey), Description: tr(sb.descriptionKey),
			Image: sb.emoji, ImageType: badgesmodel.ImageTypeEmoji, Multiple: true,
			Type: shelf.kind.ID, CreatedBy: p.BotUserID,
		}); err != nil {
			// What was made stays; adding again makes the rest.
			p.writeRecognitionInternalError(w, userID, err)
			return
		}
		shelf.exists[sb.key] = true
		created++
	}
	body := p.starterBody(shelf, reader)
	body.Created = &created
	writeRecognitionJSON(w, http.StatusOK, body)
}
