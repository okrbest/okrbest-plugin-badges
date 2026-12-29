package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gorilla/mux"
	"github.com/mattermost/mattermost/server/public/model"
	"github.com/mattermost/mattermost/server/public/pluginapi/cluster"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// maxCelebrationImportBody is the largest import request the server reads (research R8).
const maxCelebrationImportBody = 2 << 20

// maxCheerMessage is the longest cheer message, in characters (research R4).
const maxCheerMessage = 200

// celebrationUpcomingDays is how far ahead the celebrations tab looks (research R9).
const celebrationUpcomingDays = 7

// Why no cards will be posted (specs/016-celebrations/contracts/api.md §2).
const (
	celebrationPausedDisabled  = "disabled"
	celebrationPausedNoChannel = "no_channel"
)

func (p *Plugin) initializeCelebrationAPI(apiRouter *mux.Router) {
	apiRouter.HandleFunc("/celebrations", p.extractUserMiddleWare(p.getCelebrations, ResponseTypeJSON)).Methods(http.MethodGet)
	apiRouter.HandleFunc("/celebrations/me", p.extractUserMiddleWare(p.getOwnCelebrationDates, ResponseTypeJSON)).Methods(http.MethodGet)
	apiRouter.HandleFunc("/celebrations/cheer", p.extractUserMiddleWare(p.cheerCelebration, ResponseTypeJSON)).Methods(http.MethodPost)
	apiRouter.HandleFunc("/celebrations/import", p.extractUserMiddleWare(p.importCelebrations, ResponseTypeJSON)).Methods(http.MethodPost)
	apiRouter.HandleFunc("/celebrations/{user_id}", p.extractUserMiddleWare(p.putCelebrationProfile, ResponseTypeJSON)).Methods(http.MethodPut)
	p.initializeAwardAPI(apiRouter)
	p.initializeFeedbackAPI(apiRouter)
	p.initializeAnalyticsAPI(apiRouter)
	p.initializeCultureAPI(apiRouter)
	p.initializeStarterAPI(apiRouter)
	p.initializeOpsAPI(apiRouter)
}

type birthdayBody struct {
	Month int `json:"month"`
	Day   int `json:"day"`
}

type celebrationMemberBody struct {
	UserID    string        `json:"user_id"`
	Birthday  *birthdayBody `json:"birthday"`
	HireDate  *string       `json:"hire_date"`
	UpdatedBy string        `json:"updated_by,omitempty"`
	UpdatedAt int64         `json:"updated_at,omitempty"`
}

type celebrationUpcomingBody struct {
	UserID   string `json:"user_id"`
	Kind     string `json:"kind"`
	Years    int    `json:"years"`
	Date     string `json:"date"`
	PostDate string `json:"post_date"`
	Skipped  string `json:"skipped,omitempty"`
}

type celebrationsTabBody struct {
	Members  []celebrationMemberBody   `json:"members"`
	Left     []celebrationMemberBody   `json:"left"`
	Upcoming []celebrationUpcomingBody `json:"upcoming"`
	Paused   string                    `json:"paused,omitempty"`
}

func celebrationMemberOf(userID string, p *sqlstore.CelebrationProfile) celebrationMemberBody {
	out := celebrationMemberBody{UserID: userID}
	if p == nil {
		return out
	}
	if p.BirthMonth != nil && p.BirthDay != nil {
		out.Birthday = &birthdayBody{Month: *p.BirthMonth, Day: *p.BirthDay}
	}
	out.HireDate = p.HireDate
	out.UpdatedBy, out.UpdatedAt = p.UpdatedBy, p.UpdatedAt
	return out
}

// validBirthday reports whether month and day name a day of the year; February 29 counts
// (data-model.md CelebrationProfile.BirthMonth, CelebrationProfile.BirthDay).
func validBirthday(month, day int) bool {
	if month < 1 || month > 12 || day < 1 {
		return false
	}
	return day <= time.Date(2024, time.Month(month)+1, 0, 0, 0, 0, 0, time.UTC).Day()
}

var hireDatePattern = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

// minHireDate is the earliest hire date (data-model.md CelebrationProfile.HireDate).
var minHireDate = civilDate{Year: 1900, Month: time.January, Day: 1}

// validHireDate reports whether s is a real YYYY-MM-DD date on or after 1900-01-01.
func validHireDate(s string) bool {
	if !hireDatePattern.MatchString(s) {
		return false
	}
	d, err := parseCivilDate(s)
	return err == nil && !d.before(minHireDate)
}

// celebrationPaused says why the team's cards would not be posted, or "".
func (p *Plugin) celebrationPaused(settings *sqlstore.TeamRecognitionSettings) (string, error) {
	if !weeklySettings(settings).CelebrationsEnabled {
		return celebrationPausedDisabled, nil
	}
	if settings.RecognitionChannelID == nil || *settings.RecognitionChannelID == "" {
		return celebrationPausedNoChannel, nil
	}
	usable, err := p.thanksTimeChannelUsable(settings.TeamID, *settings.RecognitionChannelID)
	if err != nil || usable {
		return "", err
	}
	return celebrationPausedNoChannel, nil
}

// upcomingCelebrations lists the cards the next week's runs would post, starting today in the
// team's time zone, with the ones people turned off marked (research R9). Cards in posted, keyed
// by person, kind and year, are already up or going up, and are left out (FR-006).
func upcomingCelebrations(today civilDate, people []celebrationPerson, years string, posted map[sqlstore.CelebrationPostKey]bool) []celebrationUpcomingBody {
	out := []celebrationUpcomingBody{}
	for i := 0; i < celebrationUpcomingDays; i++ {
		postDate := today.addDays(i)
		dates, err := celebrationDates(postDate.String())
		if err != nil {
			continue
		}
		for _, c := range celebrationsFor(dates, people, years, true) {
			if posted[sqlstore.CelebrationPostKey{UserID: c.UserID, Kind: c.Kind, Year: c.Date.Year}] {
				continue
			}
			out = append(out, celebrationUpcomingBody{
				UserID: c.UserID, Kind: c.Kind, Years: c.Years,
				Date: c.Date.String(), PostDate: postDate.String(), Skipped: c.Skipped,
			})
		}
	}
	return out
}

// requireCelebrationManager writes the error and returns false unless userID may manage the
// team's celebrations.
func (p *Plugin) requireCelebrationManager(w http.ResponseWriter, userID, teamID string) bool {
	if teamID == "" {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrRequestInvalid, status: http.StatusBadRequest})
		return false
	}
	access, err := p.celebrationAccessFor(userID, teamID)
	if err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return false
	}
	if !access.manage {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrForbidden, status: http.StatusForbidden})
		return false
	}
	return true
}

func (p *Plugin) getCelebrations(w http.ResponseWriter, r *http.Request, userID string) {
	teamID := r.URL.Query().Get("team_id")
	if !p.requireCelebrationManager(w, userID, teamID) {
		return
	}
	body, err := p.celebrationsTab(teamID)
	if err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return
	}
	writeRecognitionJSON(w, http.StatusOK, body)
}

func (p *Plugin) celebrationsTab(teamID string) (*celebrationsTabBody, error) {
	settings, err := p.store.GetTeamRecognitionSettings(teamID)
	if err != nil {
		return nil, err
	}
	loc, err := settingsLocation(settings)
	if err != nil {
		return nil, err
	}
	members, err := p.store.CelebrationPeople(teamID, notificationPreferenceCategory())
	if err != nil {
		return nil, err
	}
	profiles, err := p.store.CelebrationProfiles(teamID)
	if err != nil {
		return nil, err
	}
	body := &celebrationsTabBody{Members: []celebrationMemberBody{}, Left: []celebrationMemberBody{}}
	byUser := make(map[string]*sqlstore.CelebrationProfile, len(profiles))
	for i := range profiles {
		byUser[profiles[i].UserID] = &profiles[i]
	}
	isMember := make(map[string]bool, len(members))
	for _, m := range members {
		isMember[m.UserID] = true
		body.Members = append(body.Members, celebrationMemberOf(m.UserID, byUser[m.UserID]))
	}
	for i := range profiles {
		if !isMember[profiles[i].UserID] {
			body.Left = append(body.Left, celebrationMemberOf(profiles[i].UserID, &profiles[i]))
		}
	}
	today := civilDateOf(notificationNow().In(loc))
	// The week ahead can reach into next year.
	keys, err := p.store.CelebrationPostKeysFor(teamID, today.Year, today.addDays(celebrationUpcomingDays-1).Year)
	if err != nil {
		return nil, err
	}
	posted := make(map[sqlstore.CelebrationPostKey]bool, len(keys))
	for _, k := range keys {
		posted[sqlstore.CelebrationPostKey{UserID: k.UserID, Kind: k.Kind, Year: k.Year}] = true
	}
	body.Upcoming = upcomingCelebrations(today, celebrationPeopleOf(members, profiles), weeklySettings(settings).AnniversaryYears, posted)
	if body.Paused, err = p.celebrationPaused(settings); err != nil {
		return nil, err
	}
	return body, nil
}

// celebrationProfileRequest must carry both keys; null clears that value.
type celebrationProfileRequest struct {
	Birthday json.RawMessage `json:"birthday"`
	HireDate json.RawMessage `json:"hire_date"`
}

func (p *Plugin) putCelebrationProfile(w http.ResponseWriter, r *http.Request, userID string) {
	teamID := r.URL.Query().Get("team_id")
	if !p.requireCelebrationManager(w, userID, teamID) {
		return
	}
	target := mux.Vars(r)["user_id"]
	invalid := func(field string) {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrRequestInvalid, status: http.StatusBadRequest, field: field})
	}
	var req celebrationProfileRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Birthday == nil || req.HireDate == nil {
		invalid("")
		return
	}
	next := sqlstore.CelebrationProfile{TeamID: teamID, UserID: target, UpdatedBy: userID, UpdatedAt: model.GetMillis()}
	if string(req.Birthday) != "null" {
		var b struct{ Month, Day *int }
		if json.Unmarshal(req.Birthday, &b) != nil || b.Month == nil || b.Day == nil || !validBirthday(*b.Month, *b.Day) {
			invalid("birthday")
			return
		}
		next.BirthMonth, next.BirthDay = b.Month, b.Day
	}
	if string(req.HireDate) != "null" {
		var h string
		if json.Unmarshal(req.HireDate, &h) != nil || !validHireDate(h) {
			invalid("hire_date")
			return
		}
		next.HireDate = &h
	}

	// The person must be in the team, or someone who left whose dates are still kept.
	existing, err := p.store.CelebrationProfile(teamID, target)
	if err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return
	}
	if existing == nil && !p.activeCelebrationMember(teamID, target) {
		invalid("user_id")
		return
	}
	if err := p.store.SaveCelebrationProfile(next); err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return
	}
	if next.BirthMonth == nil && next.HireDate == nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	writeRecognitionJSON(w, http.StatusOK, celebrationMemberOf(target, &next))
}

type celebrationImportRequest struct {
	CSV   *string `json:"csv"`
	Apply bool    `json:"apply"`
}

type celebrationImportBody struct {
	Added     int                      `json:"added"`
	Changed   int                      `json:"changed"`
	Unchanged int                      `json:"unchanged"`
	Errors    []celebrationImportError `json:"errors"`
	Applied   bool                     `json:"applied"`
}

// importCelebrations checks an import file and, with apply, saves its good lines in one
// transaction (contracts/api.md §4).
func (p *Plugin) importCelebrations(w http.ResponseWriter, r *http.Request, userID string) {
	teamID := r.URL.Query().Get("team_id")
	if !p.requireCelebrationManager(w, userID, teamID) {
		return
	}
	csvError := func(id string) {
		p.writeRecognitionError(w, userID, recognitionError{id: id, status: http.StatusBadRequest, field: "csv"})
	}
	var req celebrationImportRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxCelebrationImportBody)).Decode(&req); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			csvError(rrErrCelebrationsCSVTooLarge)
			return
		}
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrRequestInvalid, status: http.StatusBadRequest})
		return
	}
	if req.CSV == nil {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrRequestInvalid, status: http.StatusBadRequest, field: "csv"})
		return
	}
	existing, err := p.store.CelebrationProfiles(teamID)
	if err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return
	}
	plan, err := planCelebrationImport(*req.CSV, p.celebrationCSVLookup(teamID), existing)
	switch {
	case errors.Is(err, errCSVHeader):
		csvError(rrErrCelebrationsCSVHeader)
		return
	case errors.Is(err, errCSVTooLarge):
		csvError(rrErrCelebrationsCSVTooLarge)
		return
	case err != nil:
		p.writeRecognitionInternalError(w, userID, err)
		return
	}
	if req.Apply {
		now := model.GetMillis()
		for i := range plan.Changes {
			plan.Changes[i].TeamID, plan.Changes[i].UpdatedBy, plan.Changes[i].UpdatedAt = teamID, userID, now
		}
		if err := p.store.SaveCelebrationProfiles(plan.Changes); err != nil {
			p.writeRecognitionInternalError(w, userID, err)
			return
		}
	}
	writeRecognitionJSON(w, http.StatusOK, celebrationImportBody{
		Added: plan.Added, Changed: plan.Changed, Unchanged: plan.Unchanged, Errors: plan.Errors, Applied: req.Apply,
	})
}

// celebrationCSVLookup finds an import's people in one store query.
func (p *Plugin) celebrationCSVLookup(teamID string) csvLookup {
	return func(usernames, emails []string) (map[string]csvUser, map[string]csvUser, error) {
		users, err := p.store.CelebrationCSVUsers(teamID, usernames, emails)
		if err != nil {
			return nil, nil, err
		}
		byUsername, byEmail := map[string]csvUser{}, map[string]csvUser{}
		for _, u := range users {
			found := csvUser{UserID: u.UserID, Member: u.Member}
			byUsername[u.Username] = found
			if u.Email != "" {
				byEmail[u.Email] = found
			}
		}
		return byUsername, byEmail, nil
	}
}

type cheerRequest struct {
	PostID  string `json:"post_id"`
	Message string `json:"message"`
}

// cheerCelebration replies to a celebration card as the person who pressed "축하하기"
// (specs/016-celebrations/contracts/api.md §6, research R4).
func (p *Plugin) cheerCelebration(w http.ResponseWriter, r *http.Request, userID string) {
	fail := func(id string, status int, field string) {
		p.writeRecognitionError(w, userID, recognitionError{id: id, status: status, field: field})
	}
	var req cheerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.PostID == "" {
		fail(rrErrRequestInvalid, http.StatusBadRequest, "")
		return
	}
	card, appErr := p.API.GetPost(req.PostID)
	// Anyone can post a message of the card's type through the API; only the bot's are cards.
	if appErr != nil || card == nil || card.Type != celebrationPostType || card.UserId != p.BotUserID || card.DeleteAt != 0 {
		fail(rrErrNotFound, http.StatusNotFound, "")
		return
	}
	ch, appErr := p.API.GetChannel(card.ChannelId)
	if appErr != nil || ch == nil {
		fail(rrErrNotFound, http.StatusNotFound, "")
		return
	}
	if !p.activeCelebrationMember(ch.TeamId, userID) {
		fail(rrErrCelebrationsCannotCheer, http.StatusForbidden, "")
		return
	}
	if celebrated, _ := card.GetProp("rr_celebration_user_id").(string); celebrated == userID {
		fail(rrErrCelebrationsOwnCard, http.StatusBadRequest, "")
		return
	}
	message := strings.TrimSpace(req.Message)
	if message == "" || utf8.RuneCountInString(message) > maxCheerMessage {
		fail(rrErrCelebrationsMessage, http.StatusBadRequest, "message")
		return
	}
	if !p.canCheerIn(ch, userID) {
		fail(rrErrCelebrationsCannotPost, http.StatusForbidden, "")
		return
	}
	reply, appErr := p.API.CreatePost(&model.Post{UserId: userID, ChannelId: ch.Id, RootId: card.Id, Message: message})
	if appErr != nil {
		p.mm.Log.Error("Failed to post a cheer", "post_id", card.Id, "user_id", userID, "error", appErr.Error())
		fail(rrErrInternal, http.StatusInternalServerError, "")
		return
	}
	p.countCheer(card.Id, userID)
	writeRecognitionJSON(w, http.StatusOK, map[string]string{"post_id": reply.Id})
}

// celebrationCheeredByProp holds the IDs of the people who cheered a card, each once
// (research R3). The card shows how many there are.
const celebrationCheeredByProp = "rr_cheered_by"

// celebrationCheeredBy reads the card's cheered-by list, a []string as set here or a []any as
// read back from the database.
func celebrationCheeredBy(card *model.Post) []string {
	switch v := card.GetProp(celebrationCheeredByProp).(type) {
	case []string:
		return v
	case []any:
		out := make([]string, 0, len(v))
		for _, id := range v {
			if s, ok := id.(string); ok {
				out = append(out, s)
			}
		}
		return out
	}
	return nil
}

// countCheer adds userID to the card's cheered-by list under the card's lock. The reply is
// already posted, so a failure here is only logged: the count stays one short.
func (p *Plugin) countCheer(cardID, userID string) {
	unlock, err := p.lockCelebrationCard(cardID)
	if err != nil {
		p.mm.Log.Warn("Failed to lock a celebration card to count a cheer", "post_id", cardID, "error", err.Error())
		return
	}
	defer unlock()
	card, appErr := p.API.GetPost(cardID)
	if appErr != nil {
		p.mm.Log.Warn("Failed to read a celebration card to count a cheer", "post_id", cardID, "error", appErr.Error())
		return
	}
	cheered := celebrationCheeredBy(card)
	for _, id := range cheered {
		if id == userID {
			return
		}
	}
	card = card.Clone()
	card.AddProp(celebrationCheeredByProp, append(append([]string{}, cheered...), userID))
	// Only props change, so the host keeps EditAt and the card shows no "edited" mark.
	if _, appErr := p.API.UpdatePost(card); appErr != nil {
		p.mm.Log.Warn("Failed to count a cheer on a celebration card", "post_id", cardID, "error", appErr.Error())
	}
}

// lockCelebrationCard serializes changes to one card's cheered-by list across the cluster.
func (p *Plugin) lockCelebrationCard(cardID string) (unlock func(), err error) {
	mutex, err := cluster.NewMutex(p.API, "rr_celebration_card_"+cardID)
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

// canCheerIn reports whether userID may reply in the card's channel, adding them to it when it
// is public, they are not a member yet, and they may join the team's public channels. The reply
// is posted by the plugin, which the host does not check, so the right to post is checked here,
// after joining too: a channel can keep its members from posting.
// A person who joined and then may not post stays in the channel: it is a public channel they
// were allowed to join.
func (p *Plugin) canCheerIn(ch *model.Channel, userID string) bool {
	if ch.DeleteAt != 0 {
		return false
	}
	if !p.isChannelMember(ch.Id, userID) {
		if ch.Type != model.ChannelTypeOpen || !p.API.HasPermissionToTeam(userID, ch.TeamId, model.PermissionJoinPublicChannels) {
			return false
		}
		if _, appErr := p.API.AddChannelMember(ch.Id, userID); appErr != nil {
			p.mm.Log.Warn("Failed to add a member to the channel of a celebration card",
				"channel_id", ch.Id, "user_id", userID, "error", appErr.Error())
			return false
		}
	}
	return p.API.HasPermissionToChannel(userID, ch.Id, model.PermissionCreatePost)
}

type ownCelebrationBody struct {
	Birthday *birthdayBody `json:"birthday"`
	HireDate *string       `json:"hire_date"`
}

// getOwnCelebrationDates answers the requester's own dates in the team, for the settings window
// (specs/016-celebrations/contracts/api.md §5). It never answers anyone else's.
func (p *Plugin) getOwnCelebrationDates(w http.ResponseWriter, r *http.Request, userID string) {
	teamID := r.URL.Query().Get("team_id")
	if teamID == "" {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrRequestInvalid, status: http.StatusBadRequest})
		return
	}
	if !p.recognitionAccessFor(userID, teamID).member {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrForbidden, status: http.StatusForbidden})
		return
	}
	saved, err := p.store.CelebrationProfile(teamID, userID)
	if err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return
	}
	mine := celebrationMemberOf(userID, saved)
	writeRecognitionJSON(w, http.StatusOK, ownCelebrationBody{Birthday: mine.Birthday, HireDate: mine.HireDate})
}
