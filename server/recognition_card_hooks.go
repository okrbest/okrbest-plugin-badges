package main

import (
	"sync"

	"github.com/mattermost/mattermost/server/public/model"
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
