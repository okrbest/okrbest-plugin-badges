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
	rrErrFeedbackStrengths     = "rr.feedback.strengths_length"
	rrErrFeedbackSuggestions   = "rr.feedback.suggestions_length"
	rrErrFeedbackClosed        = "rr.feedback.closed"
	rrErrFeedbackAnswered      = "rr.feedback.answered"
	rrErrFeedbackReceiver      = "rr.feedback.receiver_invalid"
	rrErrFeedbackPublishDone   = "rr.feedback.publish_done"
	rrErrFeedbackNoChannel     = "rr.feedback.no_channel"
	rrErrFeedbackGiverGone     = "rr.feedback.giver_inactive"
	rrErrFeedbackReceiverGone  = "rr.feedback.receiver_inactive"
	rrErrFeedbackPublishFailed = "rr.feedback.publish_failed"
)

// Limits of a request (data-model.md FeedbackRequest, FeedbackAsk).
const (
	maxFeedbackTopic   = 100
	maxFeedbackAsks    = 5
	maxFeedbackDueDays = 30
	// defaultFeedbackDueDays is how far ahead the request dialog sets the due date.
	defaultFeedbackDueDays = 7
)

// How much of each list the feedback tab shows (research R11).
const (
	feedbackTabMyRequests = 20
	feedbackTabReceived   = 50
	feedbackTabSent       = 20
)

// Limits of feedback (data-model.md Feedback.strengths, Feedback.suggestions).
const (
	minFeedbackStrengths = 10
	maxFeedbackText      = 1000
)

// How feedback is made public, as the API shows it (contracts/api.md).
const (
	feedbackPublishNone      = "none"
	feedbackPublishWithdrawn = "withdrawn"
	feedbackPublished        = "published"
)

func (p *Plugin) initializeFeedbackAPI(apiRouter *mux.Router) {
	apiRouter.HandleFunc("/feedback", p.extractUserMiddleWare(p.getFeedbackTab, ResponseTypeJSON)).Methods(http.MethodGet)
	apiRouter.HandleFunc("/feedback", p.extractUserMiddleWare(p.giveFeedback, ResponseTypeJSON)).Methods(http.MethodPost)
	apiRouter.HandleFunc("/feedback/requests", p.extractUserMiddleWare(p.createFeedbackRequest, ResponseTypeJSON)).Methods(http.MethodPost)
	apiRouter.HandleFunc("/feedback/requests/{id}", p.extractUserMiddleWare(p.getFeedbackRequest, ResponseTypeJSON)).Methods(http.MethodGet)
	apiRouter.HandleFunc("/feedback/requests/{id}/answer", p.extractUserMiddleWare(p.answerFeedback, ResponseTypeJSON)).Methods(http.MethodPost)
	apiRouter.HandleFunc("/feedback/{id}", p.extractUserMiddleWare(p.getOneFeedback, ResponseTypeJSON)).Methods(http.MethodGet)
	apiRouter.HandleFunc("/feedback/{id}/publish_request", p.extractUserMiddleWare(p.askToPublishFeedback, ResponseTypeJSON)).Methods(http.MethodPost)
	apiRouter.HandleFunc("/feedback/{id}/publish", p.extractUserMiddleWare(p.decideFeedbackPublish, ResponseTypeJSON)).Methods(http.MethodPost)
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
		sqlstore.ErrFeedbackClosed:      {id: rrErrFeedbackClosed, status: http.StatusConflict},
		sqlstore.ErrFeedbackAnswered:    {id: rrErrFeedbackAnswered, status: http.StatusConflict},
	} {
		if errors.Is(err, known) {
			p.writeRecognitionError(w, userID, e)
			return
		}
	}
	p.writeRecognitionInternalError(w, userID, err)
}

// feedbackBody is one feedback, for its giver and receiver only (FR-011).
type feedbackBody struct {
	ID                string             `json:"id"`
	RequestID         *string            `json:"request_id"`
	Topic             string             `json:"topic"`
	Giver             feedbackPersonBody `json:"giver"`
	Receiver          feedbackPersonBody `json:"receiver"`
	Strengths         string             `json:"strengths"`
	Suggestions       string             `json:"suggestions"`
	Publish           string             `json:"publish"`
	RecognitionPostID *string            `json:"recognition_post_id"`
	CreatedAt         int64              `json:"created_at"`
}

// feedbackPublishOf says how feedback stands: published but its recognition gone is withdrawn
// (research R10).
func feedbackPublishOf(f *sqlstore.Feedback) (string, *string) {
	switch {
	case f.PublishState == nil:
		return feedbackPublishNone, nil
	case *f.PublishState != feedbackPublished:
		return *f.PublishState, nil
	case f.RecognitionGone:
		return feedbackPublishWithdrawn, nil
	default:
		return feedbackPublished, f.RecognitionPostID
	}
}

func (fp *feedbackPeople) feedback(f *sqlstore.Feedback) feedbackBody {
	publish, postID := feedbackPublishOf(f)
	return feedbackBody{
		ID: f.ID, RequestID: f.RequestID, Topic: f.Topic, Giver: fp.of(f.GiverID), Receiver: fp.of(f.ReceiverID),
		Strengths: f.Strengths, Suggestions: f.Suggestions, Publish: publish, RecognitionPostID: postID, CreatedAt: f.CreatedAt,
	}
}

// feedbackRequestViewBody is one request as its requester and the people asked see it. Only the
// requester gets the asks (FR-012).
type feedbackRequestViewBody struct {
	ID           string             `json:"id"`
	Requester    feedbackPersonBody `json:"requester"`
	Topic        string             `json:"topic"`
	DueOn        string             `json:"due_on"`
	Status       string             `json:"status"`
	SourcePostID *string            `json:"source_post_id"`
	Open         bool               `json:"open"`
	IsRequester  bool               `json:"is_requester"`
	Answered     bool               `json:"answered"`
	Asks         *[]feedbackAskBody `json:"asks,omitempty"`
}

// feedbackRequestOpen says whether a request still takes answers by the server's clock; the store
// decides by the database's when one comes (research R2).
func feedbackRequestOpen(r *sqlstore.FeedbackRequest) bool {
	return r.Status == sqlstore.FeedbackOpen && notificationNow().UnixMilli() < r.DueUntil
}

// feedbackRequestTakesAnswers says whether the people asked can still answer: the request is open
// and its requester is still an active member (an answer to a gone requester gets 409 closed).
func (p *Plugin) feedbackRequestTakesAnswers(r *sqlstore.FeedbackRequest) bool {
	return feedbackRequestOpen(r) && p.activeCelebrationMember(r.TeamID, r.RequesterID)
}

// visitFeedbackRequest reads the request a call names, with its asks, for its requester or a
// person asked; to anyone else it is not found.
func (p *Plugin) visitFeedbackRequest(r *http.Request, teamID, userID string) (*sqlstore.FeedbackRequest, []sqlstore.FeedbackAsk, error) {
	req, err := p.store.FeedbackRequest(mux.Vars(r)["id"])
	if err != nil {
		return nil, nil, err
	}
	if req.TeamID != teamID {
		return nil, nil, sqlstore.ErrFeedbackNotFound
	}
	asks, err := p.store.FeedbackAsks([]string{req.ID})
	if err != nil {
		return nil, nil, err
	}
	if req.RequesterID == userID {
		return req, asks, nil
	}
	for _, a := range asks {
		if a.UserID == userID {
			return req, asks, nil
		}
	}
	return nil, nil, sqlstore.ErrFeedbackNotFound
}

// getFeedbackRequest describes a request for its card and the answer dialog.
func (p *Plugin) getFeedbackRequest(w http.ResponseWriter, r *http.Request, userID string) {
	teamID, ok := p.feedbackCaller(w, r, userID)
	if !ok {
		return
	}
	req, asks, err := p.visitFeedbackRequest(r, teamID, userID)
	if err != nil {
		p.writeFeedbackError(w, userID, err)
		return
	}
	people := p.newFeedbackPeople(teamID)
	out := feedbackRequestViewBody{
		ID: req.ID, Requester: people.of(req.RequesterID), Topic: req.Topic, DueOn: req.DueOn, Status: req.Status,
		SourcePostID: req.SourcePostID, Open: p.feedbackRequestTakesAnswers(req), IsRequester: req.RequesterID == userID,
	}
	for _, a := range asks {
		if a.UserID == userID {
			out.Answered = a.Answered
		}
	}
	if out.IsRequester {
		mine := people.myRequest(req, asks)
		out.Asks = &mine.Asks
	}
	writeRecognitionJSON(w, http.StatusOK, out)
}

// feedbackTexts trims what someone wrote and checks its lengths.
func feedbackTexts(strengths, suggestions string) (string, string, *recognitionError) {
	strengths, suggestions = strings.TrimSpace(strengths), strings.TrimSpace(suggestions)
	if n := utf8.RuneCountInString(strengths); n < minFeedbackStrengths || n > maxFeedbackText {
		return "", "", badField(rrErrFeedbackStrengths, "strengths")
	}
	if utf8.RuneCountInString(suggestions) > maxFeedbackText {
		return "", "", badField(rrErrFeedbackSuggestions, "suggestions")
	}
	return strengths, suggestions, nil
}

// answerFeedback saves a person's one answer to a request and tells the requester (FR-005~FR-007).
func (p *Plugin) answerFeedback(w http.ResponseWriter, r *http.Request, userID string) {
	var body struct {
		Strengths   string `json:"strengths"`
		Suggestions string `json:"suggestions"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrRequestInvalid, status: http.StatusBadRequest})
		return
	}
	teamID, ok := p.feedbackCaller(w, r, userID)
	if !ok {
		return
	}
	strengths, suggestions, e := feedbackTexts(body.Strengths, body.Suggestions)
	if e != nil {
		p.writeRecognitionError(w, userID, *e)
		return
	}
	req, _, err := p.visitFeedbackRequest(r, teamID, userID)
	if err == nil && req.RequesterID == userID {
		err = sqlstore.ErrFeedbackNotFound
	}
	if err == nil && !p.activeCelebrationMember(teamID, req.RequesterID) {
		err = sqlstore.ErrFeedbackClosed
	}
	if err != nil {
		p.writeFeedbackError(w, userID, err)
		return
	}
	f := sqlstore.Feedback{
		ID: model.NewId(), TeamID: teamID, RequestID: &req.ID, GiverID: userID, ReceiverID: req.RequesterID,
		Strengths: strengths, Suggestions: suggestions, CreatedAt: notificationNow().UnixMilli(),
	}
	if err := p.store.AnswerFeedback(f); err != nil {
		p.writeFeedbackError(w, userID, err)
		return
	}
	saved, err := p.store.GetFeedback(f.ID)
	if err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return
	}
	// A request always has a topic.
	p.notifyFeedback(saved, "badges.server.rr.feedback.dm.answered", "badges.server.rr.feedback.dm.answered")
	writeRecognitionJSON(w, http.StatusCreated, p.newFeedbackPeople(teamID).feedback(saved))
}

// giveFeedback saves feedback given without a request and tells the receiver (FR-007, FR-008).
func (p *Plugin) giveFeedback(w http.ResponseWriter, r *http.Request, userID string) {
	var body struct {
		ReceiverID  string `json:"receiver_id"`
		Topic       string `json:"topic"`
		Strengths   string `json:"strengths"`
		Suggestions string `json:"suggestions"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrRequestInvalid, status: http.StatusBadRequest})
		return
	}
	teamID, ok := p.feedbackCaller(w, r, userID)
	if !ok {
		return
	}
	if body.ReceiverID == userID || !p.activeCelebrationMember(teamID, body.ReceiverID) {
		p.writeRecognitionError(w, userID, *badField(rrErrFeedbackReceiver, "receiver_id"))
		return
	}
	topic, ok := feedbackTopic(body.Topic, false)
	if !ok {
		p.writeRecognitionError(w, userID, *badField(rrErrFeedbackTopicLength, "topic"))
		return
	}
	strengths, suggestions, e := feedbackTexts(body.Strengths, body.Suggestions)
	if e != nil {
		p.writeRecognitionError(w, userID, *e)
		return
	}
	f := sqlstore.Feedback{
		ID: model.NewId(), TeamID: teamID, GiverID: userID, ReceiverID: body.ReceiverID, Topic: topic,
		Strengths: strengths, Suggestions: suggestions, CreatedAt: notificationNow().UnixMilli(),
	}
	if err := p.store.GiveFeedback(f); err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return
	}
	saved, err := p.store.GetFeedback(f.ID)
	if err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return
	}
	p.notifyFeedback(saved, "badges.server.rr.feedback.dm.given", "badges.server.rr.feedback.dm.given_untitled")
	writeRecognitionJSON(w, http.StatusCreated, p.newFeedbackPeople(teamID).feedback(saved))
}

type feedbackDueBody struct {
	Default string `json:"default"`
	Min     string `json:"min"`
	Max     string `json:"max"`
}

type feedbackToAnswerBody struct {
	ID           string             `json:"id"`
	Requester    feedbackPersonBody `json:"requester"`
	Topic        string             `json:"topic"`
	DueOn        string             `json:"due_on"`
	SourcePostID *string            `json:"source_post_id"`
}

type feedbackTabBody struct {
	Today      string                  `json:"today"`
	Due        feedbackDueBody         `json:"due"`
	CanPublish bool                    `json:"can_publish"`
	ToAnswer   []feedbackToAnswerBody  `json:"to_answer"`
	MyRequests []feedbackMyRequestBody `json:"my_requests"`
	Received   []feedbackBody          `json:"received"`
	Sent       []feedbackBody          `json:"sent"`
}

// getFeedbackTab lists the caller's own feedback: requests to answer, their requests with who
// answered, what they got and what they gave (FR-011, FR-012, research R11, R13).
func (p *Plugin) getFeedbackTab(w http.ResponseWriter, r *http.Request, userID string) {
	teamID, ok := p.feedbackCaller(w, r, userID)
	if !ok {
		return
	}
	out, err := p.feedbackTab(teamID, userID)
	if err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return
	}
	writeRecognitionJSON(w, http.StatusOK, out)
}

func (p *Plugin) feedbackTab(teamID, userID string) (*feedbackTabBody, error) {
	today, _, err := p.feedbackToday(teamID)
	if err != nil {
		return nil, err
	}
	out := &feedbackTabBody{
		Today: today.String(),
		Due: feedbackDueBody{
			Default: today.addDays(defaultFeedbackDueDays).String(), Min: today.addDays(1).String(), Max: today.addDays(maxFeedbackDueDays).String(),
		},
		CanPublish: p.recognitionChannel(teamID) != nil,
		ToAnswer:   []feedbackToAnswerBody{}, MyRequests: []feedbackMyRequestBody{}, Received: []feedbackBody{}, Sent: []feedbackBody{},
	}
	people := p.newFeedbackPeople(teamID)
	toAnswer, err := p.store.FeedbackToAnswer(teamID, userID)
	if err != nil {
		return nil, err
	}
	for _, q := range toAnswer {
		if !p.activeCelebrationMember(teamID, q.RequesterID) {
			continue
		}
		out.ToAnswer = append(out.ToAnswer, feedbackToAnswerBody{
			ID: q.ID, Requester: people.of(q.RequesterID), Topic: q.Topic, DueOn: q.DueOn, SourcePostID: q.SourcePostID,
		})
	}
	mine, err := p.store.FeedbackRequestsBy(teamID, userID, feedbackTabMyRequests)
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0, len(mine))
	for _, q := range mine {
		ids = append(ids, q.ID)
	}
	asks, err := p.store.FeedbackAsks(ids)
	if err != nil {
		return nil, err
	}
	for _, q := range mine {
		out.MyRequests = append(out.MyRequests, people.myRequest(q, asks))
	}
	received, err := p.store.FeedbackReceived(teamID, userID, feedbackTabReceived)
	if err != nil {
		return nil, err
	}
	for _, f := range received {
		out.Received = append(out.Received, people.feedback(f))
	}
	sent, err := p.store.FeedbackSent(teamID, userID, feedbackTabSent)
	if err != nil {
		return nil, err
	}
	for _, f := range sent {
		out.Sent = append(out.Sent, people.feedback(f))
	}
	return out, nil
}
