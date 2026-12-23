package main

import (
	"encoding/csv"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// GET /analytics/export.csv (specs/027-leader-analytics/contracts/api.md).

func (e *analyticsEnv) export(userID, query string) *httptest.ResponseRecorder {
	return e.do(http.MethodGet, "/analytics/export.csv?team_id="+rrTeam+query, userID, nil)
}

// orgCounts are numbers with every section filled in.
func (e *analyticsEnv) orgCounts() {
	e.addUnit("admin", "총무팀", "", "ujjj")
	e.mem.analytics.counts[e.day(11, 24)] = &sqlstore.AnalyticsCounts{
		Recognitions: 20, ParticipantIDs: []string{"uaaa", "ubbb", "uccc", "ueee"}, RecipientIDs: []string{"ubbb", "ueee"},
		Relations: sqlstore.AnalyticsRelations{Up: 2, Down: 2, Peer: 6, Unknown: 5},
		SameUnit:  6, CrossUnit: 2, UnknownUnit: 7,
		Flows:   []sqlstore.AnalyticsFlow{{SenderUnitID: "dev", RecipientUnitID: "design", Count: 12}, {SenderUnitID: "dev", RecipientUnitID: "dev", Count: 8}},
		Values:  []sqlstore.AnalyticsValue{{ID: "v1", Name: "협업", Count: 7}, {ID: "v2", Name: "=SUM(A1)", Count: 2}},
		NoValue: 3,
		Weeks:   []int{1, 2, 3, 4, 10},
	}
	e.mem.analytics.counts[e.day(10, 25)] = &sqlstore.AnalyticsCounts{
		Recognitions: 5, ParticipantIDs: []string{"uaaa"}, RecipientIDs: []string{}, Relations: sqlstore.AnalyticsRelations{Peer: 1, Down: 3}, SameUnit: 4,
	}
}

func TestAnalyticsExportWritesTheNumbersOnScreen(t *testing.T) {
	env := newAnalyticsEnv(t, analyticsSix...)
	env.withOrg()
	env.orgCounts()

	rec := env.export(rrAdmin, "")
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Equal(t, "text/csv; charset=utf-8", rec.Header().Get("Content-Type"))
	require.Equal(t, `attachment; filename="recognition-analytics-2026-11-24_2026-12-23.csv"`, rec.Header().Get("Content-Disposition"))
	require.Equal(t, "no-store", rec.Header().Get("Cache-Control"))
	body := rec.Body.String()
	require.True(t, strings.HasPrefix(body, "\ufeff"), "a byte order mark, for Excel")
	require.Equal(t, strings.Join([]string{
		"구분,항목,값,직전 기간",
		"기간,시작일,2026-11-24,2026-10-25",
		"기간,끝일,2026-12-23,2026-11-23",
		"범위,부서,전체,",
		"범위,구성원 수,10,",
		"요약,칭찬 수,20,5",
		"요약,참여자 수,4,1",
		"요약,참여율(%),40.0,10.0",
		"요약,받은 사람 수,2,0",
		"요약,인정 도달률(%),20.0,0.0",
		"요약,수평 칭찬 비율(%),80.0,25.0",
		"요약,관계 모름 비율(%),33.3,0.0",
		"요약,부서 간 비율(%),25.0,0.0",
		"관계,동료,6,1",
		"관계,상향,2,0",
		"관계,하향,2,3",
		"관계,모름,5,0",
		"부서,같은 부서,6,4",
		"부서,다른 부서,2,0",
		"부서,모름,7,0",
		"가치,협업,7,",
		"가치,'=SUM(A1),2,",
		"가치,가치 없음,3,",
		"부서 간 흐름,개발팀 → 소규모 부서,12,",
		"부서 간 흐름,개발팀 → 개발팀,8,",
		"미참여 부서,영업팀,3,",
		"주별 칭찬 수,2026-11-24,1,",
		"주별 칭찬 수,2026-11-30,2,",
		"주별 칭찬 수,2026-12-07,3,",
		"주별 칭찬 수,2026-12-14,4,",
		"주별 칭찬 수,2026-12-21,10,",
		"",
	}, "\r\n"), strings.TrimPrefix(body, "\ufeff"))
	for _, id := range analyticsSix {
		require.NotContains(t, body, id, "no person in the file")
	}
}

func TestAnalyticsExportMatchesTheSummary(t *testing.T) {
	env := newAnalyticsEnv(t, analyticsSix...)
	env.withOrg()
	env.orgCounts()

	for _, query := range []string{"", "&org_unit_id=hq"} {
		summary, _ := env.ok(t, query)
		rec := env.export(rrAdmin, query)
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		rows, err := csv.NewReader(strings.NewReader(strings.TrimPrefix(rec.Body.String(), "\ufeff"))).ReadAll()
		require.NoError(t, err)
		value := map[string]string{}
		for _, row := range rows[1:] {
			value[row[0]+"/"+row[1]] = row[2]
		}
		current := summary["current"].(map[string]any)
		number := func(v any) string { return strconv.Itoa(int(v.(float64))) }
		require.Equal(t, number(summary["members"]), value["범위/구성원 수"], query)
		require.Equal(t, number(current["recognitions"]), value["요약/칭찬 수"], query)
		require.Equal(t, number(current["participants"]), value["요약/참여자 수"], query)
		require.Equal(t, number(current["recipients"]), value["요약/받은 사람 수"], query)
		require.Equal(t, number(current["relations"].(map[string]any)["peer"]), value["관계/동료"], query)
		require.Equal(t, number(current["units"].(map[string]any)["cross"]), value["부서/다른 부서"], query)
		require.Equal(t, number(summary["no_value"]), value["가치/가치 없음"], query)
		if query != "" {
			require.Equal(t, "본부", value["범위/부서"])
		}
	}
}

func TestAnalyticsExportSpeaksTheReadersLanguage(t *testing.T) {
	env := newAnalyticsEnv(t, analyticsSix...)
	env.withOrg()
	env.orgCounts()
	summary, refused, err := env.p.analyticsSummary(rrAdmin, map[string][]string{"team_id": {rrTeam}})
	require.NoError(t, err)
	require.Nil(t, refused)

	data, err := analyticsCSV(env.p.i18n.For("en"), summary)
	require.NoError(t, err)
	text := strings.TrimPrefix(string(data), "\ufeff")
	for _, line := range []string{
		"Section,Item,Value,Previous period",
		"Period,From,2026-11-24,2026-10-25",
		"Scope,Department,Everyone,",
		"Scope,Members,10,",
		"Summary,Participation (%),40.0,10.0",
		"Summary,Peer and upward share (%),80.0,25.0",
		"Relations,Upward,2,0",
		"Departments,Different department,2,0",
		"Values,No value,3,",
		"Between departments,개발팀 → Small departments,12,",
		"Departments with no activity,영업팀,3,",
		"Recognitions by week,2026-12-21,10,",
	} {
		require.Contains(t, text, line+"\r\n")
	}
}

func TestAnalyticsExportWithoutOrgDataLeavesTheOrgLinesOut(t *testing.T) {
	env := newAnalyticsEnv(t, analyticsSix...)
	env.mem.analytics.counts[env.day(11, 24)] = &sqlstore.AnalyticsCounts{Recognitions: 4, ParticipantIDs: []string{}, RecipientIDs: []string{}, NoValue: 4, Weeks: []int{0, 0, 0, 0, 4}}

	rec := env.export(rrAdmin, "")
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	body := rec.Body.String()
	require.Contains(t, body, "요약,참여율(%),0.0,0.0\r\n")
	for _, absent := range []string{"수평 칭찬 비율", "관계,", "부서,같은 부서", "부서 간 흐름", "미참여 부서"} {
		require.NotContains(t, body, absent)
	}
}

func TestAnalyticsExportLeavesARateEmptyWhenThereIsNothingToDivideBy(t *testing.T) {
	env := newAnalyticsEnv(t, analyticsSix...)
	env.withOrg()
	env.mem.analytics.counts[env.day(11, 24)] = &sqlstore.AnalyticsCounts{Recognitions: 2, ParticipantIDs: []string{}, RecipientIDs: []string{}, Relations: sqlstore.AnalyticsRelations{Unknown: 2}, UnknownUnit: 2}

	body := env.export(rrAdmin, "").Body.String()
	require.Contains(t, body, "요약,수평 칭찬 비율(%),,\r\n")
	require.Contains(t, body, "요약,관계 모름 비율(%),100.0,\r\n")
	require.Contains(t, body, "요약,부서 간 비율(%),,\r\n")
}

func TestAnalyticsExportIsRefusedLikeTheSummary(t *testing.T) {
	env := newAnalyticsEnv(t, analyticsSix...)
	env.withOrg()

	requireRecognitionError(t, env.export(rrMember, ""), http.StatusForbidden, "rr.forbidden", "")
	requireRecognitionError(t, env.export(rrAdmin, "&days=5"), http.StatusBadRequest, "rr.analytics.range_invalid", "")
	requireRecognitionError(t, env.export(rrAdmin, "&org_unit_id=nope"), http.StatusBadRequest, "rr.analytics.unit_invalid", "")
	requireRecognitionError(t, env.export(rrAdmin, "&org_unit_id=design"), http.StatusConflict, "rr.analytics.too_few", "")
	require.Empty(t, env.mem.analytics.queries)

	env.makeLeader("dev")
	requireRecognitionError(t, env.export(rrMember, "&org_unit_id=sales"), http.StatusForbidden, "rr.forbidden", "")
	rec := env.export(rrMember, "")
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Contains(t, rec.Body.String(), "범위,부서,개발팀,\r\n", "a leader's file is of their own scope")
	require.Contains(t, rec.Body.String(), "범위,구성원 수,5,\r\n")
}
