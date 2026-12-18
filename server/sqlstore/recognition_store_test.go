package sqlstore

import (
	"fmt"
	"sync"
	"testing"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/stretchr/testify/require"
)

func insertRawValue(s *SQLStore, teamID, name string, order int) error {
	_, err := s.db.Exec(
		`INSERT INTO rr_values (id, team_id, name, sort_order, created_by, created_at, updated_by, updated_at)
		 VALUES ($1, $2, $3, $4, 'u', 1, 'u', 1)`,
		model.NewId(), teamID, name, order,
	)
	return err
}

func TestRecognitionMigrationCreatesTables(t *testing.T) {
	s := newTestStore(t)

	for _, table := range []string{"rr_team_settings", "rr_values"} {
		var n int
		require.NoError(t, s.db.Get(&n, "SELECT COUNT(*) FROM "+table), table)
	}

	teamID := model.NewId()
	require.NoError(t, insertRawValue(s, teamID, "Ownership", 0))
	require.Error(t, insertRawValue(s, teamID, " ownership ", 1), "names differing only in case and outer spaces must collide")
	require.NoError(t, insertRawValue(s, model.NewId(), "Ownership", 0), "another team may use the same name")
}

func TestRecognitionMigrationDownAndUp(t *testing.T) {
	s := newTestStore(t)

	// Later migrations reference rr_values, so roll them back first as morph would.
	rollBackLater(t, s, "000004_recognition_cards", "000003_recognitions")

	down, err := Assets.ReadFile("migrations/000002_recognition_foundation.down.sql")
	require.NoError(t, err)
	up, err := Assets.ReadFile("migrations/000002_recognition_foundation.up.sql")
	require.NoError(t, err)

	_, err = s.db.Exec(string(down))
	require.NoError(t, err)
	var exists bool
	require.NoError(t, s.db.Get(&exists, "SELECT to_regclass('rr_values') IS NOT NULL"))
	require.False(t, exists)

	_, err = s.db.Exec(string(up))
	require.NoError(t, err)
	require.NoError(t, s.db.Get(&exists, "SELECT to_regclass('rr_values') IS NOT NULL"))
	require.True(t, exists)
}

// rollBackLater applies the down migrations of later steps, newest first, as morph would
// before rolling back an earlier step.
func rollBackLater(t *testing.T, s *SQLStore, names ...string) {
	t.Helper()
	for _, name := range names {
		down, err := Assets.ReadFile("migrations/" + name + ".down.sql")
		require.NoError(t, err)
		_, err = s.db.Exec(string(down))
		require.NoError(t, err, name)
	}
}

func TestTeamSettingsDefaultsWhenUnset(t *testing.T) {
	s := newTestStore(t)

	got, err := s.GetTeamRecognitionSettings("team1")
	require.NoError(t, err)
	weekly := DefaultWeeklySettings()
	points := DefaultPointSettings()
	require.Equal(t, &TeamRecognitionSettings{TeamID: "team1", Timezone: DefaultRecognitionTimezone, Weekly: &weekly, Points: &points}, got)
	require.Equal(t, "Asia/Seoul", DefaultRecognitionTimezone)
}

func TestTeamSettingsSaveAndUpdate(t *testing.T) {
	s := newTestStore(t)
	channelID := model.NewId()

	require.NoError(t, s.SaveTeamRecognitionSettings(&TeamRecognitionSettings{
		TeamID: "team1", RecognitionChannelID: &channelID, Timezone: "Europe/Berlin", UpdatedBy: "u1", UpdatedAt: 100,
	}))
	got, err := s.GetTeamRecognitionSettings("team1")
	require.NoError(t, err)
	weekly := DefaultWeeklySettings()
	points := DefaultPointSettings()
	require.Equal(t, &TeamRecognitionSettings{
		TeamID: "team1", RecognitionChannelID: &channelID, Timezone: "Europe/Berlin", UpdatedBy: "u1", UpdatedAt: 100, Weekly: &weekly, Points: &points,
	}, got)

	// Saving again replaces both fields; a nil channel clears it.
	require.NoError(t, s.SaveTeamRecognitionSettings(&TeamRecognitionSettings{
		TeamID: "team1", Timezone: "UTC", UpdatedBy: "u2", UpdatedAt: 200,
	}))
	got, err = s.GetTeamRecognitionSettings("team1")
	require.NoError(t, err)
	require.Equal(t, &TeamRecognitionSettings{TeamID: "team1", Timezone: "UTC", UpdatedBy: "u2", UpdatedAt: 200, Weekly: &weekly, Points: &points}, got)

	other, err := s.GetTeamRecognitionSettings("team2")
	require.NoError(t, err)
	require.Equal(t, DefaultRecognitionTimezone, other.Timezone, "settings are per team")
}

func addValue(t *testing.T, s *SQLStore, teamID, name string) *CompanyValue {
	t.Helper()
	v, err := s.AddCompanyValue(&CompanyValue{TeamID: teamID, Name: name, CreatedBy: "u1", CreatedAt: 10})
	require.NoError(t, err, name)
	return v
}

func valueNames(t *testing.T, s *SQLStore, teamID string, includeInactive bool) []string {
	t.Helper()
	values, err := s.ListCompanyValues(teamID, includeInactive)
	require.NoError(t, err)
	names := []string{}
	for _, v := range values {
		names = append(names, v.Name)
	}
	return names
}

func TestAddCompanyValueAppendsAndTrims(t *testing.T) {
	s := newTestStore(t)

	first := addValue(t, s, "team1", "  주도성  ")
	require.Len(t, first.ID, 26)
	require.Equal(t, "주도성", first.Name)
	require.Equal(t, 0, first.SortOrder)
	require.True(t, first.Active)
	require.Equal(t, "u1", first.UpdatedBy)
	require.EqualValues(t, 10, first.UpdatedAt)

	second, err := s.AddCompanyValue(&CompanyValue{TeamID: "team1", Name: "도전", Description: "어려운 일", Emoji: "fire", CreatedBy: "u1", CreatedAt: 11})
	require.NoError(t, err)
	require.Equal(t, 1, second.SortOrder)

	got, err := s.GetCompanyValue(second.ID)
	require.NoError(t, err)
	require.Equal(t, second, got)
	require.Equal(t, []string{"주도성", "도전"}, valueNames(t, s, "team1", false))
	require.Empty(t, valueNames(t, s, "team2", true))
}

func TestAddCompanyValueRejectsTakenNames(t *testing.T) {
	s := newTestStore(t)
	existing := addValue(t, s, "team1", "Ownership")
	_, err := s.UpdateCompanyValue("team1", existing.ID, CompanyValuePatch{Active: boolPtr(false)}, "u1", 20)
	require.NoError(t, err)

	for _, name := range []string{"Ownership", " ownership ", "OWNERSHIP"} {
		_, err := s.AddCompanyValue(&CompanyValue{TeamID: "team1", Name: name, CreatedBy: "u1", CreatedAt: 30})
		var taken *ValueNameTakenError
		require.ErrorAs(t, err, &taken, name)
		require.Equal(t, existing.ID, taken.Existing.ID)
		require.False(t, taken.Existing.Active)
	}
	addValue(t, s, "team2", "Ownership")
}

func TestCompanyValueLimits(t *testing.T) {
	s := newTestStore(t)
	for i := 0; i < MaxActiveCompanyValues; i++ {
		addValue(t, s, "team1", fmt.Sprintf("value %d", i))
	}
	_, err := s.AddCompanyValue(&CompanyValue{TeamID: "team1", Name: "one more", CreatedBy: "u1"})
	require.ErrorIs(t, err, ErrActiveValueLimit)

	// Turning one off makes room; turning another back on is checked too.
	values, err := s.ListCompanyValues("team1", true)
	require.NoError(t, err)
	_, err = s.UpdateCompanyValue("team1", values[0].ID, CompanyValuePatch{Active: boolPtr(false)}, "u1", 20)
	require.NoError(t, err)
	addValue(t, s, "team1", "one more")
	_, err = s.UpdateCompanyValue("team1", values[0].ID, CompanyValuePatch{Active: boolPtr(true)}, "u1", 21)
	require.ErrorIs(t, err, ErrActiveValueLimit)

	// The total counts inactive values.
	s2 := newTestStore(t)
	for i := 0; i < MaxTotalCompanyValues; i++ {
		v := addValue(t, s2, "team1", fmt.Sprintf("value %d", i))
		_, err = s2.UpdateCompanyValue("team1", v.ID, CompanyValuePatch{Active: boolPtr(false)}, "u1", 20)
		require.NoError(t, err)
	}
	_, err = s2.AddCompanyValue(&CompanyValue{TeamID: "team1", Name: "one more", CreatedBy: "u1"})
	require.ErrorIs(t, err, ErrTotalValueLimit)
}

func TestConcurrentAddsStayWithinTheLimit(t *testing.T) {
	s := newTestStore(t)
	for i := 0; i < MaxActiveCompanyValues-1; i++ {
		addValue(t, s, "team1", fmt.Sprintf("value %d", i))
	}

	var wg sync.WaitGroup
	errs := make([]error, 2)
	for i := range errs {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, errs[i] = s.AddCompanyValue(&CompanyValue{TeamID: "team1", Name: fmt.Sprintf("racer %d", i), CreatedBy: "u1"})
		}(i)
	}
	wg.Wait()

	failed := 0
	for _, err := range errs {
		if err != nil {
			require.ErrorIs(t, err, ErrActiveValueLimit)
			failed++
		}
	}
	require.Equal(t, 1, failed)
	require.Len(t, valueNames(t, s, "team1", false), MaxActiveCompanyValues)
}

func TestUpdateCompanyValue(t *testing.T) {
	s := newTestStore(t)
	v := addValue(t, s, "team1", "주도성")
	other := addValue(t, s, "team1", "도전")

	got, err := s.UpdateCompanyValue("team1", v.ID, CompanyValuePatch{
		Name: strPtr(" 오너십 "), Description: strPtr("끝까지"), Emoji: strPtr("rocket"),
	}, "u2", 50)
	require.NoError(t, err)
	require.Equal(t, "오너십", got.Name)
	require.Equal(t, "끝까지", got.Description)
	require.Equal(t, "rocket", got.Emoji)
	require.Equal(t, "u2", got.UpdatedBy)
	require.EqualValues(t, 50, got.UpdatedAt)
	require.Equal(t, "u1", got.CreatedBy)

	// Renaming to its own name in another case is allowed; to another value's name is not.
	_, err = s.UpdateCompanyValue("team1", v.ID, CompanyValuePatch{Name: strPtr("오너십")}, "u2", 51)
	require.NoError(t, err)
	_, err = s.UpdateCompanyValue("team1", v.ID, CompanyValuePatch{Name: strPtr("도전")}, "u2", 52)
	var taken *ValueNameTakenError
	require.ErrorAs(t, err, &taken)
	require.Equal(t, other.ID, taken.Existing.ID)

	got, err = s.UpdateCompanyValue("team1", v.ID, CompanyValuePatch{Active: boolPtr(false)}, "u2", 53)
	require.NoError(t, err)
	require.False(t, got.Active)
	require.Equal(t, []string{"도전"}, valueNames(t, s, "team1", false))
	require.Equal(t, []string{"오너십", "도전"}, valueNames(t, s, "team1", true))
}

func TestCompanyValuesOfAnotherTeamAreNotFound(t *testing.T) {
	s := newTestStore(t)
	v := addValue(t, s, "team1", "주도성")

	_, err := s.UpdateCompanyValue("team2", v.ID, CompanyValuePatch{Name: strPtr("x")}, "u2", 50)
	require.ErrorIs(t, err, ErrValueNotFound)
	_, err = s.GetCompanyValue(model.NewId())
	require.ErrorIs(t, err, ErrValueNotFound)
	require.ErrorIs(t, s.ReorderCompanyValues("team2", []string{v.ID}), ErrValueOrderMismatch)
}

func TestReorderCompanyValues(t *testing.T) {
	s := newTestStore(t)
	a := addValue(t, s, "team1", "a")
	b := addValue(t, s, "team1", "b")
	c := addValue(t, s, "team1", "c")
	_, err := s.UpdateCompanyValue("team1", b.ID, CompanyValuePatch{Active: boolPtr(false)}, "u1", 20)
	require.NoError(t, err)

	require.NoError(t, s.ReorderCompanyValues("team1", []string{c.ID, a.ID, b.ID}))
	values, err := s.ListCompanyValues("team1", true)
	require.NoError(t, err)
	for i, want := range []string{"c", "a", "b"} {
		require.Equal(t, want, values[i].Name)
		require.Equal(t, i, values[i].SortOrder)
	}

	for _, ids := range [][]string{
		{c.ID, a.ID},                // missing one
		{c.ID, a.ID, b.ID, b.ID},    // duplicated
		{c.ID, a.ID, model.NewId()}, // unknown
	} {
		require.ErrorIs(t, s.ReorderCompanyValues("team1", ids), ErrValueOrderMismatch)
	}
	require.Equal(t, []string{"c", "a", "b"}, valueNames(t, s, "team1", true))

	// A new value still goes last.
	require.Equal(t, 3, addValue(t, s, "team1", "d").SortOrder)
}

func boolPtr(b bool) *bool    { return &b }
func strPtr(s string) *string { return &s }

func insertRawRecognition(s *SQLStore, id, visibility string) error {
	_, err := s.db.Exec(
		`INSERT INTO rr_recognitions (id, team_id, sender_id, message, visibility, created_at)
		 VALUES ($1, $2, $3, 'thank you so much', $4, 1)`,
		id, model.NewId(), model.NewId(), visibility,
	)
	return err
}

func TestRecognitionSendMigrationCreatesTables(t *testing.T) {
	s := newTestStore(t)

	for _, table := range []string{"rr_recognitions", "rr_recognition_recipients", "rr_recognition_values"} {
		var n int
		require.NoError(t, s.db.Get(&n, "SELECT COUNT(*) FROM "+table), table)
	}
	for _, index := range []string{
		"idx_rr_recognitions_team_created", "idx_rr_recognitions_sender",
		"idx_rr_recognitions_post", "idx_rr_recognition_recipients_user",
	} {
		var exists bool
		require.NoError(t, s.db.Get(&exists, "SELECT to_regclass($1) IS NOT NULL", index))
		require.True(t, exists, index)
	}

	require.Error(t, insertRawRecognition(s, model.NewId(), "secret"), "visibility must be public or private")

	recognitionID := model.NewId()
	require.NoError(t, insertRawRecognition(s, recognitionID, "public"))
	valueID := addValue(t, s, "team1", "Ownership").ID

	_, err := s.db.Exec(`INSERT INTO rr_recognition_recipients (recognition_id, user_id) VALUES ($1, 'u1')`, recognitionID)
	require.NoError(t, err)
	_, err = s.db.Exec(`INSERT INTO rr_recognition_recipients (recognition_id, user_id) VALUES ($1, 'u1')`, recognitionID)
	require.Error(t, err, "a recipient is listed once")
	_, err = s.db.Exec(`INSERT INTO rr_recognition_values (recognition_id, value_id) VALUES ($1, $2)`, recognitionID, valueID)
	require.NoError(t, err)
	_, err = s.db.Exec(`INSERT INTO rr_recognition_values (recognition_id, value_id) VALUES ($1, $2)`, recognitionID, valueID)
	require.Error(t, err, "a value is listed once")
	_, err = s.db.Exec(`INSERT INTO rr_recognition_values (recognition_id, value_id) VALUES ($1, $2)`, recognitionID, model.NewId())
	require.Error(t, err, "a value must exist")

	_, err = s.db.Exec(`DELETE FROM rr_recognitions WHERE id = $1`, recognitionID)
	require.NoError(t, err)
	var left int
	require.NoError(t, s.db.Get(&left,
		`SELECT (SELECT COUNT(*) FROM rr_recognition_recipients) + (SELECT COUNT(*) FROM rr_recognition_values)`))
	require.Zero(t, left, "recipients and values go with the recognition")
}

func TestRecognitionSendMigrationDownAndUp(t *testing.T) {
	s := newTestStore(t)
	rollBackLater(t, s, "000004_recognition_cards")

	down, err := Assets.ReadFile("migrations/000003_recognitions.down.sql")
	require.NoError(t, err)
	up, err := Assets.ReadFile("migrations/000003_recognitions.up.sql")
	require.NoError(t, err)

	_, err = s.db.Exec(string(down))
	require.NoError(t, err)
	var exists bool
	require.NoError(t, s.db.Get(&exists, "SELECT to_regclass('rr_recognitions') IS NOT NULL"))
	require.False(t, exists)

	_, err = s.db.Exec(string(up))
	require.NoError(t, err)
	require.NoError(t, s.db.Get(&exists, "SELECT to_regclass('rr_recognitions') IS NOT NULL"))
	require.True(t, exists)
}

func newRecognition(teamID string) Recognition {
	return Recognition{
		ID: model.NewId(), TeamID: teamID, SenderID: "sender1", Message: "thanks for the help",
		Visibility: RecognitionPublic, CreatedAt: 100,
	}
}

func countRecognitionRows(t *testing.T, s *SQLStore) int {
	t.Helper()
	var n int
	require.NoError(t, s.db.Get(&n, `SELECT (SELECT COUNT(*) FROM rr_recognitions)
		+ (SELECT COUNT(*) FROM rr_recognition_recipients) + (SELECT COUNT(*) FROM rr_recognition_values)`))
	return n
}

func TestCreateAndGetRecognition(t *testing.T) {
	s := newTestStore(t)
	a := addValue(t, s, "team1", "Ownership")
	b := addValue(t, s, "team1", "Customer focus")

	r := newRecognition("team1")
	source := model.NewId()
	r.SourcePostID = &source
	require.NoError(t, s.CreateRecognition(r, []string{"u2", "u1"}, []string{b.ID, a.ID}))

	got, err := s.GetRecognition(r.ID)
	require.NoError(t, err)
	require.Equal(t, r.ID, got.ID)
	require.Equal(t, "team1", got.TeamID)
	require.Equal(t, "sender1", got.SenderID)
	require.Equal(t, "thanks for the help", got.Message)
	require.Equal(t, RecognitionPublic, got.Visibility)
	require.Nil(t, got.ChannelID)
	require.Nil(t, got.PostID)
	require.Equal(t, &source, got.SourcePostID)
	require.Equal(t, int64(100), got.CreatedAt)
	require.ElementsMatch(t, []string{"u1", "u2"}, got.RecipientIDs)
	require.ElementsMatch(t, []string{a.ID, b.ID}, got.ValueIDs)
}

func TestCreateRecognitionWithoutValues(t *testing.T) {
	s := newTestStore(t)
	r := newRecognition("team1")
	r.Visibility = RecognitionPrivate
	require.NoError(t, s.CreateRecognition(r, []string{"u1"}, nil))

	got, err := s.GetRecognition(r.ID)
	require.NoError(t, err)
	require.Equal(t, RecognitionPrivate, got.Visibility)
	require.Equal(t, []string{"u1"}, got.RecipientIDs)
	require.Empty(t, got.ValueIDs)
}

func TestCreateRecognitionRejectsUnusableValues(t *testing.T) {
	s := newTestStore(t)
	good := addValue(t, s, "team1", "Ownership")
	inactive := addValue(t, s, "team1", "Old value")
	_, err := s.UpdateCompanyValue("team1", inactive.ID, CompanyValuePatch{Active: boolPtr(false)}, "u1", 20)
	require.NoError(t, err)
	otherTeam := addValue(t, s, "team2", "Elsewhere")

	for name, bad := range map[string]string{"inactive": inactive.ID, "other team": otherTeam.ID, "unknown": model.NewId()} {
		t.Run(name, func(t *testing.T) {
			err := s.CreateRecognition(newRecognition("team1"), []string{"u1"}, []string{good.ID, bad})
			require.ErrorIs(t, err, ErrValueNotUsable)
			var notUsable *ValueNotUsableError
			require.ErrorAs(t, err, &notUsable)
			require.Equal(t, bad, notUsable.ValueID)
			require.Zero(t, countRecognitionRows(t, s), "nothing is stored")
		})
	}
}

func TestSetRecognitionPost(t *testing.T) {
	s := newTestStore(t)
	r := newRecognition("team1")
	require.NoError(t, s.CreateRecognition(r, []string{"u1"}, nil))

	require.NoError(t, s.SetRecognitionPost(r.ID, "channel1", "post1"))
	got, err := s.GetRecognition(r.ID)
	require.NoError(t, err)
	require.Equal(t, "channel1", *got.ChannelID)
	require.Equal(t, "post1", *got.PostID)

	require.ErrorIs(t, s.SetRecognitionPost(model.NewId(), "c", "p"), ErrRecognitionNotFound)
}

func TestDeleteRecognition(t *testing.T) {
	s := newTestStore(t)
	v := addValue(t, s, "team1", "Ownership")
	r := newRecognition("team1")
	require.NoError(t, s.CreateRecognition(r, []string{"u1", "u2"}, []string{v.ID}))

	require.NoError(t, s.DeleteRecognition(r.ID, 0))
	require.Zero(t, countRecognitionRows(t, s))
	_, err := s.GetRecognition(r.ID)
	require.ErrorIs(t, err, ErrRecognitionNotFound)
}

func TestSaveSettingsAuditsPointChanges(t *testing.T) {
	s := newTestStore(t)
	base := func(by string, at int64, p *PointSettings) *TeamRecognitionSettings {
		return &TeamRecognitionSettings{TeamID: "team1", Timezone: "UTC", UpdatedBy: by, UpdatedAt: at, Points: p}
	}
	points := DefaultPointSettings()

	require.NoError(t, s.SaveTeamRecognitionSettings(base("u1", 1, nil)))
	require.NoError(t, s.SaveTeamRecognitionSettings(base("u1", 2, &points)))
	lines, _ := settingsAudit(t, s, "team1")
	require.Empty(t, lines, "no points in the request, then the same values: nothing changed (FR-014)")

	points.MonthlyAllowance = 200
	require.NoError(t, s.SaveTeamRecognitionSettings(base("u2", 3, &points)))
	require.NoError(t, s.SaveTeamRecognitionSettings(base("u2", 4, &points)))
	lines, details := settingsAudit(t, s, "team1")
	require.Len(t, lines, 1, "saving the same value again adds nothing")
	require.Equal(t, "u2", lines[0].ActorID)
	require.Equal(t, "", lines[0].SubjectID)
	require.Equal(t, AuditActionPointsSettingsChanged, lines[0].Action)
	require.Equal(t, "team_settings", lines[0].EntityType)
	require.Equal(t, "team1", lines[0].EntityID)
	require.Equal(t, int64(3), lines[0].CreatedAt)
	require.Equal(t, map[string]any{"changes": map[string]any{
		"monthly_allowance": map[string]any{"from": float64(100), "to": float64(200)},
	}}, details[0])

	won := 500
	points.KRWValue = &won
	points.Enabled = true
	require.NoError(t, s.SaveTeamRecognitionSettings(base("u1", 5, &points)))
	points.KRWValue = nil
	require.NoError(t, s.SaveTeamRecognitionSettings(base("u1", 6, &points)))
	_, details = settingsAudit(t, s, "team1")
	require.Len(t, details, 3)
	require.Equal(t, map[string]any{"changes": map[string]any{
		"enabled":       map[string]any{"from": false, "to": true},
		"won_per_point": map[string]any{"from": nil, "to": float64(500)},
	}}, details[1])
	require.Equal(t, map[string]any{"changes": map[string]any{
		"won_per_point": map[string]any{"from": float64(500), "to": nil},
	}}, details[2])

	// The settings themselves are saved as before.
	got, err := s.GetTeamRecognitionSettings("team1")
	require.NoError(t, err)
	require.Equal(t, points, *got.Points)
}

// A team's first save compares with the defaults: turning points on is the only change.
func TestFirstSettingsSaveAuditsOnlyWhatChanged(t *testing.T) {
	s := newTestStore(t)
	points := DefaultPointSettings()
	points.Enabled = true
	require.NoError(t, s.SaveTeamRecognitionSettings(&TeamRecognitionSettings{TeamID: "team1", Timezone: "UTC", UpdatedBy: "u1", UpdatedAt: 1, Points: &points}))
	_, details := settingsAudit(t, s, "team1")
	require.Equal(t, []map[string]any{{"changes": map[string]any{
		"enabled": map[string]any{"from": false, "to": true},
	}}}, details)
}
