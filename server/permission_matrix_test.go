package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"sort"
	"strings"
	"testing"

	"github.com/gorilla/mux"
	"github.com/mattermost/mattermost/server/public/model"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/larkox/mattermost-plugin-badges/badgesmodel"
	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// Every route of the recognition features, asked by every kind of caller
// (specs/030-security-privacy). A route says who may use it; everyone else must be refused.

// The kinds of caller, in the order the matrix is written.
const (
	asNobody      = "nobody"      // no user header
	asOutsider    = "outsider"    // a user who is not in the team
	asGuest       = "guest"       // a guest of the team
	asBot         = "bot"         // a bot in the team
	asDeactivated = "deactivated" // a deactivated account still in the team
	asMember      = "member"      // an ordinary active member
	asLeader      = "leader"      // a member with a leader duty
	asRewardMgr   = "reward-manager"
	asSettleMgr   = "settlement-manager"
	asCelebMgr    = "celebration-manager"
	asTeamAdmin   = "team-admin"
	asSysadmin    = "sysadmin" // a system admin who is not in the team
)

var matrixCallers = []string{
	asNobody, asOutsider, asGuest, asBot, asDeactivated, asMember, asLeader,
	asRewardMgr, asSettleMgr, asCelebMgr, asTeamAdmin, asSysadmin,
}

const (
	pmLeader = "pmleaderaaaaaaaaaaaaaaaaaa"
	pmReward = "pmrewardaaaaaaaaaaaaaaaaaa"
	pmSettle = "pmsettleaaaaaaaaaaaaaaaaaa"
	pmCeleb  = "pmcelebaaaaaaaaaaaaaaaaaaa"
)

// matrixUsers are the accounts that play the callers.
var matrixUsers = map[string]string{
	asNobody: "", asOutsider: rrOutsider, asGuest: sdGuest, asBot: sdBot, asDeactivated: sdInactive,
	asMember: rrMember, asLeader: pmLeader, asRewardMgr: pmReward, asSettleMgr: pmSettle, asCelebMgr: pmCeleb,
	asTeamAdmin: rrAdmin, asSysadmin: rrSysadmin,
}

// Who may use a route.
var (
	// Team admins and system admins.
	onlyAdmins = []string{asTeamAdmin, asSysadmin}
	// People who take part in recognition: active members who are not guests or bots.
	onlyActive = []string{asMember, asLeader, asRewardMgr, asSettleMgr, asCelebMgr, asTeamAdmin}
	// The same, and a system admin looking in from outside the team.
	activeAndAdmins = []string{asMember, asLeader, asRewardMgr, asSettleMgr, asCelebMgr, asTeamAdmin, asSysadmin}
	// Anyone with a place in the team, guests and bots included, and the admins.
	anyoneInTheTeam = []string{asGuest, asBot, asMember, asLeader, asRewardMgr, asSettleMgr, asCelebMgr, asTeamAdmin, asSysadmin}
	// The same without the system admin from outside.
	teamRows = []string{asGuest, asBot, asMember, asLeader, asRewardMgr, asSettleMgr, asCelebMgr, asTeamAdmin}
)

func with(callers []string, more ...string) []string {
	return append(append([]string{}, callers...), more...)
}

// matrixRoute is one route with the callers it lets in.
type matrixRoute struct {
	// name says what is asked when the path alone does not.
	name         string
	method, path string
	// template is the route as it is registered, to check that no route is left out.
	template string
	body     any
	// celebrations says the route needs the team that has the celebration store.
	celebrations bool
	// prepare, when set, makes what the route acts on in the fresh team and gives the path (below
	// /api/v1 unless it starts with /dialog) and the body.
	prepare func(e *matrixEnv) (string, any)
	allow   []string
	// ok is what an allowed caller gets (200 when zero); okFor gives another answer to some of
	// them, such as 400 for acting on oneself.
	ok    int
	okFor map[string]int
	// raw, when set, gives the body as it is sent and its content type, in place of body.
	raw func(e *matrixEnv) ([]byte, string)
	// noUser is what a request without a user gets (401 when zero).
	noUser int
	// refused is what a refused caller with a user gets (403 when zero); refusedFor gives another
	// answer to some of them.
	refused    int
	refusedFor map[string]int
}

func (r matrixRoute) want(caller string) int {
	allowed := false
	for _, a := range r.allow {
		allowed = allowed || a == caller
	}
	if allowed {
		if code, ok := r.okFor[caller]; ok {
			return code
		}
		if r.ok != 0 {
			return r.ok
		}
		return http.StatusOK
	}
	if caller == asNobody {
		if r.noUser != 0 {
			return r.noUser
		}
		return http.StatusUnauthorized
	}
	if code, ok := r.refusedFor[caller]; ok {
		return code
	}
	// A deactivated account is refused as someone outside the team is.
	if code, ok := r.refusedFor[asOutsider]; ok && caller == asDeactivated {
		return code
	}
	if r.refused != 0 {
		return r.refused
	}
	return http.StatusForbidden
}

// matrixEnv is the team the matrix runs against.
type matrixEnv struct {
	*recognitionEnv
	// fb is the team of most routes, cel the one of the celebration routes; one of them is nil.
	fb  *feedbackEnv
	cel *celebrationEnv
	// fallbacks are the answers of fallBack.
	fallbacks map[*mock.Call]bool
}

// newMatrixEnv is the team for most routes; the celebration routes need the celebration store.
func newMatrixEnv(t *testing.T, celebrations bool) *matrixEnv {
	t.Helper()
	var env *matrixEnv
	if celebrations {
		cel := newCheerEnv(t)
		env = &matrixEnv{recognitionEnv: cel.recognitionEnv, cel: cel}
	} else {
		fb := newFeedbackEnv(t)
		env = &matrixEnv{recognitionEnv: fb.recognitionEnv, fb: fb}
	}
	teamUser := func(id, name string, edit func(*model.User)) {
		u := &model.User{Id: id, Username: name, Locale: "ko", Roles: model.SystemUserRoleId}
		if edit != nil {
			edit(u)
		}
		env.api.On("GetUser", id).Return(u, nil).Maybe()
		env.api.On("GetUserByUsername", name).Return(u, nil).Maybe()
		env.api.On("GetTeamMember", rrTeam, id).Return(&model.TeamMember{TeamId: rrTeam, UserId: id}, nil).Maybe()
	}
	teamUser(pmLeader, "pmleader", nil)
	teamUser(pmReward, "pmreward", nil)
	teamUser(pmSettle, "pmsettle", nil)
	teamUser(pmCeleb, "pmceleb", nil)
	// The send tests already have these three; the celebration tests do not.
	teamUser(sdGuest, "guest", func(u *model.User) { u.Roles = model.SystemGuestRoleId })
	teamUser(sdBot, "helperbot", func(u *model.User) { u.IsBot = true })
	teamUser(sdInactive, "gone", func(u *model.User) { u.DeleteAt = 5 })
	teamUser(sdJunho, "junho", nil)
	teamUser(sdSora, "sora", nil)

	env.mem.rewardManagers = map[string][]string{rrTeam: {pmReward}}
	env.mem.settlementManagers = map[string][]string{rrTeam: {pmSettle}}
	env.mem.managers = map[string][]string{rrTeam: {pmCeleb}}
	env.mem.org.available = true
	env.mem.org.units = []sqlstore.OrgUnit{{ID: "dev", Name: "개발팀", Type: "team"}}
	env.mem.org.positions = []sqlstore.OrgPosition{{ID: "lead", Name: "팀장", Kind: sqlstore.OrgKindDuty}}
	env.mem.org.leaderDuties = map[string][]string{rrTeam: {"lead"}}
	for _, id := range []string{pmLeader, rrMember, pmReward, pmSettle, pmCeleb, rrAdmin, sdJunho, sdSora} {
		profile := sqlstore.OrgProfile{UserID: id, UnitID: "dev"}
		if id == pmLeader {
			profile.DutyID = "lead"
		}
		env.mem.org.profiles = append(env.mem.org.profiles, profile)
		env.mem.analytics.members = append(env.mem.analytics.members, sqlstore.NudgeMember{UserID: id, Username: id})
	}
	env.mem.analytics.counts = map[int64]*sqlstore.AnalyticsCounts{}

	// A payout of last month, for the settlement lists and file.
	paid := payout("p1", rrMember, 40, novAt(20, 9, 0), 100)
	paid.FulfilledBy = pmReward
	env.mem.settlement.payouts = []*sqlstore.Payout{paid}
	env.usersByIDs(minsu(), &model.User{Id: pmReward, Username: "pmreward", Email: "pmreward@example.com"})
	env.fallBack()
	return env
}

// fallBack answers "no" to whatever the routes ask the host and no test set up. The first
// matching answer wins, so it is called again after a route prepared its own.
func (e *matrixEnv) fallBack() {
	kept := e.api.ExpectedCalls[:0]
	for _, c := range e.api.ExpectedCalls {
		if !e.fallbacks[c] {
			kept = append(kept, c)
		}
	}
	e.api.ExpectedCalls = kept
	notFound := model.NewAppError("matrix", "app.not_found", nil, "", http.StatusNotFound)
	e.fallbacks = map[*mock.Call]bool{}
	for _, c := range []*mock.Call{
		e.api.On("HasPermissionToTeam", mock.Anything, mock.Anything, mock.Anything).Return(false),
		e.api.On("HasPermissionToChannel", mock.Anything, mock.Anything, mock.Anything).Return(false),
		e.api.On("HasPermissionTo", mock.Anything, mock.Anything).Return(false),
		e.api.On("GetChannelMember", mock.Anything, mock.Anything).Return(nil, notFound),
		e.api.On("GetTeamMember", mock.Anything, mock.Anything).Return(nil, notFound),
		e.api.On("GetUser", mock.Anything).Return(nil, notFound),
		e.api.On("GetPost", mock.Anything).Return(nil, notFound),
		e.api.On("GetTeam", mock.Anything).Return(&model.Team{Id: rrTeam, Name: "dev-team"}, nil),
		e.api.On("GetTeamMembers", mock.Anything, mock.Anything, mock.Anything).Return([]*model.TeamMember{}, nil),
	} {
		e.fallbacks[c.Maybe()] = true
	}
}

// call sends the route as the caller. A panic in a handler is caught by the router and would
// read as an empty 200, so it is reported as a failure of its own.
func (e *matrixEnv) call(r matrixRoute, caller string) (int, string) {
	reader, contentType := bytes.NewReader(nil), ""
	switch {
	case r.raw != nil:
		var raw []byte
		raw, contentType = r.raw(e)
		reader = bytes.NewReader(raw)
	case r.body != nil:
		b, err := json.Marshal(r.body)
		require.NoError(e.t, err)
		reader = bytes.NewReader(b)
	}
	req := httptest.NewRequest(r.method, r.path, reader)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	if user := matrixUsers[caller]; user != "" {
		req.Header.Set("Mattermost-User-ID", user)
	}
	rec := httptest.NewRecorder()
	e.p.router.ServeHTTP(rec, req)
	code, body := rec.Code, rec.Body.String()
	if strings.HasPrefix(r.path, "/dialog") && code == http.StatusOK {
		// A dialog answers 200 either way: a refusal is an error in the answer, or for a lookup
		// an empty list.
		var answer struct {
			Error  string            `json:"error"`
			Errors map[string]string `json:"errors"`
			Items  *[]any            `json:"items"`
		}
		if json.Unmarshal(rec.Body.Bytes(), &answer) == nil &&
			(answer.Error != "" || len(answer.Errors) > 0 || (answer.Items != nil && len(*answer.Items) == 0)) {
			code = http.StatusForbidden
		}
	}
	return code, body
}

const matrixTeam = "?team_id=" + rrTeam

func v1(path string) string { return "/api/v1" + path }

// matrixRoutes lists every route with who may use it.
func matrixRoutes() []matrixRoute {
	q := matrixTeam
	get := func(path, template string, allow []string) matrixRoute {
		return matrixRoute{method: "GET", path: v1(path), template: "/api/v1" + template, allow: allow}
	}
	celebration := func(r matrixRoute) matrixRoute {
		r.celebrations = true
		return r
	}
	return []matrixRoute{
		// Settings and company values.
		get("/settings"+q, "/settings", anyoneInTheTeam),
		{method: "PUT", path: v1("/settings" + q), template: "/api/v1/settings", allow: onlyAdmins, body: map[string]any{"timezone": "UTC"}},
		get("/values"+q, "/values", anyoneInTheTeam),
		get("/values"+q+"&include_inactive=true", "/values", onlyAdmins),
		{method: "POST", path: v1("/values"), template: "/api/v1/values", allow: onlyAdmins, ok: 201, body: map[string]any{"team_id": rrTeam, "name": "협업"}},
		{method: "PUT", path: v1("/values/order" + q), template: "/api/v1/values/order", allow: onlyAdmins, body: map[string]any{"ids": []string{}}},

		// The panel and the caller's own unit.
		get("/recognitions"+q+"&tab=all", "/recognitions", teamRows),
		get("/recognitions"+q+"&tab=received", "/recognitions", teamRows),
		get("/recognitions"+q+"&tab=sent", "/recognitions", teamRows),
		get("/recognitions"+q+"&tab=department", "/recognitions", teamRows),
		get("/org/me"+q, "/org/me", teamRows),

		// Celebrations.
		celebration(get("/celebrations"+q, "/celebrations", with(onlyAdmins, asCelebMgr))),
		celebration(get("/celebrations/me"+q, "/celebrations/me", anyoneInTheTeam)),

		// Awards.
		get("/award_programs"+q, "/award_programs", onlyAdmins),
		get("/awards"+q, "/awards", anyoneInTheTeam),

		// Feedback.
		get("/feedback"+q, "/feedback", onlyActive),

		// Analytics and the dashboard summary.
		get("/analytics/summary"+q, "/analytics/summary", with(onlyAdmins, asLeader)),
		get("/analytics/export.csv"+q, "/analytics/export.csv", with(onlyAdmins, asLeader)),
		// A leader sees their own scope and may not name a unit, their own included.
		get("/analytics/summary"+q+"&org_unit_id=dev", "/analytics/summary", onlyAdmins),
		get("/culture/summary"+q, "/culture/summary", onlyActive),

		// Rewards and redemptions.
		get("/rewards"+q, "/rewards", activeAndAdmins),
		get("/rewards"+q+"&include_inactive=1", "/rewards", with(onlyAdmins, asRewardMgr)),
		get("/redemptions"+q+"&mine=1", "/redemptions", activeAndAdmins),
		get("/redemptions"+q+"&status=open", "/redemptions", with(onlyAdmins, asRewardMgr)),

		// Points, audit, reviews and people who left.
		get("/points/me"+q, "/points/me", onlyActive),
		get("/points/people/"+sdJunho+q, "/points/people/{user_id}", onlyAdmins),
		get("/audit"+q, "/audit", onlyAdmins),
		get("/points/reviews"+q, "/points/reviews", onlyAdmins),
		get("/points/departed"+q, "/points/departed", onlyAdmins),

		// Settlement.
		get("/settlement"+q+"&month=2026-11", "/settlement", with(onlyAdmins, asSettleMgr)),
		get("/settlement/payouts"+q+"&month=2026-11&cursor=1_"+rrTeam, "/settlement/payouts", with(onlyAdmins, asSettleMgr)),
		get("/settlement/payouts.csv"+q+"&month=2026-11", "/settlement/payouts.csv", with(onlyAdmins, asSettleMgr)),

		// A company value: only admins change it; to anyone outside the team it does not exist.
		{
			name: "change a value", method: "PATCH", template: "/api/v1/values/{id}", allow: onlyAdmins,
			refusedFor: map[string]int{asOutsider: 404},
			prepare: func(e *matrixEnv) (string, any) {
				rec := e.do("POST", "/values", rrAdmin, map[string]any{"team_id": rrTeam, "name": "협업"})
				require.Equal(e.t, 201, rec.Code, rec.Body.String())
				return "/values/" + decodeJSON(e.t, rec)["id"].(string), map[string]any{"name": "도전"}
			},
		},

		// A public recognition in a channel: whoever reads the channel sees it.
		{
			name: "read a public recognition", method: "GET", template: "/api/v1/recognitions/{id}",
			allow: []string{asMember, asLeader, asTeamAdmin, asGuest}, refused: 404,
			prepare: func(e *matrixEnv) (string, any) { return "/recognitions/" + e.publicCard().ID, nil },
		},
		{
			name: "cancel a public recognition", method: "DELETE", template: "/api/v1/recognitions/{id}",
			allow: []string{asMember}, ok: 204, refused: 404,
			refusedFor: map[string]int{asLeader: 403, asTeamAdmin: 403, asGuest: 403},
			prepare:    func(e *matrixEnv) (string, any) { return "/recognitions/" + e.publicCard().ID, nil },
		},
		{
			name: "cosign a public recognition", method: "POST", template: "/api/v1/recognitions/{id}/cosign",
			allow: []string{asLeader, asTeamAdmin}, refused: 404,
			refusedFor: map[string]int{asMember: 403, asGuest: 403},
			prepare:    func(e *matrixEnv) (string, any) { return "/recognitions/" + e.publicCard().ID + "/cosign", nil },
		},
		{
			name: "withdraw a cosign", method: "DELETE", template: "/api/v1/recognitions/{id}/cosign",
			allow: []string{asLeader, asTeamAdmin}, refused: 404,
			refusedFor: map[string]int{asMember: 403, asGuest: 403},
			prepare:    func(e *matrixEnv) (string, any) { return "/recognitions/" + e.publicCard().ID + "/cosign", nil },
		},
		// A private thank-you from the member to the leader: no one else, admins included.
		{
			name: "read a private thank-you", method: "GET", template: "/api/v1/recognitions/{id}",
			allow: []string{asMember, asLeader}, refused: 404,
			prepare: func(e *matrixEnv) (string, any) { return "/recognitions/" + e.privateThanks().ID, nil },
		},
		{
			name: "cancel a private thank-you", method: "DELETE", template: "/api/v1/recognitions/{id}",
			allow: []string{asMember}, ok: 204, refused: 404, refusedFor: map[string]int{asLeader: 403},
			prepare: func(e *matrixEnv) (string, any) { return "/recognitions/" + e.privateThanks().ID, nil },
		},
		{
			name: "cosign a private thank-you", method: "POST", template: "/api/v1/recognitions/{id}/cosign",
			allow: []string{}, refused: 404, refusedFor: map[string]int{asMember: 403, asLeader: 403},
			prepare: func(e *matrixEnv) (string, any) { return "/recognitions/" + e.privateThanks().ID + "/cosign", nil },
		},

		// A thank-you the deactivated account sent, and one it received: the account reads neither.
		{
			name: "read a thank-you sent by the deactivated account", method: "GET", template: "/api/v1/recognitions/{id}",
			allow: []string{asLeader}, refused: 404,
			prepare: func(e *matrixEnv) (string, any) {
				return "/recognitions/" + e.thanksBetween(sdInactive, pmLeader).ID, nil
			},
		},
		{
			name: "cancel a thank-you sent by the deactivated account", method: "DELETE", template: "/api/v1/recognitions/{id}",
			allow: []string{}, refused: 404, refusedFor: map[string]int{asLeader: 403},
			prepare: func(e *matrixEnv) (string, any) {
				return "/recognitions/" + e.thanksBetween(sdInactive, pmLeader).ID, nil
			},
		},
		{
			name: "read a thank-you received by the deactivated account", method: "GET", template: "/api/v1/recognitions/{id}",
			allow: []string{asMember}, refused: 404,
			prepare: func(e *matrixEnv) (string, any) {
				return "/recognitions/" + e.thanksBetween(rrMember, sdInactive).ID, nil
			},
		},
		{
			name: "edit from the dialog (the deactivated account's thank-you)", method: "POST", template: DialogPath + dialogPathRecognitionEdit,
			allow: []string{}, noUser: 403,
			prepare: func(e *matrixEnv) (string, any) {
				return DialogPath + dialogPathRecognitionEdit, model.SubmitDialogRequest{
					CallbackId: recognitionEditCallbackID, State: editState(e.thanksBetween(sdInactive, pmLeader).ID),
					Submission: map[string]any{sendFieldMessage: "고쳐 쓴 감사 인사입니다 고마워요"},
				}
			},
		},

		// The starter badge set: admins look at it and add it (specs/031-onboarding).
		{
			name: "read the starter badges", method: "GET", template: "/api/v1/badges/starter", allow: onlyAdmins,
			prepare: func(e *matrixEnv) (string, any) { e.badgeShelf(); return "/badges/starter" + q, nil },
		},
		{
			name: "add the starter badges", method: "POST", template: "/api/v1/badges/starter", allow: onlyAdmins,
			prepare: func(e *matrixEnv) (string, any) { e.badgeShelf(); return "/badges/starter" + q, nil },
		},
		{
			// The release, the schema and the scheduled jobs: for whoever runs the server.
			name: "read the operations status", method: "GET", template: "/api/v1/ops/status", allow: []string{asSysadmin},
			prepare: func(e *matrixEnv) (string, any) {
				e.store.schemaState = func() (sqlstore.SchemaState, error) { return sqlstore.SchemaState{}, nil }
				e.store.runsByKind = func(int64) ([]sqlstore.JobRuns, error) { return nil, nil }
				return "/ops/status", nil
			},
		},

		// Celebrations: the dates are for the HR managers; anyone taking part may cheer a card.
		celebration(matrixRoute{
			name: "import celebration dates", method: "POST", path: v1("/celebrations/import" + q), template: "/api/v1/celebrations/import",
			allow: with(onlyAdmins, asCelebMgr), body: map[string]any{"csv": "username,birthday,hire_date\nmember,03-14,\n", "apply": false},
		}),
		celebration(matrixRoute{
			name: "save a person's dates", method: "PUT", path: v1("/celebrations/" + rrMember + q), template: "/api/v1/celebrations/{user_id}",
			allow: with(onlyAdmins, asCelebMgr), body: map[string]any{"birthday": map[string]any{"month": 3, "day": 14}, "hire_date": nil},
		}),
		celebration(matrixRoute{
			name: "cheer a celebration card", method: "POST", path: v1("/celebrations/cheer"), template: "/api/v1/celebrations/cheer",
			allow: onlyActive, body: map[string]any{"post_id": cheerCard, "message": "축하해요"},
			prepare: func(e *matrixEnv) (string, any) {
				for _, u := range onlyActive {
					e.cel.channelAccess(chPublic, matrixUsers[u], true, true)
					e.api.On("HasPermissionToChannel", matrixUsers[u], chPublic, model.PermissionReadChannel).Return(true).Maybe()
				}
				return "/celebrations/cheer", map[string]any{"post_id": cheerCard, "message": "축하해요"}
			},
		}),

		// Award programs are the admins'; a cycle is for the people who take part; nominations
		// and the decision are the committee's, and an admin is not on it by being an admin.
		{
			name: "make an award program", method: "POST", path: v1("/award_programs" + q), template: "/api/v1/award_programs",
			allow: onlyAdmins, ok: 201, body: programBody(nil),
		},
		{
			name: "change an award program", method: "PUT", template: "/api/v1/award_programs/{id}", allow: onlyAdmins,
			prepare: func(e *matrixEnv) (string, any) {
				return "/award_programs/" + e.fb.addProgram(nil).ID + q, programBody(nil)
			},
		},
		{
			name: "end an award program", method: "POST", template: "/api/v1/award_programs/{id}/end", allow: onlyAdmins, ok: 204,
			prepare: func(e *matrixEnv) (string, any) {
				return "/award_programs/" + e.fb.addProgram(nil).ID + "/end" + q, nil
			},
		},
		{
			name: "read an award cycle", method: "GET", template: "/api/v1/awards/cycles/{id}", allow: activeAndAdmins, refused: 404,
			prepare: func(e *matrixEnv) (string, any) { return cyclePath(e.fb.openCycle(nil).ID), nil },
		},
		{
			name: "nominate", method: "PUT", template: "/api/v1/awards/cycles/{id}/nomination", allow: onlyActive, refused: 404,
			refusedFor: map[string]int{asGuest: 403, asBot: 403, asSysadmin: 403},
			prepare: func(e *matrixEnv) (string, any) {
				return cyclePath(e.fb.openCycle(nil).ID) + "/nomination", map[string]any{"nominee_id": sdSora, "reason": awReason}
			},
		},
		{
			name: "withdraw a nomination", method: "DELETE", template: "/api/v1/awards/cycles/{id}/nomination", allow: onlyActive, refused: 404,
			refusedFor: map[string]int{asGuest: 403, asBot: 403, asSysadmin: 403},
			prepare:    func(e *matrixEnv) (string, any) { return cyclePath(e.fb.openCycle(nil).ID) + "/nomination", nil },
		},
		{
			name: "read the nominations (the committee is the team admin and junho)", method: "GET", template: "/api/v1/awards/cycles/{id}/nominations",
			allow: []string{asTeamAdmin}, refusedFor: map[string]int{asOutsider: 404},
			prepare: func(e *matrixEnv) (string, any) { return cyclePath(e.fb.selecting().ID) + "/nominations", nil },
		},
		{
			name: "decide an award (the committee is the team admin and junho)", method: "POST", template: "/api/v1/awards/cycles/{id}/decision",
			allow: []string{asTeamAdmin}, refusedFor: map[string]int{asOutsider: 404},
			prepare: func(e *matrixEnv) (string, any) {
				return cyclePath(e.fb.selecting().ID) + "/decision", map[string]any{"winner_ids": []string{sdSora}}
			},
		},
		{
			name: "read the candidates", method: "GET", template: "/api/v1/awards/cycles/{id}/candidates", allow: onlyActive,
			refusedFor: map[string]int{asOutsider: 404},
			prepare:    func(e *matrixEnv) (string, any) { return cyclePath(e.fb.voteCycle().ID) + "/candidates", nil },
		},
		{
			name: "vote", method: "PUT", template: "/api/v1/awards/cycles/{id}/vote", allow: onlyActive,
			refusedFor: map[string]int{asOutsider: 404},
			prepare: func(e *matrixEnv) (string, any) {
				return cyclePath(e.fb.voteCycle().ID) + "/vote", map[string]any{"nominee_id": sdSora}
			},
		},
		{
			name: "withdraw a vote", method: "DELETE", template: "/api/v1/awards/cycles/{id}/vote", allow: onlyActive,
			refusedFor: map[string]int{asOutsider: 404},
			prepare:    func(e *matrixEnv) (string, any) { return cyclePath(e.fb.voteCycle().ID) + "/vote", nil },
		},

		// Feedback is between the people in it; admins get nothing more.
		{
			name: "give feedback", method: "POST", path: v1("/feedback" + q), template: "/api/v1/feedback", allow: onlyActive, ok: 201,
			body: map[string]any{"receiver_id": sdSora, "topic": "출시 발표", "strengths": feedbackStrengths, "suggestions": ""},
		},
		{
			name: "ask for feedback", method: "POST", path: v1(feedbackRequestPath(rrTeam)), template: "/api/v1/feedback/requests", allow: onlyActive, ok: 201,
			body: feedbackRequestBody("출시 발표 어땠나요", []string{sdJunho, sdSora}, "2027-01-08", nil),
		},
		{
			name: "read a feedback request (the member asked the leader)", method: "GET", template: "/api/v1/feedback/requests/{id}",
			allow: []string{asMember, asLeader}, refused: 404,
			refusedFor: map[string]int{asOutsider: 403, asGuest: 403, asBot: 403, asDeactivated: 403, asSysadmin: 403},
			prepare:    func(e *matrixEnv) (string, any) { return feedbackRequestItemPath(e.askedLeader()), nil },
		},
		{
			name: "answer a feedback request (the member asked the leader)", method: "POST", template: "/api/v1/feedback/requests/{id}/answer",
			allow: []string{asLeader}, ok: 201, refused: 404,
			refusedFor: map[string]int{asOutsider: 403, asGuest: 403, asBot: 403, asDeactivated: 403, asSysadmin: 403},
			prepare: func(e *matrixEnv) (string, any) {
				return feedbackAnswerPath(e.askedLeader()), map[string]any{"strengths": feedbackStrengths, "suggestions": ""}
			},
		},
		{
			name: "read feedback (the leader gave it to the member)", method: "GET", template: "/api/v1/feedback/{id}",
			allow: []string{asMember, asLeader}, refused: 404,
			refusedFor: map[string]int{asOutsider: 403, asGuest: 403, asBot: 403, asDeactivated: 403, asSysadmin: 403},
			prepare:    func(e *matrixEnv) (string, any) { return feedbackItemPath(e.leaderGave(), ""), nil },
		},
		{
			name: "ask to publish feedback (the receiver asks)", method: "POST", template: "/api/v1/feedback/{id}/publish_request",
			allow: []string{asMember}, refused: 404,
			refusedFor: map[string]int{asOutsider: 403, asGuest: 403, asBot: 403, asDeactivated: 403, asSysadmin: 403},
			prepare:    func(e *matrixEnv) (string, any) { return feedbackItemPath(e.leaderGave(), "/publish_request"), nil },
		},
		{
			name: "decide on publishing feedback (the giver decides)", method: "POST", template: "/api/v1/feedback/{id}/publish",
			allow: []string{asLeader}, refused: 404,
			refusedFor: map[string]int{asOutsider: 403, asGuest: 403, asBot: 403, asDeactivated: 403, asSysadmin: 403},
			prepare: func(e *matrixEnv) (string, any) {
				id := e.leaderGave()
				rec := e.do("POST", feedbackItemPath(id, "/publish_request"), rrMember, nil)
				require.Equal(e.t, 200, rec.Code, rec.Body.String())
				return feedbackItemPath(id, "/publish"), map[string]any{"agree": false}
			},
		},

		// Rewards: the catalog is the reward managers'; a request is its requester's.
		{
			name: "add a reward", method: "POST", path: v1("/rewards" + q), template: "/api/v1/rewards",
			allow: with(onlyAdmins, asRewardMgr), ok: 201, body: map[string]any{"name": "커피", "price": 50},
		},
		{
			name: "change a reward", method: "PATCH", template: "/api/v1/rewards/{id}", allow: with(onlyAdmins, asRewardMgr),
			prepare: func(e *matrixEnv) (string, any) {
				return "/rewards/" + e.reward() + q, map[string]any{"name": "라테"}
			},
		},
		{
			name: "remove a reward's picture", method: "DELETE", template: "/api/v1/rewards/{id}/image", allow: with(onlyAdmins, asRewardMgr),
			prepare: func(e *matrixEnv) (string, any) { return "/rewards/" + e.rewardWithPicture() + "/image" + q, nil },
		},
		{
			name: "see a reward's picture", method: "GET", template: "/api/v1/rewards/{id}/image", allow: activeAndAdmins,
			prepare: func(e *matrixEnv) (string, any) { return "/rewards/" + e.rewardWithPicture() + "/image" + q, nil },
		},
		{
			name: "give a reward a picture", method: "PUT", template: "/api/v1/rewards/{id}/image", allow: with(onlyAdmins, asRewardMgr),
			prepare: func(e *matrixEnv) (string, any) { return "/rewards/" + e.reward() + "/image" + q, nil },
			raw: func(e *matrixEnv) ([]byte, string) {
				var body bytes.Buffer
				mw := multipart.NewWriter(&body)
				part, err := mw.CreateFormFile("image", "picture.png")
				require.NoError(e.t, err)
				_, err = part.Write(pngHeaderSized(64, 64))
				require.NoError(e.t, err)
				require.NoError(e.t, mw.Close())
				return body.Bytes(), mw.FormDataContentType()
			},
		},
		{
			// A reward manager cannot handle their own request; here no one else could (409).
			name: "ask for a reward", method: "POST", template: "/api/v1/redemptions", allow: onlyActive, ok: 201,
			okFor: map[string]int{asRewardMgr: 409},
			prepare: func(e *matrixEnv) (string, any) {
				return "/redemptions" + q, map[string]any{"reward_id": e.reward(), "expected_price": 50, "request_key": "matrix-key-0001"}
			},
		},
		{
			name: "approve a request (the member asked)", method: "POST", template: "/api/v1/redemptions/{id}/{action:approve|reject|fulfill}",
			allow: with(onlyAdmins, asRewardMgr),
			prepare: func(e *matrixEnv) (string, any) {
				return "/redemptions/" + e.memberAsked() + "/approve" + q, map[string]any{}
			},
		},
		{
			name: "reject a request (the member asked)", method: "POST", template: "/api/v1/redemptions/{id}/{action:approve|reject|fulfill}",
			allow: with(onlyAdmins, asRewardMgr),
			prepare: func(e *matrixEnv) (string, any) {
				return "/redemptions/" + e.memberAsked() + "/reject" + q, map[string]any{"reason": "재고가 없어 반려합니다"}
			},
		},
		{
			name: "fulfill a request (the member asked, a manager approved)", method: "POST", template: "/api/v1/redemptions/{id}/{action:approve|reject|fulfill}",
			allow: with(onlyAdmins, asRewardMgr),
			prepare: func(e *matrixEnv) (string, any) {
				id := e.memberAsked()
				rec := e.do("POST", "/redemptions/"+id+"/approve"+q, rrAdmin, map[string]any{})
				require.Equal(e.t, 200, rec.Code, rec.Body.String())
				return "/redemptions/" + id + "/fulfill" + q, map[string]any{}
			},
		},
		{
			name: "cancel a request (the member asked)", method: "POST", template: "/api/v1/redemptions/{id}/cancel", allow: []string{asMember},
			prepare: func(e *matrixEnv) (string, any) { return "/redemptions/" + e.memberAsked() + "/cancel" + q, nil },
		},

		// Points of other people, adjustments, reviews and people who left: admins only.
		{
			name: "adjust points", method: "POST", path: v1(adjustPath(rrTeam)), template: "/api/v1/points/adjustments", allow: onlyAdmins,
			body: adjustBody(sdJunho, 5, "행사 진행을 도와 주어 더합니다", "matrix-adjust-key-000000001"),
		},
		get(reviewedRecognitionsPath(rrTeam, min(rrMember, sdJunho), max(rrMember, sdJunho), "1", ""), "/points/reviews/recognitions", onlyAdmins),
		{
			name: "mark a pair reviewed", method: "POST", path: v1("/points/reviews" + q), template: "/api/v1/points/reviews", allow: onlyAdmins, ok: 204,
			body: reviewBody(min(sdJunho, sdSora), max(sdJunho, sdSora), 1, "확인함"),
		},
		{
			name: "read a person who left", method: "GET", template: "/api/v1/points/departed/{user_id}", allow: onlyAdmins,
			prepare: func(e *matrixEnv) (string, any) {
				e.fb.flow.store.departed.left = map[string]bool{rrLeftMember: true}
				return departedPersonPath(rrTeam, rrLeftMember, ""), nil
			},
		},
		{
			name: "settle a person who left", method: "POST", template: "/api/v1/points/departed/{user_id}", allow: onlyAdmins, ok: 204,
			prepare: func(e *matrixEnv) (string, any) {
				e.fb.flow.store.departed.left = map[string]bool{rrLeftMember: true}
				return departedPersonPath(rrTeam, rrLeftMember, ""), settleBody("paid", 5, "")
			},
		},

		// The send dialog and its lookups, for people who take part; editing is the sender's.
		{
			name: "send from the dialog", method: "POST", path: DialogPath + dialogPathRecognitionSend, template: DialogPath + dialogPathRecognitionSend,
			allow: onlyActive, noUser: 403,
			body: model.SubmitDialogRequest{
				CallbackId: recognitionDialogCallbackID, State: submitState(rrTeam, chPublic),
				Submission: map[string]any{sendFieldRecipients: []string{"sora"}, sendFieldMessage: "조용히 전하는 감사 인사입니다", dialogFieldVisibility: sqlstore.RecognitionPrivate},
			},
		},
		{
			name: "edit from the dialog (the member's thank-you)", method: "POST", template: DialogPath + dialogPathRecognitionEdit,
			allow: []string{asMember}, noUser: 403,
			prepare: func(e *matrixEnv) (string, any) {
				return DialogPath + dialogPathRecognitionEdit, model.SubmitDialogRequest{
					CallbackId: recognitionEditCallbackID, State: editState(e.privateThanks().ID),
					Submission: map[string]any{sendFieldMessage: "고쳐 쓴 감사 인사입니다 고마워요"},
				}
			},
		},
		{
			name: "look up recipients", method: "POST", template: DialogPath + dialogPathRecognitionRecipients, allow: onlyActive,
			prepare: func(e *matrixEnv) (string, any) {
				e.api.On("GetUsersInTeam", rrTeam, mock.Anything, mock.Anything).
					Return([]*model.User{{Id: sdSora, Username: "sora", FirstName: "Sora"}, {Id: sdJunho, Username: "junho", FirstName: "Junho"}}, nil).Maybe()
				return DialogPath + dialogPathRecognitionRecipients, model.SubmitDialogRequest{State: lookupState(rrTeam), Submission: map[string]any{}}
			},
		},
		{
			name: "look up badges", method: "POST", template: DialogPath + dialogPathRecognitionBadges, allow: onlyActive,
			prepare: func(e *matrixEnv) (string, any) {
				e.fb.giveBadges(&badgesmodel.Badge{ID: "b1", Name: "도움왕", Type: "open"})
				return DialogPath + dialogPathRecognitionBadges, model.SubmitDialogRequest{State: lookupState(rrTeam), Submission: map[string]any{}}
			},
		},
	}
}

// askedLeader has the member ask the leader and junho for feedback and gives the request's id.
func (e *matrixEnv) askedLeader() string {
	rec := e.do("POST", feedbackRequestPath(rrTeam), rrMember, feedbackRequestBody("출시 발표 어땠나요", []string{pmLeader, sdJunho}, "2027-01-08", nil))
	require.Equal(e.t, 201, rec.Code, rec.Body.String())
	return decodeJSON(e.t, rec)["id"].(string)
}

// leaderGave has the leader answer the member's request and gives the feedback's id.
func (e *matrixEnv) leaderGave() string {
	rec := e.do("POST", feedbackAnswerPath(e.askedLeader()), pmLeader, map[string]any{"strengths": feedbackStrengths, "suggestions": feedbackSuggestions})
	require.Equal(e.t, 201, rec.Code, rec.Body.String())
	return decodeJSON(e.t, rec)["id"].(string)
}

// reward is a 50-point item, with points on and everyone able to spend 120.
func (e *matrixEnv) reward() string {
	e.setRewardPoints(true, nil)
	e.mem.redemptions.redeemable = map[string]int{}
	for _, user := range matrixUsers {
		e.mem.redemptions.redeemable[user] = 120
	}
	rec := e.do("POST", rewardsPath(rrTeam, ""), pmReward, map[string]any{"name": "Coffee", "price": 50})
	require.Equal(e.t, 201, rec.Code, rec.Body.String())
	return decodeJSON(e.t, rec)["id"].(string)
}

func (e *matrixEnv) rewardWithPicture() string {
	id := e.reward()
	rec := e.putImage(id, rrTeam, pmReward, pngHeaderSized(64, 64))
	require.Equal(e.t, 200, rec.Code, rec.Body.String())
	return id
}

// memberAsked has the member ask for the reward and gives the request's id.
func (e *matrixEnv) memberAsked() string {
	rec := e.redeem(rrMember, e.reward(), 50, "matrix-key-0002")
	require.Equal(e.t, 201, rec.Code, rec.Body.String())
	return decodeJSON(e.t, rec)["redemption"].(map[string]any)["id"].(string)
}

// publicCard is a recognition the member sent to junho and sora a minute ago, with its card in
// the recognition channel. The member, the leader, the team admin and the guest are in the channel.
func (e *matrixEnv) publicCard() *sqlstore.Recognition {
	for _, u := range []string{rrMember, pmLeader, rrAdmin, sdGuest} {
		e.fb.readAccess(chPublic, u, true)
	}
	return e.fb.freshRecognition()
}

// badgeShelf lets the fake badge store take in types and badges.
func (e *matrixEnv) badgeShelf() {
	shelf := &badgeShelf{}
	e.store.getRawTypes = func() (badgesmodel.BadgeTypeList, error) { return shelf.types, nil }
	e.store.getRawBadges = func() ([]*badgesmodel.Badge, error) { return shelf.badges, nil }
	e.store.addType = func(bt *badgesmodel.BadgeTypeDefinition) (*badgesmodel.BadgeTypeDefinition, error) {
		bt.ID = "startertype"
		shelf.types = append(shelf.types, bt)
		return bt, nil
	}
	e.store.addBadge = func(b *badgesmodel.Badge) (*badgesmodel.Badge, error) {
		shelf.badges = append(shelf.badges, b)
		return b, nil
	}
}

// privateMarker is the text of the thank-you messages of these tests, to follow around.
const privateMarker = "ZQX-조용히-전하는-감사-ZQX"

// privateThanks is a thank-you the member sent to the leader and junho a minute ago.
func (e *matrixEnv) privateThanks() *sqlstore.Recognition {
	r := e.thanksBetween(rrMember, pmLeader, sdJunho)
	return r
}

// thanksBetween is a thank-you from the sender to the recipients, sent a minute ago.
func (e *matrixEnv) thanksBetween(sender string, recipients ...string) *sqlstore.Recognition {
	r := privateRecognition()
	r.ID = model.NewId()
	r.SenderID, r.RecipientIDs = sender, recipients
	r.Message = privateMarker
	r.CreatedAt = model.GetMillis() - 60_000
	return e.fb.storeRecognition(r)
}

// TestPermissionMatrix asks every route as every caller.
func TestPermissionMatrix(t *testing.T) {
	routes := matrixRoutes()
	var report strings.Builder
	failures := 0
	for _, r := range routes {
		line := []string{}
		for _, caller := range matrixCallers {
			// A fresh team for every call, so one caller's change does not answer the next.
			env := newMatrixEnv(t, r.celebrations)
			if r.prepare != nil {
				path, body := r.prepare(env)
				if !strings.HasPrefix(path, "/dialog") {
					path = v1(path)
				}
				r.path, r.body = path, body
				env.fallBack()
			}
			code, body := env.call(r, caller)
			mark := ""
			switch want := r.want(caller); {
			case code == http.StatusOK && strings.TrimSpace(body) == "" && want != http.StatusOK:
				mark = "!"
			case code != want:
				mark = fmt.Sprintf("(want %d)", want)
			}
			if code == http.StatusOK && strings.TrimSpace(body) == "" {
				mark += "[empty body: a panic?]"
			}
			if mark != "" {
				failures++
				t.Errorf("%s %s %s as %s: got %d %s", r.method, r.template, r.name, caller, code, mark)
			}
			line = append(line, fmt.Sprintf("%d%s", code, mark))
		}
		name := r.name
		if name == "" {
			name = strings.TrimPrefix(r.path, "/api/v1")
		}
		fmt.Fprintf(&report, "%-7s %-62s %s\n", r.method, name, strings.Join(line, " "))
	}
	if path := os.Getenv("RR_MATRIX_REPORT"); path != "" {
		header := fmt.Sprintf("%-7s %-62s %s\n", "", "", strings.Join(matrixCallers, " "))
		require.NoError(t, os.WriteFile(path, []byte(header+report.String()), 0o600)) //nolint:gosec // the person running the test names the file
	}
	require.Zero(t, failures)
}

// TestPermissionMatrixCoversEveryRoute fails when a route is registered and the matrix does not
// ask it. The upstream badge routes are listed apart: they are not ours to change.
func TestPermissionMatrixCoversEveryRoute(t *testing.T) {
	env := newMatrixEnv(t, false)
	covered := map[string]bool{}
	for _, r := range matrixRoutes() {
		covered[r.method+" "+r.template] = true
	}
	require.Empty(t, unlistedRoutes(t, env.p.router, covered), "routes the permission matrix does not ask")
}

// routeGroups are the sub-routers and the catch-all of server/api.go: paths that hold routes
// and answer nothing themselves.
var routeGroups = map[string]bool{"/api/v1": true, badgesmodel.PluginAPIPath: true, AutocompletePath: true, DialogPath: true, "/": true}

// unlistedRoutes walks the router and gives every route that is neither covered nor upstream's.
// A route registered without methods answers every method, so it is listed as "ANY".
func unlistedRoutes(t *testing.T, router *mux.Router, covered map[string]bool) []string {
	t.Helper()
	missing := []string{}
	require.NoError(t, router.Walk(func(route *mux.Route, _ *mux.Router, _ []*mux.Route) error {
		template, err := route.GetPathTemplate()
		if err != nil {
			missing = append(missing, "a route without a path")
			return nil
		}
		methods, err := route.GetMethods()
		if err != nil || len(methods) == 0 {
			if !routeGroups[template] {
				missing = append(missing, "ANY "+template)
			}
			return nil
		}
		for _, method := range methods {
			key := method + " " + template
			if !covered[key] && !upstreamRoutes[key] {
				missing = append(missing, key)
			}
		}
		return nil
	}))
	sort.Strings(missing)
	return missing
}

// The guard itself: a route with a method, one without, and one by prefix are all found.
func TestUnlistedRoutesAreFound(t *testing.T) {
	router := mux.NewRouter()
	api := router.PathPrefix("/api/v1").Subrouter()
	handler := func(http.ResponseWriter, *http.Request) {}
	api.HandleFunc("/listed", handler).Methods(http.MethodGet)
	api.HandleFunc("/with-method", handler).Methods(http.MethodPost)
	api.HandleFunc("/no-methods", handler)
	router.PathPrefix("/prefix").HandlerFunc(handler)
	router.PathPrefix("/").HandlerFunc(handler)

	require.Equal(t, []string{"ANY /api/v1/no-methods", "ANY /prefix", "POST /api/v1/with-method"},
		unlistedRoutes(t, router, map[string]bool{"GET /api/v1/listed": true}))
}

// upstreamRoutes are the original badge plugin's routes (server/api.go). Their checks are the
// upstream's; what they let through is written down in the privacy note.
var upstreamRoutes = map[string]bool{
	"GET /api/v1/getUserBadges/{userID}":        true,
	"GET /api/v1/getBadgeDetails/{badgeID}":     true,
	"GET /api/v1/getAllBadges":                  true,
	"POST /api/v1/ungrantBadge":                 true,
	"POST /papi/v1/ensure":                      true,
	"POST /papi/v1/grant":                       true,
	"GET /papi/v1/badge-count":                  true,
	"GET /autocomplete/getBadgeSuggestions":     true,
	"GET /autocomplete/getEditBadgeSuggestions": true,
	"GET /autocomplete/getBadgeTypeSuggestions": true,
	"GET /autocomplete/getEditTypeSuggestions":  true,
	"POST /dialog/createBadge":                  true,
	"POST /dialog/createType":                   true,
	"POST /dialog/grant":                        true,
	"POST /dialog/selectBadge":                  true,
	"POST /dialog/selectType":                   true,
	"POST /dialog/editBadge":                    true,
	"POST /dialog/editType":                     true,
	"POST /dialog/createSubscription":           true,
	"POST /dialog/deleteSubscription":           true,
	"POST /dialog/ungrant":                      true,
}

// A deactivated account is refused even when it still holds the team admin role.
func TestDeactivatedAdminIsRefused(t *testing.T) {
	env := newMatrixEnv(t, false)
	env.api.ExpectedCalls = removeCallsWith(env.api.ExpectedCalls, "HasPermissionToTeam", sdInactive, rrTeam, model.PermissionManageTeam)
	env.api.On("HasPermissionToTeam", sdInactive, rrTeam, model.PermissionManageTeam).Return(true).Maybe()
	env.fallBack()

	for _, path := range []string{"/audit" + matrixTeam, "/settings" + matrixTeam, "/points/people/" + sdJunho + matrixTeam, "/rewards" + matrixTeam} {
		rec := env.do(http.MethodGet, path, sdInactive, nil)
		require.Equal(t, http.StatusForbidden, rec.Code, "%s: %s", path, rec.Body.String())
	}
	rec := env.do(http.MethodPut, "/settings"+matrixTeam, sdInactive, map[string]any{"timezone": "UTC"})
	require.Equal(t, http.StatusForbidden, rec.Code, rec.Body.String())
}

// A cycle that ended without an award is shown to admins and the committee only, by its id as
// in the list.
func TestAwardCycleWithoutAnAwardIsForAdminsAndTheCommittee(t *testing.T) {
	env := newMatrixEnv(t, false)
	c := env.fb.selecting() // the committee is junho and the team admin
	require.Equal(t, http.StatusOK, env.fb.awardEnv.decide(c.ID, rrAdmin).Code)
	env.fallBack()

	for caller, want := range map[string]int{
		rrAdmin: http.StatusOK, sdJunho: http.StatusOK, rrSysadmin: http.StatusOK,
		rrMember: http.StatusNotFound, pmLeader: http.StatusNotFound, sdSora: http.StatusNotFound,
	} {
		rec := env.do(http.MethodGet, cyclePath(c.ID), caller, nil)
		require.Equal(t, want, rec.Code, "%s: %s", caller, rec.Body.String())
	}
}
