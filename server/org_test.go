package main

import (
	"errors"
	"net/http"
	"slices"
	"sort"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// Tests for the org snapshot, unit scope and relation rules (specs/012-org-adapter/research.md R4).

// testOrg is a team with a division "div" holding the teams "dev" and "ops", and a team "sales"
// outside it. Ranks: 1 senior, 2 middle, 3 junior. Duty "lead" counts as leader; "mentor" does not.
func testOrg(profiles ...sqlstore.OrgProfile) *orgSnapshot {
	return newOrgSnapshot(
		profiles,
		[]sqlstore.OrgUnit{
			{ID: "div", Name: "본부", Type: "division"},
			{ID: "dev", Name: "개발팀", Type: "team", ParentID: "div"},
			{ID: "ops", Name: "운영팀", Type: "team", ParentID: "div"},
			{ID: "sales", Name: "영업팀", Type: "team"},
		},
		[]sqlstore.OrgPosition{
			{ID: "senior", Name: "부장", Rank: 1, Kind: sqlstore.OrgKindPosition},
			{ID: "middle", Name: "과장", Rank: 2, Kind: sqlstore.OrgKindPosition},
			{ID: "junior", Name: "사원", Rank: 3, Kind: sqlstore.OrgKindPosition},
			{ID: "lead", Name: "팀장", Kind: sqlstore.OrgKindDuty},
			{ID: "mentor", Name: "멘토", Kind: sqlstore.OrgKindDuty},
		},
		[]string{"lead"},
	)
}

func member(id, unit, position, duty string) sqlstore.OrgProfile {
	return sqlstore.OrgProfile{UserID: id, UnitID: unit, PositionID: position, DutyID: duty}
}

func TestClassifyRelation(t *testing.T) {
	org := testOrg(
		member("devLead", "dev", "junior", "lead"),
		member("devJunior", "dev", "junior", ""),
		member("devSenior", "dev", "senior", ""),
		member("devMiddle", "dev", "middle", "mentor"),
		member("devLead2", "dev", "middle", "lead"),
		member("divLead", "div", "middle", "lead"),
		member("opsJunior", "ops", "junior", ""),
		member("opsMiddle", "ops", "middle", ""),
		member("salesJunior", "sales", "junior", ""),
		member("noUnit", "", "junior", "lead"),
		member("noPosition", "sales", "", ""),
	)

	for _, tc := range []struct {
		name, sender, recipient, want string
	}{
		{"leader to member", "devLead", "devJunior", sqlstore.RelationDown},
		{"member to leader", "devJunior", "devLead", sqlstore.RelationUp},
		{"leader rule beats rank", "devLead", "devSenior", sqlstore.RelationDown},
		{"division leader to a member below", "divLead", "opsJunior", sqlstore.RelationDown},
		{"member below to division leader", "devSenior", "divLead", sqlstore.RelationUp},
		{"division leader to a team leader below", "divLead", "devLead", sqlstore.RelationDown},
		{"team leader to another team of the division uses rank", "devLead", "opsMiddle", sqlstore.RelationUp},
		{"team leader to the division leader", "devLead", "divLead", sqlstore.RelationUp},
		{"leaders of the same team use rank", "devLead", "devLead2", sqlstore.RelationUp},
		{"a duty that is not a leader duty uses rank", "devMiddle", "devJunior", sqlstore.RelationDown},
		{"rank up", "salesJunior", "devSenior", sqlstore.RelationUp},
		{"rank down", "devSenior", "opsJunior", sqlstore.RelationDown},
		{"same rank", "devJunior", "salesJunior", sqlstore.RelationPeer},
		{"a leader without a unit leads no one", "noUnit", "devJunior", sqlstore.RelationPeer},
		{"no position", "noPosition", "devJunior", sqlstore.RelationUnknown},
		{"no profile", "stranger", "devJunior", sqlstore.RelationUnknown},
	} {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, org.classify(tc.sender, tc.recipient).Relation)
		})
	}
}

func TestClassifyWithOneRankIsUnknown(t *testing.T) {
	org := newOrgSnapshot(
		[]sqlstore.OrgProfile{member("a", "dev", "p1", ""), member("b", "dev", "p2", "")},
		[]sqlstore.OrgUnit{{ID: "dev", Type: "team"}},
		[]sqlstore.OrgPosition{
			{ID: "p1", Rank: 0, Kind: sqlstore.OrgKindPosition},
			{ID: "p2", Rank: 0, Kind: sqlstore.OrgKindPosition},
			{ID: "d", Rank: 5, Kind: sqlstore.OrgKindDuty},
		},
		nil,
	)
	require.Equal(t, sqlstore.RelationUnknown, org.classify("a", "b").Relation,
		"a team whose positions all share one rank has no rank order")
}

func TestClassifyWithoutOrgData(t *testing.T) {
	var org *orgSnapshot
	rec := org.classify("a", "b")
	require.Equal(t, sqlstore.RecipientOrg{Relation: sqlstore.RelationUnknown}, rec)
	require.Empty(t, org.scope("a"))

	empty := newOrgSnapshot(nil, nil, nil, nil)
	require.Equal(t, sqlstore.RecipientOrg{Relation: sqlstore.RelationUnknown}, empty.classify("a", "b"))
}

func TestClassifyRecordsUnits(t *testing.T) {
	org := testOrg(
		member("a", "dev", "junior", ""),
		member("b", "dev", "junior", ""),
		member("c", "ops", "junior", ""),
		member("d", "", "junior", ""),
	)
	yes, no := true, false
	dev, ops := "dev", "ops"

	require.Equal(t, sqlstore.RecipientOrg{Relation: sqlstore.RelationPeer, SameUnit: &yes, SenderUnitID: &dev, RecipientUnitID: &dev},
		org.classify("a", "b"))
	require.Equal(t, sqlstore.RecipientOrg{Relation: sqlstore.RelationPeer, SameUnit: &no, SenderUnitID: &dev, RecipientUnitID: &ops},
		org.classify("a", "c"))
	require.Equal(t, sqlstore.RecipientOrg{Relation: sqlstore.RelationPeer, SenderUnitID: &dev},
		org.classify("a", "d"), "same unit is unknown when one side has no unit")
}

// memOrg is the host org data of a test store. With available false the host has no org tables.
type memOrg struct {
	available    bool
	profiles     []sqlstore.OrgProfile
	units        []sqlstore.OrgUnit
	positions    []sqlstore.OrgPosition
	leaderDuties map[string][]string
	readErr      error
	reads        int
}

func (m *memRecognitionStore) OrgProfiles(teamID string, userIDs []string) ([]sqlstore.OrgProfile, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.org.reads++
	if m.org.readErr != nil {
		return nil, m.org.readErr
	}
	if !m.org.available {
		return nil, sqlstore.ErrOrgUnavailable
	}
	out := []sqlstore.OrgProfile{}
	for _, p := range m.org.profiles {
		for _, id := range userIDs {
			if p.UserID == id {
				out = append(out, p)
			}
		}
	}
	return out, nil
}

func (m *memRecognitionStore) OrgUnits(teamID string) ([]sqlstore.OrgUnit, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.org.reads++
	if !m.org.available {
		return nil, sqlstore.ErrOrgUnavailable
	}
	return append([]sqlstore.OrgUnit{}, m.org.units...), nil
}

func (m *memRecognitionStore) OrgPositions(teamID string) ([]sqlstore.OrgPosition, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.org.reads++
	if !m.org.available {
		return nil, sqlstore.ErrOrgUnavailable
	}
	return append([]sqlstore.OrgPosition{}, m.org.positions...), nil
}

func (m *memRecognitionStore) LeaderDutyIDs(teamID string) ([]string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.org.reads++
	return append([]string{}, m.org.leaderDuties[teamID]...), nil
}

func (m *memRecognitionStore) SaveTeamRecognitionSettingsWithLeaders(s *sqlstore.TeamRecognitionSettings, dutyIDs *[]string) error {
	if err := m.SaveTeamRecognitionSettings(s); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if dutyIDs != nil {
		if m.org.leaderDuties == nil {
			m.org.leaderDuties = map[string][]string{}
		}
		// Like the SQL store: each duty once, sorted.
		seen := map[string]bool{}
		ids := []string{}
		for _, id := range *dutyIDs {
			if !seen[id] {
				seen[id] = true
				ids = append(ids, id)
			}
		}
		sort.Strings(ids)
		m.org.leaderDuties[s.TeamID] = ids
	}
	if s.CelebrationManagerIDs != nil {
		if m.managers == nil {
			m.managers = map[string][]string{}
		}
		// Like the SQL store: each person once, sorted.
		ids := []string{}
		seen := map[string]bool{}
		for _, id := range *s.CelebrationManagerIDs {
			if !seen[id] {
				seen[id] = true
				ids = append(ids, id)
			}
		}
		sort.Strings(ids)
		m.managers[s.TeamID] = ids
	}
	if s.RewardManagerIDs != nil {
		if m.rewardManagers == nil {
			m.rewardManagers = map[string][]string{}
		}
		ids := []string{}
		seen := map[string]bool{}
		for _, id := range *s.RewardManagerIDs {
			if !seen[id] {
				seen[id] = true
				ids = append(ids, id)
			}
		}
		sort.Strings(ids)
		m.rewardManagers[s.TeamID] = ids
	}
	if s.SettlementManagerIDs != nil {
		if m.settlementManagers == nil {
			m.settlementManagers = map[string][]string{}
		}
		ids := slices.Clone(*s.SettlementManagerIDs)
		slices.Sort(ids)
		m.settlementManagers[s.TeamID] = slices.Compact(ids)
	}
	return nil
}

func newOrgTestPlugin(org memOrg) (*Plugin, *memRecognitionStore) {
	mem := &memRecognitionStore{settings: map[string]sqlstore.TeamRecognitionSettings{}, org: org}
	return &Plugin{store: mem}, mem
}

func TestReadOrgSnapshot(t *testing.T) {
	org := memOrg{
		available:    true,
		profiles:     []sqlstore.OrgProfile{member("a", "dev", "senior", "lead"), member("b", "dev", "junior", "")},
		units:        []sqlstore.OrgUnit{{ID: "dev", Type: "team"}},
		positions:    []sqlstore.OrgPosition{{ID: "senior", Rank: 1, Kind: "position"}, {ID: "junior", Rank: 2, Kind: "position"}, {ID: "lead", Kind: "duty"}},
		leaderDuties: map[string][]string{"t1": {"lead"}},
	}

	t.Run("reads four times", func(t *testing.T) {
		p, mem := newOrgTestPlugin(org)
		snap, err := p.readOrgSnapshot("t1", []string{"a", "b"})
		require.NoError(t, err)
		require.NotNil(t, snap)
		require.Equal(t, sqlstore.RelationDown, snap.classify("a", "b").Relation)
		require.Equal(t, 4, mem.org.reads)
	})

	t.Run("no org tables stops after the first read", func(t *testing.T) {
		p, mem := newOrgTestPlugin(memOrg{})
		snap, err := p.readOrgSnapshot("t1", []string{"a"})
		require.NoError(t, err)
		require.Nil(t, snap)
		require.Equal(t, 1, mem.org.reads)
	})

	t.Run("flag off reads nothing", func(t *testing.T) {
		for _, value := range []string{"false", "FALSE", "0", "f"} {
			t.Setenv(orgFeatureFlagEnv, value)
			p, mem := newOrgTestPlugin(org)
			snap, err := p.readOrgSnapshot("t1", []string{"a"})
			require.NoError(t, err)
			require.Nil(t, snap, value)
			require.Zero(t, mem.org.reads, value)
		}
	})

	t.Run("flag on or unreadable keeps org data", func(t *testing.T) {
		for _, value := range []string{"true", "", "maybe"} {
			t.Setenv(orgFeatureFlagEnv, value)
			p, _ := newOrgTestPlugin(org)
			snap, err := p.readOrgSnapshot("t1", []string{"a"})
			require.NoError(t, err)
			require.NotNil(t, snap, value)
		}
	})

	t.Run("other errors are returned", func(t *testing.T) {
		failing := org
		failing.readErr = errors.New("connection lost")
		p, _ := newOrgTestPlugin(failing)
		_, err := p.readOrgSnapshot("t1", []string{"a"})
		require.Error(t, err)
	})
}

func TestUnitScope(t *testing.T) {
	org := testOrg(
		member("divMember", "div", "", ""),
		member("devMember", "dev", "", ""),
		member("none", "", "", ""),
	)
	require.ElementsMatch(t, []string{"div", "dev", "ops"}, org.scope("divMember"), "a division covers its units")
	require.Equal(t, []string{"dev"}, org.scope("devMember"))
	require.Empty(t, org.scope("none"))
	require.Empty(t, org.scope("stranger"))

	nested := newOrgSnapshot(
		[]sqlstore.OrgProfile{member("m", "top", "", "")},
		[]sqlstore.OrgUnit{
			{ID: "top", Type: "division"},
			{ID: "sub", Type: "division", ParentID: "top"},
			{ID: "leaf", Type: "team", ParentID: "sub"},
		},
		nil, nil,
	)
	require.ElementsMatch(t, []string{"top", "sub", "leaf"}, nested.scope("m"), "the scope reaches every level")

	cyclic := newOrgSnapshot(
		[]sqlstore.OrgProfile{member("m", "a", "", "")},
		[]sqlstore.OrgUnit{
			{ID: "a", Type: "division", ParentID: "b"},
			{ID: "b", Type: "division", ParentID: "a"},
		},
		nil, nil,
	)
	require.ElementsMatch(t, []string{"a", "b"}, cyclic.scope("m"), "a cycle ends")
}

// Tests for GET /org/me (specs/012-org-adapter/contracts/api.md).
func TestOrgMeAPI(t *testing.T) {
	env := newRecognitionEnv(t)
	path := "/org/me?team_id=" + rrTeam
	org := memOrg{
		available: true,
		profiles:  []sqlstore.OrgProfile{{UserID: rrMember, UnitID: "dev"}},
		units:     []sqlstore.OrgUnit{{ID: "dev", Name: "개발팀", Type: "department"}},
	}

	requireRecognitionError(t, env.do(http.MethodGet, "/org/me?team_id=team", rrMember, nil), http.StatusBadRequest, "rr.request.invalid", "")
	requireRecognitionError(t, env.do(http.MethodGet, path, rrOutsider, nil), http.StatusForbidden, "rr.forbidden", "")

	rec := env.do(http.MethodGet, path, rrMember, nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.JSONEq(t, `{"available": false, "unit": null}`, rec.Body.String(), "no org data")

	env.mem.org = org
	rec = env.do(http.MethodGet, path, rrMember, nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.JSONEq(t, `{"available": true, "unit": {"id": "dev", "name": "개발팀", "type": "department"}}`, rec.Body.String())

	rec = env.do(http.MethodGet, path, rrAdmin, nil)
	require.JSONEq(t, `{"available": true, "unit": null}`, rec.Body.String(), "no profile")

	env.mem.org.profiles = []sqlstore.OrgProfile{{UserID: rrMember, UnitID: "gone"}}
	rec = env.do(http.MethodGet, path, rrMember, nil)
	require.JSONEq(t, `{"available": true, "unit": null}`, rec.Body.String(), "an inactive unit is no unit")
	env.mem.org = org

	t.Setenv(orgFeatureFlagEnv, "false")
	rec = env.do(http.MethodGet, path, rrMember, nil)
	require.JSONEq(t, `{"available": false, "unit": null}`, rec.Body.String(), "org turned off")
	t.Setenv(orgFeatureFlagEnv, "true")

	env.allowLogs()
	failing := org
	failing.readErr = errors.New("connection lost")
	env.mem.org = failing
	require.Equal(t, http.StatusInternalServerError, env.do(http.MethodGet, path, rrMember, nil).Code)
}
