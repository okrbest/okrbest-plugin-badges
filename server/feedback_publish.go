package main

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/gorilla/mux"
	"github.com/mattermost/mattermost/server/public/model"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// Making what went well a public recognition, with the giver's consent
// (specs/025-peer-feedback/research.md R8~R10). The receiver asks, the giver agrees or declines.
// An agreement posts an ordinary public recognition from the giver to the receiver: no points,
// values or badge, and never the suggestions (FR-015, FR-016). Logs carry the feedback ID only.

// feedbackPublishPostType is the post type of the consent DM, drawn by the webapp as a card with
// agree and decline buttons (research R7).
const feedbackPublishPostType = "custom_rr_feedback_publish"

// visitFeedback returns the feedback in the URL when it is in the team and the user gave or
// received it. Anything else is not found (contracts/api.md).
func (p *Plugin) visitFeedback(r *http.Request, teamID, userID string) (*sqlstore.Feedback, error) {
	f, err := p.store.GetFeedback(mux.Vars(r)["id"])
	if err != nil {
		return nil, err
	}
	if f.TeamID != teamID || (f.GiverID != userID && f.ReceiverID != userID) {
		return nil, sqlstore.ErrFeedbackNotFound
	}
	return f, nil
}

// writeFeedback answers with the feedback as the store has it now.
func (p *Plugin) writeFeedback(w http.ResponseWriter, userID, teamID, id string) {
	saved, err := p.store.GetFeedback(id)
	if err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return
	}
	writeRecognitionJSON(w, http.StatusOK, p.newFeedbackPeople(teamID).feedback(saved))
}

func (p *Plugin) feedbackConflict(w http.ResponseWriter, userID, id string) {
	p.writeRecognitionError(w, userID, recognitionError{id: id, status: http.StatusConflict})
}

// getOneFeedback shows feedback to its giver and receiver, for the consent card.
func (p *Plugin) getOneFeedback(w http.ResponseWriter, r *http.Request, userID string) {
	teamID, ok := p.feedbackCaller(w, r, userID)
	if !ok {
		return
	}
	f, err := p.visitFeedback(r, teamID, userID)
	if err != nil {
		p.writeFeedbackError(w, userID, err)
		return
	}
	writeRecognitionJSON(w, http.StatusOK, p.newFeedbackPeople(teamID).feedback(f))
}

// askToPublishFeedback lets the receiver ask the giver, once, to make the strengths public.
func (p *Plugin) askToPublishFeedback(w http.ResponseWriter, r *http.Request, userID string) {
	teamID, ok := p.feedbackCaller(w, r, userID)
	if !ok {
		return
	}
	f, err := p.visitFeedback(r, teamID, userID)
	if err == nil && f.ReceiverID != userID {
		err = sqlstore.ErrFeedbackNotFound
	}
	if err != nil {
		p.writeFeedbackError(w, userID, err)
		return
	}
	switch {
	case f.PublishState != nil:
		p.feedbackConflict(w, userID, rrErrFeedbackPublishDone)
		return
	case p.recognitionChannel(teamID) == nil:
		p.feedbackConflict(w, userID, rrErrFeedbackNoChannel)
		return
	case !p.activeCelebrationMember(teamID, f.GiverID):
		p.feedbackConflict(w, userID, rrErrFeedbackGiverGone)
		return
	}
	asked, err := p.store.AskFeedbackPublish(f.ID, notificationNow().UnixMilli())
	if err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return
	}
	if !asked {
		p.feedbackConflict(w, userID, rrErrFeedbackPublishDone)
		return
	}
	if !p.notifyFeedbackPublishAsked(f) {
		// The giver cannot decide without the card, so the request is taken back.
		if err := p.store.UnaskFeedbackPublish(f.ID); err != nil {
			p.mm.Log.Warn("Failed to take back a feedback publish request", "feedback_id", f.ID, "error", err.Error())
		}
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrFeedbackPublishFailed, status: http.StatusInternalServerError})
		return
	}
	p.writeFeedback(w, userID, teamID, f.ID)
}

// notifyFeedbackPublishAsked sends the giver the consent card in their language and reports
// whether it was sent.
func (p *Plugin) notifyFeedbackPublishAsked(f *sqlstore.Feedback) bool {
	giver, appErr := p.API.GetUser(f.GiverID)
	receiver, appErr2 := p.API.GetUser(f.ReceiverID)
	if appErr != nil || appErr2 != nil || giver == nil || receiver == nil {
		p.mm.Log.Warn("Failed to read the people of a feedback", "feedback_id", f.ID)
		return false
	}
	t := p.tForUser(giver)
	post := &model.Post{Type: feedbackPublishPostType, Message: strings.Join([]string{
		t("badges.server.rr.feedback.dm.publish_asked", receiver.Username),
		quote(quietMentions(f.Strengths)),
		t("badges.server.rr.feedback.dm.publish_terms"),
	}, "\n")}
	post.AddProp("from_plugin", true)
	post.AddProp("rr_feedback_id", f.ID)
	post.AddProp("rr_feedback_team_id", f.TeamID)
	if err := p.mm.Post.DM(p.BotUserID, giver.Id, post); err != nil {
		p.mm.Log.Warn("Failed to send a feedback consent DM", "feedback_id", f.ID, "error", err.Error())
		return false
	}
	return true
}

// decideFeedbackPublish takes the giver's answer. Of agreements at the same time one wins and
// posts the recognition; if it cannot, the feedback goes back to asked (research R8).
func (p *Plugin) decideFeedbackPublish(w http.ResponseWriter, r *http.Request, userID string) {
	var body struct {
		Agree *bool `json:"agree"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Agree == nil {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrRequestInvalid, status: http.StatusBadRequest})
		return
	}
	teamID, ok := p.feedbackCaller(w, r, userID)
	if !ok {
		return
	}
	f, err := p.visitFeedback(r, teamID, userID)
	if err == nil && f.GiverID != userID {
		err = sqlstore.ErrFeedbackNotFound
	}
	if err != nil {
		p.writeFeedbackError(w, userID, err)
		return
	}
	switch {
	case f.PublishState == nil || *f.PublishState != sqlstore.FeedbackPublishAsked:
		p.feedbackConflict(w, userID, rrErrFeedbackPublishDone)
		return
	case *body.Agree && p.recognitionChannel(teamID) == nil:
		p.feedbackConflict(w, userID, rrErrFeedbackNoChannel)
		return
	case *body.Agree && !p.activeCelebrationMember(teamID, f.ReceiverID):
		p.feedbackConflict(w, userID, rrErrFeedbackReceiverGone)
		return
	}
	won, err := p.store.DecideFeedbackPublish(f.ID, *body.Agree, notificationNow().UnixMilli())
	if err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return
	}
	if !won {
		p.feedbackConflict(w, userID, rrErrFeedbackPublishDone)
		return
	}
	if *body.Agree && !p.publishFeedback(f) {
		if err := p.store.RevertFeedbackPublish(f.ID); err != nil {
			p.mm.Log.Error("Failed to undo publishing feedback", "feedback_id", f.ID, "error", err.Error())
		}
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrFeedbackPublishFailed, status: http.StatusInternalServerError})
		return
	}
	p.writeFeedback(w, userID, teamID, f.ID)
}

// publishFeedback posts the strengths as the giver's public recognition of the receiver in the
// recognition channel, and links it. The giver is told in the bot DM (research R9).
func (p *Plugin) publishFeedback(f *sqlstore.Feedback) bool {
	giver, appErr := p.API.GetUser(f.GiverID)
	receiver, appErr2 := p.API.GetUser(f.ReceiverID)
	dm, appErr3 := p.API.GetDirectChannel(p.BotUserID, f.GiverID)
	if appErr != nil || appErr2 != nil || appErr3 != nil || giver == nil || receiver == nil || dm == nil {
		p.mm.Log.Warn("Failed to read what publishing feedback needs", "feedback_id", f.ID)
		return false
	}
	req := sendRequest{
		teamID: f.TeamID, sender: giver, recipients: []*model.User{receiver}, message: f.Strengths,
		hereChannelID: dm.Id, destination: destinationOrg,
	}
	if issue := p.sendPublicRecognition(&req); issue != nil {
		p.mm.Log.Warn("Failed to publish feedback", "feedback_id", f.ID, "issue", issue.key)
		return false
	}
	// The recognition is out: a failed link shows the feedback as published without its card,
	// which is better than going back to asked and posting it twice.
	if err := p.store.SetFeedbackRecognition(f.ID, req.recognitionID); err != nil {
		p.mm.Log.Error("Failed to link feedback to its recognition", "feedback_id", f.ID, "recognition_id", req.recognitionID, "error", err.Error())
	}
	return true
}
