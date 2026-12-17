package main

import (
	"time"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// pointsMonthStart is midnight on the first of now's month in the team's time zone, in Unix
// milliseconds. The monthly allowance counts points sent from then on (research R2).
func pointsMonthStart(now time.Time, loc *time.Location) int64 {
	local := now.In(loc)
	return time.Date(local.Year(), local.Month(), 1, 0, 0, 0, 0, loc).UnixMilli()
}

// pointsRemaining is what is left of the monthly allowance. It never goes below zero, also
// when the team lowers the allowance below what was already sent (FR-009).
func pointsRemaining(allowance, used int) int {
	if used >= allowance {
		return 0
	}
	return allowance - used
}

// checkPoints checks the points a sender wrote against the team's point settings
// (specs/017-points-foundation/contracts/api.md §4). points is nil when none were written; twice
// says they were written more than once. It returns the points for each recipient and, when the
// team has points on, the limit the store checks the allowance against.
func (p *Plugin) checkPoints(teamID string, points *int, twice bool) (int, *sqlstore.PointsLimit, *sendIssue) {
	settings, err := p.store.GetTeamRecognitionSettings(teamID)
	if err != nil {
		p.mm.Log.Error("Failed to get team recognition settings", "team_id", teamID, "error", err.Error())
		return 0, nil, &sendIssue{key: "badges.server.rr.send.post_failed"}
	}
	ps := sqlstore.DefaultPointSettings()
	if settings.Points != nil {
		ps = *settings.Points
	}
	if !ps.Enabled {
		if points != nil || twice {
			return 0, nil, &sendIssue{field: sendFieldPoints, key: "badges.server.rr.send.points_disabled"}
		}
		return 0, nil, nil
	}
	if twice {
		return 0, nil, &sendIssue{field: sendFieldPoints, key: "badges.server.rr.send.points_twice"}
	}
	n := 0
	if points != nil {
		n = *points
	}
	if n < 0 {
		return 0, nil, &sendIssue{field: sendFieldPoints, key: "badges.server.rr.send.points_invalid"}
	}
	if n > ps.PerRecipientMax {
		return 0, nil, &sendIssue{field: sendFieldPoints, key: "badges.server.rr.send.points_over_max", args: []any{ps.PerRecipientMax}}
	}
	loc, err := settingsLocation(settings)
	if err != nil {
		p.mm.Log.Warn("Using the default time zone for points", "team_id", teamID, "error", err.Error())
		loc, _ = time.LoadLocation(sqlstore.DefaultRecognitionTimezone)
	}
	limit := &sqlstore.PointsLimit{
		MonthStart: pointsMonthStart(time.Now(), loc), Allowance: ps.MonthlyAllowance, PerRecipientMax: ps.PerRecipientMax,
	}
	return n, limit, nil
}
