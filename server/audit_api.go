package main

import (
	"net/http"

	"github.com/mattermost/mattermost/server/public/model"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// auditPage is how many audit lines one GET /audit returns (contracts/api.md).
const auditPage = 50

// auditLineBody is an audit line as a team admin sees it. The request key stays on the server.
type auditLineBody struct {
	ID         string  `json:"id"`
	ActorID    *string `json:"actor_id"`
	SubjectID  *string `json:"subject_id"`
	Category   string  `json:"category"`
	Action     string  `json:"action"`
	EntityType string  `json:"entity_type"`
	EntityID   string  `json:"entity_id"`
	Detail     any     `json:"detail"`
	CreatedAt  int64   `json:"created_at"`
}

type auditBody struct {
	Items      []auditLineBody `json:"items"`
	NextCursor string          `json:"next_cursor"`
}

// getAudit answers a team admin with the team's audit lines, newest first, narrowed by category
// and by a person who did the change or was its subject (FR-016, FR-017).
func (p *Plugin) getAudit(w http.ResponseWriter, r *http.Request, userID string) {
	q := r.URL.Query()
	teamID := q.Get("team_id")
	category := q.Get("category")
	personID := q.Get("user_id")
	cursor, err := decodeRecognitionCursor(q.Get("cursor"))
	if !model.IsValidId(teamID) || err != nil ||
		(category != "" && !sqlstore.IsAuditCategory(category)) ||
		(personID != "" && !model.IsValidId(personID)) {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrRequestInvalid, status: http.StatusBadRequest})
		return
	}
	if !p.adminAccess(w, userID, teamID) {
		return
	}
	var before *sqlstore.AuditCursor
	if cursor != nil {
		before = &sqlstore.AuditCursor{CreatedAt: cursor.CreatedAt, ID: cursor.ID}
	}
	lines, err := p.store.ListAuditLines(teamID, sqlstore.AuditFilter{Category: category, UserID: personID}, before, auditPage+1)
	if err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return
	}
	body := auditBody{Items: []auditLineBody{}}
	if len(lines) > auditPage {
		lines = lines[:auditPage]
		last := lines[len(lines)-1]
		body.NextCursor = encodeRecognitionCursor(sqlstore.RecognitionCursor{CreatedAt: last.CreatedAt, ID: last.ID})
	}
	for _, l := range lines {
		detail := l.Detail
		if detail == nil {
			detail = map[string]any{}
		}
		body.Items = append(body.Items, auditLineBody{
			ID: l.ID, ActorID: optionalID(l.ActorID), SubjectID: optionalID(l.SubjectID), Category: l.Category,
			Action: l.Action, EntityType: l.EntityType, EntityID: l.EntityID, Detail: detail, CreatedAt: l.CreatedAt,
		})
	}
	writeRecognitionJSON(w, http.StatusOK, body)
}

// optionalID is nil for an empty ID, so it is sent as null.
func optionalID(id string) *string {
	if id == "" {
		return nil
	}
	return &id
}
