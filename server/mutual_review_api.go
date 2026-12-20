package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/mattermost/mattermost/server/public/model"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// The review list shows team admins the pairs of people who often sent each other points
// (specs/021-abuse-review). It is a prompt to look, not a verdict: nothing is blocked and the
// two people are not told (FR-013).
const (
	mutualReviewWindow        = int64(30 * 24 * time.Hour / time.Millisecond)
	mutualPairsPage           = 50
	mutualRecognitionsPage    = 20
	maxMutualReviewNoteLength = 500
)

const (
	rrErrReviewNoteLength      = "rr.reviews.note_length"
	rrErrReviewSelf            = "rr.reviews.self"
	rrErrReviewAlreadyReviewed = "rr.reviews.already_reviewed"
	rrErrReviewNotListed       = "rr.reviews.not_listed"
)

type mutualPairBody struct {
	UserA     string `json:"user_a"`
	UserB     string `json:"user_b"`
	CountAB   int    `json:"count_ab"`
	PointsAB  int    `json:"points_ab"`
	CountBA   int    `json:"count_ba"`
	PointsBA  int    `json:"points_ba"`
	LastAt    int64  `json:"last_at"`
	CanReview bool   `json:"can_review"`
}

type mutualPairsBody struct {
	Items      []mutualPairBody `json:"items"`
	NextCursor string           `json:"next_cursor"`
}

type mutualRecognitionBody struct {
	ID          string  `json:"id"`
	SenderID    string  `json:"sender_id"`
	RecipientID string  `json:"recipient_id"`
	Points      int     `json:"points"`
	CreatedAt   int64   `json:"created_at"`
	Permalink   *string `json:"permalink"`
}

type mutualRecognitionsBody struct {
	Items      []mutualRecognitionBody `json:"items"`
	NextCursor string                  `json:"next_cursor"`
}

// validPair says whether a and b are two IDs with the smaller one first.
func validPair(a, b string) bool {
	return model.IsValidId(a) && model.IsValidId(b) && a < b
}

// takePairQuery reads the query and takes it off the request. A panic is logged with the
// request's URL, and the query names the pair (FR-014).
func takePairQuery(r *http.Request) url.Values {
	q := r.URL.Query()
	r.URL.RawQuery = ""
	return q
}

// encodeMutualCursor writes a cursor as "<last_at>_<user_a>_<user_b>".
func encodeMutualCursor(p *sqlstore.MutualPair) string {
	return strconv.FormatInt(p.LastAt, 10) + "_" + p.UserA + "_" + p.UserB
}

// decodeMutualCursor reads a cursor; the empty string is no cursor.
func decodeMutualCursor(s string) (cursor *sqlstore.MutualCursor, ok bool) {
	if s == "" {
		return nil, true
	}
	parts := strings.Split(s, "_")
	if len(parts) != 3 || !validPair(parts[1], parts[2]) {
		return nil, false
	}
	at, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || at < 0 {
		return nil, false
	}
	return &sqlstore.MutualCursor{LastAt: at, UserA: parts[1], UserB: parts[2]}, true
}

// writeMutualReviewError answers a failed check or review of a pair.
func (p *Plugin) writeMutualReviewError(w http.ResponseWriter, userID string, err error) {
	switch {
	case errors.Is(err, sqlstore.ErrMutualAlreadyReviewed):
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrReviewAlreadyReviewed, status: http.StatusConflict})
	case errors.Is(err, sqlstore.ErrMutualNotListed):
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrReviewNotListed, status: http.StatusConflict})
	default:
		p.writeRecognitionInternalError(w, userID, err)
	}
}

// getMutualPairs answers a team admin with the pairs that meet the criteria, the most recent
// exchange first (FR-001~FR-006).
func (p *Plugin) getMutualPairs(w http.ResponseWriter, r *http.Request, userID string) {
	q := takePairQuery(r)
	teamID := q.Get("team_id")
	after, ok := decodeMutualCursor(q.Get("cursor"))
	if !model.IsValidId(teamID) || !ok {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrRequestInvalid, status: http.StatusBadRequest})
		return
	}
	if !p.adminAccess(w, userID, teamID) {
		return
	}
	pairs, err := p.store.ListMutualPairs(teamID, model.GetMillis()-mutualReviewWindow, after, mutualPairsPage+1)
	if err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return
	}
	body := mutualPairsBody{Items: []mutualPairBody{}}
	if len(pairs) > mutualPairsPage {
		pairs = pairs[:mutualPairsPage]
		body.NextCursor = encodeMutualCursor(pairs[len(pairs)-1])
	}
	for _, m := range pairs {
		body.Items = append(body.Items, mutualPairBody{
			UserA: m.UserA, UserB: m.UserB, CountAB: m.CountAB, PointsAB: m.PointsAB, CountBA: m.CountBA, PointsBA: m.PointsBA,
			LastAt: m.LastAt, CanReview: userID != m.UserA && userID != m.UserB,
		})
	}
	writeRecognitionJSON(w, http.StatusOK, body)
}

// getMutualRecognitions answers with the recognitions counted for a pair on the list, newest
// first, without their messages (FR-007).
func (p *Plugin) getMutualRecognitions(w http.ResponseWriter, r *http.Request, userID string) {
	q := takePairQuery(r)
	teamID, userA, userB := q.Get("team_id"), q.Get("user_a"), q.Get("user_b")
	throughAt, timeErr := strconv.ParseInt(q.Get("through_at"), 10, 64)
	cursor, cursorErr := decodeRecognitionCursor(q.Get("cursor"))
	if !model.IsValidId(teamID) || !validPair(userA, userB) || timeErr != nil || throughAt < 1 || cursorErr != nil {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrRequestInvalid, status: http.StatusBadRequest})
		return
	}
	if !p.adminAccess(w, userID, teamID) {
		return
	}
	since := model.GetMillis() - mutualReviewWindow
	if err := p.store.CheckMutualPair(teamID, userA, userB, since, throughAt); err != nil {
		p.writeMutualReviewError(w, userID, err)
		return
	}
	list, err := p.store.ListMutualRecognitions(teamID, userA, userB, since, throughAt, cursor, mutualRecognitionsPage+1)
	if err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return
	}
	body := mutualRecognitionsBody{Items: []mutualRecognitionBody{}}
	if len(list) > mutualRecognitionsPage {
		list = list[:mutualRecognitionsPage]
		last := list[len(list)-1]
		body.NextCursor = encodeRecognitionCursor(sqlstore.RecognitionCursor{CreatedAt: last.CreatedAt, ID: last.ID})
	}
	lookups := newStateLookups()
	for _, m := range list {
		body.Items = append(body.Items, mutualRecognitionBody{
			ID: m.ID, SenderID: m.SenderID, RecipientID: m.RecipientID, Points: m.Points, CreatedAt: m.CreatedAt,
			Permalink: p.pointEntryLink(m.ID, userID, lookups),
		})
	}
	writeRecognitionJSON(w, http.StatusOK, body)
}

// reviewMutualPair marks a pair as reviewed up to the last recognition the admin saw. No one
// reviews a pair they are part of, a system admin included (FR-009~FR-012).
func (p *Plugin) reviewMutualPair(w http.ResponseWriter, r *http.Request, userID string) {
	teamID := r.URL.Query().Get("team_id")
	if !model.IsValidId(teamID) {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrRequestInvalid, status: http.StatusBadRequest})
		return
	}
	if !p.adminAccess(w, userID, teamID) {
		return
	}
	var in struct {
		UserA     string `json:"user_a"`
		UserB     string `json:"user_b"`
		ThroughAt int64  `json:"through_at"`
		Note      string `json:"note"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil || !validPair(in.UserA, in.UserB) || in.ThroughAt < 1 {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrRequestInvalid, status: http.StatusBadRequest})
		return
	}
	note := strings.TrimSpace(in.Note)
	if utf8.RuneCountInString(note) > maxMutualReviewNoteLength {
		p.writeRecognitionError(w, userID, *badField(rrErrReviewNoteLength, "note"))
		return
	}
	if userID == in.UserA || userID == in.UserB {
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrReviewSelf, status: http.StatusForbidden})
		return
	}
	if err := p.store.ReviewMutualPair(sqlstore.MutualReviewRequest{
		TeamID: teamID, UserA: in.UserA, UserB: in.UserB, ActorID: userID, Note: note,
		Since: model.GetMillis() - mutualReviewWindow, ThroughAt: in.ThroughAt,
	}); err != nil {
		p.writeMutualReviewError(w, userID, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
