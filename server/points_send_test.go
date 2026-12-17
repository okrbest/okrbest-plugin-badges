package main

import (
	"testing"
	"time"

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
