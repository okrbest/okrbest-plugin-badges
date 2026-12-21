package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gorilla/mux"
	"github.com/mattermost/mattermost/server/public/model"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// Peer feedback (specs/025-peer-feedback/contracts/api.md). Its content is only ever shown to the
// person who gave it and the person who got it (FR-011); nothing here logs a pair of people or
// what one wrote to the other (FR-021).

// Error IDs of the feedback API.
const (
	rrErrFeedbackNotFound      = "rr.feedback.not_found"
	rrErrFeedbackTopicLength   = "rr.feedback.topic_length"
	rrErrFeedbackAsksInvalid   = "rr.feedback.asks_invalid"
	rrErrFeedbackAskNotAllowed = "rr.feedback.ask_not_allowed"
	rrErrFeedbackDueInvalid    = "rr.feedback.due_invalid"
	rrErrFeedbackSourceInvalid = "rr.feedback.source_invalid"
	rrErrFeedbackTooManyOpen   = "rr.feedback.too_many_open"
)

// Limits of a request (data-model.md FeedbackRequest, FeedbackAsk).
const (
	maxFeedbackTopic   = 100
	maxFeedbackAsks    = 5
	maxFeedbackDueDays = 30
)

func (p *Plugin) initializeFeedbackAPI(apiRouter *mux.Router) {
	apiRouter.HandleFunc("/feedback/requests", p.extractUserMiddleWare(p.createFeedbackRequest, ResponseTypeJSON)).Methods(http.MethodPost)
}

// feedbackPersonBody is a person as feedback shows them; active is a member of the team now.
type feedbackPersonBody struct {
	ID          string `json:"id"`
	Username    string `json:"username"`
	DisplayName string `json:"display_name"`
	Active      bool   `json:"active"`
}

type feedbackAskBody struct {
	User     feedbackPersonBody `json:"user"`
	Answered bool               `json:"answered"`
}

// feedbackMyRequestBody is a request as its requester sees it: who answered, never what.
type feedbackMyRequestBody struct {
	ID           string            `json:"id"`
	Topic        string            `json:"topic"`
	DueOn        string            `json:"due_on"`
	Status       string            `json:"status"`
	SourcePostID *string           `json:"source_post_id"`
	CreatedAt    int64             `json:"created_at"`
	Asks         []feedbackAskBody `json:"asks"`
}

// feedbackPeople describes people for one request, each read once.
type feedbackPeople struct {
	p      *Plugin
	teamID string
	seen   map[string]feedbackPersonBody
}

func (p *Plugin) newFeedbackPeople(teamID string) *feedbackPeople {
	return &feedbackPeople{p: p, teamID: teamID, seen: map[string]feedbackPersonBody{}}
}

func (fp *feedbackPeople) of(userID string) feedbackPersonBody {
	if body, ok := fp.seen[userID]; ok {
		return body
	}
	body := feedbackPersonBody{ID: userID}
	if u, appErr := fp.p.API.GetUser(userID); appErr == nil && u != nil {
		body.Username = u.Username
		body.DisplayName = fp.p.displayName(u)
	}
	body.Active = fp.p.activeCelebrationMember(fp.teamID, userID)
	fp.seen[userID] = body
	return body
}

func (fp *feedbackPeople) myRequest(r *sqlstore.FeedbackRequest, asks []sqlstore.FeedbackAsk) feedbackMyRequestBody {
	out := feedbackMyRequestBody{
		ID: r.ID, Topic: r.Topic, DueOn: r.DueOn, Status: r.Status, SourcePostID: r.SourcePostID, CreatedAt: r.CreatedAt,
		Asks: []feedbackAskBody{},
	}
	for _, a := range asks {
		if a.RequestID == r.ID {
			out.Asks = append(out.Asks, feedbackAskBody{User: fp.of(a.UserID), Answered: a.Answered})
		}
	}
	return out
}

// feedbackCaller checks that the caller is an active member of the request's team and answers
// 403 otherwise.
func (p *Plugin) feedbackCaller(w http.ResponseWriter, r *http.Request, userID string) (string, bool) {
	teamID := r.URL.Query().Get("team_id")
	if !p.activeCelebrationMember(teamID, userID) {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrForbidden, status: http.StatusForbidden})
		return "", false
	}
	return teamID, true
}

// feedbackToday is the day in the team's time zone now.
func (p *Plugin) feedbackToday(teamID string) (civilDate, *time.Location, error) {
	loc, err := p.teamLocation(teamID)
	if err != nil {
		return civilDate{}, nil, err
	}
	return civilDateOf(notificationNow().In(loc)), loc, nil
}

// feedbackTopic trims a topic and reports whether it has at most maxFeedbackTopic characters, and
// at least one when required.
func feedbackTopic(topic string, required bool) (string, bool) {
	topic = strings.TrimSpace(topic)
	n := utf8.RuneCountInString(topic)
	return topic, n <= maxFeedbackTopic && (n > 0 || !required)
}

// createFeedbackRequest asks one to five members for feedback and sends each a DM (FR-001~FR-004).
func (p *Plugin) createFeedbackRequest(w http.ResponseWriter, r *http.Request, userID string) {
	var req struct {
		Topic        string   `json:"topic"`
		UserIDs      []string `json:"user_ids"`
		DueOn        string   `json:"due_on"`
		SourcePostID *string  `json:"source_post_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrRequestInvalid, status: http.StatusBadRequest})
		return
	}
	teamID, ok := p.feedbackCaller(w, r, userID)
	if !ok {
		return
	}
	topic, ok := feedbackTopic(req.Topic, true)
	if !ok {
		p.writeRecognitionError(w, userID, *badField(rrErrFeedbackTopicLength, "topic"))
		return
	}
	if e := p.checkFeedbackAsks(teamID, userID, req.UserIDs); e != nil {
		p.writeRecognitionError(w, userID, *e)
		return
	}
	today, loc, err := p.feedbackToday(teamID)
	if err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return
	}
	due, err := parseCivilDate(req.DueOn)
	if err != nil || due.String() != req.DueOn || !today.before(due) || today.addDays(maxFeedbackDueDays).before(due) {
		p.writeRecognitionError(w, userID, *badField(rrErrFeedbackDueInvalid, "due_on"))
		return
	}
	var source *string
	if req.SourcePostID != nil && *req.SourcePostID != "" {
		if _, issue := p.checkSourcePost(teamID, userID, *req.SourcePostID); issue != nil {
			p.writeRecognitionError(w, userID, *badField(rrErrFeedbackSourceInvalid, "source_post_id"))
			return
		}
		source = req.SourcePostID
	}
	next := due.addDays(1)
	request := sqlstore.FeedbackRequest{
		ID: model.NewId(), TeamID: teamID, RequesterID: userID, Topic: topic, SourcePostID: source,
		DueOn: due.String(), DueUntil: time.Date(next.Year, next.Month, next.Day, 0, 0, 0, 0, loc).UnixMilli(),
		Status: sqlstore.FeedbackOpen, CreatedAt: notificationNow().UnixMilli(), UserIDs: req.UserIDs,
	}
	if err := p.store.CreateFeedbackRequest(request, sqlstore.FeedbackMaxOpen); err != nil {
		p.writeFeedbackError(w, userID, err)
		return
	}
	p.notifyFeedbackRequest(&request, due)
	asks := make([]sqlstore.FeedbackAsk, 0, len(req.UserIDs))
	for _, id := range req.UserIDs {
		asks = append(asks, sqlstore.FeedbackAsk{RequestID: request.ID, UserID: id})
	}
	writeRecognitionJSON(w, http.StatusCreated, p.newFeedbackPeople(teamID).myRequest(&request, asks))
}

// checkFeedbackAsks checks whom a request asks: one to five people, none twice, not the requester,
// each an active member of the team.
func (p *Plugin) checkFeedbackAsks(teamID, requesterID string, ids []string) *recognitionError {
	if len(ids) == 0 || len(ids) > maxFeedbackAsks {
		return badField(rrErrFeedbackAsksInvalid, "user_ids")
	}
	seen := map[string]bool{}
	for _, id := range ids {
		if id == requesterID || seen[id] {
			return badField(rrErrFeedbackAsksInvalid, "user_ids")
		}
		seen[id] = true
	}
	for _, id := range ids {
		if !p.activeCelebrationMember(teamID, id) {
			return badField(rrErrFeedbackAskNotAllowed, "user_ids")
		}
	}
	return nil
}

// writeFeedbackError answers a store error.
func (p *Plugin) writeFeedbackError(w http.ResponseWriter, userID string, err error) {
	for known, e := range map[error]recognitionError{
		sqlstore.ErrFeedbackNotFound:    {id: rrErrFeedbackNotFound, status: http.StatusNotFound},
		sqlstore.ErrFeedbackTooManyOpen: {id: rrErrFeedbackTooManyOpen, status: http.StatusConflict},
	} {
		if errors.Is(err, known) {
			p.writeRecognitionError(w, userID, e)
			return
		}
	}
	p.writeRecognitionInternalError(w, userID, err)
}
