package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

func elementNames(d model.Dialog) []string {
	names := []string{}
	for _, e := range d.Elements {
		names = append(names, e.Name)
	}
	return names
}

func element(t *testing.T, d model.Dialog, name string) model.DialogElement {
	t.Helper()
	for _, e := range d.Elements {
		if e.Name == name {
			return e
		}
	}
	t.Fatalf("no element %q in %v", name, elementNames(d))
	return model.DialogElement{}
}

func requireOpenable(t *testing.T, d model.Dialog) {
	t.Helper()
	req := model.OpenDialogRequest{TriggerId: "trigger1", URL: "http://localhost/plugins/x", Dialog: d}
	require.NoError(t, req.IsValid())
}

func (e *sendEnv) user(t *testing.T, id string) *model.User {
	t.Helper()
	u, err := e.p.mm.User.Get(id)
	require.NoError(t, err)
	return u
}

func TestRecognitionDialogBasic(t *testing.T) {
	env := newSendEnv(t)
	env.channelAccess(chPublic, rrMember, true, true)
	ko := env.p.i18n.For("ko")

	d := env.p.recognitionDialog(env.user(t, rrMember), rrTeam, chPublic, dialogPrefill{})
	requireOpenable(t, d)
	require.Equal(t, recognitionDialogCallbackID, d.CallbackId)
	require.Equal(t, ko("badges.server.rr.dialog.title"), d.Title)
	require.Equal(t, ko("badges.server.rr.dialog.submit"), d.SubmitLabel)
	require.Equal(t, []string{"recipients", "message", "visibility"}, elementNames(d), "no values and no destination choice")

	recipients := element(t, d, "recipients")
	require.Equal(t, "select", recipients.Type)
	require.Equal(t, "dynamic", recipients.DataSource)
	require.True(t, recipients.MultiSelect)
	require.Equal(t, "/plugins/com.okrbest.badges/dialog/recognition/recipients", recipients.DataSourceURL)
	require.False(t, recipients.Optional)
	require.Empty(t, recipients.Default)

	message := element(t, d, "message")
	require.Equal(t, "textarea", message.Type)
	require.Equal(t, minMessageLength, message.MinLength)
	require.Equal(t, maxMessageLength, message.MaxLength)
	require.False(t, message.Optional)

	visibility := element(t, d, "visibility")
	require.Equal(t, "radio", visibility.Type)
	require.Equal(t, sqlstore.RecognitionPublic, visibility.Default)
	require.Equal(t, []string{sqlstore.RecognitionPublic, sqlstore.RecognitionPrivate},
		[]string{visibility.Options[0].Value, visibility.Options[1].Value})
	require.Equal(t, ko("badges.server.rr.dialog.visibility_private_help"), visibility.HelpText)

	var state recognitionDialogState
	require.NoError(t, json.Unmarshal([]byte(d.State), &state))
	require.Equal(t, recognitionDialogState{TeamID: rrTeam, ChannelID: chPublic}, state)
}

func TestRecognitionDialogFollowsSenderLanguage(t *testing.T) {
	env := newSendEnv(t)
	env.channelAccess(chPublic, sdSora, true, true)
	en := env.p.i18n.For("en")

	d := env.p.recognitionDialog(env.user(t, sdSora), rrTeam, chPublic, dialogPrefill{})
	require.Equal(t, en("badges.server.rr.dialog.title"), d.Title)
	require.Equal(t, en("badges.server.rr.dialog.recipients"), element(t, d, "recipients").DisplayName)
	require.NotEqual(t, env.p.i18n.For("ko")("badges.server.rr.dialog.title"), d.Title)
}

func TestRecognitionDialogValues(t *testing.T) {
	env := newSendEnv(t)
	env.channelAccess(chPublic, rrMember, true, true)
	add := func(name, emoji string) *sqlstore.CompanyValue {
		v, err := env.mem.AddCompanyValue(&sqlstore.CompanyValue{TeamID: rrTeam, Name: name, Emoji: emoji, CreatedBy: rrAdmin, CreatedAt: 1})
		require.NoError(t, err)
		return v
	}
	a := add("Ownership", "fire")
	b := add("Customer focus", "")
	off := add("Retired", "")
	_, err := env.mem.UpdateCompanyValue(rrTeam, off.ID, sqlstore.CompanyValuePatch{Active: model.NewPointer(false)}, rrAdmin, 2)
	require.NoError(t, err)
	require.NoError(t, env.mem.ReorderCompanyValues(rrTeam, []string{b.ID, off.ID, a.ID}))

	d := env.p.recognitionDialog(env.user(t, rrMember), rrTeam, chPublic, dialogPrefill{valueIDs: []string{a.ID, off.ID, "missing"}})
	requireOpenable(t, d)
	require.Equal(t, []string{"recipients", "message", "values", "visibility"}, elementNames(d))

	values := element(t, d, "values")
	require.Equal(t, "select", values.Type)
	require.Empty(t, values.DataSource)
	require.True(t, values.MultiSelect)
	require.True(t, values.Optional)
	require.Len(t, values.Options, 2, "only active values")
	require.Equal(t, "Customer focus", values.Options[0].Text, "in the admin order")
	require.Equal(t, b.ID, values.Options[0].Value)
	require.Equal(t, ":fire: Ownership", values.Options[1].Text)
	require.Equal(t, a.ID, values.Options[1].Value)
	require.Equal(t, a.ID, values.Default, "prefilled values that can still be used")
}

func TestRecognitionDialogPrefilledRecipients(t *testing.T) {
	env := newSendEnv(t)
	env.channelAccess(chPublic, rrMember, true, true)

	d := env.p.recognitionDialog(env.user(t, rrMember), rrTeam, chPublic, dialogPrefill{usernames: []string{"junho", "sora"}, sourcePostID: "src1"})
	requireOpenable(t, d)
	require.Equal(t, "junho,sora", element(t, d, "recipients").Default)

	var state recognitionDialogState
	require.NoError(t, json.Unmarshal([]byte(d.State), &state))
	require.Equal(t, "src1", state.SourcePostID)
}

func TestRecognitionDialogDestination(t *testing.T) {
	env := newSendEnv(t)
	env.addDirectChannels()
	env.saveChannel(chPublic2)
	for _, ch := range []string{chPublic, chPublic2, chDM} {
		env.channelAccess(ch, rrMember, true, true)
	}
	ko := env.p.i18n.For("ko")

	d := env.p.recognitionDialog(env.user(t, rrMember), rrTeam, chPublic, dialogPrefill{})
	requireOpenable(t, d)
	require.Equal(t, []string{"recipients", "message", "visibility", "destination"}, elementNames(d))
	dest := element(t, d, "destination")
	require.Equal(t, "radio", dest.Type)
	require.Equal(t, destinationOrg, dest.Default)
	require.Equal(t, []string{destinationOrg, destinationHere}, []string{dest.Options[0].Value, dest.Options[1].Value})
	require.Contains(t, dest.Options[0].Text, "채널 chpublic", "names the recognition channel")
	require.Empty(t, dest.HelpText)

	d = env.p.recognitionDialog(env.user(t, rrMember), rrTeam, chDM, dialogPrefill{})
	require.Equal(t, ko("badges.server.rr.dialog.destination_here_restricted"), element(t, d, "destination").HelpText,
		"says who sees a post in a direct message")

	d = env.p.recognitionDialog(env.user(t, rrMember), rrTeam, chPublic2, dialogPrefill{})
	require.NotContains(t, elementNames(d), "destination", "already in the recognition channel")
}

// postDialog sends a dialog request to the plugin as userID ("" for none).
func (e *sendEnv) postDialog(t *testing.T, path, userID string, req model.SubmitDialogRequest) *httptest.ResponseRecorder {
	t.Helper()
	body, err := json.Marshal(req)
	require.NoError(t, err)
	r := httptest.NewRequest(http.MethodPost, DialogPath+path, bytes.NewReader(body))
	if userID != "" {
		r.Header.Set("Mattermost-User-ID", userID)
	}
	rec := httptest.NewRecorder()
	e.p.router.ServeHTTP(rec, r)
	return rec
}

func lookupState(teamID string) string {
	b, _ := json.Marshal(recognitionDialogState{TeamID: teamID, ChannelID: chPublic})
	return string(b)
}

func lookupItems(t *testing.T, rec *httptest.ResponseRecorder) []model.DialogSelectOption {
	t.Helper()
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var resp model.LookupDialogResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp), rec.Body.String())
	require.NotNil(t, resp.Items, "items is a list, even when empty")
	return resp.Items
}

func TestRecipientLookup(t *testing.T) {
	env := newSendEnv(t)
	found := []*model.User{
		env.user(t, sdJunho), env.user(t, rrMember), env.user(t, sdBot), env.user(t, sdGuest),
		env.user(t, sdInactive), env.user(t, sdSora),
	}
	var search *model.UserSearch
	env.api.On("SearchUsers", mock.Anything).Run(func(a mock.Arguments) {
		search = a.Get(0).(*model.UserSearch)
	}).Return(found, nil)

	rec := env.postDialog(t, dialogPathRecognitionRecipients, rrMember, model.SubmitDialogRequest{
		State: lookupState(rrTeam), Submission: map[string]any{"query": "  ju "},
	})
	items := lookupItems(t, rec)
	require.Equal(t, []model.DialogSelectOption{
		{Text: "Junho (@junho)", Value: "junho"},
		{Text: "Sora (@sora)", Value: "sora"},
	}, items, "no sender, bots, guests or inactive users")
	require.Equal(t, "ju", search.Term)
	require.Equal(t, rrTeam, search.TeamId)
	require.False(t, search.AllowInactive)
	require.GreaterOrEqual(t, search.Limit, maxLookupResults)
}

func TestRecipientLookupLimitsResults(t *testing.T) {
	env := newSendEnv(t)
	many := []*model.User{}
	for i := 0; i < 30; i++ {
		many = append(many, &model.User{Id: fmt.Sprintf("user%02daaaaaaaaaaaaaaaaaaaa", i), Username: fmt.Sprintf("user%02d", i), Roles: model.SystemUserRoleId})
	}
	env.api.On("SearchUsers", mock.Anything).Return(many, nil)

	items := lookupItems(t, env.postDialog(t, dialogPathRecognitionRecipients, rrMember, model.SubmitDialogRequest{
		State: lookupState(rrTeam), Submission: map[string]any{"query": "user"},
	}))
	require.Len(t, items, maxLookupResults)
	require.Equal(t, "@user00", items[0].Text, "a user without a display name shows the username")
}

func TestRecipientLookupWithoutQueryListsTeamMembers(t *testing.T) {
	env := newSendEnv(t)
	env.api.On("GetUsersInTeam", rrTeam, 0, mock.Anything).Return([]*model.User{env.user(t, sdSora), env.user(t, rrMember)}, nil)

	items := lookupItems(t, env.postDialog(t, dialogPathRecognitionRecipients, rrMember, model.SubmitDialogRequest{
		State: lookupState(rrTeam), Submission: map[string]any{},
	}))
	require.Equal(t, []model.DialogSelectOption{{Text: "Sora (@sora)", Value: "sora"}}, items)
}

func TestRecipientLookupRefusesOutsiders(t *testing.T) {
	env := newSendEnv(t)
	cases := map[string]struct {
		userID, state string
	}{
		"guest":         {sdGuest, lookupState(rrTeam)},
		"not a member":  {rrOutsider, lookupState(rrTeam)},
		"another team":  {rrMember, lookupState(rrOtherTeamID)},
		"broken state":  {rrMember, "{"},
		"missing state": {rrMember, ""},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			items := lookupItems(t, env.postDialog(t, dialogPathRecognitionRecipients, c.userID, model.SubmitDialogRequest{
				State: c.state, Submission: map[string]any{"query": "ju"},
			}))
			require.Empty(t, items)
		})
	}
	env.api.AssertNotCalled(t, "SearchUsers", mock.Anything)

	rec := env.postDialog(t, dialogPathRecognitionRecipients, "", model.SubmitDialogRequest{State: lookupState(rrTeam)})
	require.Equal(t, http.StatusUnauthorized, rec.Code)
}
