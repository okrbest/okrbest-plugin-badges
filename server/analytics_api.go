package main

import (
	"net/http"
	"net/url"

	"github.com/gorilla/mux"
	"github.com/mattermost/mattermost/server/public/model"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

const (
	rrErrAnalyticsRange = "rr.analytics.range_invalid"
	rrErrAnalyticsUnit  = "rr.analytics.unit_invalid"
)

// analyticsMinMembers is the fewest members whose numbers are shown: fewer would be the numbers
// of one or two people (FR-018).
const analyticsMinMembers = 3

func (p *Plugin) initializeAnalyticsAPI(apiRouter *mux.Router) {
	apiRouter.HandleFunc("/analytics/summary", p.extractUserMiddleWare(p.getAnalyticsSummary, ResponseTypeJSON)).Methods(http.MethodGet)
	apiRouter.HandleFunc("/analytics/export.csv", p.extractUserMiddleWare(p.getAnalyticsCSV, ResponseTypeJSON)).Methods(http.MethodGet)
}

type analyticsRangeBody struct {
	From         string `json:"from"`
	To           string `json:"to"`
	Days         int    `json:"days"`
	PreviousFrom string `json:"previous_from"`
	PreviousTo   string `json:"previous_to"`
}

// analyticsCountsBody are the counts of one range. Rates are left to the screen, which shows
// them with these numbers (research R7). Relations and Units are there with org data.
type analyticsCountsBody struct {
	Recognitions int                     `json:"recognitions"`
	Participants int                     `json:"participants"`
	Recipients   int                     `json:"recipients"`
	Relations    *analyticsRelationsBody `json:"relations,omitempty"`
	Units        *analyticsPairUnitsBody `json:"units,omitempty"`
}

type analyticsRelationsBody struct {
	Up      int `json:"up"`
	Down    int `json:"down"`
	Peer    int `json:"peer"`
	Unknown int `json:"unknown"`
}

type analyticsPairUnitsBody struct {
	Same    int `json:"same"`
	Cross   int `json:"cross"`
	Unknown int `json:"unknown"`
}

type analyticsUnitBody struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	ParentID string `json:"parent_id"`
}

type analyticsPickedUnitBody struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type analyticsValueBody struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Count int    `json:"count"`
}

type analyticsFlowUnitBody struct {
	Kind string `json:"kind"`
	Name string `json:"name"`
}

func (u analyticsFlowUnitBody) less(o analyticsFlowUnitBody) bool {
	if u.Kind != o.Kind {
		return u.Kind > o.Kind // named units first
	}
	return u.Name < o.Name
}

type analyticsFlowBody struct {
	From  analyticsFlowUnitBody `json:"from"`
	To    analyticsFlowUnitBody `json:"to"`
	Count int                   `json:"count"`
}

type analyticsIdleUnitBody struct {
	Name    string `json:"name"`
	Members int    `json:"members"`
}

type analyticsWeekBody struct {
	Start string `json:"start"`
	Count int    `json:"count"`
}

// analyticsSummaryBody is the answer. It names no person (FR-017). The lists are missing when
// the scope has too few members, and the org ones when there is no org data.
type analyticsSummaryBody struct {
	Range analyticsRangeBody `json:"range"`
	// Viewer says whose view this is: a team admin's, or a leader's of their own scope (027).
	Viewer       string                   `json:"viewer"`
	OrgAvailable bool                     `json:"org_available"`
	Units        []analyticsUnitBody      `json:"units"`
	Unit         *analyticsPickedUnitBody `json:"unit"`
	Members      int                      `json:"members"`
	TooFew       bool                     `json:"too_few"`
	Current      *analyticsCountsBody     `json:"current,omitempty"`
	Previous     *analyticsCountsBody     `json:"previous,omitempty"`
	Values       *[]analyticsValueBody    `json:"values,omitempty"`
	NoValue      *int                     `json:"no_value,omitempty"`
	Flows        *[]analyticsFlowBody     `json:"flows,omitempty"`
	IdleUnits    *[]analyticsIdleUnitBody `json:"idle_units,omitempty"`
	Weeks        *[]analyticsWeekBody     `json:"weeks,omitempty"`
}

func analyticsCountsOf(c *sqlstore.AnalyticsCounts, withOrg bool) *analyticsCountsBody {
	body := &analyticsCountsBody{Recognitions: c.Recognitions, Participants: len(c.ParticipantIDs), Recipients: len(c.RecipientIDs)}
	if withOrg {
		body.Relations = &analyticsRelationsBody{Up: c.Relations.Up, Down: c.Relations.Down, Peer: c.Relations.Peer, Unknown: c.Relations.Unknown}
		body.Units = &analyticsPairUnitsBody{Same: c.SameUnit, Cross: c.CrossUnit, Unknown: c.UnknownUnit}
	}
	return body
}

// Viewers of analytics (specs/027-leader-analytics/contracts/api.md).
const (
	analyticsViewerAdmin  = "admin"
	analyticsViewerLeader = "leader"
)

var (
	analyticsForbidden    = &recognitionError{id: rrErrForbidden, status: http.StatusForbidden}
	analyticsBadRequest   = &recognitionError{id: rrErrRequestInvalid, status: http.StatusBadRequest}
	analyticsRangeInvalid = &recognitionError{id: rrErrAnalyticsRange, status: http.StatusBadRequest}
	analyticsUnitInvalid  = &recognitionError{id: rrErrAnalyticsUnit, status: http.StatusBadRequest}
)

// getAnalyticsSummary answers a team admin or a leader with the numbers for a range and the
// range before it (contracts/api.md of 026 and 027).
func (p *Plugin) getAnalyticsSummary(w http.ResponseWriter, r *http.Request, userID string) {
	body, refused, err := p.analyticsSummary(userID, r.URL.Query())
	switch {
	case err != nil:
		p.writeRecognitionInternalError(w, userID, err)
	case refused != nil:
		p.writeRecognitionError(w, userID, *refused)
	default:
		writeRecognitionJSON(w, http.StatusOK, body)
	}
}

// analyticsSummary works out what the person may see and counts it. A team admin sees the whole
// team or a unit they choose; a leader sees their own scope and cannot choose (027 research R1,
// R2). The screen and the CSV file both come from here, so their numbers are the same.
func (p *Plugin) analyticsSummary(userID string, q url.Values) (*analyticsSummaryBody, *recognitionError, error) {
	teamID := q.Get("team_id")
	if !model.IsValidId(teamID) {
		return nil, analyticsBadRequest, nil
	}
	access := p.recognitionAccessFor(userID, teamID)
	if !access.member {
		return nil, analyticsForbidden, nil
	}
	people, err := p.store.NudgeMembers(teamID)
	if err != nil {
		return nil, nil, err
	}
	members := make([]string, 0, len(people))
	for _, m := range people {
		members = append(members, m.UserID)
	}
	org, err := p.readOrgSnapshot(teamID, members)
	if err != nil {
		return nil, nil, err
	}
	body := &analyticsSummaryBody{Viewer: analyticsViewerAdmin, OrgAvailable: org != nil, Units: []analyticsUnitBody{}}
	var units *analyticsUnits
	if org != nil {
		units = newAnalyticsUnits(org, members)
	}
	var scope map[string]bool
	if access.admin {
		if units != nil {
			body.Units = units.list()
		}
		if q.Has("org_unit_id") {
			unit, found := org.unitNamed(q.Get("org_unit_id"))
			if !found {
				return nil, analyticsUnitInvalid, nil
			}
			body.Unit = &analyticsPickedUnitBody{ID: unit.ID, Name: unit.Name}
			scope = units.below(unit.ID)
		}
	} else {
		leaderScope, ok := analyticsLeaderScope(org, members, userID)
		if !ok || q.Has("org_unit_id") {
			return nil, analyticsForbidden, nil
		}
		unit := org.units[org.unitOf(userID)]
		body.Viewer = analyticsViewerLeader
		body.Unit = &analyticsPickedUnitBody{ID: unit.ID, Name: unit.Name}
		scope = leaderScope
	}
	settings, err := p.store.GetTeamRecognitionSettings(teamID)
	if err != nil {
		return nil, nil, err
	}
	loc, err := settingsLocation(settings)
	if err != nil {
		return nil, nil, err
	}
	rng, ok := analyticsRangeOf(q, notificationNow(), loc)
	if !ok {
		return nil, analyticsRangeInvalid, nil
	}
	body.Range = analyticsRangeBody{
		From: rng.fromDate(), To: rng.toDate(), Days: rng.Days, PreviousFrom: rng.previousFromDate(), PreviousTo: rng.previousToDate(),
	}
	if scope != nil {
		inScope := make([]string, 0, len(members))
		for _, id := range members {
			if scope[org.unitOf(id)] {
				inScope = append(inScope, id)
			}
		}
		members = inScope
	}
	body.Members = len(members)
	// A leader is one of the members and knows their own part, so their numbers need enough
	// people besides them (user decision of 2026-12-23).
	needed := analyticsMinMembers
	if body.Viewer == analyticsViewerLeader {
		needed++
	}
	body.TooFew = len(members) < needed
	if body.TooFew {
		return body, nil, nil
	}
	weekStarts := analyticsWeekStarts(rng)
	query := sqlstore.AnalyticsQuery{TeamID: teamID, From: rng.From.UnixMilli(), To: rng.To.UnixMilli(), Members: members, Scoped: scope != nil}
	for _, start := range weekStarts {
		query.WeekStarts = append(query.WeekStarts, start.UnixMilli())
	}
	current, err := p.store.AnalyticsCounts(query)
	if err != nil {
		return nil, nil, err
	}
	previous, err := p.store.AnalyticsCounts(sqlstore.AnalyticsQuery{
		TeamID: teamID, From: rng.PreviousFrom.UnixMilli(), To: rng.From.UnixMilli(), Members: members, Scoped: scope != nil,
		// Only its totals are shown, next to the range on screen.
		TotalsOnly: true,
	})
	if err != nil {
		return nil, nil, err
	}
	body.Current, body.Previous = analyticsCountsOf(current, org != nil), analyticsCountsOf(previous, org != nil)
	values := make([]analyticsValueBody, 0, len(current.Values))
	for _, v := range current.Values {
		values = append(values, analyticsValueBody{ID: v.ID, Name: v.Name, Count: v.Count})
	}
	body.Values, body.NoValue = &values, &current.NoValue
	weeks := make([]analyticsWeekBody, 0, len(weekStarts))
	for i, start := range weekStarts {
		week := analyticsWeekBody{Start: start.Format(analyticsDateLayout)}
		if i < len(current.Weeks) {
			week.Count = current.Weeks[i]
		}
		weeks = append(weeks, week)
	}
	body.Weeks = &weeks
	if units != nil {
		flows, idle := units.flows(current.Flows), units.idle(scope, current.ParticipantIDs)
		body.Flows, body.IdleUnits = &flows, &idle
	}
	return body, nil, nil
}
