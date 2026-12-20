package main

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/stretchr/testify/require"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// Tests for the mutual review API (specs/021-abuse-review/contracts/api.md).

// memMutual answers with what a test put in and keeps what it was asked. Counting is tested
// against the SQL store.
type memMutual struct {
	pairs        []*sqlstore.MutualPair
	recognitions []*sqlstore.MutualRecognition
	err          error
	panics       bool
	since        []int64
	through      int64
	after        *sqlstore.MutualCursor
	before       *sqlstore.RecognitionCursor
	reviews      []sqlstore.MutualReviewRequest
}

func (m *memSendStore) ListMutualPairs(_ string, since int64, after *sqlstore.MutualCursor, limit int) ([]*sqlstore.MutualPair, error) {
	m.mutual.since = append(m.mutual.since, since)
	m.mutual.after = after
	if m.mutual.panics {
		panic("store")
	}
	return m.mutual.pairs[:min(limit, len(m.mutual.pairs))], nil
}

func (m *memSendStore) ListMutualRecognitions(_, _, _ string, since, throughAt int64, before *sqlstore.RecognitionCursor, limit int) ([]*sqlstore.MutualRecognition, error) {
	m.mutual.since = append(m.mutual.since, since)
	m.mutual.through, m.mutual.before = throughAt, before
	return m.mutual.recognitions[:min(limit, len(m.mutual.recognitions))], nil
}

func (m *memSendStore) CheckMutualPair(_, _, _ string, _, _ int64) error {
	if m.mutual.panics {
		panic("store")
	}
	return m.mutual.err
}

func (m *memSendStore) ReviewMutualPair(req sqlstore.MutualReviewRequest) error {
	if m.mutual.err != nil {
		return m.mutual.err
	}
	m.mutual.reviews = append(m.mutual.reviews, req)
	return nil
}

func ordered(a, b string) (string, string) { return min(a, b), max(a, b) }

func reviewsPath(teamID, cursor string) string {
	return "/points/reviews?" + url.Values{"team_id": {teamID}, "cursor": {cursor}}.Encode()
}

func reviewedRecognitionsPath(teamID, a, b, through, cursor string) string {
	return "/points/reviews/recognitions?" + url.Values{"team_id": {teamID}, "user_a": {a}, "user_b": {b}, "through_at": {through}, "cursor": {cursor}}.Encode()
}

func reviewBody(a, b string, through any, note string) map[string]any {
	return map[string]any{"user_a": a, "user_b": b, "through_at": through, "note": note}
}

func TestMutualReviewChecksTheCaller(t *testing.T) {
	env := newPointsAdminEnv(t)
	a, b := ordered(rrMember, sdJunho)
	call := func(team, caller string) []int {
		return []int{
			env.do(http.MethodGet, reviewsPath(team, ""), caller, nil).Code,
			env.do(http.MethodGet, reviewedRecognitionsPath(team, a, b, "5", ""), caller, nil).Code,
			env.do(http.MethodPost, reviewsPath(team, ""), caller, reviewBody(a, b, 5, "")).Code,
		}
	}
	for name, caller := range map[string]string{
		"reward manager": rrHR1, "member": rrMember, "guest": rrGuest, "outsider": rrOutsider, "left the team": rrLeftMember,
	} {
		require.Equal(t, []int{403, 403, 403}, call(rrTeam, caller), name)
	}
	require.Equal(t, []int{403, 403, 403}, call(rrOtherTeamID, rrAdmin), "a team admin of another team")
	require.Empty(t, env.flow.store.mutual.reviews)
	require.Equal(t, []int{200, 200, 204}, call(rrTeam, rrAdmin))
	require.Equal(t, []int{200, 200, 204}, call(rrTeam, rrSysadmin))
}

func TestMutualReviewChecksTheRequest(t *testing.T) {
	env := newPointsAdminEnv(t)
	a, b := ordered(rrMember, sdJunho)
	for name, path := range map[string]string{
		"team":               reviewsPath("team", ""),
		"list cursor":        reviewsPath(rrTeam, "5_"+a),
		"list cursor time":   reviewsPath(rrTeam, "x_"+a+"_"+b),
		"list cursor person": reviewsPath(rrTeam, "5_"+a+"_x"),
		"person":             reviewedRecognitionsPath(rrTeam, "x", b, "5", ""),
		"order":              reviewedRecognitionsPath(rrTeam, b, a, "5", ""),
		"same person":        reviewedRecognitionsPath(rrTeam, a, a, "5", ""),
		"no time":            reviewedRecognitionsPath(rrTeam, a, b, "", ""),
		"zero time":          reviewedRecognitionsPath(rrTeam, a, b, "0", ""),
		"cursor":             reviewedRecognitionsPath(rrTeam, a, b, "5", "5_x"),
	} {
		t.Run(name, func(t *testing.T) {
			requireRecognitionError(t, env.do(http.MethodGet, path, rrAdmin, nil), http.StatusBadRequest, "rr.request.invalid", "")
		})
	}
	for name, body := range map[string]map[string]any{
		"order":       reviewBody(b, a, 5, ""),
		"person":      reviewBody("x", b, 5, ""),
		"no time":     {"user_a": a, "user_b": b},
		"text time":   reviewBody(a, b, "5", ""),
		"broken time": reviewBody(a, b, 5.5, ""),
	} {
		t.Run("post "+name, func(t *testing.T) {
			requireRecognitionError(t, env.do(http.MethodPost, reviewsPath(rrTeam, ""), rrAdmin, body), http.StatusBadRequest, "rr.request.invalid", "")
		})
	}
	requireRecognitionError(t, env.do(http.MethodPost, reviewsPath(rrTeam, ""), rrAdmin, reviewBody(a, b, 5, strings.Repeat("가", 501))),
		http.StatusBadRequest, "rr.reviews.note_length", "note")
	require.Empty(t, env.flow.store.mutual.reviews)
}

func TestMutualReviewList(t *testing.T) {
	env := newPointsAdminEnv(t)
	a, b := ordered(rrMember, sdJunho)
	ownA, ownB := ordered(rrAdmin, sdJunho)
	env.flow.store.mutual.pairs = []*sqlstore.MutualPair{
		{UserA: a, UserB: b, CountAB: 3, PointsAB: 60, CountBA: 2, PointsBA: 40, LastAt: 900},
		{UserA: ownA, UserB: ownB, CountAB: 2, PointsAB: 2, CountBA: 3, PointsBA: 3, LastAt: 800},
	}

	rec := env.do(http.MethodGet, reviewsPath(rrTeam, ""), rrAdmin, nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	body := decodeJSON(t, rec)
	items := body["items"].([]any)
	require.Equal(t, map[string]any{
		"user_a": a, "user_b": b, "count_ab": float64(3), "points_ab": float64(60), "count_ba": float64(2), "points_ba": float64(40),
		"last_at": float64(900), "can_review": true,
	}, items[0])
	require.Equal(t, false, items[1].(map[string]any)["can_review"], "an admin cannot review their own")
	require.Equal(t, "", body["next_cursor"])
	month := (30 * 24 * time.Hour).Milliseconds()
	require.InDelta(t, model.GetMillis()-month, env.flow.store.mutual.since[0], 10_000)

	env.flow.store.mutual.pairs = nil
	for i := range 51 {
		env.flow.store.mutual.pairs = append(env.flow.store.mutual.pairs, &sqlstore.MutualPair{UserA: a, UserB: b, LastAt: int64(100 - i)})
	}
	body = decodeJSON(t, env.do(http.MethodGet, reviewsPath(rrTeam, ""), rrAdmin, nil))
	require.Len(t, body["items"], 50)
	cursor := body["next_cursor"].(string)
	require.Equal(t, http.StatusOK, env.do(http.MethodGet, reviewsPath(rrTeam, cursor), rrAdmin, nil).Code)
	require.Equal(t, &sqlstore.MutualCursor{LastAt: 51, UserA: a, UserB: b}, env.flow.store.mutual.after)
}

func TestMutualReviewRecognitions(t *testing.T) {
	env := newPointsAdminEnv(t)
	env.readAccess(chPublic, rrAdmin, true)
	shown := env.freshRecognition()
	a, b := ordered(rrMember, sdJunho)
	m := &env.flow.store.mutual
	m.recognitions = []*sqlstore.MutualRecognition{
		{ID: shown.ID, SenderID: rrMember, RecipientID: sdJunho, Points: 20, CreatedAt: 900},
		{ID: "hiddenaaaaaaaaaaaaaaaaaaaa", SenderID: sdJunho, RecipientID: rrMember, Points: 10, CreatedAt: 800},
	}
	rec := env.do(http.MethodGet, reviewedRecognitionsPath(rrTeam, a, b, "900", ""), rrAdmin, nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.NotContains(t, rec.Body.String(), "message", "the text of a recognition stays out")
	items := decodeJSON(t, rec)["items"].([]any)
	require.NotNil(t, items[0].(map[string]any)["permalink"])
	require.Equal(t, map[string]any{
		"id": "hiddenaaaaaaaaaaaaaaaaaaaa", "sender_id": sdJunho, "recipient_id": rrMember, "points": float64(10),
		"created_at": float64(800), "permalink": nil,
	}, items[1], "a card that is gone has no link")
	require.Equal(t, int64(900), m.through)

	m.recognitions = nil
	for i := range 21 {
		m.recognitions = append(m.recognitions, &sqlstore.MutualRecognition{ID: fmt.Sprintf("r%02daaaaaaaaaaaaaaaaaaaaaaa", i), CreatedAt: int64(900 - i)})
	}
	body := decodeJSON(t, env.do(http.MethodGet, reviewedRecognitionsPath(rrTeam, a, b, "900", ""), rrAdmin, nil))
	require.Len(t, body["items"], 20)
	require.Equal(t, http.StatusOK, env.do(http.MethodGet, reviewedRecognitionsPath(rrTeam, a, b, "900", body["next_cursor"].(string)), rrAdmin, nil).Code)
	require.Equal(t, &sqlstore.RecognitionCursor{CreatedAt: 881, ID: "r19aaaaaaaaaaaaaaaaaaaaaaa"}, m.before)
}

func TestMutualReviewMark(t *testing.T) {
	env := newPointsAdminEnv(t)
	a, b := ordered(rrMember, sdJunho)
	rec := env.do(http.MethodPost, reviewsPath(rrTeam, ""), rrAdmin, reviewBody(a, b, 900, "  같은 프로젝트 \n"))
	require.Equal(t, http.StatusNoContent, rec.Code, rec.Body.String())
	require.Empty(t, rec.Body.String())
	got := env.flow.store.mutual.reviews
	require.Len(t, got, 1)
	require.InDelta(t, model.GetMillis()-(30*24*time.Hour).Milliseconds(), got[0].Since, 10_000)
	got[0].Since = 0
	require.Equal(t, sqlstore.MutualReviewRequest{TeamID: rrTeam, UserA: a, UserB: b, ActorID: rrAdmin, Note: "같은 프로젝트", ThroughAt: 900}, got[0])
	require.Empty(t, *env.flow.posts, "no one is told")

	require.Equal(t, http.StatusNoContent, env.do(http.MethodPost, reviewsPath(rrTeam, ""), rrAdmin, reviewBody(a, b, 900, strings.Repeat("가", 500))).Code)
}

func TestMutualReviewRefusals(t *testing.T) {
	env := newPointsAdminEnv(t)
	for _, admin := range []string{rrAdmin, rrSysadmin} {
		a, b := ordered(admin, sdJunho)
		requireRecognitionError(t, env.do(http.MethodPost, reviewsPath(rrTeam, ""), admin, reviewBody(a, b, 5, "")),
			http.StatusForbidden, "rr.reviews.self", "")
	}
	a, b := ordered(rrMember, sdJunho)
	for _, c := range []struct {
		err    error
		status int
		id     string
	}{
		{sqlstore.ErrMutualAlreadyReviewed, http.StatusConflict, "rr.reviews.already_reviewed"},
		{sqlstore.ErrMutualNotListed, http.StatusConflict, "rr.reviews.not_listed"},
		{errors.New("db"), http.StatusInternalServerError, "rr.internal"},
	} {
		env.flow.store.mutual.err = c.err
		requireRecognitionError(t, env.do(http.MethodPost, reviewsPath(rrTeam, ""), rrAdmin, reviewBody(a, b, 5, "")), c.status, c.id, "")
		requireRecognitionError(t, env.do(http.MethodGet, reviewedRecognitionsPath(rrTeam, a, b, "5", ""), rrAdmin, nil), c.status, c.id, "")
	}
	require.Empty(t, env.flow.store.mutual.reviews)
}

func TestAuditTakesTheReviewCategory(t *testing.T) {
	env := newPointsAdminEnv(t)
	env.addAuditLine(&sqlstore.AuditLine{ID: "x1aaaaaaaaaaaaaaaaaaaaaaaa", TeamID: rrTeam, ActorID: rrAdmin, SubjectID: rrMember,
		Category: sqlstore.AuditCategoryReview, Action: sqlstore.AuditActionMutualReviewed, EntityType: "user", EntityID: sdJunho, CreatedAt: 1})
	items := decodeJSON(t, env.do(http.MethodGet, auditPath(rrTeam, "review", "", ""), rrAdmin, nil))["items"].([]any)
	require.Len(t, items, 1)
	require.Equal(t, sdJunho, items[0].(map[string]any)["entity_id"])
}

// A panic is logged with the request's URL; the pair must not be in it (FR-014).
func TestMutualReviewKeepsThePairOutOfAPanicLog(t *testing.T) {
	a, b := ordered(rrMember, sdJunho)
	for name, path := range map[string]string{
		"list":         reviewsPath(rrTeam, "900_"+a+"_"+b),
		"recognitions": reviewedRecognitionsPath(rrTeam, a, b, "900", ""),
	} {
		t.Run(name, func(t *testing.T) {
			env := newPointsAdminEnv(t)
			env.flow.store.mutual.panics = true
			env.do(http.MethodGet, path, rrAdmin, nil)
			logged := strings.Join(env.loggedErrors(), "\n")
			require.Contains(t, logged, "Recovered from a panic")
			require.Contains(t, logged, "/points/reviews")
			require.NotContains(t, logged, a)
			require.NotContains(t, logged, b)
		})
	}
}

// The server does not know who reviewed the pair: it may have been the caller, on a retry.
func TestMutualReviewDoesNotBlameAnotherAdmin(t *testing.T) {
	env := newPointsAdminEnv(t)
	for _, locale := range []string{"ko", "en"} {
		message := env.p.i18n.For(locale)(recognitionErrorKeys[rrErrReviewAlreadyReviewed])
		require.NotEmpty(t, message)
		require.NotContains(t, message, "다른 관리자")
		require.NotContains(t, strings.ToLower(message), "another admin")
	}
}
