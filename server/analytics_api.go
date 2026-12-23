package main

import (
	"net/http"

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
}

type analyticsRangeBody struct {
	From         string `json:"from"`
	To           string `json:"to"`
	Days         int    `json:"days"`
	PreviousFrom string `json:"previous_from"`
	PreviousTo   string `json:"previous_to"`
}

// analyticsCountsBody are the counts of one range. Rates are left to the screen, which shows
// them with these numbers (research R7).
type analyticsCountsBody struct {
	Recognitions int `json:"recognitions"`
	Participants int `json:"participants"`
	Recipients   int `json:"recipients"`
}

// analyticsSummaryBody is the answer. It names no person (FR-017).
type analyticsSummaryBody struct {
	Range    analyticsRangeBody   `json:"range"`
	Members  int                  `json:"members"`
	TooFew   bool                 `json:"too_few"`
	Current  *analyticsCountsBody `json:"current,omitempty"`
	Previous *analyticsCountsBody `json:"previous,omitempty"`
}

func analyticsCountsOf(c *sqlstore.AnalyticsCounts) *analyticsCountsBody {
	return &analyticsCountsBody{Recognitions: c.Recognitions, Participants: len(c.ParticipantIDs), Recipients: len(c.RecipientIDs)}
}

// getAnalyticsSummary answers a team admin with the team's numbers for a range and the range
// before it (contracts/api.md).
func (p *Plugin) getAnalyticsSummary(w http.ResponseWriter, r *http.Request, userID string) {
	q := r.URL.Query()
	teamID := q.Get("team_id")
	if !model.IsValidId(teamID) {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrRequestInvalid, status: http.StatusBadRequest})
		return
	}
	if !p.adminAccess(w, userID, teamID) {
		return
	}
	settings, err := p.store.GetTeamRecognitionSettings(teamID)
	if err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return
	}
	loc, err := settingsLocation(settings)
	if err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return
	}
	rng, ok := analyticsRangeOf(q, notificationNow(), loc)
	if !ok {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrAnalyticsRange, status: http.StatusBadRequest})
		return
	}
	people, err := p.store.NudgeMembers(teamID)
	if err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return
	}
	members := make([]string, 0, len(people))
	for _, m := range people {
		members = append(members, m.UserID)
	}
	body := analyticsSummaryBody{
		Range: analyticsRangeBody{
			From: rng.fromDate(), To: rng.toDate(), Days: rng.Days, PreviousFrom: rng.previousFromDate(), PreviousTo: rng.previousToDate(),
		},
		Members: len(members),
		TooFew:  len(members) < analyticsMinMembers,
	}
	if body.TooFew {
		writeRecognitionJSON(w, http.StatusOK, body)
		return
	}
	current, err := p.store.AnalyticsCounts(sqlstore.AnalyticsQuery{TeamID: teamID, From: rng.From.UnixMilli(), To: rng.To.UnixMilli(), Members: members})
	if err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return
	}
	previous, err := p.store.AnalyticsCounts(sqlstore.AnalyticsQuery{TeamID: teamID, From: rng.PreviousFrom.UnixMilli(), To: rng.From.UnixMilli(), Members: members})
	if err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return
	}
	body.Current, body.Previous = analyticsCountsOf(current), analyticsCountsOf(previous)
	writeRecognitionJSON(w, http.StatusOK, body)
}
