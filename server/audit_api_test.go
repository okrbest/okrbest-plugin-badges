package main

import (
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// Tests for GET /audit (specs/019-audit-adjustment/contracts/api.md).

func auditPath(teamID, category, userID, cursor string) string {
	q := url.Values{"team_id": {teamID}}
	if category != "" {
		q.Set("category", category)
	}
	if userID != "" {
		q.Set("user_id", userID)
	}
	if cursor != "" {
		q.Set("cursor", cursor)
	}
	return "/audit?" + q.Encode()
}

// ListAuditLines follows the SQL store: the team's lines, narrowed by category and by a person
// who is the actor or the subject, newest first.
func (m *memSendStore) ListAuditLines(teamID string, filter sqlstore.AuditFilter, before *sqlstore.AuditCursor, limit int) ([]*sqlstore.AuditLine, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []*sqlstore.AuditLine{}
	for _, l := range m.adjustments.audit {
		if l.TeamID != teamID ||
			(filter.Category != "" && l.Category != filter.Category) ||
			(filter.UserID != "" && l.ActorID != filter.UserID && l.SubjectID != filter.UserID) ||
			(before != nil && (l.CreatedAt > before.CreatedAt || (l.CreatedAt == before.CreatedAt && l.ID >= before.ID))) {
			continue
		}
		c := *l
		out = append(out, &c)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].CreatedAt != out[j].CreatedAt {
			return out[i].CreatedAt > out[j].CreatedAt
		}
		return out[i].ID > out[j].ID
	})
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func (e *cardEnv) addAuditLine(l *sqlstore.AuditLine) {
	e.flow.store.mu.Lock()
	defer e.flow.store.mu.Unlock()
	e.flow.store.adjustments.audit = append(e.flow.store.adjustments.audit, l)
}

func TestAuditChecksTheCaller(t *testing.T) {
	env := newPointsAdminEnv(t)

	for name, caller := range map[string]string{
		"reward manager": rrHR1,
		"member":         rrMember,
		"guest":          rrGuest,
		"outsider":       rrOutsider,
		"left the team":  rrLeftMember,
	} {
		t.Run(name, func(t *testing.T) {
			requireRecognitionError(t, env.do(http.MethodGet, auditPath(rrTeam, "", "", ""), caller, nil), http.StatusForbidden, "rr.forbidden", "")
		})
	}
	requireRecognitionError(t, env.do(http.MethodGet, auditPath(rrOtherTeamID, "", "", ""), rrAdmin, nil),
		http.StatusForbidden, "rr.forbidden", "") // a team admin of another team

	require.Equal(t, http.StatusOK, env.do(http.MethodGet, auditPath(rrTeam, "", "", ""), rrAdmin, nil).Code)
	require.Equal(t, http.StatusOK, env.do(http.MethodGet, auditPath(rrTeam, "", "", ""), rrSysadmin, nil).Code,
		"a system admin need not be a team member")
}

func TestAuditChecksTheRequest(t *testing.T) {
	env := newPointsAdminEnv(t)

	for name, path := range map[string]string{
		"team":     auditPath("team", "", "", ""),
		"category": auditPath(rrTeam, "points", "", ""),
		"person":   auditPath(rrTeam, "", "nobody", ""),
		"cursor":   auditPath(rrTeam, "", "", "12_x"),
	} {
		t.Run(name, func(t *testing.T) {
			requireRecognitionError(t, env.do(http.MethodGet, path, rrAdmin, nil), http.StatusBadRequest, "rr.request.invalid", "")
		})
	}
}

func TestAuditLines(t *testing.T) {
	env := newPointsAdminEnv(t)
	env.addAuditLine(&sqlstore.AuditLine{ID: "a1aaaaaaaaaaaaaaaaaaaaaaaa", TeamID: rrTeam, ActorID: rrAdmin, SubjectID: sdJunho,
		Category: sqlstore.AuditCategoryAdjustment, Action: sqlstore.AuditActionPointsAdjusted, EntityType: "adjustment", EntityID: "e1",
		Detail: map[string]any{"delta": 10, "reason": "행사 보상", "balance_after": 40}, RequestKey: "k", CreatedAt: 100})
	env.addAuditLine(&sqlstore.AuditLine{ID: "a2aaaaaaaaaaaaaaaaaaaaaaaa", TeamID: rrTeam, SubjectID: sdSora,
		Category: sqlstore.AuditCategoryRecognition, Action: sqlstore.AuditActionRecognitionHidden, EntityType: "recognition", EntityID: "r1",
		CreatedAt: 200})
	env.addAuditLine(&sqlstore.AuditLine{ID: "a3aaaaaaaaaaaaaaaaaaaaaaaa", TeamID: rrTeam, ActorID: rrAdmin,
		Category: sqlstore.AuditCategorySettings, Action: sqlstore.AuditActionPointsSettingsChanged, EntityType: "team_settings", EntityID: rrTeam,
		CreatedAt: 300})
	env.addAuditLine(&sqlstore.AuditLine{ID: "a4aaaaaaaaaaaaaaaaaaaaaaaa", TeamID: rrOtherTeamID, ActorID: rrAdmin, SubjectID: sdJunho,
		Category: sqlstore.AuditCategoryAdjustment, Action: sqlstore.AuditActionPointsAdjusted, EntityType: "adjustment", EntityID: "e2",
		CreatedAt: 400})

	ids := func(body map[string]any) []string {
		out := []string{}
		for _, it := range body["items"].([]any) {
			out = append(out, it.(map[string]any)["id"].(string))
		}
		return out
	}

	body := decodeJSON(t, env.do(http.MethodGet, auditPath(rrTeam, "", "", ""), rrAdmin, nil))
	require.Equal(t, []string{"a3aaaaaaaaaaaaaaaaaaaaaaaa", "a2aaaaaaaaaaaaaaaaaaaaaaaa", "a1aaaaaaaaaaaaaaaaaaaaaaaa"}, ids(body),
		"newest first, and none of another team")
	require.Equal(t, "", body["next_cursor"])
	items := body["items"].([]any)
	require.Equal(t, map[string]any{
		"id": "a1aaaaaaaaaaaaaaaaaaaaaaaa", "actor_id": rrAdmin, "subject_id": sdJunho, "category": "adjustment",
		"action": "points_adjusted", "entity_type": "adjustment", "entity_id": "e1",
		"detail": map[string]any{"delta": float64(10), "reason": "행사 보상", "balance_after": float64(40)}, "created_at": float64(100),
	}, items[2], "the request key stays on the server")
	hidden := items[1].(map[string]any)
	require.Nil(t, hidden["actor_id"], "nobody in particular")
	require.Equal(t, map[string]any{}, hidden["detail"])
	require.Nil(t, items[0].(map[string]any)["subject_id"])

	body = decodeJSON(t, env.do(http.MethodGet, auditPath(rrTeam, "recognition", "", ""), rrAdmin, nil))
	require.Equal(t, []string{"a2aaaaaaaaaaaaaaaaaaaaaaaa"}, ids(body))

	body = decodeJSON(t, env.do(http.MethodGet, auditPath(rrTeam, "", sdJunho, ""), rrAdmin, nil))
	require.Equal(t, []string{"a1aaaaaaaaaaaaaaaaaaaaaaaa"}, ids(body), "the subject")
	body = decodeJSON(t, env.do(http.MethodGet, auditPath(rrTeam, "", rrAdmin, ""), rrAdmin, nil))
	require.Equal(t, []string{"a3aaaaaaaaaaaaaaaaaaaaaaaa", "a1aaaaaaaaaaaaaaaaaaaaaaaa"}, ids(body), "the actor")
	body = decodeJSON(t, env.do(http.MethodGet, auditPath(rrTeam, "settings", rrAdmin, ""), rrAdmin, nil))
	require.Equal(t, []string{"a3aaaaaaaaaaaaaaaaaaaaaaaa"}, ids(body), "both filters at once")
}

func TestAuditPages(t *testing.T) {
	env := newPointsAdminEnv(t)
	for i := 1; i <= 51; i++ {
		env.addAuditLine(&sqlstore.AuditLine{ID: fmt.Sprintf("p%02daaaaaaaaaaaaaaaaaaaaaaa", i), TeamID: rrTeam, ActorID: rrAdmin,
			Category: sqlstore.AuditCategorySettings, Action: sqlstore.AuditActionPointsSettingsChanged, EntityType: "team_settings",
			EntityID: rrTeam, CreatedAt: int64(i * 1000)})
	}

	body := decodeJSON(t, env.do(http.MethodGet, auditPath(rrTeam, "", "", ""), rrAdmin, nil))
	require.Len(t, body["items"], 50)
	cursor := body["next_cursor"].(string)
	require.NotEmpty(t, cursor)

	body = decodeJSON(t, env.do(http.MethodGet, auditPath(rrTeam, "", "", cursor), rrAdmin, nil))
	items := body["items"].([]any)
	require.Len(t, items, 1)
	require.Equal(t, "p01aaaaaaaaaaaaaaaaaaaaaaa", items[0].(map[string]any)["id"])
	require.Equal(t, "", body["next_cursor"])
}
