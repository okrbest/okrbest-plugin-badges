package sqlstore

import (
	"testing"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/stretchr/testify/require"
)

// Tests for the org adapter schema and store (specs/012-org-adapter/data-model.md).

func TestOrgAdapterMigrationAddsRecipientColumns(t *testing.T) {
	s := newTestStore(t)

	recognitionID := model.NewId()
	require.NoError(t, insertRawRecognition(s, recognitionID, "public"))

	_, err := s.db.Exec(`INSERT INTO rr_recognition_recipients (recognition_id, user_id) VALUES ($1, 'u1')`, recognitionID)
	require.NoError(t, err)

	var row struct {
		Relation        string  `db:"relation"`
		SameUnit        *bool   `db:"same_unit"`
		SenderUnitID    *string `db:"sender_unit_id"`
		RecipientUnitID *string `db:"recipient_unit_id"`
	}
	require.NoError(t, s.db.Get(&row,
		`SELECT relation, same_unit, sender_unit_id, recipient_unit_id FROM rr_recognition_recipients WHERE recognition_id = $1`,
		recognitionID))
	require.Equal(t, "unknown", row.Relation, "rows written without a record are unknown")
	require.Nil(t, row.SameUnit)
	require.Nil(t, row.SenderUnitID)
	require.Nil(t, row.RecipientUnitID)

	insertRelation := func(user, relation string) error {
		_, insertErr := s.db.Exec(
			`INSERT INTO rr_recognition_recipients (recognition_id, user_id, relation, same_unit, sender_unit_id, recipient_unit_id)
			 VALUES ($1, $2, $3, true, 'unit-a', 'unit-a')`,
			recognitionID, user, relation)
		return insertErr
	}
	for i, relation := range []string{"up", "down", "peer", "unknown"} {
		require.NoError(t, insertRelation("r"+string(rune('a'+i)), relation), relation)
	}
	require.Error(t, insertRelation("rz", "sideways"), "relation is one of the listed values")
}

func TestOrgAdapterMigrationCreatesLeaderDutiesAndIndexes(t *testing.T) {
	s := newTestStore(t)

	insertDuty := func() error {
		_, err := s.db.Exec(`INSERT INTO rr_leader_duties (team_id, duty_id) VALUES ('t1', 'd1')`)
		return err
	}
	require.NoError(t, insertDuty())
	require.Error(t, insertDuty(), "a duty is listed once per team")

	for _, index := range []string{
		"idx_rr_recognition_recipients_recipient_unit",
		"idx_rr_recognition_recipients_sender_unit",
	} {
		var exists bool
		require.NoError(t, s.db.Get(&exists, "SELECT to_regclass($1) IS NOT NULL", index))
		require.True(t, exists, index)
	}
}

// createCoreOrgTables makes the columns of the host org tables the plugin reads (research R1, R7).
// They live in the test schema, which is dropped with the test. Without kind, the tables match a host
// before its migration 000153.
func createCoreOrgTables(t *testing.T, s *SQLStore, withKind bool) {
	t.Helper()
	kindColumn, dutyColumn := "", ""
	if withKind {
		kindColumn = ", Kind varchar(32) NOT NULL DEFAULT 'position'"
		dutyColumn = ", PrimaryDutyID varchar(26) NOT NULL DEFAULT ''"
	}
	for _, stmt := range []string{
		`CREATE TABLE OrgUnits (ID varchar(26) PRIMARY KEY, TeamID varchar(26) NOT NULL, Code varchar(64) NOT NULL DEFAULT '',
			Name varchar(128) NOT NULL, Type varchar(32) NOT NULL, ParentID varchar(26) NOT NULL DEFAULT '',
			Active boolean NOT NULL DEFAULT true)`,
		`CREATE TABLE PositionDefinitions (ID varchar(26) PRIMARY KEY, TeamID varchar(26) NOT NULL, Code varchar(64) NOT NULL DEFAULT '',
			Name varchar(128) NOT NULL, Rank int NOT NULL DEFAULT 0, Active boolean NOT NULL DEFAULT true` + kindColumn + `)`,
		`CREATE TABLE UserOrgProfiles (TeamID varchar(26) NOT NULL, UserID varchar(26) NOT NULL,
			PrimaryPositionID varchar(26) NOT NULL DEFAULT '', PrimaryOrgUnitID varchar(26) NOT NULL DEFAULT '',
			EffectiveFrom bigint NOT NULL DEFAULT 0, EffectiveTo bigint NOT NULL DEFAULT 0` + dutyColumn + `,
			PRIMARY KEY (TeamID, UserID))`,
	} {
		_, err := s.db.Exec(stmt)
		require.NoError(t, err)
	}
}

func addOrgUnit(t *testing.T, s *SQLStore, id, teamID, name, unitType, parentID string, active bool) {
	t.Helper()
	_, err := s.db.Exec(`INSERT INTO orgunits (id, teamid, name, type, parentid, active) VALUES ($1, $2, $3, $4, $5, $6)`,
		id, teamID, name, unitType, parentID, active)
	require.NoError(t, err)
}

func addPosition(t *testing.T, s *SQLStore, id, teamID, name string, rank int, kind string, active bool) {
	t.Helper()
	_, err := s.db.Exec(`INSERT INTO positiondefinitions (id, teamid, name, rank, kind, active) VALUES ($1, $2, $3, $4, $5, $6)`,
		id, teamID, name, rank, kind, active)
	require.NoError(t, err)
}

func addProfile(t *testing.T, s *SQLStore, teamID, userID, unitID, positionID, dutyID string, effectiveTo int64) {
	t.Helper()
	_, err := s.db.Exec(
		`INSERT INTO userorgprofiles (teamid, userid, primaryorgunitid, primarypositionid, primarydutyid, effectiveto)
		 VALUES ($1, $2, $3, $4, $5, $6)`,
		teamID, userID, unitID, positionID, dutyID, effectiveTo)
	require.NoError(t, err)
}

func TestOrgReadsWithoutCoreTables(t *testing.T) {
	s := newTestStore(t)

	_, err := s.OrgProfiles("t1", []string{"u1"})
	require.ErrorIs(t, err, ErrOrgUnavailable)
	_, err = s.OrgUnits("t1")
	require.ErrorIs(t, err, ErrOrgUnavailable)
	_, err = s.OrgPositions("t1")
	require.ErrorIs(t, err, ErrOrgUnavailable)
}

func TestOrgReadsWithoutKindColumn(t *testing.T) {
	s := newTestStore(t)
	createCoreOrgTables(t, s, false)

	_, err := s.OrgProfiles("t1", []string{"u1"})
	require.ErrorIs(t, err, ErrOrgUnavailable, "a host before 000153 has no duties")
	_, err = s.OrgPositions("t1")
	require.ErrorIs(t, err, ErrOrgUnavailable)
}

func TestOrgUnitsAndPositionsAreTheTeamsActiveOnes(t *testing.T) {
	s := newTestStore(t)
	createCoreOrgTables(t, s, true)

	addOrgUnit(t, s, "div", "t1", "본부", "division", "", true)
	addOrgUnit(t, s, "dev", "t1", "개발팀", "team", "div", true)
	addOrgUnit(t, s, "old", "t1", "옛 팀", "team", "div", false)
	addOrgUnit(t, s, "other", "t2", "다른 팀", "team", "", true)
	addPosition(t, s, "p1", "t1", "부장", 1, "position", true)
	addPosition(t, s, "d1", "t1", "팀장", 0, "duty", true)
	addPosition(t, s, "p9", "t1", "옛 직급", 9, "position", false)
	addPosition(t, s, "px", "t2", "다른 팀 직급", 2, "position", true)

	units, err := s.OrgUnits("t1")
	require.NoError(t, err)
	require.ElementsMatch(t, []OrgUnit{
		{ID: "div", Name: "본부", Type: "division"},
		{ID: "dev", Name: "개발팀", Type: "team", ParentID: "div"},
	}, units)

	positions, err := s.OrgPositions("t1")
	require.NoError(t, err)
	require.ElementsMatch(t, []OrgPosition{
		{ID: "p1", Name: "부장", Rank: 1, Kind: "position"},
		{ID: "d1", Name: "팀장", Rank: 0, Kind: "duty"},
	}, positions)
}

func TestOrgProfilesKeepOnlyValidEntries(t *testing.T) {
	s := newTestStore(t)
	createCoreOrgTables(t, s, true)
	now := model.GetMillis()

	addOrgUnit(t, s, "dev", "t1", "개발팀", "team", "", true)
	addOrgUnit(t, s, "old", "t1", "옛 팀", "team", "", false)
	addOrgUnit(t, s, "other", "t2", "다른 팀", "team", "", true)
	addPosition(t, s, "p1", "t1", "부장", 1, "position", true)
	addPosition(t, s, "p9", "t1", "옛 직급", 9, "position", false)
	addPosition(t, s, "px", "t2", "다른 팀 직급", 2, "position", true)
	addPosition(t, s, "d1", "t1", "팀장", 0, "duty", true)

	addProfile(t, s, "t1", "full", "dev", "p1", "d1", 0)
	addProfile(t, s, "t1", "future", "dev", "p1", "", now+60_000)
	addProfile(t, s, "t1", "ended", "dev", "p1", "d1", now-60_000)
	addProfile(t, s, "t1", "inactive", "old", "p9", "", 0)
	addProfile(t, s, "t1", "foreign", "other", "px", "", 0)
	addProfile(t, s, "t1", "swapped", "dev", "d1", "p1", 0)
	addProfile(t, s, "t2", "full", "other", "px", "", 0)
	addProfile(t, s, "t1", "unasked", "dev", "p1", "", 0)

	profiles, err := s.OrgProfiles("t1", []string{"full", "future", "ended", "inactive", "foreign", "swapped", "missing"})
	require.NoError(t, err)
	require.ElementsMatch(t, []OrgProfile{
		{UserID: "full", UnitID: "dev", PositionID: "p1", DutyID: "d1"},
		{UserID: "future", UnitID: "dev", PositionID: "p1"},
		{UserID: "inactive"},
		{UserID: "foreign"},
		{UserID: "swapped", UnitID: "dev"},
	}, profiles, "ended profiles drop out; inactive, other-team and wrong-kind ids read as empty")

	none, err := s.OrgProfiles("t1", nil)
	require.NoError(t, err)
	require.Empty(t, none)
}

func TestLeaderDutiesAreSavedWithTheSettings(t *testing.T) {
	s := newTestStore(t)

	ids, err := s.LeaderDutyIDs("t1")
	require.NoError(t, err)
	require.Empty(t, ids)

	settings := &TeamRecognitionSettings{TeamID: "t1", Timezone: "UTC", UpdatedBy: "admin", UpdatedAt: 5}
	duties := []string{"d2", "d1", "d2"}
	require.NoError(t, s.SaveTeamRecognitionSettingsWithLeaders(settings, &duties))
	require.NoError(t, s.SaveTeamRecognitionSettingsWithLeaders(
		&TeamRecognitionSettings{TeamID: "t2", Timezone: "UTC", UpdatedBy: "admin", UpdatedAt: 5}, &[]string{"d9"}))

	ids, err = s.LeaderDutyIDs("t1")
	require.NoError(t, err)
	require.Equal(t, []string{"d1", "d2"}, ids, "duplicates count once")
	saved, err := s.GetTeamRecognitionSettings("t1")
	require.NoError(t, err)
	require.Equal(t, "UTC", saved.Timezone)

	settings.Timezone = "Asia/Seoul"
	require.NoError(t, s.SaveTeamRecognitionSettingsWithLeaders(settings, nil))
	ids, err = s.LeaderDutyIDs("t1")
	require.NoError(t, err)
	require.Equal(t, []string{"d1", "d2"}, ids, "nil keeps the leader duties")
	saved, err = s.GetTeamRecognitionSettings("t1")
	require.NoError(t, err)
	require.Equal(t, "Asia/Seoul", saved.Timezone)

	require.NoError(t, s.SaveTeamRecognitionSettingsWithLeaders(settings, &[]string{}))
	ids, err = s.LeaderDutyIDs("t1")
	require.NoError(t, err)
	require.Empty(t, ids, "an empty list clears them")

	other, err := s.LeaderDutyIDs("t2")
	require.NoError(t, err)
	require.Equal(t, []string{"d9"}, other, "another team keeps its own")
}

type recipientRecord struct {
	UserID          string  `db:"user_id"`
	Relation        string  `db:"relation"`
	SameUnit        *bool   `db:"same_unit"`
	SenderUnitID    *string `db:"sender_unit_id"`
	RecipientUnitID *string `db:"recipient_unit_id"`
}

func recipientRecords(t *testing.T, s *SQLStore, recognitionID string) map[string]recipientRecord {
	t.Helper()
	rows := []recipientRecord{}
	require.NoError(t, s.db.Select(&rows,
		`SELECT user_id, relation, same_unit, sender_unit_id, recipient_unit_id
		 FROM rr_recognition_recipients WHERE recognition_id = $1`, recognitionID))
	out := map[string]recipientRecord{}
	for _, r := range rows {
		out[r.UserID] = r
	}
	return out
}

func TestCreateRecognitionStoresRecipientOrg(t *testing.T) {
	s := newTestStore(t)
	yes := true
	dev, ops := "dev", "ops"

	r := newRecognition("team1")
	r.RecipientOrg = map[string]RecipientOrg{
		"u1": {Relation: RelationDown, SameUnit: &yes, SenderUnitID: &dev, RecipientUnitID: &dev},
		"u2": {Relation: RelationPeer, SenderUnitID: &dev},
	}
	require.NoError(t, s.CreateRecognition(r, []string{"u1", "u2", "u3"}, nil))

	rows := recipientRecords(t, s, r.ID)
	require.Equal(t, recipientRecord{UserID: "u1", Relation: "down", SameUnit: &yes, SenderUnitID: &dev, RecipientUnitID: &dev}, rows["u1"])
	require.Equal(t, recipientRecord{UserID: "u2", Relation: "peer", SenderUnitID: &dev}, rows["u2"])
	require.Equal(t, recipientRecord{UserID: "u3", Relation: "unknown"}, rows["u3"], "a recipient without a record is unknown")

	value := addValue(t, s, "team1", "Ownership")
	require.NoError(t, s.UpdateRecognitionContent(r.ID, "edited message", []string{value.ID}))
	require.Equal(t, rows, recipientRecords(t, s, r.ID), "editing keeps the records (FR-011)")

	bad := newRecognition("team1")
	bad.RecipientOrg = map[string]RecipientOrg{"u1": {Relation: "sideways", RecipientUnitID: &ops}}
	require.Error(t, s.CreateRecognition(bad, []string{"u1"}, nil))
}

func TestOrgAdapterMigrationDownAndUp(t *testing.T) {
	s := newTestStore(t)

	recognitionID := model.NewId()
	require.NoError(t, insertRawRecognition(s, recognitionID, "public"))
	_, err := s.db.Exec(`INSERT INTO rr_recognition_recipients (recognition_id, user_id, relation) VALUES ($1, 'u1', 'peer')`, recognitionID)
	require.NoError(t, err)

	down, err := Assets.ReadFile("migrations/000005_org_adapter.down.sql")
	require.NoError(t, err)
	up, err := Assets.ReadFile("migrations/000005_org_adapter.up.sql")
	require.NoError(t, err)

	_, err = s.db.Exec(string(down))
	require.NoError(t, err)
	var exists bool
	require.NoError(t, s.db.Get(&exists, "SELECT to_regclass('rr_leader_duties') IS NOT NULL"))
	require.False(t, exists)
	var n int
	require.NoError(t, s.db.Get(&n,
		`SELECT COUNT(*) FROM information_schema.columns
		 WHERE table_schema = current_schema() AND table_name = 'rr_recognition_recipients'
		   AND column_name IN ('relation', 'same_unit', 'sender_unit_id', 'recipient_unit_id')`))
	require.Zero(t, n, "down removes the four columns")

	_, err = s.db.Exec(string(up))
	require.NoError(t, err)
	var relation string
	require.NoError(t, s.db.Get(&relation, `SELECT relation FROM rr_recognition_recipients WHERE recognition_id = $1`, recognitionID))
	require.Equal(t, "unknown", relation, "rows from before the migration read as unknown")
	require.NoError(t, s.db.Get(&exists, "SELECT to_regclass('rr_leader_duties') IS NOT NULL"))
	require.True(t, exists)
}

func TestSaveSettingsAuditsRewardManagers(t *testing.T) {
	s := newTestStore(t)
	save := func(at int64, managers *[]string, p *PointSettings) {
		t.Helper()
		require.NoError(t, s.SaveTeamRecognitionSettingsWithLeaders(&TeamRecognitionSettings{
			TeamID: "team1", Timezone: "UTC", UpdatedBy: "admin", UpdatedAt: at, RewardManagerIDs: managers, Points: p,
		}, nil))
	}

	save(1, &[]string{"x"}, nil)
	save(2, &[]string{"b", "a", "a"}, nil)
	lines, details := settingsAudit(t, s, "team1")
	require.Len(t, lines, 4, "x added, then a and b added and x removed")
	type change struct{ action, subject string }
	got := []change{}
	for i, l := range lines {
		got = append(got, change{l.Action, l.SubjectID})
		require.Equal(t, "admin", l.ActorID)
		require.Equal(t, map[string]any{}, details[i])
	}
	// Lines of one save share its time; their order among themselves is not fixed.
	require.Equal(t, change{AuditActionRewardManagerAdded, "x"}, got[0])
	require.ElementsMatch(t, []change{
		{AuditActionRewardManagerAdded, "a"},
		{AuditActionRewardManagerAdded, "b"},
		{AuditActionRewardManagerRemoved, "x"},
	}, got[1:])

	// Leaving the managers out of the request, or keeping the same ones, writes nothing.
	save(3, nil, nil)
	save(4, &[]string{"a", "b"}, nil)
	lines, _ = settingsAudit(t, s, "team1")
	require.Len(t, lines, 4)

	// Points and managers in one save: one points line and one line per manager.
	points := DefaultPointSettings()
	points.PerRecipientMax = 50
	save(5, &[]string{"a"}, &points)
	lines, details = settingsAudit(t, s, "team1")
	require.Len(t, lines, 6)
	last := map[string]int{}
	for i := 4; i < 6; i++ {
		last[lines[i].Action] = i
	}
	require.Contains(t, last, AuditActionPointsSettingsChanged)
	require.Equal(t, map[string]any{"changes": map[string]any{
		"per_recipient_max": map[string]any{"from": float64(30), "to": float64(50)},
	}}, details[last[AuditActionPointsSettingsChanged]])
	require.Contains(t, last, AuditActionRewardManagerRemoved)
	require.Equal(t, "b", lines[last[AuditActionRewardManagerRemoved]].SubjectID)

	ids, err := s.RewardManagerIDs("team1")
	require.NoError(t, err)
	require.Equal(t, []string{"a"}, ids)
}

// saveNamed saves the settings with the people named; nil leaves a list out of the request.
func saveNamed(s *SQLStore, at int64, settlement, rewards *[]string) error {
	return s.SaveTeamRecognitionSettingsWithLeaders(&TeamRecognitionSettings{
		TeamID: "team1", Timezone: "UTC", UpdatedBy: "admin", UpdatedAt: at,
		SettlementManagerIDs: settlement, RewardManagerIDs: rewards,
	}, nil)
}

func TestSaveSettingsAuditsSettlementManagers(t *testing.T) {
	s := newTestStore(t)
	type change struct{ action, subject string }
	changes := func() []change {
		lines, details := settingsAudit(t, s, "team1")
		got := []change{}
		for i, l := range lines {
			got = append(got, change{l.Action, l.SubjectID})
			require.Equal(t, AuditCategorySettings, l.Category, "shown under the settings kind (US6/AC3)")
			require.Equal(t, "admin", l.ActorID)
			require.Equal(t, "team_settings", l.EntityType)
			require.Equal(t, map[string]any{}, details[i])
		}
		return got
	}
	managers := func() []string {
		ids, err := s.SettlementManagerIDs("team1")
		require.NoError(t, err)
		return ids
	}

	require.NoError(t, saveNamed(s, 1, &[]string{"x"}, nil))
	require.NoError(t, saveNamed(s, 2, &[]string{"b", "a", "a"}, nil))
	require.Equal(t, []string{"a", "b"}, managers())
	got := changes()
	require.Len(t, got, 4)
	require.Equal(t, change{AuditActionSettlementManagerAdded, "x"}, got[0])
	require.ElementsMatch(t, []change{
		{AuditActionSettlementManagerAdded, "a"},
		{AuditActionSettlementManagerAdded, "b"},
		{AuditActionSettlementManagerRemoved, "x"},
	}, got[1:])

	// The same people, or a request without them, change and write nothing.
	require.NoError(t, saveNamed(s, 3, &[]string{"b", "a"}, nil))
	require.NoError(t, saveNamed(s, 4, nil, nil))
	require.Equal(t, []string{"a", "b"}, managers())
	require.Len(t, changes(), 4)

	// Reward managers changed in the same save have their own lines.
	require.NoError(t, saveNamed(s, 5, &[]string{"a"}, &[]string{"b"}))
	require.ElementsMatch(t, []change{
		{AuditActionSettlementManagerRemoved, "b"},
		{AuditActionRewardManagerAdded, "b"},
	}, changes()[4:])
	rewards, err := s.RewardManagerIDs("team1")
	require.NoError(t, err)
	require.Equal(t, []string{"b"}, rewards)

	// An empty list takes everyone off, in this team only.
	require.NoError(t, s.SaveTeamRecognitionSettingsWithLeaders(&TeamRecognitionSettings{
		TeamID: "team2", Timezone: "UTC", UpdatedBy: "admin", UpdatedAt: 6, SettlementManagerIDs: &[]string{"z"}}, nil))
	require.NoError(t, saveNamed(s, 7, &[]string{}, nil))
	require.Empty(t, managers())
	require.Equal(t, change{AuditActionSettlementManagerRemoved, "a"}, changes()[6])
	others, err := s.SettlementManagerIDs("team2")
	require.NoError(t, err)
	require.Equal(t, []string{"z"}, others)
}

// FR-004: naming someone and recording it happen together or not at all.
func TestSettlementManagersStayWhenTheChangeCannotBeAudited(t *testing.T) {
	s := newTestStore(t)
	require.NoError(t, saveNamed(s, 1, &[]string{"a"}, nil))
	failAuditWrites(t, s)

	require.Error(t, saveNamed(s, 2, &[]string{"b"}, nil))

	ids, err := s.SettlementManagerIDs("team1")
	require.NoError(t, err)
	require.Equal(t, []string{"a"}, ids)
}
