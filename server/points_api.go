package main

import (
	"errors"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"github.com/mattermost/mattermost/server/public/model"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// pointEntriesPage is how many ledger lines one page of GET /points/me holds.
const pointEntriesPage = 20

// initializePointsAPI registers the reader's own points (specs/017-points-foundation/contracts/api.md §2).
func (p *Plugin) initializePointsAPI(apiRouter *mux.Router) {
	apiRouter.HandleFunc("/points/me", p.extractUserMiddleWare(p.getMyPoints, ResponseTypeJSON)).Methods(http.MethodGet)
}

type pointEntryBody struct {
	ID            string  `json:"id"`
	Kind          string  `json:"kind"`
	Delta         int     `json:"delta"`
	ActorID       *string `json:"actor_id"`
	RecognitionID *string `json:"recognition_id"`
	Permalink     *string `json:"permalink"`
	// RewardName names the item of an exchange or refund line (018 research R12).
	RewardName *string `json:"reward_name,omitempty"`
	// AwardName names the award of a bonus line (024 research R10).
	AwardName *string `json:"award_name,omitempty"`
	// Reason is why an admin adjusted the points, on an adjustment line (019 FR-010).
	Reason    string `json:"reason,omitempty"`
	CreatedAt int64  `json:"created_at"`
}

type myPointsBody struct {
	Enabled         bool             `json:"enabled"`
	Balance         int              `json:"balance"`
	Allowance       int              `json:"allowance"`
	Used            int              `json:"used"`
	Remaining       int              `json:"remaining"`
	PerRecipientMax int              `json:"per_recipient_max"`
	Redeemable      int              `json:"redeemable"`
	PendingRecent   int              `json:"pending_recent"`
	OpenRedemptions int              `json:"open_redemptions"`
	Entries         []pointEntryBody `json:"entries"`
	NextCursor      string           `json:"next_cursor"`
}

// offPointsBody is what a team with points off answers a reader who still has points or ledger
// lines: those alone, read-only (specs/020-krw-settlement/research.md R12).
type offPointsBody struct {
	Enabled         bool             `json:"enabled"`
	OpenRedemptions int              `json:"open_redemptions"`
	Balance         int              `json:"balance"`
	Entries         []pointEntryBody `json:"entries"`
	NextCursor      string           `json:"next_cursor"`
}

// getMyPoints answers with the reader's balance, what is left of their allowance and their
// ledger lines. Only the reader's own points are ever returned (FR-020).
func (p *Plugin) getMyPoints(w http.ResponseWriter, r *http.Request, userID string) {
	q := r.URL.Query()
	teamID := q.Get("team_id")
	if !model.IsValidId(teamID) {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrRequestInvalid, status: http.StatusBadRequest})
		return
	}
	cursor, err := decodeRecognitionCursor(q.Get("cursor"))
	if err != nil {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrRequestInvalid, status: http.StatusBadRequest})
		return
	}
	reader, err := p.mm.User.Get(userID)
	// One's own points are for the people who take part: not guests, bots or deactivated accounts.
	if err != nil || !p.canTakePart(teamID, reader) {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrForbidden, status: http.StatusForbidden})
		return
	}
	ps, loc, ok := p.pointsSettings(teamID)
	if !ok {
		p.writeRecognitionInternalError(w, userID, errors.New("failed to read the point settings"))
		return
	}
	// Requests still open keep the rewards tab, also with points off (018 research R12).
	open, err := p.store.OpenRedemptionCount(teamID, userID)
	if err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return
	}
	summary, err := p.store.PointsSummary(teamID, userID, pointsMonthStart(time.Now(), loc))
	if err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return
	}
	entries, next, err := p.pointEntryPage(teamID, userID, cursor)
	if err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return
	}
	if !ps.Enabled {
		if summary.Balance == 0 && len(entries) == 0 {
			writeRecognitionJSON(w, http.StatusOK, map[string]any{"enabled": false, "open_redemptions": open})
			return
		}
		writeRecognitionJSON(w, http.StatusOK, offPointsBody{
			OpenRedemptions: open, Balance: summary.Balance, Entries: entries, NextCursor: next,
		})
		return
	}
	redeemable, err := p.store.RedeemablePoints(teamID, userID, recognitionEditWindow)
	if err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return
	}
	writeRecognitionJSON(w, http.StatusOK, myPointsBody{
		Enabled: true, Balance: summary.Balance, Allowance: ps.MonthlyAllowance, Used: summary.Used,
		Remaining: pointsRemaining(ps.MonthlyAllowance, summary.Used), PerRecipientMax: ps.PerRecipientMax,
		Redeemable: redeemable.Redeemable, PendingRecent: redeemable.PendingRecent, OpenRedemptions: open,
		Entries: entries, NextCursor: next,
	})
}

// pointEntryPage is one page of the reader's ledger lines, newest first, and the cursor of the
// next page, empty on the last one.
func (p *Plugin) pointEntryPage(teamID, userID string, cursor *sqlstore.RecognitionCursor) ([]pointEntryBody, string, error) {
	var before *sqlstore.PointCursor
	if cursor != nil {
		before = &sqlstore.PointCursor{CreatedAt: cursor.CreatedAt, ID: cursor.ID}
	}
	entries, err := p.store.ListPointEntries(teamID, userID, before, pointEntriesPage+1)
	if err != nil {
		return nil, "", err
	}
	next := ""
	if len(entries) > pointEntriesPage {
		entries = entries[:pointEntriesPage]
		last := entries[len(entries)-1]
		next = encodeRecognitionCursor(sqlstore.RecognitionCursor{CreatedAt: last.CreatedAt, ID: last.ID})
	}
	lookups := newStateLookups()
	links := map[string]*string{}
	page := make([]pointEntryBody, 0, len(entries))
	for _, e := range entries {
		entry := pointEntryBody{
			ID: e.ID, Kind: e.Kind, Delta: e.Delta, ActorID: e.ActorID, RecognitionID: e.RecognitionID,
			RewardName: e.RewardName, AwardName: e.AwardName, CreatedAt: e.CreatedAt,
		}
		switch e.Kind {
		case sqlstore.PointKindAdjustment:
			entry.Reason = e.Memo
		case sqlstore.PointKindDepartedSettlement:
			// Who settled the points is for admins only (022 research R8).
			entry.ActorID = nil
		case sqlstore.PointKindAwardBonus:
			// A bonus has no sender; who decided it is in the audit log (024 contracts/api.md).
			entry.ActorID = nil
		}
		if id := derefString(e.RecognitionID); id != "" {
			link, seen := links[id]
			if !seen {
				link = p.pointEntryLink(id, userID, lookups)
				links[id] = link
			}
			entry.Permalink = link
		}
		page = append(page, entry)
	}
	return page, next, nil
}

// pointEntryLink is the link to a ledger line's recognition when it still exists and the reader
// may see it: the card of a public one, the reader's own copy of a thank-you message
// (specs/010-recognition-panel visibility). Otherwise nil.
func (p *Plugin) pointEntryLink(recognitionID, userID string, l *stateLookups) *string {
	r, _, err := p.loadVisibleRecognition(recognitionID, userID)
	if err != nil {
		if !errors.Is(err, errRecognitionHidden) {
			p.mm.Log.Warn("Failed to load the recognition of a point entry", "recognition_id", recognitionID, "error", err.Error())
		}
		return nil
	}
	link := ""
	if r.Visibility == sqlstore.RecognitionPublic {
		link = p.lookupPermalink(l, r.TeamID, derefString(r.PostID))
	} else {
		link = p.thankYouLink(r, userID, l)
	}
	if link == "" {
		return nil
	}
	return &link
}
