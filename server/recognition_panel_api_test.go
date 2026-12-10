package main

import (
	"fmt"
	"net/http"
	"net/url"
	"testing"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/stretchr/testify/require"
)

// Tests for GET /recognitions (specs/010-recognition-panel/contracts/api.md).

func panelPath(teamID, tab, cursor string) string {
	q := url.Values{}
	if teamID != "" {
		q.Set("team_id", teamID)
	}
	if tab != "" {
		q.Set("tab", tab)
	}
	if cursor != "" {
		q.Set("cursor", cursor)
	}
	return "/recognitions?" + q.Encode()
}

func TestRecognitionPanelAPIChecksTheRequest(t *testing.T) {
	env := newCardEnv(t)
	for name, path := range map[string]string{
		"no team":     panelPath("", "all", ""),
		"bad team":    panelPath("team", "all", ""),
		"no tab":      panelPath(rrTeam, "", ""),
		"unknown tab": panelPath(rrTeam, "mine", ""),
		"bad cursor":  panelPath(rrTeam, "all", "12_x"),
	} {
		t.Run(name, func(t *testing.T) {
			requireRecognitionError(t, env.do(http.MethodGet, path, rrMember, nil), http.StatusBadRequest, "rr.request.invalid", "")
		})
	}
	requireRecognitionError(t, env.do(http.MethodGet, panelPath(rrTeam, "all", ""), rrOutsider, nil), http.StatusForbidden, "rr.forbidden", "")
}

func TestRecognitionPanelAPIPage(t *testing.T) {
	env := newCardEnv(t)
	env.readAccess(chPublic, rrMember, true)
	for i := 1; i <= 21; i++ {
		r := publicRecognition()
		r.ID, r.CreatedAt = fmt.Sprintf("rec%023d", i), int64(1000+i)
		r.PostID = model.NewPointer(fmt.Sprintf("post%022d", i))
		env.storeRecognition(r)
	}

	rec := env.do(http.MethodGet, panelPath(rrTeam, "all", ""), rrMember, nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	body := decodeJSON(t, rec)
	items := body["items"].([]any)
	require.Len(t, items, 20)
	require.Equal(t, fmt.Sprintf("1002_rec%023d", 2), body["next_cursor"])

	first := items[0].(map[string]any)
	require.Equal(t, fmt.Sprintf("rec%023d", 21), first["id"])
	state := decodeJSON(t, env.do(http.MethodGet, "/recognitions/"+first["id"].(string), rrMember, nil))
	for key, value := range state {
		require.Equal(t, value, first[key], "the item is the card state: "+key)
	}
	require.Equal(t, map[string]any{"id": chPublic, "name": chPublic[:8], "display_name": "채널 " + chPublic[:8]}, first["channel"])
	require.Equal(t, env.p.permalink(rrTeam, fmt.Sprintf("post%022d", 21)), first["post_link"])

	rec = env.do(http.MethodGet, panelPath(rrTeam, "all", body["next_cursor"].(string)), rrMember, nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	body = decodeJSON(t, rec)
	require.Len(t, body["items"], 1)
	require.Equal(t, "", body["next_cursor"])
}
