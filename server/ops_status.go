package main

import (
	"net/http"
	"time"

	"github.com/gorilla/mux"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// What an operator reads after an upload and when looking after the server: the release, the
// schema against the release's, and when each scheduled job last finished
// (spec-docs/operations.md, specs/033-operations). It names no team and no person.

func (p *Plugin) initializeOpsAPI(apiRouter *mux.Router) {
	apiRouter.HandleFunc("/ops/status", p.extractUserMiddleWare(p.getOpsStatus, ResponseTypeJSON)).Methods(http.MethodGet)
}

// opsRecentWindow is the span "recent" runs are counted over.
const opsRecentWindow = 7 * 24 * time.Hour

type opsSchema struct {
	sqlstore.SchemaState
	// Current says the database has exactly this release's migrations.
	Current bool `json:"current"`
}

type opsNode struct {
	// Scheduled says this server holds the scheduled job. It is false when scheduling failed at
	// activation.
	Scheduled bool `json:"scheduled"`
	notificationCycle
}

type opsStatus struct {
	Version string    `json:"version"`
	Schema  opsSchema `json:"schema"`
	// Jobs has every kind the release schedules, in the order a cycle runs them.
	Jobs []sqlstore.JobRuns `json:"jobs"`
	// Node is about the server that answered; in a cluster each server has its own.
	Node opsNode `json:"node"`
}

// isActiveSystemAdmin says the caller is a system admin whose account is in use.
func (p *Plugin) isActiveSystemAdmin(userID string) bool {
	if userID == "" {
		return false
	}
	u, appErr := p.API.GetUser(userID)
	return appErr == nil && u != nil && u.DeleteAt == 0 && !u.IsBot && u.IsSystemAdmin()
}

func (p *Plugin) getOpsStatus(w http.ResponseWriter, _ *http.Request, userID string) {
	if !p.isActiveSystemAdmin(userID) {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrForbidden, status: http.StatusForbidden})
		return
	}
	schema, err := p.store.SchemaState()
	if err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return
	}
	runs, err := p.store.NotificationRunsByKind(time.Now().Add(-opsRecentWindow).UnixMilli())
	if err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return
	}
	byKind := make(map[string]sqlstore.JobRuns, len(runs))
	for _, r := range runs {
		byKind[r.Kind] = r
	}
	jobs := make([]sqlstore.JobRuns, 0, len(notificationJobs))
	for _, job := range notificationJobs {
		r := byKind[job.Kind]
		r.Kind = job.Kind
		jobs = append(jobs, r)
	}

	notificationRunner.Lock()
	scheduled := notificationRunner.job != nil
	notificationRunner.Unlock()

	writeRecognitionJSON(w, http.StatusOK, opsStatus{
		Version: manifest.Version,
		Schema:  opsSchema{SchemaState: schema, Current: schema.Current()},
		Jobs:    jobs,
		Node:    opsNode{Scheduled: scheduled, notificationCycle: lastNotificationCycle()},
	})
}
