package main

import (
	"strings"
	"time"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/pkg/errors"

	"github.com/larkox/mattermost-plugin-badges/server/i18n"
	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// The personal weekly summary tells each person who received recognition last week what they
// received, on Monday morning in the team's time (specs/014-weekly-thanks, US2).

const weeklySummaryKind = "weekly_summary"

// weeklySummaryRecent is how many recognitions the summary lists.
const weeklySummaryRecent = 5

// weeklySummaryLineRunes is where a recognition's first line is cut.
const weeklySummaryLineRunes = 80

func weeklySummaryJob() NotificationJob {
	return NotificationJob{
		Kind: weeklySummaryKind,
		Schedule: WhenEnabled{
			Schedule: Weekly{Weekday: time.Monday, Hour: 9, SameDay: true},
			Enabled: func(team *sqlstore.TeamRecognitionSettings) bool {
				return weeklySettings(team).WeeklySummaryEnabled
			},
		},
		Run: func(p *Plugin, teamID, periodKey string) error {
			return p.sendWeeklySummaries(teamID, periodKey)
		},
	}
}

// sendWeeklySummaries sends last week's summary to everyone in the team who received recognition
// then, each through the gate. A failure for one person does not stop the others; the failures are
// returned together so that the next cycle tries again, and the gate skips those already decided.
func (p *Plugin) sendWeeklySummaries(teamID, periodKey string) error {
	settings, err := p.store.GetTeamRecognitionSettings(teamID)
	if err != nil {
		return err
	}
	loc, err := settingsLocation(settings)
	if err != nil {
		return err
	}
	localNow := notificationNow().In(loc)
	y, m, d := localNow.Date()
	thisMonday := time.Date(y, m, d-isoDayIndex(localNow.Weekday()), 0, 0, 0, 0, loc)
	from := time.Date(y, m, d-isoDayIndex(localNow.Weekday())-7, 0, 0, 0, 0, loc).UnixMilli()
	to := thisMonday.UnixMilli()

	recipients, err := p.store.WeeklySummaryRecipients(teamID, from, to)
	if err != nil {
		return err
	}
	feedbackReceivers, err := p.store.WeeklyFeedbackReceivers(teamID, from, to)
	if err != nil {
		return err
	}
	recipients = mergeUnique(recipients, feedbackReceivers)
	var failures []string
	for _, userID := range recipients {
		_, err := p.sendPeriodicNotification(PeriodicNotification{
			TeamID:    teamID,
			UserID:    userID,
			Kind:      weeklySummaryKind,
			PeriodKey: periodKey,
			Build: func(_ *model.User, t i18n.Func) (*model.Post, error) {
				summary, err := p.store.WeeklySummaryFor(teamID, userID, from, to, weeklySummaryRecent)
				if err != nil {
					return nil, err
				}
				return &model.Post{Message: p.weeklySummaryMessage(summary, t)}, nil
			},
		})
		if err != nil {
			failures = append(failures, userID+": "+err.Error())
		}
	}
	if len(failures) > 0 {
		return errors.Errorf("%d of %d weekly summaries failed: %s", len(failures), len(recipients), strings.Join(failures, "; "))
	}
	return nil
}

// weeklySummaryMessage writes the summary in the person's language
// (specs/014-weekly-thanks/contracts/messages.md). The gate adds the footer.
func (p *Plugin) weeklySummaryMessage(s *sqlstore.WeeklySummary, t i18n.Func) string {
	feedback := ""
	if s.FeedbackCount > 0 {
		feedback = t("badges.server.rr.summary.feedback", s.FeedbackCount)
	}
	// Someone who got only feedback gets only its line (specs/025-peer-feedback R14).
	if s.Count == 0 && feedback != "" {
		return feedback
	}
	var b strings.Builder
	b.WriteString(t("badges.server.rr.summary.title", s.Count))
	if len(s.TopValues) > 0 {
		b.WriteString("\n" + t("badges.server.rr.summary.values", strings.Join(s.TopValues, ", ")))
	}
	b.WriteString("\n")

	names := map[string]string{}
	for _, item := range s.Recent {
		name, ok := names[item.SenderID]
		switch {
		case item.Award != "":
			name = item.Award
		case !ok:
			name = p.weeklySummarySender(item.SenderID, t)
			names[item.SenderID] = name
		}
		text := firstLine(item.Message, weeklySummaryLineRunes)
		if item.CosignCount > 0 {
			b.WriteString("\n" + t("badges.server.rr.summary.item_with_others", name, item.CosignCount, text))
		} else {
			b.WriteString("\n" + t("badges.server.rr.summary.item", name, text))
		}
	}

	if more := s.Count - len(s.Recent); more > 0 {
		b.WriteString("\n" + t("badges.server.rr.summary.more", more))
	} else {
		b.WriteString("\n" + t("badges.server.rr.summary.all"))
	}
	if feedback != "" {
		b.WriteString("\n\n" + feedback)
	}
	return b.String()
}

// weeklySummarySender names the sender as @username, or says someone when the account cannot be read.
func (p *Plugin) weeklySummarySender(userID string, t i18n.Func) string {
	user, appErr := p.API.GetUser(userID)
	if appErr != nil || user == nil {
		return t("badges.server.rr.summary.unknown_sender")
	}
	return "@" + user.Username
}

// firstLine returns the first line of the message, cut at limit runes with an ellipsis.
func firstLine(message string, limit int) string {
	line, _, _ := strings.Cut(strings.TrimSpace(message), "\n")
	line = strings.TrimSpace(line)
	if runes := []rune(line); len(runes) > limit {
		return string(runes[:limit]) + "…"
	}
	return line
}

// mergeUnique joins two lists of user IDs, once each, keeping the first list's order.
func mergeUnique(a, b []string) []string {
	seen := make(map[string]bool, len(a)+len(b))
	out := make([]string, 0, len(a)+len(b))
	for _, id := range append(append([]string{}, a...), b...) {
		if !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out
}
