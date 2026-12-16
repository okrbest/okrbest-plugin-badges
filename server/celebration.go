package main

import (
	"sort"
	"time"

	"github.com/pkg/errors"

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
