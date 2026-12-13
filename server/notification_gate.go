package main

import (
	"net/http"
	"strings"
	"time"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/pkg/errors"

	"github.com/larkox/mattermost-plugin-badges/server/i18n"
	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// notificationDailyCap is the most scheduled notifications a person gets in a day, across teams (FR-004).
const notificationDailyCap = 2

// notificationPreferenceCategory is where the host stores the settings a plugin registers with
// registerUserSettings: pp_<plugin ID> (research R3).
func notificationPreferenceCategory() string {
	return "pp_" + manifest.Id
}

// notificationPreferenceName names a person's setting for a kind of scheduled notification.
func notificationPreferenceName(kind string) string {
	return "notify_" + kind
}

// notificationNow is the clock of the gate and the runner. Tests replace it.
var notificationNow = time.Now

// PeriodicNotification is one scheduled notification for one person.
// See specs/013-notification-foundation/contracts/notification.md.
type PeriodicNotification struct {
	TeamID    string
	UserID    string
	Kind      string
	PeriodKey string
	// Build makes the message in the person's language. The gate adds the footer.
	Build func(user *model.User, t i18n.Func) (*model.Post, error)
}

// NotificationResult is what the gate did with a scheduled notification.
type NotificationResult string

const (
	NotificationSent       NotificationResult = "sent"
	NotificationSkippedOff NotificationResult = "skipped_off"
	NotificationSkippedCap NotificationResult = "skipped_cap"
	NotificationDuplicate  NotificationResult = "duplicate"
	NotificationIneligible NotificationResult = "ineligible"
)

// sendPeriodicNotification sends a scheduled notification as a bot DM when the person may get it:
// an active member of the team, the kind turned on, not yet decided for the period, and under
// today's cap (FR-001 to FR-008, research R1). Event notifications do not use it (FR-017).
func (p *Plugin) sendPeriodicNotification(n PeriodicNotification) (NotificationResult, error) {
	key := sqlstore.NotificationKey{TeamID: n.TeamID, UserID: n.UserID, Kind: n.Kind, PeriodKey: n.PeriodKey}
	// A rerun of a period skips decided people before any read (ClaimNotification checks again under the lock).
	decided, err := p.store.NotificationDecided(key)
	if err != nil {
		return "", err
	}
	if decided {
		return NotificationDuplicate, nil
	}

	user, appErr := p.API.GetUser(n.UserID)
	if appErr != nil {
		if appErr.StatusCode == http.StatusNotFound {
			return NotificationIneligible, nil
		}
		return "", errors.Wrap(appErr, "failed to get the person")
	}
	if user == nil || user.DeleteAt != 0 || user.IsBot || user.IsGuest() {
		return NotificationIneligible, nil
	}
	member, appErr := p.API.GetTeamMember(n.TeamID, n.UserID)
	if appErr != nil {
		if appErr.StatusCode == http.StatusNotFound {
			return NotificationIneligible, nil
		}
		// A passing error is not "not a member": the next run decides again.
		return "", errors.Wrap(appErr, "failed to get the team membership")
	}
	if member == nil || member.DeleteAt != 0 {
		return NotificationIneligible, nil
	}

	off, err := p.notificationTurnedOff(n.UserID, n.Kind)
	if err != nil {
		return "", err
	}

	loc, err := p.teamLocation(n.TeamID)
	if err != nil {
		return "", err
	}
	now := notificationNow()
	dayStart, dayEnd := localDayBounds(now.In(loc))

	claimed, err := p.store.ClaimNotification(sqlstore.NotificationClaim{
		Key:      key,
		Off:      off,
		DayStart: dayStart.UnixMilli(),
		DayEnd:   dayEnd.UnixMilli(),
		DailyCap: notificationDailyCap,
		Now:      now.UnixMilli(),
		Uncapped: isUncappedNotificationKind(key.Kind),
		// Every claim leaves the uncapped kinds out of today's count.
		UncountedKinds: uncappedNotificationKinds,
	})
	if err != nil {
		return "", err
	}
	switch claimed {
	case sqlstore.ClaimDuplicate:
		return NotificationDuplicate, nil
	case sqlstore.ClaimSkippedOff:
		return NotificationSkippedOff, nil
	case sqlstore.ClaimSkippedCap:
		return NotificationSkippedCap, nil
	}

	if err := p.deliverPeriodicNotification(n, user); err != nil {
		if releaseErr := p.store.DeleteNotificationClaim(key); releaseErr != nil {
			p.API.LogError("Failed to release a scheduled notification claim", "kind", n.Kind, "error", releaseErr.Error())
		}
		return "", err
	}
	if err := p.store.MarkNotificationSent(key, notificationNow().UnixMilli()); err != nil {
		// The message went out. The pending record still counts as sent, so it is not sent again.
		p.API.LogError("Failed to mark a scheduled notification sent", "kind", n.Kind, "error", err.Error())
	}
	return NotificationSent, nil
}

func (p *Plugin) deliverPeriodicNotification(n PeriodicNotification, user *model.User) error {
	t := p.tForUser(user)
	post, err := n.Build(user, t)
	if err != nil {
		return err
	}
	if post == nil {
		return errors.New("the scheduled notification has no message")
	}
	post.Message = strings.TrimRight(post.Message, "\n") + "\n\n" + t("badges.server.rr.notify.footer")
	return errors.Wrap(p.mm.Post.DM(p.BotUserID, user.Id, post), "failed to send the scheduled notification")
}

// notificationTurnedOff reads the person's setting for the kind. No value or an unknown value means on.
// A read error is returned so that the notification is not sent this time (FR-003).
func (p *Plugin) notificationTurnedOff(userID, kind string) (bool, error) {
	prefs, appErr := p.API.GetPreferencesForUser(userID)
	if appErr != nil {
		return false, errors.Wrap(appErr, "failed to read the notification setting")
	}
	name := notificationPreferenceName(kind)
	for _, pref := range prefs {
		if pref.Category == notificationPreferenceCategory() && pref.Name == name {
			return pref.Value == "off", nil
		}
	}
	return false, nil
}

// teamLocation returns the team's recognition time zone, Asia/Seoul when it has none.
func (p *Plugin) teamLocation(teamID string) (*time.Location, error) {
	settings, err := p.store.GetTeamRecognitionSettings(teamID)
	if err != nil {
		return nil, err
	}
	return settingsLocation(settings)
}

// settingsLocation returns the time zone of team settings, Asia/Seoul when they have none.
func settingsLocation(settings *sqlstore.TeamRecognitionSettings) (*time.Location, error) {
	name := settings.Timezone
	if name == "" {
		name = sqlstore.DefaultRecognitionTimezone
	}
	loc, err := time.LoadLocation(name)
	return loc, errors.Wrapf(err, "unknown team time zone %q", name)
}

// localDayBounds returns the start of the day of localNow and the start of the next day, in its location.
func localDayBounds(localNow time.Time) (time.Time, time.Time) {
	y, m, d := localNow.Date()
	start := time.Date(y, m, d, 0, 0, 0, 0, localNow.Location())
	return start, time.Date(y, m, d+1, 0, 0, 0, 0, localNow.Location())
}
