package main

import (
	"net/http"
	"strings"
	"testing"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// Tests for the request DMs (specs/018-reward-redemption/contracts/messages.md, research R11).

func TestRequestRedemptionSendsDMs(t *testing.T) {
	env, coffee := rewardWithPoints(t)
	env.mem.rewardManagers = map[string][]string{rrTeam: {rrHR2, rrHR1, rrMember}}
	hr1, appErr := env.p.API.GetUser(rrHR1)
	require.Nil(t, appErr)
	hr1.Locale = "en"

	require.Equal(t, http.StatusCreated, env.redeem(rrMember, coffee, 50, "k1").Code)

	// FR-021: the requester, in their language, with the price and what is left.
	require.Equal(t, []string{"**Coffee**(50P) 교환을 신청했어요. 남은 포인트는 120P예요. 담당자가 확인하면 알려 드릴게요."},
		env.dmsTo(rrMember))
	// FR-022: each named manager but the requester, with a link to the requests tab.
	link := "/dev/" + manifest.Id + "/admin?tab=redemptions"
	require.Equal(t, []string{"member 님이 **Coffee**(50P) 교환을 신청했어요. [교환 신청 보기](" + link + ")"}, env.dmsTo(rrHR2))
	require.Equal(t, []string{"member asked to redeem **Coffee** (50P). [View requests](" + link + ")"}, env.dmsTo(rrHR1))

	// The same key again sends nothing.
	require.Equal(t, http.StatusOK, env.redeem(rrMember, coffee, 50, "k1").Code)
	require.Len(t, *env.dms, 3)
}

func TestRequestRedemptionDMsGoToTeamAdmins(t *testing.T) {
	env, coffee := rewardWithPoints(t)
	env.mem.rewardManagers = map[string][]string{}
	env.teamMembers([]*model.TeamMember{{TeamId: rrTeam, UserId: rrAdmin, SchemeAdmin: true}})

	require.Equal(t, http.StatusCreated, env.redeem(rrMember, coffee, 50, "k1").Code)
	require.Len(t, env.dmsTo(rrAdmin), 1, "no named manager, so the team admins hear of it")
	require.Empty(t, env.dmsTo(rrSysadmin))
}

func TestRequestRedemptionDMFailureKeepsTheRequest(t *testing.T) {
	env, coffee := rewardWithPoints(t)
	env.api.ExpectedCalls = removeCalls(env.api.ExpectedCalls, "GetDirectChannel")
	env.api.On("GetDirectChannel", "bot", mock.Anything).
		Return(nil, model.NewAppError("GetDirectChannel", "x", nil, "", http.StatusInternalServerError))

	rec := env.redeem(rrMember, coffee, 50, "k1")
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	id := decodeJSON(t, rec)["redemption"].(map[string]any)["id"].(string)

	warnings := strings.Join(env.loggedWarnings(), "\n")
	require.Contains(t, warnings, id)
	require.Contains(t, warnings, "requested")
	require.Contains(t, warnings, "new_request")
	// FR-023: no item, price or points in the log.
	for _, secret := range []string{"Coffee", "50P", "120"} {
		require.NotContains(t, warnings, secret)
	}
}
