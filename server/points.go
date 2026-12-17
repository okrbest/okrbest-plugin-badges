package main

import (
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/mattermost/mattermost/server/public/model"

	"github.com/larkox/mattermost-plugin-badges/server/i18n"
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
	ps, loc, ok := p.pointsSettings(teamID)
	if !ok {
		return 0, nil, &sendIssue{key: "badges.server.rr.send.post_failed"}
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
	limit := &sqlstore.PointsLimit{
		MonthStart: pointsMonthStart(time.Now(), loc), Allowance: ps.MonthlyAllowance, PerRecipientMax: ps.PerRecipientMax,
	}
	return n, limit, nil
}

// pointsSettings returns the team's point settings and their time zone. ok is false when the
// settings cannot be read.
func (p *Plugin) pointsSettings(teamID string) (sqlstore.PointSettings, *time.Location, bool) {
	settings, err := p.store.GetTeamRecognitionSettings(teamID)
	if err != nil {
		p.mm.Log.Error("Failed to get team recognition settings", "team_id", teamID, "error", err.Error())
		return sqlstore.PointSettings{}, nil, false
	}
	ps := sqlstore.DefaultPointSettings()
	if settings.Points != nil {
		ps = *settings.Points
	}
	loc, err := settingsLocation(settings)
	if err != nil {
		p.mm.Log.Warn("Using the default time zone for points", "team_id", teamID, "error", err.Error())
		loc, _ = time.LoadLocation(sqlstore.DefaultRecognitionTimezone)
	}
	return ps, loc, true
}

// pointsDialogElement is the dialog's points field, or nil when the team has points off
// (specs/017-points-foundation/contracts/ui.md §1). Its help shows what is left this month.
func (p *Plugin) pointsDialogElement(tr i18n.Func, teamID, senderID string) *model.DialogElement {
	ps, loc, ok := p.pointsSettings(teamID)
	if !ok || !ps.Enabled {
		return nil
	}
	used := 0
	if summary, err := p.store.PointsSummary(teamID, senderID, pointsMonthStart(time.Now(), loc)); err != nil {
		p.mm.Log.Warn("Failed to count the points a sender used", "team_id", teamID, "error", err.Error())
	} else {
		used = summary.Used
	}
	return &model.DialogElement{
		DisplayName: tr("badges.server.rr.dialog.points"),
		Name:        sendFieldPoints,
		Type:        "text",
		SubType:     "number",
		Optional:    true,
		Placeholder: "0",
		HelpText:    tr("badges.server.rr.dialog.points_help", pointsRemaining(ps.MonthlyAllowance, used), ps.PerRecipientMax),
	}
}

// submissionPoints reads the dialog's points field. Empty and 0 are no points (nil), so that a
// dialog opened before the team turned points off can still send. A value that is not a whole
// number of 0 or more reads as -1, which checkPoints reports.
func submissionPoints(submission map[string]any) *int {
	invalid := -1
	switch v := submission[sendFieldPoints].(type) {
	case nil:
		return nil
	case float64:
		if v < 0 || v != math.Trunc(v) {
			return &invalid
		}
		if v == 0 {
			return nil
		}
		n := math.MaxInt
		if v < math.MaxInt32 {
			n = int(v)
		}
		return &n
	case string:
		text := strings.TrimSpace(v)
		if text == "" {
			return nil
		}
		for _, r := range text {
			if r < '0' || r > '9' {
				return &invalid
			}
		}
		n, err := strconv.Atoi(text)
		if err != nil {
			n = math.MaxInt
		}
		if n == 0 {
			return nil
		}
		return &n
	default:
		return &invalid
	}
}

// pointsShown returns the points a recognition's post text and its DMs show, by the team's
// settings now (FR-018): the post when points and card display are on, the DMs and the sender's
// copy when points are on. Each is 0 when it shows none.
func (p *Plugin) pointsShown(teamID string, points int) (onPost, inDM int) {
	if points <= 0 {
		return 0, 0
	}
	ps, _, ok := p.pointsSettings(teamID)
	if !ok || !ps.Enabled {
		return 0, 0
	}
	if ps.ShowOnCard {
		onPost = points
	}
	return onPost, points
}

const pointsReconcileKind = "points_reconcile"

// pointsReconcileJob checks each team's balances against its ledger at 3:00 team time, on teams
// with points on or off, since a team that turned points off keeps its ledger (research R11).
func pointsReconcileJob() NotificationJob {
	return NotificationJob{
		Kind:     pointsReconcileKind,
		Schedule: Daily{Hour: 3},
		Run: func(p *Plugin, teamID, _ string) error {
			return p.reconcilePoints(teamID)
		},
	}
}

// reconcilePoints warns about the people whose balance differs from their ledger lines. It names
// them by ID and count only, never a balance, and fixes nothing: a mismatch finishes the day. A
// failed read makes the next cycle try again.
func (p *Plugin) reconcilePoints(teamID string) error {
	off, err := p.store.PointMismatches(teamID)
	if err != nil {
		return err
	}
	if len(off) > 0 {
		p.API.LogWarn("Point balances do not match the ledger",
			"team_id", teamID, "count", len(off), "user_ids", strings.Join(off, ","))
	}
	return nil
}
