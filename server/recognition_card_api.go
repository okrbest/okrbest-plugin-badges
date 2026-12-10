package main

import (
	"errors"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/mattermost/mattermost/server/public/model"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// Recognition card API (specs/009-recognition-cards/contracts/api.md).

func (p *Plugin) initializeRecognitionCardAPI(apiRouter *mux.Router) {
	apiRouter.HandleFunc("/recognitions/{id}", p.extractUserMiddleWare(p.getRecognitionCard, ResponseTypeJSON)).Methods(http.MethodGet)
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
