package main

import (
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"testing"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/stretchr/testify/require"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// Tests for handling requests (specs/018-reward-redemption/contracts/api.md, 처리;
// contracts/messages.md). The SQL store's transitions and refunds are tested in sqlstore.

var redemptionChangeFrom = map[string][]string{
	sqlstore.RedemptionApproved:  {sqlstore.RedemptionRequested},
	sqlstore.RedemptionFulfilled: {sqlstore.RedemptionApproved},
	sqlstore.RedemptionRejected:  {sqlstore.RedemptionRequested, sqlstore.RedemptionApproved},
	sqlstore.RedemptionCancelled: {sqlstore.RedemptionRequested},
}

func (m *memRecognitionStore) ChangeRedemption(c sqlstore.RedemptionChange) (*sqlstore.Redemption, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, r := range m.redemptions.items {
		if r.ID != c.ID || r.TeamID != c.TeamID {
			continue
		}
		if c.To == sqlstore.RedemptionCancelled && c.ActorID != r.UserID {
			return nil, sqlstore.ErrRedemptionNotRequester
		}
		if c.To != sqlstore.RedemptionCancelled && c.ActorID == r.UserID {
			return nil, sqlstore.ErrRedemptionOwnRequest
		}
		allowed := false
		for _, from := range redemptionChangeFrom[c.To] {
			allowed = allowed || r.Status == from
		}
		if !allowed {
			return nil, sqlstore.ErrRedemptionDecided
		}
		now, actor := int64(1), c.ActorID
		switch c.To {
		case sqlstore.RedemptionApproved, sqlstore.RedemptionRejected:
			r.DecidedBy, r.DecidedAt, r.DecisionNote = &actor, &now, c.Note
		case sqlstore.RedemptionFulfilled:
			r.FulfilledBy, r.FulfilledAt, r.FulfillMemo = &actor, &now, c.Note
		case sqlstore.RedemptionCancelled:
			r.CancelledAt = &now
		}
		r.Status = c.To
		out := *r
		return &out, nil
	}
	return nil, sqlstore.ErrRedemptionNotFound
}

func (m *memRecognitionStore) ListRedemptions(teamID, view string, after *sqlstore.RecognitionCursor, limit int) ([]*sqlstore.RedemptionListItem, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	statuses := map[string][]string{
		sqlstore.RedemptionViewOpen:     {sqlstore.RedemptionRequested},
		sqlstore.RedemptionViewApproved: {sqlstore.RedemptionApproved},
		sqlstore.RedemptionViewClosed:   {sqlstore.RedemptionFulfilled, sqlstore.RedemptionRejected, sqlstore.RedemptionCancelled},
	}[view]
	newest := view == sqlstore.RedemptionViewClosed
	out := []*sqlstore.RedemptionListItem{}
	for _, r := range m.redemptions.items {
		in := false
		for _, s := range statuses {
			in = in || r.Status == s
		}
		if r.TeamID != teamID || !in {
			continue
		}
		if after != nil {
			later := r.RequestedAt > after.CreatedAt || (r.RequestedAt == after.CreatedAt && r.ID > after.ID)
			if later == newest || (r.RequestedAt == after.CreatedAt && r.ID == after.ID) {
				continue
			}
		}
		item := &sqlstore.RedemptionListItem{Redemption: *r}
		for _, f := range m.redemptions.items {
			if f.TeamID == r.TeamID && f.UserID == r.UserID && f.RewardID == r.RewardID && f.Status == sqlstore.RedemptionFulfilled {
				item.FulfilledCount++
			}
		}
		out = append(out, item)
	}
	sort.Slice(out, func(i, j int) bool {
		before := out[i].RequestedAt < out[j].RequestedAt ||
			(out[i].RequestedAt == out[j].RequestedAt && out[i].ID < out[j].ID)
		return before != newest
	})
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func (e *recognitionEnv) handleRedemption(actor, id, action string, body map[string]any) *httptest.ResponseRecorder {
	return e.do(http.MethodPost, "/redemptions/"+id+"/"+action+"?team_id="+rrTeam, actor, body)
}

// requested makes rrMember request the item and returns the request ID.
func (e *recognitionEnv) requested(rewardID, key string) string {
	e.t.Helper()
	rec := e.redeem(rrMember, rewardID, 50, key)
	require.Equal(e.t, http.StatusCreated, rec.Code, rec.Body.String())
	return decodeJSON(e.t, rec)["redemption"].(map[string]any)["id"].(string)
}

func TestHandleRedemptionAPI(t *testing.T) {
	env, coffee := rewardWithPoints(t)
	rec := env.do(http.MethodPatch, "/rewards/"+coffee+"?team_id="+rrTeam, rrHR2,
		map[string]any{"fulfill_note": "Pick it up at the front desk"})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	first := env.requested(coffee, "k1")
	*env.dms = nil

	// US2 AC1: approved, with the note quoted under the message.
	rec = env.handleRedemption(rrHR2, first, "approve", map[string]any{"note": "Ready tomorrow"})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	got := decodeJSON(t, rec)["redemption"].(map[string]any)
	require.Equal(t, "approved", got["status"])
	require.Equal(t, rrHR2, got["decided_by"])
	require.Equal(t, "Ready tomorrow", got["decision_note"])
	require.Equal(t, []string{"**Coffee** 교환 신청이 승인됐어요.\n> 메모: Ready tomorrow"}, env.dmsTo(rrMember))

	// US2 AC2: fulfilled, with how to get it.
	*env.dms = nil
	rec = env.handleRedemption(rrHR2, first, "fulfill", map[string]any{})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Equal(t, "fulfilled", decodeJSON(t, rec)["redemption"].(map[string]any)["status"])
	require.Equal(t, []string{"**Coffee** 지급을 마쳤어요.\n> 받는 방법: Pick it up at the front desk"}, env.dmsTo(rrMember))

	// US2 AC8: a closed request stays closed.
	requireRecognitionError(t, env.handleRedemption(rrHR2, first, "reject", map[string]any{"reason": "x"}),
		http.StatusConflict, "rr.redemptions.already_decided", "")

	// US2 AC3, AC4: a reason is required to reject; the price comes back in the DM.
	second := env.requested(coffee, "k2")
	*env.dms = nil
	requireRecognitionError(t, env.handleRedemption(rrHR2, second, "reject", map[string]any{"reason": "  "}),
		http.StatusBadRequest, "rr.redemptions.reason_required", "reason")
	requireRecognitionError(t, env.handleRedemption(rrHR2, second, "approve", map[string]any{"note": strings.Repeat("a", 501)}),
		http.StatusBadRequest, "rr.redemptions.note_length", "note")
	rec = env.handleRedemption(rrHR2, second, "reject", map[string]any{"reason": "Out of stock\n[link](http://x)"})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Equal(t, "rejected", decodeJSON(t, rec)["redemption"].(map[string]any)["status"])
	require.Equal(t, []string{"**Coffee** 교환 신청이 반려됐어요. 50P를 돌려드렸어요.\n> 사유: Out of stock\n> [link](http://x)"},
		env.dmsTo(rrMember))

	// A bad body is refused before anything changes.
	third := env.requested(coffee, "k3")
	rec = env.do(http.MethodPost, "/redemptions/"+third+"/approve?team_id="+rrTeam, rrHR2, "not an object")
	requireRecognitionError(t, rec, http.StatusBadRequest, "rr.request.invalid", "")
}

func TestHandleRedemptionAPIRefusals(t *testing.T) {
	env, coffee := rewardWithPoints(t)
	id := env.requested(coffee, "k1")

	// SC-005: members, guests and other teams' people cannot handle requests.
	for _, u := range []string{rrMember, rrHR1, rrGuest, rrOutsider, rrLeftMember} {
		rec := env.handleRedemption(u, id, "approve", map[string]any{})
		require.Equal(t, http.StatusForbidden, rec.Code, u)
	}
	// US2 AC6: no one handles their own request.
	env.mem.redemptions.redeemable[rrHR2] = 120
	env.teamMembers([]*model.TeamMember{{TeamId: rrTeam, UserId: rrAdmin, SchemeAdmin: true}})
	rec := env.redeem(rrHR2, coffee, 50, "own")
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	own := decodeJSON(t, rec)["redemption"].(map[string]any)["id"].(string)
	for _, action := range []string{"approve", "fulfill"} {
		requireRecognitionError(t, env.handleRedemption(rrHR2, own, action, map[string]any{}),
			http.StatusForbidden, "rr.redemptions.own_request", "")
	}
	requireRecognitionError(t, env.handleRedemption(rrHR2, own, "reject", map[string]any{"reason": "mine"}),
		http.StatusForbidden, "rr.redemptions.own_request", "")
	// A team admin can.
	require.Equal(t, http.StatusOK, env.handleRedemption(rrAdmin, own, "approve", map[string]any{}).Code)

	// Unknown IDs and other teams' requests are not found.
	requireRecognitionError(t, env.handleRedemption(rrHR2, "nosuchidaaaaaaaaaaaaaaaaaa", "approve", map[string]any{}),
		http.StatusNotFound, "rr.redemptions.not_found", "")
	env.mem.redemptions.items[0].TeamID = rrOtherTeamID
	requireRecognitionError(t, env.handleRedemption(rrHR2, id, "approve", map[string]any{}),
		http.StatusNotFound, "rr.redemptions.not_found", "")
	require.Equal(t, sqlstore.RedemptionRequested, env.mem.redemptions.items[0].Status)
}

func TestListHandlerRedemptionsAPI(t *testing.T) {
	env, coffee := rewardWithPoints(t)
	env.mem.org = memOrg{
		available: true,
		profiles:  []sqlstore.OrgProfile{{UserID: rrMember, UnitID: "dev"}},
		units:     []sqlstore.OrgUnit{{ID: "dev", Name: "개발팀", Type: "team"}},
	}
	first := env.requested(coffee, "k1")
	require.Equal(t, http.StatusOK, env.handleRedemption(rrHR2, first, "approve", map[string]any{}).Code)
	require.Equal(t, http.StatusOK, env.handleRedemption(rrHR2, first, "fulfill", map[string]any{}).Code)
	env.requested(coffee, "k2")
	env.mem.redemptions.redeemable[rrHR1] = 120
	require.Equal(t, http.StatusCreated, env.redeem(rrHR1, coffee, 50, "hr1").Code)

	list := func(actor, query string) map[string]any {
		rec := env.do(http.MethodGet, redemptionsPath(rrTeam, query), actor, nil)
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		return decodeJSON(t, rec)
	}

	// US2 AC7: who, which department, how often they got it; nothing about recognitions or balances.
	items := list(rrHR2, "status=open")["items"].([]any)
	require.Len(t, items, 2)
	item := items[0].(map[string]any)
	keys := make([]string, 0, len(item))
	for k := range item {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	require.Equal(t, []string{"cancelled_at", "decided_at", "decided_by", "decision_note", "fulfill_memo", "fulfilled_at", //nolint:misspell // API field name
		"fulfilled_by", "fulfilled_count", "id", "mine", "price", "requested_at", "reward_id", "reward_name", "status", "user"}, keys)
	require.Equal(t, map[string]any{"id": rrMember, "username": "member", "display_name": "member", "org_unit_name": "개발팀"}, item["user"])
	require.EqualValues(t, 1, item["fulfilled_count"])
	require.Equal(t, false, item["mine"])
	hr1 := items[1].(map[string]any)["user"].(map[string]any)
	require.Nil(t, hr1["org_unit_name"], "no org data for this person")

	closed := list(rrAdmin, "status=closed")["items"].([]any)
	require.Len(t, closed, 1)
	require.Equal(t, first, closed[0].(map[string]any)["id"])
	require.Empty(t, list(rrHR2, "status=approved")["items"])

	// SC-005: only handlers read other people's requests.
	for _, u := range []string{rrMember, rrHR1, rrGuest, rrOutsider} {
		require.Equal(t, http.StatusForbidden, env.do(http.MethodGet, redemptionsPath(rrTeam, "status=open"), u, nil).Code, u)
	}
	for _, q := range []string{"status=bad", "status=open&cursor=bad", ""} {
		require.Equal(t, http.StatusBadRequest, env.do(http.MethodGet, redemptionsPath(rrTeam, q), rrHR2, nil).Code, q)
	}
}

func TestListHandlerRedemptionsAPIPages(t *testing.T) {
	env, coffee := rewardWithPoints(t)
	for i := 0; i < 21; i++ {
		env.requested(coffee, "k"+strings.Repeat("x", i))
	}
	body := decodeJSON(t, env.do(http.MethodGet, redemptionsPath(rrTeam, "status=open"), rrHR2, nil))
	require.Len(t, body["items"].([]any), 20)
	cursor := body["next_cursor"].(string)
	require.NotEmpty(t, cursor)
	body = decodeJSON(t, env.do(http.MethodGet, redemptionsPath(rrTeam, "status=open&cursor="+cursor), rrHR2, nil))
	require.Len(t, body["items"].([]any), 1)
	require.Equal(t, "", body["next_cursor"])
}

// US3: the requester cancels a waiting request and gets the price back in a DM.
func TestCancelRedemptionAPI(t *testing.T) {
	env, coffee := rewardWithPoints(t)
	id := env.requested(coffee, "k1")
	*env.dms = nil

	// US3 AC3, SC-005: no one else cancels it, not even a handler.
	for _, u := range []string{rrHR2, rrAdmin, rrHR1} {
		requireRecognitionError(t, env.handleRedemption(u, id, "cancel", map[string]any{}), http.StatusForbidden, "rr.forbidden", "")
	}
	for _, u := range []string{rrGuest, rrOutsider} {
		require.Equal(t, http.StatusForbidden, env.handleRedemption(u, id, "cancel", map[string]any{}).Code, u)
	}

	// US3 AC1.
	rec := env.handleRedemption(rrMember, id, "cancel", map[string]any{})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	got := decodeJSON(t, rec)["redemption"].(map[string]any)
	require.Equal(t, "cancelled", got["status"]) //nolint:misspell // API status value
	require.NotNil(t, got["cancelled_at"])       //nolint:misspell // API field name
	require.Equal(t, []string{"**Coffee** 교환 신청을 취소했어요. 50P를 돌려드렸어요."}, env.dmsTo(rrMember))
	require.Empty(t, env.dmsTo(rrHR2), "handlers are not told")

	// US3 AC2: an approved request cannot be canceled.
	approved := env.requested(coffee, "k2")
	require.Equal(t, http.StatusOK, env.handleRedemption(rrHR2, approved, "approve", map[string]any{}).Code)
	requireRecognitionError(t, env.handleRedemption(rrMember, approved, "cancel", map[string]any{}),
		http.StatusConflict, "rr.redemptions.already_decided", "")
	requireRecognitionError(t, env.handleRedemption(rrMember, "nosuchidaaaaaaaaaaaaaaaaaa", "cancel", map[string]any{}),
		http.StatusNotFound, "rr.redemptions.not_found", "")
}

// US7 AC1, AC3, AC4 and FR-020: once in, a request is finished whatever changes after it.
func TestRedemptionsFinishAfterPointsOffHiddenItemAndInactiveRequester(t *testing.T) {
	env, coffee := rewardWithPoints(t)
	env.mem.redemptions.redeemable[rrMember] = 500
	toCancel := env.requested(coffee, "k1")
	toReject := env.requested(coffee, "k2")
	toFulfill := env.requested(coffee, "k3")
	require.Equal(t, http.StatusOK, env.handleRedemption(rrHR2, toFulfill, "approve", nil).Code)

	// Points off and the item hidden.
	env.setRewardPoints(false, nil)
	rec := env.do(http.MethodPatch, "/rewards/"+coffee+"?team_id="+rrTeam, rrHR2, map[string]any{"active": false})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

	// The requester still cancels, and the handler still sees and decides the rest.
	rec = env.do(http.MethodPost, "/redemptions/"+toCancel+"/cancel?team_id="+rrTeam, rrMember, nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	open := decodeJSON(t, env.do(http.MethodGet, redemptionsPath(rrTeam, "status=open"), rrHR2, nil))["items"].([]any)
	require.Len(t, open, 1)
	require.Equal(t, toReject, open[0].(map[string]any)["id"])

	// The requester is deactivated: handling still goes through.
	u, appErr := env.api.GetUser(rrMember)
	require.Nil(t, appErr)
	u.DeleteAt = 1
	rec = env.handleRedemption(rrHR2, toReject, "reject", map[string]any{"reason": "Out of stock"})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	rec = env.handleRedemption(rrHR2, toFulfill, "fulfill", nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

	statuses := map[string]string{}
	for _, r := range env.mem.redemptions.items {
		statuses[r.ID] = r.Status
	}
	require.Equal(t, map[string]string{ //nolint:misspell // API status value
		toCancel: sqlstore.RedemptionCancelled, toReject: sqlstore.RedemptionRejected, toFulfill: sqlstore.RedemptionFulfilled,
	}, statuses)

	// A new request is still refused (US7 AC3).
	u.DeleteAt = 0
	env.setRewardPoints(true, nil)
	require.Equal(t, http.StatusOK, env.do(http.MethodPatch, "/rewards/"+coffee+"?team_id="+rrTeam, rrHR2, map[string]any{"active": true}).Code)
	env.setRewardPoints(false, nil)
	requireRecognitionError(t, env.redeem(rrMember, coffee, 50, "k4"), http.StatusConflict, rrErrRedemptionPointsDisabled, "")
}

// 020 FR-022, FR-023: the won value a delivery keeps is for the settlement screen and the audit
// log. The exchange answers and messages stay as they were in 018.
func TestDeliveryAnswersHaveNoWonValue(t *testing.T) {
	own := []string{"cancelled_at", "decided_at", "decided_by", "decision_note", "fulfill_memo", "fulfilled_at", //nolint:misspell // API field name
		"fulfilled_by", "id", "mine", "price", "requested_at", "reward_id", "reward_name", "status"}
	handler := append([]string{"fulfilled_count", "user"}, own...)
	keys := func(item any) []string {
		out := []string{}
		for k := range item.(map[string]any) {
			out = append(out, k)
		}
		return out
	}
	messages := map[string][]string{}
	for name, value := range map[string]*int{"without a won value": nil, "with a won value": model.NewPointer(1357)} {
		t.Run(name, func(t *testing.T) {
			env, coffee := rewardWithPoints(t)
			id := env.requested(coffee, "k1")
			require.Equal(t, http.StatusOK, env.handleRedemption(rrHR2, id, "approve", map[string]any{}).Code)
			require.Len(t, env.mem.redemptions.items, 1)
			env.mem.redemptions.items[0].FulfilledKRWValue, env.mem.redemptions.items[0].KRWRecorded = value, true
			*env.dms = nil

			rec := env.handleRedemption(rrHR2, id, "fulfill", map[string]any{"note": "handed over"})
			require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
			body := decodeJSON(t, rec)
			require.ElementsMatch(t, []string{"redemption"}, keys(body))
			require.ElementsMatch(t, own, keys(body["redemption"]))
			messages[name] = env.dmsTo(rrMember)
			require.Len(t, messages[name], 1)

			mine := env.do(http.MethodGet, redemptionsPath(rrTeam, "mine=1"), rrMember, nil)
			closed := env.do(http.MethodGet, redemptionsPath(rrTeam, "status=closed"), rrHR2, nil)
			items := decodeJSON(t, mine)["items"].([]any)
			require.Len(t, items, 1)
			require.ElementsMatch(t, own, keys(items[0]))
			items = decodeJSON(t, closed)["items"].([]any)
			require.Len(t, items, 1)
			require.ElementsMatch(t, handler, keys(items[0]))
			for _, answer := range []string{rec.Body.String(), mine.Body.String(), closed.Body.String()} {
				require.NotContains(t, answer, "1357")
			}
		})
	}
	require.Equal(t, messages["without a won value"], messages["with a won value"])
}
