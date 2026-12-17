package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"

	"github.com/pkg/errors"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// maxCelebrationCSVLines is the most data lines one import reads (contracts/api.md §4).
const maxCelebrationCSVLines = 5000

var (
	// errCSVHeader: the file has no usable header, or cannot be read as CSV.
	errCSVHeader = errors.New("the celebration CSV has no usable header")
	// errCSVTooLarge: the file has more than maxCelebrationCSVLines data lines.
	errCSVTooLarge = errors.New("the celebration CSV has too many lines")
)

// Reasons a line cannot be imported (contracts/api.md §4).
const (
	csvUserNotFound = "user_not_found"
	csvNotMember    = "not_member"
	csvBadBirthday  = "bad_birthday"
	csvBadHireDate  = "bad_hire_date"
	csvDuplicate    = "duplicate"
	csvEmpty        = "empty"
)

// The columns, by English and Korean header.
const (
	csvColumnUser     = "username"
	csvColumnBirthday = "birthday"
	csvColumnHireDate = "hire_date"
)

var csvHeaderNames = map[string]string{
	"username":  csvColumnUser,
	"사용자명":      csvColumnUser,
	"birthday":  csvColumnBirthday,
	"생일":        csvColumnBirthday,
	"hire_date": csvColumnHireDate,
	"입사일":       csvColumnHireDate,
}

var csvBirthdayPattern = regexp.MustCompile(`^(\d{1,2})-(\d{1,2})$`)

// csvHireDatePattern is YYYY-M-D with one- or two-digit months and days.
var csvHireDatePattern = regexp.MustCompile(`^(\d{4})-(\d{1,2})-(\d{1,2})$`)

// csvUser is a person found by username or email. Member is false for someone who is not an
// active member of the team, or is a guest or a bot.
type csvUser struct {
	UserID string
	Member bool
}

// csvLookup finds people by lowercase usernames and emails, all at once. A missing key is someone
// who does not exist.
type csvLookup func(usernames, emails []string) (byUsername, byEmail map[string]csvUser, err error)

type celebrationImportError struct {
	Line   int    `json:"line"`
	Value  string `json:"value"`
	Reason string `json:"reason"`
}

// celebrationImportPlan is what an import would do. Changes hold the new dates of the people
// added or changed; the caller fills in the team and who saved them.
type celebrationImportPlan struct {
	Added     int
	Changed   int
	Unchanged int
	Errors    []celebrationImportError
	Changes   []sqlstore.CelebrationProfile
}

type csvLine struct {
	line                 int
	user, birthday, hire string
	username, email      string
}

// planCelebrationImport reads an import file and checks each line against the people it names
// and the dates already saved. An empty cell keeps the saved value (FR-005).
func planCelebrationImport(text string, lookup csvLookup, existing []sqlstore.CelebrationProfile) (*celebrationImportPlan, error) {
	lines, err := readCelebrationCSV(strings.TrimPrefix(text, "\ufeff"))
	if err != nil {
		return nil, err
	}

	var usernames, emails []string
	for _, l := range lines {
		switch {
		case l.email != "":
			emails = append(emails, l.email)
		case l.username != "":
			usernames = append(usernames, l.username)
		}
	}
	byUsername, byEmail := map[string]csvUser{}, map[string]csvUser{}
	if len(usernames)+len(emails) > 0 {
		if byUsername, byEmail, err = lookup(usernames, emails); err != nil {
			return nil, errors.Wrap(err, "failed to look up the people of a celebration CSV")
		}
	}

	saved := make(map[string]sqlstore.CelebrationProfile, len(existing))
	for _, p := range existing {
		saved[p.UserID] = p
	}
	out := &celebrationImportPlan{Errors: []celebrationImportError{}, Changes: []sqlstore.CelebrationProfile{}}
	seen := map[string]bool{}
	for _, l := range lines {
		bad := func(value, reason string) {
			out.Errors = append(out.Errors, celebrationImportError{Line: l.line, Value: value, Reason: reason})
		}
		u, found := byUsername[l.username], l.username != "" && byUsername[l.username].UserID != ""
		if l.email != "" {
			u, found = byEmail[l.email], byEmail[l.email].UserID != ""
		}
		switch {
		case !found:
			bad(l.user, csvUserNotFound)
			continue
		case !u.Member:
			bad(l.user, csvNotMember)
			continue
		case seen[u.UserID]:
			bad(l.user, csvDuplicate)
			continue
		}
		seen[u.UserID] = true
		if l.birthday == "" && l.hire == "" {
			bad(l.user, csvEmpty)
			continue
		}

		before, had := saved[u.UserID]
		next := sqlstore.CelebrationProfile{UserID: u.UserID, BirthMonth: before.BirthMonth, BirthDay: before.BirthDay, HireDate: before.HireDate}
		if l.birthday != "" {
			month, day, ok := parseCSVBirthday(l.birthday)
			if !ok {
				bad(l.birthday, csvBadBirthday)
				continue
			}
			next.BirthMonth, next.BirthDay = &month, &day
		}
		if l.hire != "" {
			hire, ok := parseCSVHireDate(l.hire)
			if !ok {
				bad(l.hire, csvBadHireDate)
				continue
			}
			next.HireDate = &hire
		}
		switch {
		case !had:
			out.Added++
		case sameCelebrationDates(before, next):
			out.Unchanged++
			continue
		default:
			out.Changed++
		}
		out.Changes = append(out.Changes, next)
	}
	return out, nil
}

// readCelebrationCSV reads the header and the data lines, trimming each cell.
func readCelebrationCSV(text string) ([]csvLine, error) {
	r := csv.NewReader(strings.NewReader(text))
	r.FieldsPerRecord = -1
	header, err := r.Read()
	if err != nil {
		return nil, errCSVHeader
	}
	columns := map[string]int{}
	for i, name := range header {
		// Other columns, named or not, are left out; a known one may appear only once.
		column, ok := csvHeaderNames[strings.ToLower(strings.TrimSpace(name))]
		if !ok {
			continue
		}
		if _, twice := columns[column]; twice {
			return nil, errCSVHeader
		}
		columns[column] = i
	}
	_, hasBirthday := columns[csvColumnBirthday]
	_, hasHire := columns[csvColumnHireDate]
	if _, ok := columns[csvColumnUser]; !ok || (!hasBirthday && !hasHire) {
		return nil, errCSVHeader
	}
	cell := func(record []string, column string) string {
		i, ok := columns[column]
		if !ok || i >= len(record) {
			return ""
		}
		return strings.TrimSpace(record[i])
	}

	var lines []csvLine
	for {
		record, err := r.Read()
		if err == io.EOF {
			return lines, nil
		}
		if err != nil {
			return nil, errCSVHeader
		}
		if len(lines) == maxCelebrationCSVLines {
			return nil, errCSVTooLarge
		}
		line, _ := r.FieldPos(0)
		l := csvLine{line: line, user: cell(record, csvColumnUser), birthday: cell(record, csvColumnBirthday), hire: cell(record, csvColumnHireDate)}
		name := strings.ToLower(l.user)
		if strings.Contains(name, "@") && !strings.HasPrefix(name, "@") {
			l.email = name
		} else {
			l.username = strings.TrimPrefix(name, "@")
		}
		lines = append(lines, l)
	}
}

// parseCSVHireDate reads YYYY-MM-DD, allowing one-digit months and days, and returns it with
// two-digit ones when it is a valid hire date.
func parseCSVHireDate(s string) (string, bool) {
	m := csvHireDatePattern.FindStringSubmatch(s)
	if m == nil {
		return "", false
	}
	month, _ := strconv.Atoi(m[2])
	day, _ := strconv.Atoi(m[3])
	out := fmt.Sprintf("%s-%02d-%02d", m[1], month, day)
	return out, validHireDate(out)
}

// parseCSVBirthday reads MM-DD, allowing one-digit months and days.
func parseCSVBirthday(s string) (int, int, bool) {
	m := csvBirthdayPattern.FindStringSubmatch(s)
	if m == nil {
		return 0, 0, false
	}
	month, _ := strconv.Atoi(m[1])
	day, _ := strconv.Atoi(m[2])
	return month, day, validBirthday(month, day)
}

func sameCelebrationDates(a, b sqlstore.CelebrationProfile) bool {
	eq := func(x, y *int) bool { return (x == nil) == (y == nil) && (x == nil || *x == *y) }
	sameHire := (a.HireDate == nil) == (b.HireDate == nil) && (a.HireDate == nil || *a.HireDate == *b.HireDate)
	return eq(a.BirthMonth, b.BirthMonth) && eq(a.BirthDay, b.BirthDay) && sameHire
}
