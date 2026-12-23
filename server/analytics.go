package main

import (
	"net/url"
	"sort"
	"strconv"
	"time"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// Admin analytics (specs/026-admin-analytics): team admins see how recognition is going as
// counts. Nothing here names a person, and nothing is written.

const (
	analyticsDefaultDays = 30
	analyticsMaxDays     = 366
	analyticsDateLayout  = "2006-01-02"
)

// analyticsRange is the days a request covers in the team's time zone: [From, To), and the same
// number of days before it (research R6).
type analyticsRange struct {
	From, To     time.Time
	PreviousFrom time.Time
	Days         int
}

func (r analyticsRange) fromDate() string         { return r.From.Format(analyticsDateLayout) }
func (r analyticsRange) toDate() string           { return r.To.AddDate(0, 0, -1).Format(analyticsDateLayout) }
func (r analyticsRange) previousFromDate() string { return r.PreviousFrom.Format(analyticsDateLayout) }
func (r analyticsRange) previousToDate() string {
	return r.From.AddDate(0, 0, -1).Format(analyticsDateLayout)
}

// analyticsRangeOf reads the range a query asks for: days (7, 30 or 90, ending today) or from and
// to as dates, both counted, at most 366 days and not after today. It reports whether the query is valid.
func analyticsRangeOf(q url.Values, now time.Time, loc *time.Location) (analyticsRange, bool) {
	y, m, d := now.In(loc).Date()
	today := time.Date(y, m, d, 0, 0, 0, 0, loc)
	if q.Has("from") || q.Has("to") {
		if q.Has("days") {
			return analyticsRange{}, false
		}
		from, okFrom := analyticsDate(q.Get("from"), loc)
		to, okTo := analyticsDate(q.Get("to"), loc)
		if !okFrom || !okTo || to.Before(from) || to.After(today) {
			return analyticsRange{}, false
		}
		days := calendarDays(from, to) + 1
		if days > analyticsMaxDays {
			return analyticsRange{}, false
		}
		return analyticsRangeEnding(to, days), true
	}
	days := analyticsDefaultDays
	if q.Has("days") {
		switch q.Get("days") {
		case "7", "30", "90":
			days, _ = strconv.Atoi(q.Get("days"))
		default:
			return analyticsRange{}, false
		}
	}
	return analyticsRangeEnding(today, days), true
}

// analyticsRangeEnding is the range of days whose last day is last. Days are moved by the
// calendar, so a day of 23 or 25 hours is still one day.
func analyticsRangeEnding(last time.Time, days int) analyticsRange {
	from := last.AddDate(0, 0, -(days - 1))
	return analyticsRange{From: from, To: last.AddDate(0, 0, 1), PreviousFrom: from.AddDate(0, 0, -days), Days: days}
}

// analyticsDate reads YYYY-MM-DD as the start of that day in loc.
func analyticsDate(s string, loc *time.Location) (time.Time, bool) {
	t, err := time.ParseInLocation(analyticsDateLayout, s, loc)
	if err != nil || t.Format(analyticsDateLayout) != s {
		return time.Time{}, false
	}
	return t, true
}

// calendarDays counts the days from one local midnight to a later one.
func calendarDays(from, to time.Time) int {
	fy, fm, fd := from.Date()
	ty, tm, td := to.Date()
	a := time.Date(fy, fm, fd, 0, 0, 0, 0, time.UTC)
	b := time.Date(ty, tm, td, 0, 0, 0, 0, time.UTC)
	return int(b.Sub(a) / (24 * time.Hour))
}

// analyticsWeekStarts lists the starts of the weeks in the range: the first day, then every
// Monday after it (research R6).
func analyticsWeekStarts(r analyticsRange) []time.Time {
	starts := []time.Time{r.From}
	next := r.From.AddDate(0, 0, 7-isoDayIndex(r.From.Weekday()))
	for ; next.Before(r.To); next = next.AddDate(0, 0, 7) {
		starts = append(starts, next)
	}
	return starts
}

// Kinds of a unit in a flow (contracts/api.md).
const (
	analyticsUnitNamed = "unit"
	analyticsUnitSmall = "small"
	analyticsUnitGone  = "gone"
)

// analyticsFlowsMax is how many flows an answer lists.
const analyticsFlowsMax = 10

// analyticsUnits is the team's org data as analytics use it: the active units, how many members
// each has directly, and how many people the small units have together.
type analyticsUnits struct {
	org          *orgSnapshot
	direct       map[string]int
	smallMembers int
	names        map[string]string
}

func newAnalyticsUnits(org *orgSnapshot, members []string) *analyticsUnits {
	u := &analyticsUnits{org: org, direct: map[string]int{}, names: map[string]string{}}
	for _, id := range members {
		if unitID := org.unitOf(id); unitID != "" {
			u.direct[unitID]++
		}
	}
	sameName := map[string]int{}
	for _, unit := range org.units {
		sameName[unit.Name]++
		if n := u.direct[unit.ID]; n < analyticsMinMembers {
			u.smallMembers += n
		}
	}
	// Units of different parents can share a name: those say whose they are.
	for id, unit := range org.units {
		u.names[id] = unit.Name
		if parent, ok := org.units[unit.ParentID]; ok && sameName[unit.Name] > 1 {
			u.names[id] = parent.Name + " / " + unit.Name
		}
	}
	return u
}

// below returns the unit and every unit under it.
func (u *analyticsUnits) below(unitID string) map[string]bool {
	in := map[string]bool{unitID: true}
	for queue := []string{unitID}; len(queue) > 0; queue = queue[1:] {
		for _, child := range u.org.children[queue[0]] {
			if !in[child] {
				in[child] = true
				queue = append(queue, child)
			}
		}
	}
	return in
}

// analyticsFlowSide is one end of a flow: a unit shown by name, or the small or gone units as one.
type analyticsFlowSide struct {
	kind   string
	unitID string
}

// side places a unit in a flow. A unit of one or two members would give those people's numbers
// away, so it joins the small units; a unit that is no longer there joins the gone ones (research R5).
func (u *analyticsUnits) side(unitID string) analyticsFlowSide {
	switch _, ok := u.org.units[unitID]; {
	case !ok:
		return analyticsFlowSide{kind: analyticsUnitGone}
	case u.direct[unitID] < analyticsMinMembers:
		return analyticsFlowSide{kind: analyticsUnitSmall}
	default:
		return analyticsFlowSide{kind: analyticsUnitNamed, unitID: unitID}
	}
}

func (u *analyticsUnits) label(side analyticsFlowSide) analyticsFlowUnitBody {
	return analyticsFlowUnitBody{Kind: side.kind, Name: u.names[side.unitID]}
}

// flows sums the unit pairs by their sides and keeps the largest. When the small units have too
// few members even together, their flows are left out: they would be one or two people's (FR-017).
func (u *analyticsUnits) flows(counted []sqlstore.AnalyticsFlow) []analyticsFlowBody {
	type key struct{ from, to analyticsFlowSide }
	sums := map[key]int{}
	for _, f := range counted {
		k := key{u.side(f.SenderUnitID), u.side(f.RecipientUnitID)}
		if u.smallMembers < analyticsMinMembers && (k.from.kind == analyticsUnitSmall || k.to.kind == analyticsUnitSmall) {
			continue
		}
		sums[k] += f.Count
	}
	out := make([]analyticsFlowBody, 0, len(sums))
	for k, n := range sums {
		out = append(out, analyticsFlowBody{From: u.label(k.from), To: u.label(k.to), Count: n})
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.Count != b.Count {
			return a.Count > b.Count
		}
		if a.From != b.From {
			return a.From.less(b.From)
		}
		return a.To.less(b.To)
	})
	if len(out) > analyticsFlowsMax {
		out = out[:analyticsFlowsMax]
	}
	return out
}

// idle lists the units in scope (all when nil) with enough members of whom no one took part.
func (u *analyticsUnits) idle(scope map[string]bool, participants []string) []analyticsIdleUnitBody {
	active := map[string]bool{}
	for _, id := range participants {
		active[u.org.unitOf(id)] = true
	}
	out := []analyticsIdleUnitBody{}
	for unitID, n := range u.direct {
		if n >= analyticsMinMembers && !active[unitID] && (scope == nil || scope[unitID]) {
			out = append(out, analyticsIdleUnitBody{Name: u.names[unitID], Members: n})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Members != out[j].Members {
			return out[i].Members > out[j].Members
		}
		return out[i].Name < out[j].Name
	})
	return out
}

// list is the units for the picker, by name.
func (u *analyticsUnits) list() []analyticsUnitBody {
	out := make([]analyticsUnitBody, 0, len(u.org.units))
	for _, unit := range u.org.units {
		out = append(out, analyticsUnitBody{ID: unit.ID, Name: unit.Name, ParentID: unit.ParentID})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Name != out[j].Name {
			return out[i].Name < out[j].Name
		}
		return out[i].ID < out[j].ID
	})
	return out
}

// unitNamed finds an active unit of the team. It finds none without org data or for an empty ID.
func (o *orgSnapshot) unitNamed(unitID string) (sqlstore.OrgUnit, bool) {
	if o == nil || unitID == "" {
		return sqlstore.OrgUnit{}, false
	}
	unit, ok := o.units[unitID]
	return unit, ok
}

// analyticsLeaderScope returns the units a leader sees: the scope of their own unit, as in the
// department tab (specs/012-org-adapter). A leader is an active member who holds a duty the team
// counts as a leader's and has an active unit (specs/027-leader-analytics research R1).
func analyticsLeaderScope(org *orgSnapshot, members []string, userID string) (map[string]bool, bool) {
	if org == nil || !org.leaderDuties[org.profiles[userID].DutyID] || org.unitOf(userID) == "" {
		return nil, false
	}
	active := false
	for _, id := range members {
		if id == userID {
			active = true
			break
		}
	}
	if !active {
		return nil, false
	}
	scope := map[string]bool{}
	for _, unitID := range org.scope(userID) {
		scope[unitID] = true
	}
	return scope, true
}

// canViewAnalytics says whether the person sees analytics at all: a team admin, or a leader.
func (p *Plugin) canViewAnalytics(teamID, userID string, admin bool) (bool, error) {
	if admin {
		return true, nil
	}
	org, err := p.readOrgSnapshot(teamID, []string{userID})
	if err != nil || org == nil {
		return false, err
	}
	people, err := p.store.NudgeMembers(teamID)
	if err != nil {
		return false, err
	}
	members := make([]string, 0, len(people))
	for _, m := range people {
		members = append(members, m.UserID)
	}
	_, ok := analyticsLeaderScope(org, members, userID)
	return ok, nil
}
