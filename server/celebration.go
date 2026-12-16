package main

import (
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/pkg/errors"

	"github.com/larkox/mattermost-plugin-badges/server/i18n"
	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// Birthday and work anniversary cards (specs/016-celebrations).

// Kinds of celebration cards.
const (
	celebrationBirthday    = "birthday"
	celebrationAnniversary = "anniversary"
)

// civilDate is a date in a team's time zone.
type civilDate struct {
	Year  int
	Month time.Month
	Day   int
}

func civilDateOf(t time.Time) civilDate {
	y, m, d := t.Date()
	return civilDate{Year: y, Month: m, Day: d}
}

func parseCivilDate(s string) (civilDate, error) {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return civilDate{}, errors.Wrapf(err, "bad date %q", s)
	}
	return civilDateOf(t), nil
}

func (d civilDate) time() time.Time { return time.Date(d.Year, d.Month, d.Day, 0, 0, 0, 0, time.UTC) }

func (d civilDate) addDays(n int) civilDate { return civilDateOf(d.time().AddDate(0, 0, n)) }

func (d civilDate) String() string { return d.time().Format("2006-01-02") }

func (d civilDate) before(o civilDate) bool { return d.time().Before(o.time()) }

func isLeapYear(y int) bool { return y%4 == 0 && (y%100 != 0 || y%400 == 0) }

// fallsOn says whether a yearly day (month, day) is celebrated on date. February 29 is
// celebrated on February 28 in common years.
func fallsOn(month time.Month, day int, date civilDate) bool {
	if month == time.February && day == 29 && !isLeapYear(date.Year) {
		day = 28
	}
	return month == date.Month && day == date.Day
}

// celebrationDates are the days whose cards go out on the run day periodKey: the day itself from
// Monday to Thursday, Friday to Sunday on a Friday, and none at the weekend.
func celebrationDates(periodKey string) ([]civilDate, error) {
	d, err := parseCivilDate(periodKey)
	if err != nil {
		return nil, err
	}
	switch d.time().Weekday() {
	case time.Saturday, time.Sunday:
		return nil, nil
	case time.Friday:
		return []civilDate{d, d.addDays(1), d.addDays(2)}, nil
	default:
		return []civilDate{d}, nil
	}
}

// anniversaryYearCounts says whether a team with the rule marks the nth anniversary: 1, 3, 5, 10
// and every 5 years after that by default, or every year.
func anniversaryYearCounts(rule string, n int) bool {
	if n < 1 {
		return false
	}
	switch rule {
	case sqlstore.AnniversaryYearsEvery:
		return true
	case sqlstore.AnniversaryYearsDefault:
		return n == 1 || n == 3 || n == 5 || n == 10 || (n > 10 && n%5 == 0)
	}
	return false
}

// celebrationPerson is a team member with their birthday, hire date and own settings.
type celebrationPerson struct {
	UserID   string
	Username string
	// BirthMonth is 0 when the person has no birthday saved.
	BirthMonth time.Month
	BirthDay   int
	// Hire is nil when the person has no hire date saved.
	Hire          *civilDate
	BirthdayOn    bool
	AnniversaryOn bool
}

// celebrationPeopleOf joins the team's members with their profiles. Profiles of people who are not
// members are left out; a stored date that cannot be read is treated as missing.
func celebrationPeopleOf(members []sqlstore.CelebrationPerson, profiles []sqlstore.CelebrationProfile) []celebrationPerson {
	byUser := make(map[string]sqlstore.CelebrationProfile, len(profiles))
	for _, p := range profiles {
		byUser[p.UserID] = p
	}
	people := make([]celebrationPerson, 0, len(members))
	for _, m := range members {
		person := celebrationPerson{UserID: m.UserID, Username: m.Username, BirthdayOn: m.BirthdayOn, AnniversaryOn: m.AnniversaryOn}
		if p, ok := byUser[m.UserID]; ok {
			if p.BirthMonth != nil && p.BirthDay != nil {
				person.BirthMonth, person.BirthDay = time.Month(*p.BirthMonth), *p.BirthDay
			}
			if p.HireDate != nil {
				if hire, err := parseCivilDate(*p.HireDate); err == nil {
					person.Hire = &hire
				}
			}
		}
		people = append(people, person)
	}
	return people
}

// celebrationCard is one card to post.
type celebrationCard struct {
	UserID   string
	Username string
	Kind     string
	// Years is the anniversary's count of years, 0 for a birthday.
	Years int
	// Date is the celebrated day; PostedEarly is true when it is not the run day, dates[0].
	Date        civilDate
	PostedEarly bool
	// Skipped is "birthday_off" or "anniversary_off" when the person's own setting keeps the card
	// back. Only set when the caller asks for skipped cards.
	Skipped string
}

// celebrationsFor lists the cards of the run whose celebrated days are dates (dates[0] is the run
// day), for a team marking the years rule. With includeSkipped it also returns the cards that the
// people's own settings keep back, marked Skipped. Cards are ordered by date, kind (birthdays
// first), username and user ID (specs/016-celebrations/contracts/schedule.md).
func celebrationsFor(dates []civilDate, people []celebrationPerson, years string, includeSkipped bool) []celebrationCard {
	var cards []celebrationCard
	for i, date := range dates {
		for _, p := range people {
			if p.BirthMonth != 0 && fallsOn(p.BirthMonth, p.BirthDay, date) {
				c := celebrationCard{UserID: p.UserID, Username: p.Username, Kind: celebrationBirthday, Date: date, PostedEarly: i > 0}
				if !p.BirthdayOn {
					c.Skipped = "birthday_off"
				}
				if c.Skipped == "" || includeSkipped {
					cards = append(cards, c)
				}
			}
			if p.Hire != nil && fallsOn(p.Hire.Month, p.Hire.Day, date) {
				n := date.Year - p.Hire.Year
				if !anniversaryYearCounts(years, n) {
					continue
				}
				c := celebrationCard{UserID: p.UserID, Username: p.Username, Kind: celebrationAnniversary, Years: n, Date: date, PostedEarly: i > 0}
				if !p.AnniversaryOn {
					c.Skipped = "anniversary_off"
				}
				if c.Skipped == "" || includeSkipped {
					cards = append(cards, c)
				}
			}
		}
	}
	sort.SliceStable(cards, func(i, j int) bool {
		a, b := cards[i], cards[j]
		if a.Date != b.Date {
			return a.Date.before(b.Date)
		}
		if a.Kind != b.Kind {
			return a.Kind == celebrationBirthday
		}
		if a.Username != b.Username {
			return a.Username < b.Username
		}
		return a.UserID < b.UserID
	})
	return cards
}

// celebrationPostType is the post type of a celebration card, drawn by the webapp.
const celebrationPostType = "custom_rr_celebration"

// celebrationsKind is the scheduled job's kind. Its cards are channel posts, not personal
// notifications, so they do not go through sendPeriodicNotification or the daily cap.
const celebrationsKind = "celebrations"

// celebrationPostRetention is how long card records are kept: past a year, so a card is never
// posted twice in one year (data-model.md).
const celebrationPostRetention = 400 * 24 * time.Hour

// celebrationPendingWarnAfter is how old an unfinished claim must be to be reported. A claim
// stays pending only when the server stopped between claiming and posting a card; it is not
// posted again, since a missed card is better than a doubled one (research R2).
const celebrationPendingWarnAfter = time.Hour

// celebrationsJob posts the day's cards from 09:00 in teams with celebrations on.
func celebrationsJob() NotificationJob {
	return NotificationJob{
		Kind: celebrationsKind,
		Schedule: WhenEnabled{Schedule: Daily{Hour: 9}, Enabled: func(team *sqlstore.TeamRecognitionSettings) bool {
			return weeklySettings(team).CelebrationsEnabled
		}},
		Run: func(p *Plugin, teamID, periodKey string) error {
			return p.postCelebrations(teamID, periodKey)
		},
	}
}

// postCelebrations posts the run day's cards in the team's recognition channel
// (specs/016-celebrations/contracts/schedule.md). A channel that is not set or cannot be used ends
// the day. Each card is claimed before it is posted, so it goes out once a year; a failed card is
// released and the error makes the next cycle try again. Errors and logs never name a date.
func (p *Plugin) postCelebrations(teamID, periodKey string) error {
	dates, err := celebrationDates(periodKey)
	if err != nil || len(dates) == 0 {
		return err
	}
	settings, err := p.store.GetTeamRecognitionSettings(teamID)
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
		p.API.LogError("Skipped the celebration cards: the recognition channel cannot be used",
			"team_id", teamID, "channel_id", channelID)
		return nil
	}

	members, err := p.store.CelebrationPeople(teamID, notificationPreferenceCategory())
	if err != nil {
		return err
	}
	profiles, err := p.store.CelebrationProfiles(teamID)
	if err != nil {
		return err
	}
	cards := celebrationsFor(dates, celebrationPeopleOf(members, profiles), weeklySettings(settings).AnniversaryYears, false)

	now := notificationNow().UnixMilli()
	var failed []string
	for _, c := range cards {
		key := sqlstore.CelebrationPostKey{TeamID: teamID, UserID: c.UserID, Kind: c.Kind, Year: c.Date.Year}
		claimed, err := p.store.ClaimCelebrationPost(key, c.Date.String(), now)
		if err != nil {
			failed = append(failed, c.UserID)
			continue
		}
		if !claimed {
			continue
		}
		post := p.celebrationPost(channelID, c)
		if err := p.mm.Post.CreatePost(post); err != nil {
			if relErr := p.store.ReleaseCelebrationPost(key); relErr != nil {
				p.API.LogError("Failed to release a celebration card; it will not be posted again",
					"team_id", teamID, "user_id", c.UserID, "kind", c.Kind, "error", relErr.Error())
			}
			failed = append(failed, c.UserID)
			continue
		}
		if err := p.store.MarkCelebrationPosted(key, post.Id); err != nil {
			p.API.LogError("Failed to record a posted celebration card",
				"team_id", teamID, "user_id", c.UserID, "kind", c.Kind, "error", err.Error())
		}
	}
	if len(failed) > 0 {
		first := failed
		if len(first) > 5 {
			first = first[:5]
		}
		return errors.Errorf("%d of %d celebration cards failed (first: %s)", len(failed), len(cards), strings.Join(first, ", "))
	}
	return nil
}

// celebrationPost builds a card in the server's language. The webapp draws it from the props in
// the viewer's language; the message is for mobile, notifications and search.
func (p *Plugin) celebrationPost(channelID string, c celebrationCard) *model.Post {
	t := p.serverT()
	weekday := ""
	switch c.Date.time().Weekday() {
	case time.Saturday:
		weekday = t("badges.server.rr.celebrate.saturday")
	case time.Sunday:
		weekday = t("badges.server.rr.celebrate.sunday")
	}
	var message string
	switch {
	case c.Kind == celebrationBirthday && c.PostedEarly:
		message = t("badges.server.rr.celebrate.birthday_ahead", c.Username, weekday)
	case c.Kind == celebrationBirthday:
		message = t("badges.server.rr.celebrate.birthday_today", c.Username)
	case c.PostedEarly:
		message = t("badges.server.rr.celebrate.anniversary_ahead", c.Username, celebrationYearsLabel(t, c.Years), weekday)
	default:
		message = t("badges.server.rr.celebrate.anniversary_today", c.Username, celebrationYearsLabel(t, c.Years))
	}

	post := &model.Post{UserId: p.BotUserID, ChannelId: channelID, Type: celebrationPostType, Message: message}
	post.AddProp("from_plugin", true)
	post.AddProp("rr_celebration_user_id", c.UserID)
	post.AddProp("rr_celebration_kind", c.Kind)
	post.AddProp("rr_celebration_date", c.Date.String())
	if c.Kind == celebrationAnniversary {
		post.AddProp("rr_celebration_years", c.Years)
	}
	return post
}

// celebrationYearsLabel writes an anniversary's years the way the language says them: the plain
// number ("3주년") or an English ordinal ("3rd work anniversary"). The catalog picks the style, so
// both languages take the same message arguments.
func celebrationYearsLabel(t i18n.Func, n int) string {
	if t("badges.server.rr.celebrate.years_style") == "ordinal" {
		return englishOrdinal(n)
	}
	return strconv.Itoa(n)
}

// englishOrdinal writes n as an English ordinal: 1st, 2nd, 3rd, 4th, 11th, 21st.
func englishOrdinal(n int) string {
	suffix := "th"
	if n%100 < 11 || n%100 > 13 {
		switch n % 10 {
		case 1:
			suffix = "st"
		case 2:
			suffix = "nd"
		case 3:
			suffix = "rd"
		}
	}
	return strconv.Itoa(n) + suffix
}

// cleanCelebrationPosts deletes old card records and reports claims that never finished, once,
// at the first cycle after they are an hour old.
func (p *Plugin) cleanCelebrationPosts(now time.Time) {
	to := now.Add(-celebrationPendingWarnAfter).UnixMilli()
	stuck, err := p.store.PendingCelebrationPostsBetween(to-notificationRunnerInterval.Milliseconds(), to)
	if err != nil {
		p.API.LogError("Failed to check unfinished celebration cards", "error", err.Error())
	}
	for _, k := range stuck {
		p.API.LogWarn("A celebration card may not have been posted; it will not be tried again",
			"team_id", k.TeamID, "user_id", k.UserID, "kind", k.Kind)
	}
	if err := p.store.DeleteCelebrationPostsBefore(now.Add(-celebrationPostRetention).UnixMilli()); err != nil {
		p.API.LogError("Failed to delete old celebration card records", "error", err.Error())
	}
}
