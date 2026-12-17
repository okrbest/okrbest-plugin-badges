package main

import (
	"math"
	"strconv"
	"strings"
	"unicode"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// oneLine is what a recognition command says (research R5, specs/017-points-foundation research R8):
//
//	[--post <postId>] (@username)* [+N] (#value)* [+N] [message]
type oneLine struct {
	sourcePostID  string
	usernames     []string
	points        *int
	pointsTwice   bool
	valueIDs      []string
	unknownValues []string
	message       string
}

const sourcePostFlag = "--post"

// nextToken splits off the first run of non-space characters of s, which starts with one.
func nextToken(s []rune) (token, rest []rune) {
	i := 0
	for i < len(s) && !unicode.IsSpace(s[i]) {
		i++
	}
	return s[:i], s[i:]
}

func trimLeftSpace(s []rune) []rune {
	i := 0
	for i < len(s) && unicode.IsSpace(s[i]) {
		i++
	}
	return s[i:]
}

// hasPrefixFold reports whether s starts with prefix, ignoring case.
func hasPrefixFold(s, prefix []rune) bool {
	if len(prefix) > len(s) {
		return false
	}
	for i, r := range prefix {
		if unicode.ToLower(r) != unicode.ToLower(s[i]) {
			return false
		}
	}
	return true
}

// matchValue finds the longest value name at the start of s that ends at a space or at the end
// of s. Names may contain spaces.
func matchValue(s []rune, values []*sqlstore.CompanyValue) (*sqlstore.CompanyValue, int) {
	var best *sqlstore.CompanyValue
	bestLen := 0
	for _, v := range values {
		name := []rune(strings.TrimSpace(v.Name))
		n := len(name)
		if n == 0 || n <= bestLen || !hasPrefixFold(s, name) {
			continue
		}
		if n < len(s) && !unicode.IsSpace(s[n]) {
			continue
		}
		best, bestLen = v, n
	}
	return best, bestLen
}

// parseOneLine reads the text after the command trigger. values are the team's active values.
func parseOneLine(text string, values []*sqlstore.CompanyValue) oneLine {
	var out oneLine
	s := trimLeftSpace([]rune(strings.TrimSpace(text)))

	if token, rest := nextToken(s); string(token) == sourcePostFlag {
		id, after := nextToken(trimLeftSpace(rest))
		out.sourcePostID = string(id)
		s = trimLeftSpace(after)
	}

	for len(s) > 1 && s[0] == '@' && !unicode.IsSpace(s[1]) {
		token, rest := nextToken(s)
		out.usernames = append(out.usernames, string(token[1:]))
		s = trimLeftSpace(rest)
	}

	s = out.readPoints(s)
	seen := map[string]bool{}
	for len(s) > 1 && s[0] == '#' && !unicode.IsSpace(s[1]) {
		if v, n := matchValue(s[1:], values); v != nil {
			if !seen[v.ID] {
				seen[v.ID] = true
				out.valueIDs = append(out.valueIDs, v.ID)
			}
			s = trimLeftSpace(s[1+n:])
			continue
		}
		token, rest := nextToken(s)
		out.unknownValues = append(out.unknownValues, string(token[1:]))
		s = trimLeftSpace(rest)
	}

	s = out.readPoints(s)
	if out.points != nil && !out.pointsTwice {
		// "#value +10 +20" is points twice too, like "+10 +20 #value".
		s = out.readPoints(s)
	}

	out.message = strings.TrimSpace(string(s))
	return out
}

// readPoints reads a +N token at the start of s. A second one marks pointsTwice. A + not
// followed by digits only is left for the message.
func (out *oneLine) readPoints(s []rune) []rune {
	if out.pointsTwice || len(s) < 2 || s[0] != '+' {
		return s
	}
	token, rest := nextToken(s)
	digits := string(token[1:])
	if digits == "" {
		return s
	}
	for _, r := range digits {
		if r < '0' || r > '9' {
			return s
		}
	}
	if out.points != nil {
		out.pointsTwice = true
		return trimLeftSpace(rest)
	}
	n, err := strconv.Atoi(digits)
	if err != nil {
		n = math.MaxInt
	}
	out.points = &n
	return trimLeftSpace(rest)
}
