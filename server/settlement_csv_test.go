package main

import (
	"encoding/csv"
	"strings"
	"testing"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/stretchr/testify/require"
)

func csvRow() payoutCSVRow {
	return payoutCSVRow{
		Date: "2026-11-28", Name: "김민수", Username: "minsu", Email: "minsu@example.com", Department: "개발팀",
		Reward: "커피 쿠폰", Points: 1040, KRWValue: model.NewPointer(int64(100)), KRWAmount: model.NewPointer(int64(104000)), Handler: "이영희",
	}
}

// readCSV checks the byte order mark and reads the records after it.
func readCSV(t *testing.T, data []byte) [][]string {
	t.Helper()
	body, ok := strings.CutPrefix(string(data), "\ufeff")
	require.True(t, ok, "starts with a byte order mark")
	records, err := csv.NewReader(strings.NewReader(body)).ReadAll()
	require.NoError(t, err)
	return records
}

func TestSettlementCSV(t *testing.T) {
	env := newRecognitionEnv(t)
	unknown := csvRow()
	unknown.Name, unknown.Email, unknown.Department, unknown.KRWValue, unknown.KRWAmount = "", "", "", nil, nil

	data, err := settlementCSV(env.p.i18n.For("ko"), []payoutCSVRow{csvRow(), unknown})

	require.NoError(t, err)
	require.Equal(t, "\ufeff지급일,이름,아이디,이메일,부서,항목,포인트,1P 원화 가치,원화 금액,처리한 사람\r\n"+
		"2026-11-28,김민수,minsu,minsu@example.com,개발팀,커피 쿠폰,1040,100,104000,이영희\r\n"+
		"2026-11-28,,minsu,,,커피 쿠폰,1040,,,이영희\r\n", string(data))

	data, err = settlementCSV(env.p.i18n.For("en"), nil)
	require.NoError(t, err)
	require.Equal(t, [][]string{{"Delivery date", "Name", "Username", "Email", "Department", "Reward", "Points", "KRW per point", "KRW amount", "Delivered by"}},
		readCSV(t, data))
}

func TestSettlementCSVKeepsSpreadsheetsFromRunningText(t *testing.T) {
	env := newRecognitionEnv(t)
	tr := env.p.i18n.For("ko")
	for _, start := range []string{"=", "+", "-", "@", "\t", "\r", "\n"} {
		row := csvRow()
		text := start + "1+1"
		row.Name, row.Username, row.Email, row.Department, row.Reward, row.Handler = text, text, text, text, text, text

		data, err := settlementCSV(tr, []payoutCSVRow{row})

		require.NoError(t, err)
		record := readCSV(t, data)[1]
		for _, column := range []int{1, 2, 3, 4, 5, 9} {
			require.True(t, strings.HasPrefix(record[column], "'"), "column %d of %q", column, start)
			require.True(t, strings.HasSuffix(record[column], "1+1"))
		}
		require.Equal(t, "2026-11-28", record[0])
		require.Equal(t, []string{"1040", "100", "104000"}, record[6:9], "numbers stay numbers")
	}
}

func TestSettlementCSVReadsBackTheSame(t *testing.T) {
	env := newRecognitionEnv(t)
	row := csvRow()
	row.Name, row.Reward, row.Department = `김 "민수", 주니어`, "커피\n쿠폰, 1+1", "a=b"

	data, err := settlementCSV(env.p.i18n.For("ko"), []payoutCSVRow{row})

	require.NoError(t, err)
	record := readCSV(t, data)[1]
	require.Equal(t, row.Name, record[1])
	require.Equal(t, row.Department, record[4])
	require.Equal(t, row.Reward, record[5])
}
