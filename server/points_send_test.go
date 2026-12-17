package main

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/stretchr/testify/require"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// turnPointsOn switches points on in the test team with the default amounts.
func turnPointsOn(t *testing.T, env *sendEnv) sqlstore.PointSettings {
	t.Helper()
	settings, err := env.mem.GetTeamRecognitionSettings(rrTeam)
	require.NoError(t, err)
	points := sqlstore.DefaultPointSettings()
	points.Enabled = true
	settings.Points = &points
	require.NoError(t, env.mem.SaveTeamRecognitionSettings(settings))
	return points
}

func TestOneLineSendsPoints(t *testing.T) {
	env, f, req := publicSendEnv(t)
	turnPointsOn(t, env)

	env.runRecognitionCommand(t, rrMember, "/칭찬 @junho @sora +10 #주도성 "+req.message)

	r := f.store.only(t)
	require.Equal(t, 10, r.Points)
	require.NotNil(t, r.PointsLimit)
	require.Equal(t, 100, r.PointsLimit.Allowance)
	require.Equal(t, 30, r.PointsLimit.PerRecipientMax)
	seoul, err := time.LoadLocation(sqlstore.DefaultRecognitionTimezone)
	require.NoError(t, err)
	require.Equal(t, pointsMonthStart(time.UnixMilli(r.CreatedAt), seoul), r.PointsLimit.MonthStart)
}

func TestOneLineWithoutPointsSendsNone(t *testing.T) {
	env, f, req := publicSendEnv(t)
	turnPointsOn(t, env)

	env.runRecognitionCommand(t, rrMember, "/칭찬 @junho #주도성 "+req.message)

	require.Equal(t, 0, f.store.only(t).Points)
}

func TestOneLinePointIssues(t *testing.T) {
	cases := map[string]struct {
		on      bool
		command string
		key     string
		args    []any
	}{
		"points off":    {false, "/칭찬 @junho +10 ", "badges.server.rr.send.points_disabled", nil},
		"zero, off":     {false, "/칭찬 @junho +0 ", "badges.server.rr.send.points_disabled", nil},
		"over the max":  {true, "/칭찬 @junho +31 ", "badges.server.rr.send.points_over_max", []any{30}},
		"twice":         {true, "/칭찬 @junho +10 #주도성 +10 ", "badges.server.rr.send.points_twice", nil},
		"far too large": {true, "/칭찬 @junho +99999999999999999999 ", "badges.server.rr.send.points_over_max", []any{30}},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			env, f, req := publicSendEnv(t)
			if c.on {
				turnPointsOn(t, env)
			}
			ko := env.p.i18n.For("ko")

			posts := env.runRecognitionCommand(t, rrMember, c.command+req.message)

			require.Empty(t, f.store.recognitions, "nothing is stored")
			require.Len(t, posts, 1)
			require.Contains(t, posts[0].Message, ko(c.key, c.args...))
			require.Contains(t, posts[0].Message, ko("badges.server.rr.send.usage"))
		})
	}
}

func TestSendStopsAtTheMonthlyAllowance(t *testing.T) {
	env, f, req := publicSendEnv(t)
	turnPointsOn(t, env)
	ko := env.p.i18n.For("ko")

	// 30 to two people uses 60 of 100.
	env.runRecognitionCommand(t, rrMember, "/칭찬 @junho @sora +30 "+req.message)
	require.Len(t, f.store.recognitions, 1)

	posts := env.runRecognitionCommand(t, rrMember, "/칭찬 @junho @sora +25 "+req.message)

	require.Len(t, f.store.recognitions, 1, "the second is not stored")
	require.Len(t, posts, 1)
	require.Equal(t, ko("badges.server.rr.send.points_over_allowance", 40, 50), posts[0].Message)
}

func TestRecognitionDialogPointsField(t *testing.T) {
	env, f, req := publicSendEnv(t)
	ko := env.p.i18n.For("ko")

	d := env.p.recognitionDialog(env.user(t, rrMember), rrTeam, chPublic, dialogPrefill{})
	require.NotContains(t, elementNames(d), "points", "points off: the dialog is as before")

	turnPointsOn(t, env)
	env.runRecognitionCommand(t, rrMember, "/칭찬 @junho @sora +20 "+req.message)
	require.Len(t, f.store.recognitions, 1, "40 of 100 used")

	d = env.p.recognitionDialog(env.user(t, rrMember), rrTeam, chPublic, dialogPrefill{})
	requireOpenable(t, d)
	require.Equal(t, []string{"recipients", "message", "values", "points", "visibility"}, elementNames(d))
	points := element(t, d, "points")
	require.Equal(t, "text", points.Type)
	require.Equal(t, "number", points.SubType)
	require.True(t, points.Optional)
	require.Equal(t, "0", points.Placeholder)
	require.Equal(t, ko("badges.server.rr.dialog.points"), points.DisplayName)
	require.Equal(t, ko("badges.server.rr.dialog.points_help", 60, 30), points.HelpText)
}

func TestRecognitionDialogSubmitSendsPoints(t *testing.T) {
	cases := map[string]struct {
		value any
		want  int
	}{
		"text":   {"12", 12},
		"spaces": {" 12 ", 12},
		"number": {float64(12), 12},
		"empty":  {"", 0},
		"zero":   {"0", 0},
		"absent": {nil, 0},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			env, f, req := publicSendEnv(t)
			turnPointsOn(t, env)
			submission := map[string]any{"recipients": []any{"junho"}, "message": req.message, "visibility": "public"}
			if c.value != nil {
				submission["points"] = c.value
			}

			resp := env.submit(t, rrMember, submitState(rrTeam, chPublic), submission)

			require.Empty(t, resp.Error)
			require.Empty(t, resp.Errors)
			require.Equal(t, c.want, f.store.only(t).Points)
		})
	}
}

func TestRecognitionDialogSubmitPointIssues(t *testing.T) {
	cases := map[string]struct {
		on         bool
		allowance  int
		recipients []any
		value      any
		key        string
		args       []any
	}{
		"not a number":     {true, 100, []any{"junho"}, "열", "badges.server.rr.send.points_invalid", nil},
		"negative":         {true, 100, []any{"junho"}, "-5", "badges.server.rr.send.points_invalid", nil},
		"fraction":         {true, 100, []any{"junho"}, float64(1.5), "badges.server.rr.send.points_invalid", nil},
		"over the max":     {true, 100, []any{"junho"}, "31", "badges.server.rr.send.points_over_max", []any{30}},
		"turned off since": {false, 100, []any{"junho"}, "10", "badges.server.rr.send.points_disabled", nil},
		"over allowance":   {true, 50, []any{"junho", "sora"}, "30", "badges.server.rr.send.points_over_allowance", []any{50, 60}},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			env, f, req := publicSendEnv(t)
			if c.on {
				turnPointsOn(t, env)
				settings, err := env.mem.GetTeamRecognitionSettings(rrTeam)
				require.NoError(t, err)
				settings.Points.MonthlyAllowance = c.allowance
				require.NoError(t, env.mem.SaveTeamRecognitionSettings(settings))
			}

			resp := env.submit(t, rrMember, submitState(rrTeam, chPublic), map[string]any{
				"recipients": c.recipients, "message": req.message, "visibility": "public", "points": c.value,
			})

			require.Equal(t, env.p.i18n.For("ko")(c.key, c.args...), resp.Errors["points"])
			require.Empty(t, f.store.recognitions)
		})
	}
}

func TestRecognitionDialogSubmitZeroPointsWhenTurnedOff(t *testing.T) {
	env, f, req := publicSendEnv(t)

	resp := env.submit(t, rrMember, submitState(rrTeam, chPublic), map[string]any{
		"recipients": []any{"junho"}, "message": req.message, "visibility": "public", "points": "0",
	})

	require.Empty(t, resp.Errors, "a dialog opened before points were turned off can still send nothing")
	require.Equal(t, 0, f.store.only(t).Points)
}

func TestPointsInPostAndMessages(t *testing.T) {
	cases := map[string]struct {
		on, showOnCard bool
		wantPost       bool
		wantDM         bool
	}{
		"points and card display on": {true, true, true, true},
		"card display off":           {true, false, false, true},
		"points off":                 {false, true, false, false},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			env, f, req := publicSendEnv(t)
			req.points = 10
			if c.on {
				points := turnPointsOn(t, env)
				points.ShowOnCard = c.showOnCard
				settings, err := env.mem.GetTeamRecognitionSettings(rrTeam)
				require.NoError(t, err)
				settings.Points = &points
				require.NoError(t, env.mem.SaveTeamRecognitionSettings(settings))
				req.pointsLimit = &sqlstore.PointsLimit{Allowance: 100, PerRecipientMax: 30}
			} else {
				req.points = 0 // checkPoints gives no points when they are off
			}
			ko := env.p.i18n.For("ko")
			en := env.p.i18n.For("en")

			require.Nil(t, env.p.sendRecognition(req))

			post := f.postsIn(chPublic)[0]
			require.Equal(t, c.wantPost, strings.Contains(post.Message, ko("badges.server.rr.post.points", 10)), post.Message)
			dms := f.postsIn("dm-" + sdSora)
			require.Len(t, dms, 1)
			require.Equal(t, c.wantDM, strings.Contains(dms[0].Message, en("badges.server.rr.dm.points", 10)), dms[0].Message)
		})
	}
}

func TestPointsInThankYouCards(t *testing.T) {
	env, f, req := publicSendEnv(t)
	points := turnPointsOn(t, env)
	points.ShowOnCard = false
	settings, err := env.mem.GetTeamRecognitionSettings(rrTeam)
	require.NoError(t, err)
	settings.Points = &points
	require.NoError(t, env.mem.SaveTeamRecognitionSettings(settings))
	req.private = true
	req.points = 10
	req.pointsLimit = &sqlstore.PointsLimit{Allowance: 100, PerRecipientMax: 30}
	ko := env.p.i18n.For("ko")

	require.Nil(t, env.p.sendRecognition(req))

	for _, id := range []string{sdJunho, sdSora} {
		dms := f.postsIn("dm-" + id)
		require.Len(t, dms, 1)
		require.NotContains(t, dms[0].Message, "@", "no mentions")
		require.Contains(t, dms[0].Message, "10P", "each recipient's card shows the points")
	}
	copies := f.postsIn("dm-" + rrMember)
	require.Len(t, copies, 1)
	require.Contains(t, copies[0].Message, ko("badges.server.rr.post.points", 10), "the sender's copy shows points with card display off")
}

func TestRecognitionStatePoints(t *testing.T) {
	ten := 10
	cases := map[string]struct {
		on, showOnCard bool
		points         int
		want           *int
	}{
		"shown":            {true, true, 10, &ten},
		"card display off": {true, false, 10, nil},
		"points off":       {false, true, 10, nil},
		"no points":        {true, true, 0, nil},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			env := newCardEnv(t)
			if c.on {
				settings, err := env.mem.GetTeamRecognitionSettings(rrTeam)
				require.NoError(t, err)
				settings.Points.Enabled = true
				settings.Points.ShowOnCard = c.showOnCard
				require.NoError(t, env.mem.SaveTeamRecognitionSettings(settings))
			}
			r := publicRecognition()
			r.Points = c.points
			env.storeRecognition(r)

			viewer := cardViewer{user: env.user(t, rrAdmin), canReadChannel: true, activeTeamMember: true}
			state, err := env.p.recognitionState(r, viewer, cardNow)
			require.NoError(t, err)

			require.Len(t, state.Recipients, 2)
			for _, rc := range state.Recipients {
				require.Equal(t, c.want, rc.Points)
			}
			body, err := json.Marshal(state)
			require.NoError(t, err)
			require.Contains(t, string(body), `"points":`, "recipients always carry the field")
			var raw struct {
				Sender map[string]any `json:"sender"`
			}
			require.NoError(t, json.Unmarshal(body, &raw))
			require.NotContains(t, raw.Sender, "points", "the sender has no points field")
		})
	}
}

func TestRecognitionPanelItemsCarryPoints(t *testing.T) {
	env := newCardEnv(t)
	env.readAccess(chPublic, rrMember, true)
	settings, err := env.mem.GetTeamRecognitionSettings(rrTeam)
	require.NoError(t, err)
	settings.Points.Enabled = true
	require.NoError(t, env.mem.SaveTeamRecognitionSettings(settings))
	r := publicRecognition()
	r.Points = 10
	env.storeRecognition(r)

	rec := env.do(http.MethodGet, panelPath(rrTeam, "all", ""), rrMember, nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	items := decodeJSON(t, rec)["items"].([]any)
	require.Len(t, items, 1)
	for _, rc := range items[0].(map[string]any)["recipients"].([]any) {
		require.Equal(t, float64(10), rc.(map[string]any)["points"])
	}
}

// Points given stay in the thank-you messages after an edit, even when the team turned points off
// since the sending: r.Points proves they were on then (FR-018).
func TestEditKeepsPointsInThankYouMessages(t *testing.T) {
	env, r, cards := privateFixture(t)
	env.store.recognitions[r.ID].Points = 10
	env.watchActions()

	resp := submitResponse(t, env.postDialog(t, dialogPathRecognitionEdit, rrMember, model.SubmitDialogRequest{
		CallbackId: recognitionEditCallbackID, State: editState(r.ID), UserId: rrMember,
		Submission: map[string]any{"message": "롤백까지 마무리해 줘서 고마워요"},
	}))
	require.Empty(t, resp.Error)
	require.Contains(t, cards[sdJunho].Message, "포인트 10P를 받았어요.")
	require.Contains(t, cards[sdSora].Message, "You received 10P.")
	require.Contains(t, cards[rrMember].Message, "한 사람에게 10P")
}
