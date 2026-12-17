package main

import (
	"errors"
	"sync"

	"github.com/mattermost/mattermost/server/public/model"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// Host edits and deletions of recognition posts (specs/009-recognition-cards/research.md R3, R4).

// cardEdits is the edit allow table: the text the plugin is about to give a post. The host runs
// MessageWillBeUpdated for the plugin's own UpdatePost too, in the same process and call, so
// this is how the hook tells the plugin's edits from a user's (R3).
var cardEdits = struct {
	sync.Mutex
	messages map[string]string
}{messages: map[string]string{}}

func allowCardEdit(postID, message string) {
	cardEdits.Lock()
	defer cardEdits.Unlock()
	cardEdits.messages[postID] = message
}

func forgetCardEdit(postID string) {
	cardEdits.Lock()
	defer cardEdits.Unlock()
	delete(cardEdits.messages, postID)
}

func cardEditAllowed(postID, message string) bool {
	cardEdits.Lock()
	defer cardEdits.Unlock()
	allowed, ok := cardEdits.messages[postID]
	return ok && allowed == message
}

// recognitionMessageWillBeUpdated refuses edits of recognition posts made outside the card:
// only host actions that keep the text, type and recognition (such as pinning) and the plugin's
// own edits pass. The reason is in the server language: the hook cannot tell who is editing.
func (p *Plugin) recognitionMessageWillBeUpdated(newPost, oldPost *model.Post) (*model.Post, string) {
	if oldPost == nil || (oldPost.Type != recognitionPostType && newPost.Type != recognitionPostType) {
		return newPost, ""
	}
	if cardEditAllowed(newPost.Id, newPost.Message) {
		return newPost, ""
	}
	if newPost.Message == oldPost.Message && newPost.Type == oldPost.Type &&
		newPost.GetProp("rr_recognition_id") == oldPost.GetProp("rr_recognition_id") {
		return newPost, ""
	}
	return nil, p.serverT()("badges.server.rr.post.edit_refused")
}

// recognitionMessageHasBeenDeleted follows the host's deletion of a recognition post (R4).
// Deleting a public card within 15 minutes cancels the recognition; later it only hides it.
// Any other post of a recognition only leaves its record. A recognition that is gone already,
// as when the plugin deletes the posts of a canceled one, needs nothing.
func (p *Plugin) recognitionMessageHasBeenDeleted(post *model.Post) {
	id, _ := post.GetProp("rr_recognition_id").(string)
	if id == "" {
		return
	}
	// The 15 minutes are judged when the post was deleted, not after waiting for the lock.
	deletedAt := model.GetMillis()
	unlock, err := p.lockRecognition(id)
	if err != nil {
		p.mm.Log.Error("Failed to lock a recognition after its post was deleted", "recognition_id", id, "post_id", post.Id, "error", err.Error())
		p.hideRecognitionOfDeletedCard(id, post.Id, deletedAt)
		return
	}
	defer unlock()

	r, err := p.store.GetRecognition(id)
	if errors.Is(err, sqlstore.ErrRecognitionNotFound) {
		return
	}
	if err != nil {
		p.mm.Log.Error("Failed to load a recognition after its post was deleted", "recognition_id", id, "post_id", post.Id, "error", err.Error())
		return
	}

	if r.Visibility != sqlstore.RecognitionPublic || derefString(r.PostID) != post.Id {
		p.forgetRecognitionPost(r.ID, post.Id)
		return
	}
	if withinEditWindow(r, deletedAt) {
		err := p.takeBackRecognition(r, post.Id)
		// When the store finds the 15 minutes over by the database clock, the points stay and
		// the card is handled as deleted later (specs/018-reward-redemption research R2).
		if !errors.Is(err, sqlstore.ErrEditWindowClosed) {
			if err != nil && !errors.Is(err, sqlstore.ErrRecognitionNotFound) {
				p.mm.Log.Error("Failed to cancel a recognition whose card was deleted", "recognition_id", r.ID, "error", err.Error())
			}
			return
		}
	}
	if err := p.store.MarkRecognitionPostMissing(r.ID, deletedAt); err != nil {
		p.mm.Log.Error("Failed to hide a recognition whose card was deleted", "recognition_id", r.ID, "error", err.Error())
		return
	}
	p.publishRecognitionChanged(r)
	p.forgetRecognitionPost(r.ID, post.Id)
}

// hideRecognitionOfDeletedCard is what the delete hook can still do without the lock: when the
// deleted post was a public card, the recognition no longer shows. Canceling needs the lock, so
// a card deleted within 15 minutes is only hidden here; the failure is logged.
func (p *Plugin) hideRecognitionOfDeletedCard(id, postID string, deletedAt int64) {
	r, err := p.store.GetRecognition(id)
	if err != nil || r.Visibility != sqlstore.RecognitionPublic || derefString(r.PostID) != postID {
		return
	}
	if err := p.store.MarkRecognitionPostMissing(r.ID, deletedAt); err != nil {
		if !errors.Is(err, sqlstore.ErrRecognitionNotFound) {
			p.mm.Log.Error("Failed to hide a recognition whose card was deleted", "recognition_id", r.ID, "error", err.Error())
		}
		return
	}
	p.publishRecognitionChanged(r)
}
