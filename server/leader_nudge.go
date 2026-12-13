package main

import (
	"sort"
	"strings"
	"time"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/pkg/errors"

	"github.com/larkox/mattermost-plugin-badges/server/i18n"
	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// The leader nudge tells each leader, every other Monday, which members in their scope received
// no recognition in the last 30 days (specs/015-leader-nudge).

const leaderNudgeKind = "leader_nudge"

// leaderNudgeWindow is how far back a recognition counts.
const leaderNudgeWindow = 30 * 24 * time.Hour

// leaderNudgeShown is how many people the DM names; the rest are counted.
const leaderNudgeShown = 20

// leaderNudgeNewDays is how many days after joining a person is shown as new.
const leaderNudgeNewDays = 30

// leaderNudgeFailedIDs is how many failed leaders the job's error names.
const leaderNudgeFailedIDs = 5

func leaderNudgeJob() NotificationJob {
	return NotificationJob{
		Kind: leaderNudgeKind,
		Schedule: WhenEnabled{
			Schedule: EvenWeeks{Schedule: Weekly{Weekday: time.Monday, Hour: 10, SameDay: true}},
			Enabled: func(team *sqlstore.TeamRecognitionSettings) bool {
				return weeklySettings(team).LeaderNudgeEnabled
			},
		},
		Run: func(p *Plugin, teamID, periodKey string) error {
			return p.sendLeaderNudges(teamID, periodKey)
		},
	}
}

// nudgeEntry is one person in a leader's list.
type nudgeEntry struct {
	UserID   string
	Username string
	UnitName string
	JoinedAt int64
}

// leaderNudgeLists returns, for each leader among the members, the members in the leader's scope
// who are not in received, sorted by unit name then username (research R6). A leader is a member
// whose duty is a leader duty and who has an active unit. The leader is left out of their own
// list; co-leaders and lower leaders are not. With no org data there are no leaders.
func leaderNudgeLists(members []sqlstore.NudgeMember, org *orgSnapshot, received map[string]bool) map[string][]nudgeEntry {
	lists := map[string][]nudgeEntry{}
	if org == nil {
		return lists
	}
	for _, leader := range members {
		if !org.leaderDuties[org.profiles[leader.UserID].DutyID] {
			continue
		}
		scope := org.scope(leader.UserID)
		if len(scope) == 0 {
			continue
		}
		inScope := make(map[string]bool, len(scope))
		for _, unitID := range scope {
			inScope[unitID] = true
		}
		list := []nudgeEntry{}
		for _, m := range members {
			if m.UserID == leader.UserID || received[m.UserID] {
				continue
			}
			unitID := org.unitOf(m.UserID)
			if !inScope[unitID] {
				continue
			}
			list = append(list, nudgeEntry{UserID: m.UserID, Username: m.Username, UnitName: org.units[unitID].Name, JoinedAt: m.JoinedAt})
		}
		sort.Slice(list, func(i, j int) bool {
			if list[i].UnitName != list[j].UnitName {
				return list[i].UnitName < list[j].UnitName
			}
			if list[i].Username != list[j].Username {
				return list[i].Username < list[j].Username
			}
			return list[i].UserID < list[j].UserID
		})
		lists[leader.UserID] = list
	}
	return lists
}

// sendLeaderNudges sends each leader in the team with a non-empty list their nudge, each through
// the gate. A failure for one leader does not stop the others; the next cycle tries again and the
// gate skips leaders already decided (FR-008). A team with no org data sends nothing.
func (p *Plugin) sendLeaderNudges(teamID, periodKey string) error {
	members, err := p.store.NudgeMembers(teamID)
	if err != nil {
		return err
	}
	ids := make([]string, 0, len(members))
	for _, m := range members {
		ids = append(ids, m.UserID)
	}
	org, err := p.readOrgSnapshot(teamID, ids)
	if err != nil {
		return err
	}
	if org == nil {
		return nil
	}
	now := notificationNow()
	recipients, err := p.store.WeeklySummaryRecipients(teamID, now.Add(-leaderNudgeWindow).UnixMilli(), now.UnixMilli())
	if err != nil {
		return err
	}
	received := make(map[string]bool, len(recipients))
	for _, id := range recipients {
		received[id] = true
	}

	lists := leaderNudgeLists(members, org, received)
	leaders := make([]string, 0, len(lists))
	for leaderID, list := range lists {
		if len(list) > 0 {
			leaders = append(leaders, leaderID)
		}
	}
	sort.Strings(leaders)

	var failed []string
	var firstErr error
	for _, leaderID := range leaders {
		list := lists[leaderID]
		_, err := p.sendPeriodicNotification(PeriodicNotification{
			TeamID:    teamID,
			UserID:    leaderID,
			Kind:      leaderNudgeKind,
			PeriodKey: periodKey,
			Build: func(_ *model.User, t i18n.Func) (*model.Post, error) {
				return &model.Post{Message: leaderNudgeMessage(list, now, t)}, nil
			},
		})
		if err != nil {
			failed = append(failed, leaderID)
			if firstErr == nil {
				firstErr = err
			}
		}
	}
	if len(failed) > 0 {
		named := failed
		if len(named) > leaderNudgeFailedIDs {
			named = named[:leaderNudgeFailedIDs]
		}
		return errors.Wrapf(firstErr, "%d of %d leader nudges failed (first: %s)", len(failed), len(leaders), strings.Join(named, ", "))
	}
	return nil
}

// leaderNudgeMessage writes the nudge in the leader's language
// (specs/015-leader-nudge/contracts/messages.md). The gate adds the footer.
func leaderNudgeMessage(list []nudgeEntry, now time.Time, t i18n.Func) string {
	var b strings.Builder
	b.WriteString(t("badges.server.rr.nudge.title", len(list)))
	for i, e := range list {
		if i == leaderNudgeShown {
			b.WriteString("\n" + t("badges.server.rr.nudge.more", len(list)-leaderNudgeShown))
			break
		}
		name := "@" + e.Username
		if days, ok := joinedDays(e.JoinedAt, now); ok && days < leaderNudgeNewDays {
			b.WriteString("\n" + t("badges.server.rr.nudge.item_new", name, e.UnitName, days))
		} else {
			b.WriteString("\n" + t("badges.server.rr.nudge.item", name, e.UnitName))
		}
	}
	b.WriteString("\n" + t("badges.server.rr.nudge.closing"))
	return b.String()
}

// joinedDays counts whole days since joinedAt (ms). It reports false when the join time is unknown.
func joinedDays(joinedAt int64, now time.Time) (int, bool) {
	if joinedAt <= 0 {
		return 0, false
	}
	days := int(now.Sub(time.UnixMilli(joinedAt)) / (24 * time.Hour))
	if days < 0 {
		days = 0
	}
	return days, true
}
