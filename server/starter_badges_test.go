package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/larkox/mattermost-plugin-badges/badgesmodel"
)

// The starter badge set (specs/031-onboarding/contracts/api.md).

// badgeShelf keeps the types and badges the fake store hands out and takes in.
type badgeShelf struct {
	types  badgesmodel.BadgeTypeList
	badges []*badgesmodel.Badge
}

func newStarterEnv(t *testing.T) (*recognitionEnv, *badgeShelf) {
	t.Helper()
	env := newRecognitionEnv(t)
	shelf := &badgeShelf{}
	env.api.On("KVSetWithOptions", mock.Anything, mock.Anything, mock.Anything).Return(true, nil).Maybe()
	env.store.getRawTypes = func() (badgesmodel.BadgeTypeList, error) { return shelf.types, nil }
	env.store.getRawBadges = func() ([]*badgesmodel.Badge, error) { return shelf.badges, nil }
	env.store.addType = func(bt *badgesmodel.BadgeTypeDefinition) (*badgesmodel.BadgeTypeDefinition, error) {
		bt.ID = badgesmodel.BadgeType(fmt.Sprintf("type%d", len(shelf.types)+1))
		shelf.types = append(shelf.types, bt)
		return bt, nil
	}
	env.store.addBadge = func(b *badgesmodel.Badge) (*badgesmodel.Badge, error) {
		b.ID = badgesmodel.BadgeID(fmt.Sprintf("badge%d", len(shelf.badges)+1))
		shelf.badges = append(shelf.badges, b)
		return b, nil
	}
	return env, shelf
}

const starterPath = "/badges/starter?team_id=" + rrTeam

func starterBadgesOf(t *testing.T, rec *httptest.ResponseRecorder) []map[string]any {
	t.Helper()
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	out := []map[string]any{}
	for _, b := range decodeJSON(t, rec)["badges"].([]any) {
		out = append(out, b.(map[string]any))
	}
	return out
}

func TestStarterBadgesAreListedBeforeTheyExist(t *testing.T) {
	env, shelf := newStarterEnv(t)

	rec := env.do(http.MethodGet, starterPath, rrAdmin, nil)
	badges := starterBadgesOf(t, rec)
	require.Len(t, badges, 7)
	require.Equal(t, map[string]any{"key": "helper", "emoji": "handshake", "name": "든든한 동료", "description": "막힐 때 먼저 손을 내밀어 줬어요", "exists": false}, badges[0])
	for _, b := range badges {
		require.Equal(t, false, b["exists"])
		require.NotEmpty(t, b["name"])
		require.NotEmpty(t, b["description"])
		require.NotEmpty(t, b["emoji"])
	}
	require.EqualValues(t, 0, decodeJSON(t, rec)["existing"])
	require.Empty(t, shelf.types, "reading makes nothing")
	require.Empty(t, shelf.badges)
}

func TestAddingTheStarterBadgesMakesSevenAnyoneCanGive(t *testing.T) {
	env, shelf := newStarterEnv(t)

	rec := env.do(http.MethodPost, starterPath, rrAdmin, nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	body := decodeJSON(t, rec)
	require.EqualValues(t, 7, body["created"])
	require.EqualValues(t, 7, body["existing"])

	require.Len(t, shelf.types, 1)
	kind := shelf.types[0]
	require.Equal(t, "칭찬 배지", kind.Name)
	require.Equal(t, "bot", kind.CreatedBy, "the plugin's own type")
	require.True(t, kind.CanGrant.Everyone, "anyone may attach one to a recognition")
	require.False(t, kind.CanCreate.Everyone)
	require.Len(t, shelf.badges, 7)
	for _, b := range shelf.badges {
		require.Equal(t, kind.ID, b.Type)
		require.Equal(t, "bot", b.CreatedBy)
		require.Equal(t, badgesmodel.ImageTypeEmoji, b.ImageType)
		require.True(t, b.Multiple, "a person can get the same badge again")
		require.True(t, b.IsValid(), b.Name)
	}
	require.Equal(t, "든든한 동료", shelf.badges[0].Name)
	require.Equal(t, "handshake", shelf.badges[0].Image)
}

func TestAddingTheStarterBadgesAgainMakesNoMore(t *testing.T) {
	env, shelf := newStarterEnv(t)
	require.Equal(t, http.StatusOK, env.do(http.MethodPost, starterPath, rrAdmin, nil).Code)

	// Again, and by someone who reads English.
	body := decodeJSON(t, env.do(http.MethodPost, starterPath, rrSysadmin, nil))
	require.EqualValues(t, 0, body["created"])
	require.EqualValues(t, 7, body["existing"])
	require.Len(t, shelf.types, 1)
	require.Len(t, shelf.badges, 7)

	badges := starterBadgesOf(t, env.do(http.MethodGet, starterPath, rrSysadmin, nil))
	require.Equal(t, "Reliable teammate", badges[0]["name"], "shown in the reader's language")
	require.Equal(t, true, badges[0]["exists"], "the Korean one is the same badge")
}

func TestAddingTheStarterBadgesFillsInWhatIsMissing(t *testing.T) {
	env, shelf := newStarterEnv(t)
	require.Equal(t, http.StatusOK, env.do(http.MethodPost, starterPath, rrSysadmin, nil).Code)
	require.Equal(t, "Reliable teammate", shelf.badges[0].Name, "made in English by the system admin")
	shelf.badges = append(shelf.badges[:2], shelf.badges[3:]...) // someone deleted the third

	badges := starterBadgesOf(t, env.do(http.MethodGet, starterPath, rrAdmin, nil))
	require.Equal(t, false, badges[2]["exists"])
	require.Equal(t, true, badges[3]["exists"])

	body := decodeJSON(t, env.do(http.MethodPost, starterPath, rrAdmin, nil))
	require.EqualValues(t, 1, body["created"])
	require.Len(t, shelf.badges, 7)
	require.Len(t, shelf.types, 1)
}

// Another plugin's badges, and an admin's own type with a badge of the same name, are not the set.
func TestStarterBadgesAreOnlyThePluginsOwn(t *testing.T) {
	env, shelf := newStarterEnv(t)
	shelf.types = badgesmodel.BadgeTypeList{
		{ID: "theirs", Name: "Plugin badges: other", CreatedBy: "otherbot"},
		{ID: "admins", Name: "우리 배지", CreatedBy: rrAdmin},
	}
	shelf.badges = []*badgesmodel.Badge{{ID: "x", Name: "든든한 동료", Type: "admins", CreatedBy: rrAdmin, Image: "star", ImageType: badgesmodel.ImageTypeEmoji}}

	badges := starterBadgesOf(t, env.do(http.MethodGet, starterPath, rrAdmin, nil))
	require.Equal(t, false, badges[0]["exists"])

	body := decodeJSON(t, env.do(http.MethodPost, starterPath, rrAdmin, nil))
	require.EqualValues(t, 7, body["created"])
	require.Len(t, shelf.types, 3)
	require.Len(t, shelf.badges, 8)
}

func TestStarterBadgesAreForAdmins(t *testing.T) {
	env, shelf := newStarterEnv(t)
	for _, method := range []string{http.MethodGet, http.MethodPost} {
		for _, caller := range []string{rrMember, rrOutsider, rrLeftMember} {
			requireRecognitionError(t, env.do(method, starterPath, caller, nil), http.StatusForbidden, "rr.forbidden", "")
		}
		requireRecognitionError(t, env.do(method, "/badges/starter", rrAdmin, nil), http.StatusBadRequest, "rr.request.invalid", "")
		requireRecognitionError(t, env.do(method, "/badges/starter?team_id=nope", rrAdmin, nil), http.StatusBadRequest, "rr.request.invalid", "")
	}
	require.Empty(t, shelf.types)
	require.Empty(t, shelf.badges)
}

// A starter badge someone renamed is still that badge: adding the set again makes no eighth
// (contracts/api.md: an existing badge is left alone even when its name was changed).
func TestARenamedStarterBadgeIsNotMadeAgain(t *testing.T) {
	env, shelf := newStarterEnv(t)
	require.Equal(t, http.StatusOK, env.do(http.MethodPost, starterPath, rrAdmin, nil).Code)
	shelf.badges[0].Name = "우리 팀의 기둥"
	shelf.badges[3].Name, shelf.badges[3].Image = "번뜩이는 생각", "star2" // renamed, and another picture

	rec := env.do(http.MethodGet, starterPath, rrAdmin, nil)
	for _, b := range starterBadgesOf(t, rec) {
		require.Equal(t, true, b["exists"], b["key"])
	}
	require.EqualValues(t, 7, decodeJSON(t, rec)["existing"])

	body := decodeJSON(t, env.do(http.MethodPost, starterPath, rrAdmin, nil))
	require.EqualValues(t, 0, body["created"])
	require.Len(t, shelf.badges, 7)
}

// Renamed and deleted together: the set is filled back to seven and never past it.
func TestTheStarterSetIsNeverMoreThanSeven(t *testing.T) {
	env, shelf := newStarterEnv(t)
	require.Equal(t, http.StatusOK, env.do(http.MethodPost, starterPath, rrAdmin, nil).Code)
	shelf.badges[1].Name, shelf.badges[1].Image = "다른 이름", "star2"
	shelf.badges = append(shelf.badges[:5], shelf.badges[6:]...) // the sixth is deleted

	body := decodeJSON(t, env.do(http.MethodPost, starterPath, rrAdmin, nil))
	require.EqualValues(t, 1, body["created"])
	require.EqualValues(t, 7, body["existing"])
	require.Len(t, shelf.badges, 7)

	body = decodeJSON(t, env.do(http.MethodPost, starterPath, rrSysadmin, nil))
	require.EqualValues(t, 0, body["created"])
	require.Len(t, shelf.badges, 7)
}
