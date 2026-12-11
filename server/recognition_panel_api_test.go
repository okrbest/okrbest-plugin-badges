package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/stretchr/testify/require"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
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

// itemIDs lists the recognition IDs of a panel page, newest first.
func itemIDs(t *testing.T, rec *httptest.ResponseRecorder) []string {
	t.Helper()
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	ids := []string{}
	for _, item := range decodeJSON(t, rec)["items"].([]any) {
		ids = append(ids, item.(map[string]any)["id"].(string))
	}
	return ids
}

// The all tab shows the public recognitions the viewer can read, as the channel cards do, and
// never a thank-you message (FR-007, SC-002).
func TestRecognitionPanelAllTabPermissions(t *testing.T) {
	env := newCardEnv(t)
	at := func(id, channelID string, createdAt int64) *sqlstore.Recognition {
		r := publicRecognition()
		r.ID, r.ChannelID, r.CreatedAt = id, model.NewPointer(channelID), createdAt
		r.PostID = model.NewPointer("post" + id[:22])
		return env.storeRecognition(r)
	}
	joined := at("joinedaaaaaaaaaaaaaaaaaaa", chPublic, 5000)
	unjoined := at("unjoinedaaaaaaaaaaaaaaaaa", chPublic2, 4000)
	at("privchaaaaaaaaaaaaaaaaaaaa", chPrivate, 3000)
	thanks := privateRecognition()
	thanks.ID, thanks.CreatedAt, thanks.RecipientIDs = "thanksaaaaaaaaaaaaaaaaaaa", 6000, []string{sdJunho}
	env.storeRecognition(thanks)
	elsewhere := at("elsewhereaaaaaaaaaaaaaaaa", chOther, 7000)
	elsewhere.TeamID = rrOtherTeamID

	access := func(userID string, joinedPublic, team bool) {
		env.readAccess(chPublic, userID, joinedPublic)
		env.readAccess(chPublic2, userID, false)
		env.readAccess(chPrivate, userID, false)
		env.publicReadAccess(userID, team)
	}

	// A team member reads public channels without joining them, but not the private one, and
	// does not see a thank-you message addressed to them here.
	access(sdJunho, true, true)
	require.Equal(t, []string{joined.ID, unjoined.ID}, itemIDs(t, env.do(http.MethodGet, panelPath(rrTeam, "all", ""), sdJunho, nil)))

	// A guest reads only the channels they joined.
	access(sdGuest, true, false)
	require.Equal(t, []string{joined.ID}, itemIDs(t, env.do(http.MethodGet, panelPath(rrTeam, "all", ""), sdGuest, nil)))

	// A member who has joined none of them still sees the public channels through the team.
	access(sdSora, false, true)
	require.Equal(t, []string{joined.ID, unjoined.ID}, itemIDs(t, env.do(http.MethodGet, panelPath(rrTeam, "all", ""), sdSora, nil)))

	// Another team's list is not theirs to read.
	requireRecognitionError(t, env.do(http.MethodGet, panelPath(rrOtherTeamID, "all", ""), sdJunho, nil), http.StatusForbidden, "rr.forbidden", "")
}

// The received and sent tabs hold public recognitions and thank-you messages together; a
// thank-you message reaches only its sender and recipients, and links to their own copy
// (FR-008, FR-009, FR-015).
func TestRecognitionPanelReceivedAndSent(t *testing.T) {
	env := newCardEnv(t)
	public := func(id, channelID string, createdAt int64, recipients ...string) *sqlstore.Recognition {
		r := publicRecognition()
		r.ID, r.ChannelID, r.CreatedAt, r.RecipientIDs = id, model.NewPointer(channelID), createdAt, recipients
		r.PostID = model.NewPointer("post" + id[:22])
		return env.storeRecognition(r)
	}
	thanksTo := func(id string, createdAt int64, recipients ...string) *sqlstore.Recognition {
		r := privateRecognition()
		r.ID, r.CreatedAt, r.RecipientIDs = id, createdAt, recipients
		return env.storeRecognition(r)
	}
	pub := public("pubaaaaaaaaaaaaaaaaaaaaaaa", chPublic, 5000, sdJunho, sdSora)
	left := public("leftaaaaaaaaaaaaaaaaaaaaaa", chPrivate, 4000, sdJunho)
	thanks := thanksTo("thanksaaaaaaaaaaaaaaaaaaa", 6000, sdJunho)
	bare := thanksTo("bareaaaaaaaaaaaaaaaaaaaaaa", 3000, sdJunho)
	require.NoError(t, env.store.AddRecognitionPost(thanks.ID, "dmjunhoaaaaaaaaaaaaaaaaaaa", sqlstore.RecognitionPostPrivateCard, sdJunho))
	require.NoError(t, env.store.AddRecognitionPost(thanks.ID, "dmsenderaaaaaaaaaaaaaaaaaa", sqlstore.RecognitionPostSenderCopy, rrMember))

	for _, u := range []string{sdJunho, sdSora, rrMember} {
		env.readAccess(chPublic, u, true)
		env.readAccess(chPrivate, u, u == rrMember) // junho has left the private channel
		env.publicReadAccess(u, true)
	}
	page := func(tab, userID string) []any {
		rec := env.do(http.MethodGet, panelPath(rrTeam, tab, ""), userID, nil)
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		return decodeJSON(t, rec)["items"].([]any)
	}
	ids := func(items []any) []string {
		out := []string{}
		for _, i := range items {
			out = append(out, i.(map[string]any)["id"].(string))
		}
		return out
	}

	received := page("received", sdJunho)
	require.Equal(t, []string{thanks.ID, pub.ID, bare.ID}, ids(received), "the left private channel drops out")
	require.Nil(t, received[0].(map[string]any)["channel"])
	require.Equal(t, "private", received[0].(map[string]any)["visibility"])
	require.Equal(t, env.p.permalink(rrTeam, "dmjunhoaaaaaaaaaaaaaaaaaaa"), received[0].(map[string]any)["post_link"])
	require.Equal(t, "", received[2].(map[string]any)["post_link"], "no recorded copy, no link")
	require.NotNil(t, received[1].(map[string]any)["channel"])

	sent := page("sent", rrMember)
	require.Equal(t, []string{thanks.ID, pub.ID, left.ID, bare.ID}, ids(sent))
	require.Equal(t, env.p.permalink(rrTeam, "dmsenderaaaaaaaaaaaaaaaaaa"), sent[0].(map[string]any)["post_link"])

	// 소라 was recognized in public only; the thank-you messages are not theirs in any tab.
	require.Equal(t, []string{pub.ID}, ids(page("received", sdSora)))
	require.Empty(t, page("sent", sdSora))
	require.Equal(t, []string{pub.ID, left.ID}, ids(page("all", rrMember)))
}

// panelOrg puts junho in "dev" and sora in the division "div" above "dev" and "ops"; rrMember has
// no profile.
func panelOrg() memOrg {
	return memOrg{
		available: true,
		profiles: []sqlstore.OrgProfile{
			{UserID: sdJunho, UnitID: "dev"},
			{UserID: sdSora, UnitID: "div"},
		},
		units: []sqlstore.OrgUnit{
			{ID: "div", Type: "division"},
			{ID: "dev", Type: "team", ParentID: "div"},
			{ID: "ops", Type: "team", ParentID: "div"},
			{ID: "sales", Type: "team"},
		},
	}
}

// The department tab lists the public recognitions a unit in the viewer's scope received or sent,
// by the units recorded when they were sent, with the all tab's visibility rules (SC-003).
func TestRecognitionPanelDepartmentTab(t *testing.T) {
	env := newCardEnv(t)
	env.mem.org = panelOrg()
	n := 0
	add := func(senderUnit, recipientUnit string, edit func(r *sqlstore.Recognition)) *sqlstore.Recognition {
		n++
		r := publicRecognition()
		r.ID, r.CreatedAt = fmt.Sprintf("dept%022d", n), int64(1000+n)
		r.PostID = model.NewPointer(fmt.Sprintf("post%022d", n))
		rec := sqlstore.RecipientOrg{Relation: sqlstore.RelationUnknown, SenderUnitID: &senderUnit, RecipientUnitID: &recipientUnit}
		r.RecipientOrg = map[string]sqlstore.RecipientOrg{}
		for _, id := range r.RecipientIDs {
			r.RecipientOrg[id] = rec
		}
		if edit != nil {
			edit(r)
		}
		return env.storeRecognition(r)
	}
	same := add("dev", "dev", nil)
	sub := add("ops", "ops", nil)
	into := add("sales", "dev", nil)
	out := add("dev", "sales", nil)
	other := add("sales", "sales", nil)
	add("dev", "dev", func(r *sqlstore.Recognition) {
		r.Visibility, r.ChannelID, r.PostID = sqlstore.RecognitionPrivate, nil, nil
	})
	add("dev", "dev", func(r *sqlstore.Recognition) { r.ChannelID = model.NewPointer(chPrivate) })
	add("dev", "dev", func(r *sqlstore.Recognition) { r.PostMissingAt = model.NewPointer(int64(5)) })

	for _, u := range []string{sdJunho, sdSora, rrMember} {
		env.readAccess(chPublic, u, true)
		env.readAccess(chPrivate, u, false)
		env.publicReadAccess(u, true)
	}
	department := func(userID string) []string {
		return itemIDs(t, env.do(http.MethodGet, panelPath(rrTeam, "department", ""), userID, nil))
	}

	require.Equal(t, []string{out.ID, into.ID, same.ID}, department(sdJunho),
		"the unit's own, received from or sent to another unit; not thank-you messages, unreadable channels or hidden cards")
	require.Equal(t, []string{out.ID, into.ID, sub.ID, same.ID}, department(sdSora), "a division covers the units below it")
	require.Empty(t, department(rrMember), "no unit, empty list")

	// junho moves to sales: the list follows the viewer's unit now and the units recorded then.
	env.mem.org.profiles[0].UnitID = "sales"
	require.Equal(t, []string{other.ID, out.ID, into.ID}, department(sdJunho))

	env.mem.org = memOrg{}
	require.Empty(t, department(sdSora), "no org data, empty list")
	t.Setenv(orgFeatureFlagEnv, "false")
	env.mem.org = panelOrg()
	require.Empty(t, department(sdSora), "org turned off, empty list")
}
