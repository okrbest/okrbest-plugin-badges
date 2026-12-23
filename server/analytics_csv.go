package main

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"net/http"
	"strconv"

	"github.com/larkox/mattermost-plugin-badges/server/i18n"
)

// The analytics file (specs/027-leader-analytics/contracts/api.md): one number a line, with the
// number of the range before it where there is one. It is written from the same summary as the
// screen, so the two cannot differ, and like the summary it names no person.

const rrErrAnalyticsTooFew = "rr.analytics.too_few"

// percentOf writes a share as a percent with one decimal, or nothing when there is nothing to
// divide by.
func percentOf(part, whole int) string {
	if whole <= 0 {
		return ""
	}
	return strconv.FormatFloat(float64(part)*100/float64(whole), 'f', 1, 64)
}

// analyticsCSV writes the summary as a file: a byte order mark, so that Excel reads it as UTF-8,
// a header, and the lines (research R5).
func analyticsCSV(tr i18n.Func, b *analyticsSummaryBody) ([]byte, error) {
	records := [][]string{{
		tr("badges.server.rr.analytics_csv_col_section"),
		tr("badges.server.rr.analytics_csv_col_item"),
		tr("badges.server.rr.analytics_csv_col_value"),
		tr("badges.server.rr.analytics_csv_col_previous"),
	}}
	add := func(section, item, value, previous string) {
		records = append(records, []string{section, item, value, previous})
	}
	count := strconv.Itoa

	period := tr("badges.server.rr.analytics_csv_period")
	add(period, tr("badges.server.rr.analytics_csv_from"), b.Range.From, b.Range.PreviousFrom)
	add(period, tr("badges.server.rr.analytics_csv_to"), b.Range.To, b.Range.PreviousTo)

	scope := tr("badges.server.rr.analytics_csv_scope")
	unit := tr("badges.server.rr.analytics_csv_everyone")
	if b.Unit != nil {
		unit = csvText(b.Unit.Name)
	}
	add(scope, tr("badges.server.rr.analytics_csv_unit"), unit, "")
	add(scope, tr("badges.server.rr.analytics_csv_members"), count(b.Members), "")
	if b.Current == nil || b.Previous == nil {
		return writeAnalyticsCSV(records)
	}
	now, before := b.Current, b.Previous

	summary := tr("badges.server.rr.analytics_csv_summary")
	add(summary, tr("badges.server.rr.analytics_csv_recognitions"), count(now.Recognitions), count(before.Recognitions))
	add(summary, tr("badges.server.rr.analytics_csv_participants"), count(now.Participants), count(before.Participants))
	add(summary, tr("badges.server.rr.analytics_csv_participation"), percentOf(now.Participants, b.Members), percentOf(before.Participants, b.Members))
	add(summary, tr("badges.server.rr.analytics_csv_recipients"), count(now.Recipients), count(before.Recipients))
	add(summary, tr("badges.server.rr.analytics_csv_reach"), percentOf(now.Recipients, b.Members), percentOf(before.Recipients, b.Members))
	if r, pr := now.Relations, before.Relations; r != nil && pr != nil {
		known, knownBefore := r.Peer+r.Up+r.Down, pr.Peer+pr.Up+pr.Down
		add(summary, tr("badges.server.rr.analytics_csv_horizontal"), percentOf(r.Peer+r.Up, known), percentOf(pr.Peer+pr.Up, knownBefore))
		add(summary, tr("badges.server.rr.analytics_csv_unknown_relation"), percentOf(r.Unknown, known+r.Unknown), percentOf(pr.Unknown, knownBefore+pr.Unknown))
	}
	if u, pu := now.Units, before.Units; u != nil && pu != nil {
		add(summary, tr("badges.server.rr.analytics_csv_cross"), percentOf(u.Cross, u.Same+u.Cross), percentOf(pu.Cross, pu.Same+pu.Cross))
	}
	if r, pr := now.Relations, before.Relations; r != nil && pr != nil {
		relations := tr("badges.server.rr.analytics_csv_relations")
		add(relations, tr("badges.server.rr.analytics_csv_peer"), count(r.Peer), count(pr.Peer))
		add(relations, tr("badges.server.rr.analytics_csv_up"), count(r.Up), count(pr.Up))
		add(relations, tr("badges.server.rr.analytics_csv_down"), count(r.Down), count(pr.Down))
		add(relations, tr("badges.server.rr.analytics_csv_unknown"), count(r.Unknown), count(pr.Unknown))
	}
	if u, pu := now.Units, before.Units; u != nil && pu != nil {
		units := tr("badges.server.rr.analytics_csv_units")
		add(units, tr("badges.server.rr.analytics_csv_same_unit"), count(u.Same), count(pu.Same))
		add(units, tr("badges.server.rr.analytics_csv_cross_unit"), count(u.Cross), count(pu.Cross))
		add(units, tr("badges.server.rr.analytics_csv_unknown"), count(u.Unknown), count(pu.Unknown))
	}

	values := tr("badges.server.rr.analytics_csv_values")
	if b.Values != nil {
		for _, v := range *b.Values {
			add(values, csvText(v.Name), count(v.Count), "")
		}
	}
	if b.NoValue != nil {
		add(values, tr("badges.server.rr.analytics_csv_no_value"), count(*b.NoValue), "")
	}
	if b.Flows != nil {
		flows := tr("badges.server.rr.analytics_csv_flows")
		side := func(u analyticsFlowUnitBody) string {
			switch u.Kind {
			case analyticsUnitSmall:
				return tr("badges.server.rr.analytics_csv_small_units")
			case analyticsUnitGone:
				return tr("badges.server.rr.analytics_csv_gone_units")
			default:
				return u.Name
			}
		}
		for _, f := range *b.Flows {
			add(flows, csvText(tr("badges.server.rr.analytics_csv_flow", side(f.From), side(f.To))), count(f.Count), "")
		}
	}
	if b.IdleUnits != nil {
		idle := tr("badges.server.rr.analytics_csv_idle")
		for _, u := range *b.IdleUnits {
			add(idle, csvText(u.Name), count(u.Members), "")
		}
	}
	if b.Weeks != nil {
		weeks := tr("badges.server.rr.analytics_csv_weeks")
		for _, w := range *b.Weeks {
			add(weeks, w.Start, count(w.Count), "")
		}
	}
	return writeAnalyticsCSV(records)
}

func writeAnalyticsCSV(records [][]string) ([]byte, error) {
	var out bytes.Buffer
	out.WriteString("\ufeff")
	w := csv.NewWriter(&out)
	w.UseCRLF = true
	if err := w.WriteAll(records); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// getAnalyticsCSV answers with the file of what the summary shows for the same query. A scope
// with too few members has no numbers to write, so it is refused.
func (p *Plugin) getAnalyticsCSV(w http.ResponseWriter, r *http.Request, userID string) {
	body, refused, err := p.analyticsSummary(userID, r.URL.Query())
	switch {
	case err != nil:
		p.writeRecognitionInternalError(w, userID, err)
		return
	case refused != nil:
		p.writeRecognitionError(w, userID, *refused)
		return
	case body.TooFew:
		p.writeRecognitionError(w, userID, recognitionError{id: rrErrAnalyticsTooFew, status: http.StatusConflict})
		return
	}
	data, err := analyticsCSV(p.userT(userID), body)
	if err != nil {
		p.writeRecognitionInternalError(w, userID, err)
		return
	}
	h := w.Header()
	h.Set("Content-Type", "text/csv; charset=utf-8")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Cache-Control", "no-store")
	h.Set("Content-Disposition", fmt.Sprintf(`attachment; filename="recognition-analytics-%s_%s.csv"`, body.Range.From, body.Range.To))
	_, _ = w.Write(data)
}
