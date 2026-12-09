package main

import (
	"encoding/json"
	"testing"

	"github.com/mattermost/mattermost/server/public/model"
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
