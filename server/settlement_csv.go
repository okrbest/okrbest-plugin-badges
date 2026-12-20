package main

import (
	"bytes"
	"encoding/csv"
	"strconv"
	"strings"

	"github.com/larkox/mattermost-plugin-badges/server/i18n"
)

// payoutCSVRow is a delivery in the settlement file (specs/020-krw-settlement/contracts/api.md).
// The won figures are nil when they are unknown or there were none.
type payoutCSVRow struct {
	Date       string
	Name       string
	Username   string
	Email      string
	Department string
	Reward     string
	Points     int
	KRWValue   *int64
	KRWAmount  *int64
	Handler    string
}

// settlementCSV writes the file: a byte order mark, so that Excel reads it as UTF-8, then a
// header and one line per delivery (research R10). Numbers carry no unit or separator.
func settlementCSV(tr i18n.Func, rows []payoutCSVRow) ([]byte, error) {
	var out bytes.Buffer
	out.WriteString("\ufeff")
	w := csv.NewWriter(&out)
	w.UseCRLF = true
	records := make([][]string, 0, len(rows)+1)
	records = append(records, []string{
		tr("badges.server.rr.settlement_csv_date"),
		tr("badges.server.rr.settlement_csv_name"),
		tr("badges.server.rr.settlement_csv_username"),
		tr("badges.server.rr.settlement_csv_email"),
		tr("badges.server.rr.settlement_csv_department"),
		tr("badges.server.rr.settlement_csv_reward"),
		tr("badges.server.rr.settlement_csv_points"),
		tr("badges.server.rr.settlement_csv_krw_value"),
		tr("badges.server.rr.settlement_csv_krw_amount"),
		tr("badges.server.rr.settlement_csv_handler"),
	})
	for _, r := range rows {
		records = append(records, []string{
			r.Date, csvText(r.Name), csvText(r.Username), csvText(r.Email), csvText(r.Department), csvText(r.Reward),
			strconv.Itoa(r.Points), csvNumber(r.KRWValue), csvNumber(r.KRWAmount), csvText(r.Handler),
		})
	}
	if err := w.WriteAll(records); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// csvText keeps a spreadsheet from running text people wrote as a formula.
func csvText(s string) string {
	if s != "" && strings.ContainsRune("=+-@\t\r\n", rune(s[0])) {
		return "'" + s
	}
	return s
}

func csvNumber(n *int64) string {
	if n == nil {
		return ""
	}
	return strconv.FormatInt(*n, 10)
}
