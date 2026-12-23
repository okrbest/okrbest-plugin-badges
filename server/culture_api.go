package main

import (
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"github.com/mattermost/mattermost/server/public/model"
)

// The dashboard plugin shows every team member how recognition is going in the team
// (specs/028-culture-signals/contracts/api.md). Its webapp reads this with the member's own
// session, as it reads Boards and Playbooks. Only public recognitions are counted and no person
// is named: a private thank-you leaves no trace here.

// cultureChangedEvent tells open dashboards to read the summary again. It carries only the team.
const cultureChangedEvent = "rr_culture_changed"

// Periods of the summary and their days, today included.
const (
	culturePeriodWeek  = "week"
	culturePeriodMonth = "month"
)

var culturePeriodDays = map[string]int{culturePeriodWeek: 7, culturePeriodMonth: 30}

// Directions of the trend against the range before.
const (
	cultureTrendUp   = "up"
	cultureTrendDown = "down"
	cultureTrendFlat = "flat"
)

func (p *Plugin) initializeCultureAPI(apiRouter *mux.Router) {
	apiRouter.HandleFunc("/culture/summary", p.extractUserMiddleWare(p.getCultureSummary, ResponseTypeJSON)).Methods(http.MethodGet)
}

type cultureValueBody struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Count int    `json:"count"`
}

type cultureTrendBody struct {
	Direction string `json:"direction"`
	Delta     int    `json:"delta"`
}

type cultureSummaryBody struct {
	Period               string             `json:"period"`
	From                 string             `json:"from"`
	To                   string             `json:"to"`
	PreviousFrom         string             `json:"previous_from"`
	PreviousTo           string             `json:"previous_to"`
	Recognitions         int                `json:"recognitions"`
	Givers               int                `json:"givers"`
	Receivers            int                `json:"receivers"`
	Participants         int                `json:"participants"`
	TopValues            []cultureValueBody `json:"top_values"`
	PreviousRecognitions int                `json:"previous_recognitions"`
	Trend                cultureTrendBody   `json:"trend"`
}

func cultureTrend(now, before int) cultureTrendBody {
	switch {
	case now > before:
		return cultureTrendBody{Direction: cultureTrendUp, Delta: now - before}
	case now < before:
		return cultureTrendBody{Direction: cultureTrendDown, Delta: before - now}
	default:
		return cultureTrendBody{Direction: cultureTrendFlat}
	}
}

// getCultureSummary answers a member of the team with the team's public recognition counts for
// the last week or month and how they compare with the same number of days before.
func (p *Plugin) getCultureSummary(w http.ResponseWriter, r *http.Request, userID string) {
	q := r.URL.Query()
	teamID, period := q.Get("team_id"), culturePeriodWeek
	if q.Has("period") {
		period = q.Get("period")
	}
	days, known := culturePeriodDays[period]
	if !model.IsValidId(teamID) || !known {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrRequestInvalid, status: http.StatusBadRequest})
		return
	}
	// The numbers are the whole team's, so they are for the people who take part in it: a guest
	// sees a channel or two, not the team (specs/028-culture-signals FR-001).
	if u, appErr := p.API.GetUser(userID); appErr != nil || !p.canTakePart(teamID, u) {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrForbidden, status: http.StatusForbidden})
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
	y, m, d := notificationNow().In(loc).Date()
	rng := analyticsRangeEnding(time.Date(y, m, d, 0, 0, 0, 0, loc), days)
	now, err := p.store.CultureStats(teamID, rng.From.UnixMilli(), rng.To.UnixMilli())
	if err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return
	}
	before, err := p.store.CultureStats(teamID, rng.PreviousFrom.UnixMilli(), rng.From.UnixMilli())
	if err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return
	}
	body := cultureSummaryBody{
		Period: period, From: rng.fromDate(), To: rng.toDate(), PreviousFrom: rng.previousFromDate(), PreviousTo: rng.previousToDate(),
		Recognitions: now.Recognitions, Givers: now.Givers, Receivers: now.Receivers, Participants: now.Participants,
		TopValues:            make([]cultureValueBody, 0, len(now.TopValues)),
		PreviousRecognitions: before.Recognitions,
		Trend:                cultureTrend(now.Recognitions, before.Recognitions),
	}
	for _, v := range now.TopValues {
		body.TopValues = append(body.TopValues, cultureValueBody{ID: v.ID, Name: v.Name, Count: v.Count})
	}
	writeRecognitionJSON(w, http.StatusOK, body)
}

// publishCultureChanged tells the team's open dashboards that the public recognitions changed.
func (p *Plugin) publishCultureChanged(teamID string) {
	if teamID == "" {
		return
	}
	p.API.PublishWebSocketEvent(cultureChangedEvent, map[string]any{"team_id": teamID}, &model.WebsocketBroadcast{TeamId: teamID})
}
