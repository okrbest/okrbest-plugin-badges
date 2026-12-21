package main

import (
	"errors"
	"sort"
	"sync"
	"testing"
	"time"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/larkox/mattermost-plugin-badges/badgesmodel"
	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// memAwards keeps award programs in memory with the semantics of the SQL store.
type memAwards struct {
	mu       sync.Mutex
	programs []*sqlstore.AwardProgram
	cycles   []*sqlstore.AwardCycle
	// nominations are in the order they were made.
	nominations []*sqlstore.Nomination
	winners     []*sqlstore.AwardWinner
	// votes are one per voter and cycle (specs/024-award-voting).
	votes []*sqlstore.AwardVote
	// endedVoteOpen plays a database clock that still has the vote open (review finding 1).
	endedVoteOpen bool
	// bonuses are the winners paid a bonus, as the ledger would have them.
	bonuses []*sqlstore.AwardWinner
	// failPosted fails recording that a card is out.
	failPosted error
	// changes makes that many program updates fail as if a cycle had opened meanwhile.
	changes int
}

func cloneAwardProgram(p *sqlstore.AwardProgram) *sqlstore.AwardProgram {
	c := *p
	c.CommitteeIDs = append([]string{}, p.CommitteeIDs...)
	sort.Strings(c.CommitteeIDs)
	return &c
}

func (m *memRecognitionStore) AwardPrograms(teamID string) ([]*sqlstore.AwardProgram, error) {
	m.awards.mu.Lock()
	defer m.awards.mu.Unlock()
	out := []*sqlstore.AwardProgram{}
	for _, active := range []bool{true, false} {
		for _, p := range m.awards.programs {
			if p.TeamID == teamID && p.Active == active {
				out = append(out, cloneAwardProgram(p))
			}
		}
	}
	return out, nil
}

func (m *memAwards) program(teamID, id string) *sqlstore.AwardProgram {
	for _, p := range m.programs {
		if p.ID == id && p.TeamID == teamID {
			return p
		}
	}
	return nil
}

func (m *memRecognitionStore) AwardProgram(teamID, id string) (*sqlstore.AwardProgram, error) {
	m.awards.mu.Lock()
	defer m.awards.mu.Unlock()
	if p := m.awards.program(teamID, id); p != nil {
		return cloneAwardProgram(p), nil
	}
	return nil, sqlstore.ErrAwardNotFound
}

func (m *memRecognitionStore) CreateAwardProgram(p sqlstore.AwardProgram) error {
	m.awards.mu.Lock()
	defer m.awards.mu.Unlock()
	p.Active = true
	m.awards.programs = append(m.awards.programs, cloneAwardProgram(&p))
	return nil
}

func (m *memRecognitionStore) UpdateAwardProgram(p sqlstore.AwardProgram, wasOpened int) error {
	m.awards.mu.Lock()
	defer m.awards.mu.Unlock()
	old := m.awards.program(p.TeamID, p.ID)
	switch {
	case old == nil:
		return sqlstore.ErrAwardNotFound
	case !old.Active:
		return sqlstore.ErrAwardEnded
	case old.Opened != wasOpened || m.awards.changes > 0:
		m.awards.changes--
		return sqlstore.ErrAwardChanged
	}
	*old = *cloneAwardProgram(&p)
	return nil
}

func (m *memRecognitionStore) ChangeAwardCommittee(teamID, programID string, committeeIDs []string, by string, at int64) error {
	m.awards.mu.Lock()
	defer m.awards.mu.Unlock()
	p := m.awards.program(teamID, programID)
	if p == nil {
		return sqlstore.ErrAwardNotFound
	}
	for _, c := range m.awards.cycles {
		if c.ProgramID == programID && c.Status == sqlstore.AwardOpen {
			p.CommitteeIDs, p.UpdatedBy, p.UpdatedAt = append([]string(nil), committeeIDs...), by, at
			return nil
		}
	}
	return sqlstore.ErrAwardEnded
}

func (m *memRecognitionStore) EndAwardProgram(teamID, id, by string, at int64) error {
	m.awards.mu.Lock()
	defer m.awards.mu.Unlock()
	p := m.awards.program(teamID, id)
	if p == nil {
		return sqlstore.ErrAwardNotFound
	}
	if p.Active {
		p.Active, p.UpdatedBy, p.UpdatedAt = false, by, at
	}
	return nil
}

func (m *memRecognitionStore) OpenAwardCycle(p sqlstore.AwardProgram, dates sqlstore.AwardCycleDates, at int64) (bool, error) {
	m.awards.mu.Lock()
	defer m.awards.mu.Unlock()
	now := m.awards.program(p.TeamID, p.ID)
	if now == nil || !now.Active || now.Opened != p.Opened || now.Cadence != p.Cadence || now.StartOn != p.StartOn || now.EndOn != p.EndOn {
		return false, nil
	}
	// As the SQL store, the caller must have read the program's vote (specs/024-award-voting).
	if (now.VoteDays == nil) != (p.VoteDays == nil) || (now.VoteDays != nil && *now.VoteDays != *p.VoteDays) || (now.VoteDays != nil) != (dates.VoteUntil != nil) {
		return false, nil
	}
	now.Opened = dates.Opened
	m.awards.cycles = append(m.awards.cycles, &sqlstore.AwardCycle{
		ID: model.NewId(), ProgramID: p.ID, TeamID: p.TeamID, Name: now.Name, Description: now.Description, ScopeUnitID: now.ScopeUnitID,
		BadgeID: now.BadgeID, StartsOn: dates.StartsOn, EndsOn: dates.EndsOn, NominateUntil: dates.NominateUntil,
		Status: sqlstore.AwardOpen, CreatedAt: at, VoteUntil: dates.VoteUntil, BonusPoints: now.BonusPoints,
	})
	return true, nil
}

// awardCycles returns copies of the cycles keep selects.
func (m *memRecognitionStore) awardCycles(keep func(*sqlstore.AwardCycle) bool) []*sqlstore.AwardCycle {
	m.awards.mu.Lock()
	defer m.awards.mu.Unlock()
	out := []*sqlstore.AwardCycle{}
	for _, c := range m.awards.cycles {
		if keep(c) {
			one := *c
			for _, n := range m.awards.nominations {
				if n.CycleID == c.ID {
					one.Nominations++
				}
			}
			out = append(out, &one)
		}
	}
	return out
}

func (m *memRecognitionStore) OpenAwardCycles(teamID string) ([]*sqlstore.AwardCycle, error) {
	out := m.awardCycles(func(c *sqlstore.AwardCycle) bool { return c.TeamID == teamID && c.Status == sqlstore.AwardOpen })
	sort.SliceStable(out, func(i, j int) bool { return out[i].NominateUntil < out[j].NominateUntil })
	return out, nil
}

func (m *memRecognitionStore) AwardProgramCycles(teamID string) ([]*sqlstore.AwardCycle, error) {
	last := map[string]string{}
	for _, c := range m.awardCycles(func(c *sqlstore.AwardCycle) bool { return c.Status != sqlstore.AwardOpen }) {
		last[c.ProgramID] = c.ID
	}
	return m.awardCycles(func(c *sqlstore.AwardCycle) bool {
		return c.TeamID == teamID && (c.Status == sqlstore.AwardOpen || last[c.ProgramID] == c.ID)
	}), nil
}

func (m *memRecognitionStore) AwardCycle(id string) (*sqlstore.AwardCycle, error) {
	out := m.awardCycles(func(c *sqlstore.AwardCycle) bool { return c.ID == id })
	if len(out) == 0 {
		return nil, sqlstore.ErrAwardNotFound
	}
	return out[0], nil
}

func (m *memAwards) step(cycleID, step string) **int64 {
	for _, c := range m.cycles {
		if c.ID == cycleID {
			return map[string]**int64{
				sqlstore.AwardStepAnnounced: &c.AnnouncedAt, sqlstore.AwardStepReminded: &c.RemindedAt, sqlstore.AwardStepNotified: &c.NotifiedAt,
				sqlstore.AwardStepVoteAnnounced: &c.VoteAnnouncedAt,
			}[step]
		}
	}
	return nil
}

func (m *memRecognitionStore) ClaimAwardStep(cycleID, step string, at int64) (bool, error) {
	m.awards.mu.Lock()
	defer m.awards.mu.Unlock()
	v := m.awards.step(cycleID, step)
	if *v != nil {
		return false, nil
	}
	*v = &at
	return true, nil
}

func (m *memRecognitionStore) ReleaseAwardStep(cycleID, step string) error {
	m.awards.mu.Lock()
	defer m.awards.mu.Unlock()
	*m.awards.step(cycleID, step) = nil
	return nil
}

// nominating checks that the cycle takes nominations, as the SQL store does with its own clock.
func (m *memAwards) nominating(cycleID string) error {
	for _, c := range m.cycles {
		if c.ID == cycleID {
			if c.Status != sqlstore.AwardOpen || notificationNow().UnixMilli() >= c.NominateUntil {
				return sqlstore.ErrAwardClosed
			}
			return nil
		}
	}
	return sqlstore.ErrAwardNotFound
}

// withdraw removes the person's nomination and returns it, if any.
func (m *memAwards) withdraw(cycleID, nominatorID string) *sqlstore.Nomination {
	for i, n := range m.nominations {
		if n.CycleID == cycleID && n.NominatorID == nominatorID {
			m.nominations = append(m.nominations[:i:i], m.nominations[i+1:]...)
			return n
		}
	}
	return nil
}

func (m *memRecognitionStore) SaveNomination(n sqlstore.Nomination) error {
	m.awards.mu.Lock()
	defer m.awards.mu.Unlock()
	if err := m.awards.nominating(n.CycleID); err != nil {
		return err
	}
	n.CreatedAt = n.UpdatedAt
	if old := m.awards.withdraw(n.CycleID, n.NominatorID); old != nil && old.NomineeID == n.NomineeID {
		n.CreatedAt = old.CreatedAt
	}
	m.awards.nominations = append(m.awards.nominations, &n)
	return nil
}

func (m *memRecognitionStore) DeleteNomination(cycleID, nominatorID string) error {
	m.awards.mu.Lock()
	defer m.awards.mu.Unlock()
	if err := m.awards.nominating(cycleID); err != nil {
		return err
	}
	m.awards.withdraw(cycleID, nominatorID)
	return nil
}

func (m *memRecognitionStore) NominationsBy(nominatorID string, cycleIDs []string) (map[string]*sqlstore.Nomination, error) {
	m.awards.mu.Lock()
	defer m.awards.mu.Unlock()
	out := map[string]*sqlstore.Nomination{}
	for _, n := range m.awards.nominations {
		for _, id := range cycleIDs {
			if n.CycleID == id && n.NominatorID == nominatorID {
				one := *n
				out[id] = &one
			}
		}
	}
	return out, nil
}

func (m *memRecognitionStore) AwardNominations(cycleID string) ([]*sqlstore.Nomination, error) {
	m.awards.mu.Lock()
	defer m.awards.mu.Unlock()
	out := []*sqlstore.Nomination{}
	count, first := map[string]int{}, map[string]int64{}
	for _, n := range m.awards.nominations {
		if n.CycleID != cycleID {
			continue
		}
		one := *n
		out = append(out, &one)
		if count[n.NomineeID]++; count[n.NomineeID] == 1 {
			first[n.NomineeID] = n.CreatedAt
		}
		first[n.NomineeID] = min(first[n.NomineeID], n.CreatedAt)
	}
	at := map[string]int{}
	for i, n := range out {
		if _, ok := at[n.NomineeID]; !ok {
			at[n.NomineeID] = i
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i].NomineeID, out[j].NomineeID
		switch {
		case count[a] != count[b]:
			return count[a] > count[b]
		case first[a] != first[b]:
			return first[a] < first[b]
		}
		return at[a] < at[b]
	})
	return out, nil
}

func (m *memRecognitionStore) DecideAwardCycle(cycleID, by string, winnerIDs []string, at int64) error {
	m.awards.mu.Lock()
	defer m.awards.mu.Unlock()
	switch err := m.awards.nominating(cycleID); {
	case err == nil:
		return sqlstore.ErrAwardStillOpen
	case !errors.Is(err, sqlstore.ErrAwardClosed):
		return err
	}
	c := m.awards.cycle(cycleID)
	if c.Status != sqlstore.AwardOpen {
		return sqlstore.ErrAwardDecided
	}
	if c.VoteUntil != nil && notificationNow().UnixMilli() < *c.VoteUntil {
		return sqlstore.ErrAwardStillOpen
	}
	nominated := map[string]bool{}
	for _, n := range m.awards.nominations {
		if n.CycleID == cycleID {
			nominated[n.NomineeID] = true
		}
	}
	winners := []*sqlstore.AwardWinner{}
	for _, id := range winnerIDs {
		if !nominated[id] {
			return sqlstore.ErrAwardWinnersInvalid
		}
		nominated[id] = false
		winners = append(winners, &sqlstore.AwardWinner{CycleID: cycleID, UserID: id, RecognitionID: model.NewId()})
	}
	if c.BonusPoints > 0 && m.pointsOn(c.TeamID) {
		for _, w := range winners {
			w.BonusPoints = c.BonusPoints
		}
		m.awards.bonuses = append(m.awards.bonuses, winners...)
	}
	c.Status = sqlstore.AwardNoAward
	if len(winners) > 0 {
		c.Status = sqlstore.AwardDecided
	}
	c.DecidedBy, c.DecidedAt = &by, &at
	m.awards.winners = append(m.awards.winners, winners...)
	return nil
}

func (m *memRecognitionStore) CloseEmptyAwardCycle(cycleID string, at int64) (bool, error) {
	m.awards.mu.Lock()
	defer m.awards.mu.Unlock()
	if err := m.awards.nominating(cycleID); !errors.Is(err, sqlstore.ErrAwardClosed) {
		return false, err
	}
	for _, n := range m.awards.nominations {
		if n.CycleID == cycleID {
			return false, nil
		}
	}
	c := m.awards.cycle(cycleID)
	if c.Status != sqlstore.AwardOpen {
		return false, nil
	}
	c.Status, c.DecidedAt = sqlstore.AwardNoAward, &at
	return true, nil
}

func (m *memRecognitionStore) AwardWinners(cycleIDs []string) ([]*sqlstore.AwardWinner, error) {
	m.awards.mu.Lock()
	defer m.awards.mu.Unlock()
	out := []*sqlstore.AwardWinner{}
	for _, w := range m.awards.winners {
		for _, id := range cycleIDs {
			if w.CycleID == id {
				one := *w
				out = append(out, &one)
			}
		}
	}
	return out, nil
}

func (m *memRecognitionStore) FinishedAwardCycles(teamID string, all bool, userID string, limit int) ([]*sqlstore.AwardCycle, error) {
	out := m.awardCycles(func(c *sqlstore.AwardCycle) bool {
		if c.TeamID != teamID || c.Status == sqlstore.AwardOpen {
			return false
		}
		mine := false
		for _, id := range m.awards.program(teamID, c.ProgramID).CommitteeIDs {
			mine = mine || id == userID
		}
		return all || mine || c.Status == sqlstore.AwardDecided
	})
	sort.SliceStable(out, func(i, j int) bool { return *out[i].DecidedAt > *out[j].DecidedAt })
	return out[:min(len(out), limit)], nil
}

// AwardWinners adds where each card is, which the recognitions know.
func (m *memCardStore) AwardWinners(cycleIDs []string) ([]*sqlstore.AwardWinner, error) {
	winners, err := m.memRecognitionStore.AwardWinners(cycleIDs)
	for _, w := range winners {
		if r := m.recognitions[w.RecognitionID]; r != nil && r.PostMissingAt == nil {
			w.PostID = r.PostID
		}
	}
	return winners, err
}

func (m *memRecognitionStore) UnpostedAwardCycles(teamID string) ([]*sqlstore.AwardCycle, error) {
	waiting := map[string]bool{}
	m.awards.mu.Lock()
	for _, w := range m.awards.winners {
		waiting[w.CycleID] = waiting[w.CycleID] || w.PostedAt == nil
	}
	m.awards.mu.Unlock()
	return m.awardCycles(func(c *sqlstore.AwardCycle) bool { return c.TeamID == teamID && waiting[c.ID] }), nil
}

func (m *memRecognitionStore) MarkAwardPosted(recognitionID string, at int64) error {
	m.awards.mu.Lock()
	defer m.awards.mu.Unlock()
	if m.awards.failPosted != nil {
		return m.awards.failPosted
	}
	for _, w := range m.awards.winners {
		if w.RecognitionID == recognitionID && w.PostedAt == nil {
			w.PostedAt = &at
		}
	}
	return nil
}

func (m *memRecognitionStore) RecognitionAward(recognitionID string) (string, error) {
	m.awards.mu.Lock()
	defer m.awards.mu.Unlock()
	for _, w := range m.awards.winners {
		if w.RecognitionID == recognitionID {
			return m.awards.cycle(w.CycleID).Name, nil
		}
	}
	return "", nil
}

func (m *memRecognitionStore) RecognitionBadgeGiven(string, string) (bool, error) { return false, nil }

func (m *memCardStore) RecognitionBadgeGiven(recognitionID, userID string) (bool, error) {
	for _, g := range m.grants {
		if g.recognitionID == recognitionID && g.userID == userID {
			return true, nil
		}
	}
	return false, nil
}

func (m *memAwards) cycle(id string) *sqlstore.AwardCycle {
	for _, c := range m.cycles {
		if c.ID == id {
			return c
		}
	}
	return nil
}

// Award badges of the tests: an admin may give awBadge.
const (
	awBadge      = "awardbadgeaaaaaaaaaaaaaaaa"
	awOtherBadge = "otherbadgeaaaaaaaaaaaaaaaa"
	// awDivision has awUnit below it; awElsewhere is on its own.
	awDivision  = "divisionaaaaaaaaaaaaaaaaaa"
	awUnit      = "unitaaaaaaaaaaaaaaaaaaaaaa"
	awElsewhere = "elsewhereaaaaaaaaaaaaaaaaa"
)

func awardUnitsOrg() memOrg {
	return memOrg{available: true, units: []sqlstore.OrgUnit{
		{ID: awUnit, Name: "플랫폼팀", Type: "team", ParentID: awDivision},
		{ID: awDivision, Name: "개발본부", Type: "division"},
		{ID: awElsewhere, Name: "영업팀", Type: "team"},
	}}
}

// awardEnv is rrTeam in Seoul, posting in chPublic, with a clock the test sets.
type awardEnv struct {
	*cardEnv
	seoul *time.Location
	now   time.Time
	// failPosts makes posts in these channels ("dm-<user>" for a DM) fail.
	failPosts map[string]bool
	badges    map[badgesmodel.BadgeID]*badgesmodel.Badge
}

func newAwardEnv(t *testing.T) *awardEnv {
	t.Helper()
	seoul, err := time.LoadLocation("Asia/Seoul")
	require.NoError(t, err)
	env := &awardEnv{cardEnv: newCardEnv(t), seoul: seoul, failPosts: map[string]bool{}}
	env.saveChannel(chPublic)
	env.api.On("GetUser", "bot").Return(&model.User{Id: "bot", Username: "badges", IsBot: true}, nil).Maybe()
	for _, id := range []string{rrMember, rrAdmin, sdJunho, sdSora} {
		env.channelAccess(chPublic, id, true, true)
	}
	create := env.flow.posts
	env.api.ExpectedCalls = removeCalls(env.api.ExpectedCalls, "CreatePost")
	env.api.On("CreatePost", mock.Anything).Return(func(post *model.Post) *model.Post {
		env.mu.Lock()
		defer env.mu.Unlock()
		if env.failPosts[post.ChannelId] {
			return nil
		}
		created := post.Clone()
		created.Id = model.NewId()
		*create = append(*create, created)
		return created
	}, func(post *model.Post) *model.AppError {
		env.mu.Lock()
		defer env.mu.Unlock()
		if env.failPosts[post.ChannelId] {
			return model.NewAppError("CreatePost", "app.post.save.app_error", nil, "", 500)
		}
		return nil
	}).Maybe()
	previous := notificationNow
	notificationNow = func() time.Time {
		env.mu.Lock()
		defer env.mu.Unlock()
		return env.now
	}
	t.Cleanup(func() { notificationNow = previous })
	env.at("2027-01-01", 9)
	for _, id := range []string{sdJunho, sdSora, sdGuest, sdInactive, sdBot} {
		for _, team := range []string{rrTeam, rrOtherTeamID} {
			env.api.On("HasPermissionToTeam", id, team, model.PermissionManageTeam).Return(false).Maybe()
		}
	}
	// The team admin made awBadge; the other badge is someone else's.
	badges := map[badgesmodel.BadgeID]*badgesmodel.Badge{
		awBadge:      {ID: awBadge, Name: "이달의 동료", Image: "trophy", ImageType: badgesmodel.ImageTypeEmoji, Type: "type1", CreatedBy: rrAdmin},
		awOtherBadge: {ID: awOtherBadge, Name: "남의 배지", Image: "star", ImageType: badgesmodel.ImageTypeEmoji, Type: "type1", CreatedBy: rrMember},
	}
	env.flowEnv.store.getRawBadges = func() ([]*badgesmodel.Badge, error) {
		return []*badgesmodel.Badge{badges[awBadge], badges[awOtherBadge]}, nil
	}
	env.flowEnv.store.getRawTypes = func() (badgesmodel.BadgeTypeList, error) {
		return badgesmodel.BadgeTypeList{{ID: "type1", CreatedBy: "nobody"}}, nil
	}
	env.flowEnv.store.getTypeSubscriptions = func(badgesmodel.BadgeType) ([]string, error) { return nil, nil }
	env.badges = badges
	env.flowEnv.store.getBadge = func(id badgesmodel.BadgeID) (*badgesmodel.Badge, error) {
		if b := badges[id]; b != nil {
			return b, nil
		}
		return nil, sqlstore.ErrBadgeNotFound
	}
	return env
}

// at sets the clock to the hour of a day in Seoul.
func (e *awardEnv) at(day string, hour int) {
	e.t.Helper()
	d, err := parseCivilDate(day)
	require.NoError(e.t, err)
	e.mu.Lock()
	defer e.mu.Unlock()
	e.now = time.Date(d.Year, d.Month, d.Day, hour, 0, 0, 0, e.seoul)
}

func (e *awardEnv) failPost(channel string, fail bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.failPosts[channel] = fail
}

// addProgram stores a monthly program of January 1 to 10, changed by edit when given.
func (e *awardEnv) addProgram(edit func(*sqlstore.AwardProgram)) *sqlstore.AwardProgram {
	e.t.Helper()
	p := sqlstore.AwardProgram{
		ID: model.NewId(), TeamID: rrTeam, Name: "이달의 동료", Description: "서로 도운 동료", Cadence: sqlstore.AwardMonthly,
		StartOn: "2027-01-01", EndOn: "2027-01-10", BadgeID: awBadge, CreatedBy: rrAdmin, CreatedAt: 1, UpdatedBy: rrAdmin, UpdatedAt: 1,
		CommitteeIDs: []string{sdJunho},
	}
	if edit != nil {
		edit(&p)
	}
	require.NoError(e.t, e.mem.CreateAwardProgram(p))
	return &p
}

// awardPosts are the messages of the award posts in a channel.
func (e *awardEnv) awardPosts(channelID string) []string {
	out := []string{}
	for _, post := range e.flow.postsIn(channelID) {
		if post.Type == awardCyclePostType {
			out = append(out, post.Message)
		}
	}
	return out
}
