package main

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"github.com/mattermost/mattermost/server/public/model"
	"github.com/mattermost/mattermost/server/public/pluginapi/cluster"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// Recognition card API (specs/009-recognition-cards/contracts/api.md).

func (p *Plugin) initializeRecognitionCardAPI(apiRouter *mux.Router) {
	apiRouter.HandleFunc("/recognitions/{id}", p.extractUserMiddleWare(p.getRecognitionCard, ResponseTypeJSON)).Methods(http.MethodGet)
	apiRouter.HandleFunc("/recognitions/{id}", p.extractUserMiddleWare(p.cancelRecognition, ResponseTypeJSON)).Methods(http.MethodDelete)
	apiRouter.HandleFunc("/recognitions/{id}/cosign", p.extractUserMiddleWare(p.cosignRecognition, ResponseTypeJSON)).Methods(http.MethodPost)
	apiRouter.HandleFunc("/recognitions/{id}/cosign", p.extractUserMiddleWare(p.uncosignRecognition, ResponseTypeJSON)).Methods(http.MethodDelete)
}

// recognitionLockWait bounds how long a request waits for another change to the same recognition.
var recognitionLockWait = 15 * time.Second

// lockRecognition serializes changes to one recognition across the cluster (research R5). An ID
// that cannot name a recognition is not one the viewer can see, and makes no lock key.
func (p *Plugin) lockRecognition(id string) (unlock func(), err error) {
	if !model.IsValidId(id) {
		return nil, errRecognitionHidden
	}
	mutex, err := cluster.NewMutex(p.API, "rr_recognition_"+id)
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

var errRecognitionHidden = errors.New("recognition hidden from the viewer")

// loadVisibleRecognition returns the recognition and its viewer when userID may see it. Every
// reason it may not is the same not-found answer, so a hidden recognition is not revealed.
func (p *Plugin) loadVisibleRecognition(id, userID string) (*sqlstore.Recognition, cardViewer, error) {
	r, err := p.store.GetRecognition(id)
	if errors.Is(err, sqlstore.ErrRecognitionNotFound) {
		return nil, cardViewer{}, errRecognitionHidden
	}
	if err != nil {
		return nil, cardViewer{}, err
	}
	if !recognitionVisible(r) {
		return nil, cardViewer{}, errRecognitionHidden
	}
	viewer, err := p.loadCardViewer(r, userID)
	if err != nil || !canSeeRecognition(r, viewer) {
		return nil, cardViewer{}, errRecognitionHidden
	}
	return r, viewer, nil
}

// writeRecognitionLoadError answers a failed loadVisibleRecognition.
func (p *Plugin) writeRecognitionLoadError(w http.ResponseWriter, userID string, err error) {
	if errors.Is(err, errRecognitionHidden) {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrRecognitionNotFound, status: http.StatusNotFound})
		return
	}
	p.writeRecognitionInternalError(w, userID, err)
}

// writeRecognitionState answers with the recognition as the viewer's card shows it.
func (p *Plugin) writeRecognitionState(w http.ResponseWriter, userID string, r *sqlstore.Recognition, viewer cardViewer) {
	state, err := p.recognitionState(r, viewer, model.GetMillis())
	if err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return
	}
	writeRecognitionJSON(w, http.StatusOK, state)
}

func (p *Plugin) getRecognitionCard(w http.ResponseWriter, req *http.Request, userID string) {
	r, viewer, err := p.loadVisibleRecognition(mux.Vars(req)["id"], userID)
	if err != nil {
		p.writeRecognitionLoadError(w, userID, err)
		return
	}
	p.writeRecognitionState(w, userID, r, viewer)
}

func (p *Plugin) cosignRecognition(w http.ResponseWriter, req *http.Request, userID string) {
	p.changeCosign(w, mux.Vars(req)["id"], userID, true)
}

func (p *Plugin) uncosignRecognition(w http.ResponseWriter, req *http.Request, userID string) {
	p.changeCosign(w, mux.Vars(req)["id"], userID, false)
}

// changeCosign adds or withdraws the user's cosign. Asking for the state it already has changes
// nothing. A change updates the recipients' notices and tells open cards; the card post itself
// is never edited (FR-008).
func (p *Plugin) changeCosign(w http.ResponseWriter, id, userID string, cosign bool) {
	unlock, err := p.lockRecognition(id)
	if err != nil {
		p.writeRecognitionLoadError(w, userID, err)
		return
	}
	defer unlock()

	r, viewer, err := p.loadVisibleRecognition(id, userID)
	if err != nil {
		p.writeRecognitionLoadError(w, userID, err)
		return
	}
	if !canCosignRecognition(r, viewer) {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrCosignNotAllowed, status: http.StatusForbidden})
		return
	}
	var changed bool
	if cosign {
		changed, err = p.store.AddCosign(r.ID, userID, model.GetMillis())
	} else {
		changed, err = p.store.RemoveCosign(r.ID, userID)
	}
	if errors.Is(err, sqlstore.ErrRecognitionNotFound) {
		p.writeRecognitionLoadError(w, userID, errRecognitionHidden)
		return
	}
	if err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return
	}
	if changed {
		p.syncCosignNotices(r)
		p.publishRecognitionChanged(r)
	}
	p.writeRecognitionState(w, userID, r, viewer)
}

// senderMayChange checks that the viewer sent the recognition and that its 15 minutes are not
// over (FR-009). It answers the request and returns false when they may not change it.
func (p *Plugin) senderMayChange(w http.ResponseWriter, userID string, r *sqlstore.Recognition) bool {
	if r.SenderID != userID {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrNotSender, status: http.StatusForbidden})
		return false
	}
	if !withinEditWindow(r, model.GetMillis()) {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrEditWindowClosed, status: http.StatusConflict})
		return false
	}
	return true
}

// cancelRecognition takes a recognition back within 15 minutes: its badges, its records and
// every post made for it (FR-010, research R7). The store goes first so the delete hook finds
// nothing to do; a post that cannot be deleted is logged and the rest still go (FR-014).
func (p *Plugin) cancelRecognition(w http.ResponseWriter, req *http.Request, userID string) {
	id := mux.Vars(req)["id"]
	unlock, err := p.lockRecognition(id)
	if err != nil {
		p.writeRecognitionLoadError(w, userID, err)
		return
	}
	defer unlock()

	r, _, err := p.loadVisibleRecognition(id, userID)
	if err != nil {
		p.writeRecognitionLoadError(w, userID, err)
		return
	}
	if !p.senderMayChange(w, userID, r) {
		return
	}
	if err := p.takeBackRecognition(r, ""); err != nil {
		if errors.Is(err, sqlstore.ErrRecognitionNotFound) {
			p.writeRecognitionLoadError(w, userID, errRecognitionHidden)
			return
		}
		// The store judged the 15 minutes again by the database clock after locking the
		// balances (specs/018-reward-redemption research R2).
		if errors.Is(err, sqlstore.ErrEditWindowClosed) {
			p.writeRecognitionError(w, userID, recognitionError{id: rrErrEditWindowClosed, status: http.StatusConflict})
			return
		}
		p.writeRecognitionInternalError(w, userID, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// takeBackRecognition removes a recognition with its badges and records, then deletes every
// post made for it except goneID, which the host already deleted (research R7). The caller
// holds the recognition's lock.
func (p *Plugin) takeBackRecognition(r *sqlstore.Recognition, goneID string) error {
	posts, err := p.store.ListRecognitionPosts(r.ID)
	if err != nil {
		return err
	}
	postIDs := []string{}
	seen := map[string]bool{goneID: true}
	for _, post := range posts {
		if !seen[post.PostID] {
			postIDs = append(postIDs, post.PostID)
			seen[post.PostID] = true
		}
	}
	if card := derefString(r.PostID); card != "" && !seen[card] {
		postIDs = append(postIDs, card) // sent before cards were recorded
	}

	if err := p.store.CancelRecognition(r.ID, recognitionEditWindow); err != nil {
		return err
	}
	// The host's deletions remove the posts; open panels list the recognition apart from them
	// (specs/010-recognition-panel research R7).
	p.publishRecognitionChanged(r)
	for _, postID := range postIDs {
		if err := p.mm.Post.DeletePost(postID); err != nil {
			p.mm.Log.Error("Failed to delete a post of a canceled recognition", "recognition_id", r.ID, "post_id", postID, "error", err.Error())
		}
	}
	return nil
}
