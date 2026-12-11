package main

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/pkg/errors"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// The weekly thanks time posts a start, a progress and a close message in the team's recognition
// channel on the day the team chose (specs/014-weekly-thanks/data-model.md ThanksTimeStage).

type thanksTimeStage int

const (
	thanksTimeStart thanksTimeStage = iota
	thanksTimeProgress
	thanksTimeClose
)

// thanksTimeProgressAfter is how long after the start the progress post goes out, in minutes.
const thanksTimeProgressAfter = 120

const minutesPerDay = 24 * 60

// weeklySettings returns the team's weekly settings, or the defaults when they were not read.
func weeklySettings(team *sqlstore.TeamRecognitionSettings) sqlstore.WeeklySettings {
	if team == nil || team.Weekly == nil {
		return sqlstore.DefaultWeeklySettings()
	}
	return *team.Weekly
}

// thanksTimeSchedule is due during its stage's window on the thanks time day, in teams that have
// the thanks time on and a recognition channel set. Its periods are ISO weeks.
type thanksTimeSchedule struct {
	Stage thanksTimeStage
}

// Due implements NotificationSchedule.
func (s thanksTimeSchedule) Due(team *sqlstore.TeamRecognitionSettings, localNow time.Time) (string, bool) {
	key := isoWeekKey(localNow)
	w := weeklySettings(team)
	if !w.ThanksTimeEnabled || team.RecognitionChannelID == nil || *team.RecognitionChannelID == "" ||
		localNow.Weekday() != time.Weekday(w.ThanksTimeWeekday) {
		return key, false
	}
	m := localNow.Hour()*60 + localNow.Minute()
	start, end := w.ThanksTimeStartMinute, w.ThanksTimeEndMinute
	switch s.Stage {
	case thanksTimeStart:
		return key, start <= m && m < end
	case thanksTimeProgress:
		at := start + thanksTimeProgressAfter
		return key, at < end && at <= m && m < end
	case thanksTimeClose:
		return key, end <= m && m < minutesPerDay
	}
	return key, false
}

// thanksTimeJob is the scheduled job of one stage. Its posts are channel posts, not personal
// notifications, so they do not go through sendPeriodicNotification.
func thanksTimeJob(kind string, stage thanksTimeStage) NotificationJob {
	return NotificationJob{
		Kind:     kind,
		Schedule: thanksTimeSchedule{Stage: stage},
		Run: func(p *Plugin, teamID, _ string) error {
			return p.postThanksTime(teamID, stage)
		},
	}
}

// postThanksTime posts the stage's message in the team's recognition channel, in the server's
// language (research R7, R8). A channel that cannot be used is logged and ends the stage for the
// week; a failed count or post is returned so that the next cycle tries again.
func (p *Plugin) postThanksTime(teamID string, stage thanksTimeStage) error {
	settings, err := p.store.GetTeamRecognitionSettings(teamID)
	if err != nil {
		return err
	}
	loc, err := settingsLocation(settings)
	if err != nil {
		return err
	}
	if settings.RecognitionChannelID == nil || *settings.RecognitionChannelID == "" {
		return nil
	}
	channelID := *settings.RecognitionChannelID
	usable, err := p.thanksTimeChannelUsable(teamID, channelID)
	if err != nil {
		return err
	}
	if !usable {
		p.API.LogError("Skipped a thanks time post: the recognition channel cannot be used",
			"team_id", teamID, "channel_id", channelID)
		return nil
	}

	w := weeklySettings(settings)
	localNow := notificationNow().In(loc)
	y, mo, today := localNow.Date()
	at := func(day, minute int) time.Time { return time.Date(y, mo, day, 0, minute, 0, 0, loc) }
	// The thanks time's day is the latest chosen weekday up to today, so that a post that slips
	// past midnight still counts the thanks time it belongs to.
	thanksDay := time.Weekday(w.ThanksTimeWeekday)
	d := today - (isoDayIndex(localNow.Weekday())-isoDayIndex(thanksDay)+7)%7
	endLabel := fmt.Sprintf("%02d:%02d", w.ThanksTimeEndMinute/60, w.ThanksTimeEndMinute%60)
	t := p.serverT()

	var message string
	switch stage {
	case thanksTimeStart:
		message = t("badges.server.rr.thanks.start", endLabel)
	case thanksTimeProgress:
		stats, err := p.store.ThanksTimeStats(teamID, at(d, w.ThanksTimeStartMinute).UnixMilli(), localNow.UnixMilli())
		if err != nil {
			return err
		}
		message = t("badges.server.rr.thanks.progress", stats.Participants, stats.Recognitions, endLabel)
	case thanksTimeClose:
		monday := d - isoDayIndex(thanksDay)
		stats, err := p.store.ThanksTimeStats(teamID, at(monday, 0).UnixMilli(), at(d, w.ThanksTimeEndMinute).UnixMilli())
		if err != nil {
			return err
		}
		message = t("badges.server.rr.thanks.close", stats.Recognitions, stats.Participants)
		if len(stats.TopValues) > 0 {
			message += "\n" + t("badges.server.rr.thanks.close_values", strings.Join(stats.TopValues, ", "))
		}
	default:
		return errors.Errorf("unknown thanks time stage %d", stage)
	}

	post := &model.Post{UserId: p.BotUserID, ChannelId: channelID, Message: message}
	post.AddProp("from_plugin", true)
	return errors.Wrap(p.mm.Post.CreatePost(post), "failed to post the thanks time message")
}

// thanksTimeChannelUsable says whether the bot can post in the channel: a public, unarchived
// channel of the team. A channel that no longer exists is not usable; other lookup errors are
// returned.
func (p *Plugin) thanksTimeChannelUsable(teamID, channelID string) (bool, error) {
	ch, appErr := p.API.GetChannel(channelID)
	if appErr != nil {
		if appErr.StatusCode == http.StatusNotFound {
			return false, nil
		}
		return false, errors.Wrap(appErr, "failed to get the recognition channel")
	}
	return ch != nil && ch.TeamId == teamID && ch.Type == model.ChannelTypeOpen && ch.DeleteAt == 0, nil
}
