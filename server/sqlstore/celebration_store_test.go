package sqlstore

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func intp(v int) *int       { return &v }
func strp(v string) *string { return &v }
func profile(team, user string, month, day int, hire string) CelebrationProfile {
	p := CelebrationProfile{TeamID: team, UserID: user, UpdatedBy: "hr", UpdatedAt: 1}
	if month != 0 {
		p.BirthMonth, p.BirthDay = intp(month), intp(day)
	}
	if hire != "" {
		p.HireDate = strp(hire)
	}
	return p
}

func TestCelebrationProfileSaveAndRead(t *testing.T) {
	s := newTestStore(t)

	none, err := s.CelebrationProfile("team1", "minji")
	require.NoError(t, err)
	require.Nil(t, none, "no profile yet")

	require.NoError(t, s.SaveCelebrationProfile(profile("team1", "minji", 3, 14, "2023-05-02")))
	require.NoError(t, s.SaveCelebrationProfile(profile("team1", "junho", 2, 29, "")))
	require.NoError(t, s.SaveCelebrationProfile(profile("team1", "sora", 0, 0, "2019-01-07")))
	require.NoError(t, s.SaveCelebrationProfile(profile("team2", "minji", 7, 1, "")))

	got, err := s.CelebrationProfile("team1", "minji")
	require.NoError(t, err)
	require.Equal(t, profile("team1", "minji", 3, 14, "2023-05-02"), *got)

	all, err := s.CelebrationProfiles("team1")
	require.NoError(t, err)
	require.Equal(t, []CelebrationProfile{
		profile("team1", "junho", 2, 29, ""),
		profile("team1", "minji", 3, 14, "2023-05-02"),
		profile("team1", "sora", 0, 0, "2019-01-07"),
	}, all, "the team's profiles by user ID, birthday only and hire date only included, other teams not")

	// A later save replaces the values and who changed them.
	changed := profile("team1", "minji", 0, 0, "2023-05-03")
	changed.UpdatedBy, changed.UpdatedAt = "hr2", 2
	require.NoError(t, s.SaveCelebrationProfile(changed))
	got, err = s.CelebrationProfile("team1", "minji")
	require.NoError(t, err)
	require.Equal(t, changed, *got)

	// Clearing both values deletes the row.
	require.NoError(t, s.SaveCelebrationProfile(profile("team1", "minji", 0, 0, "")))
	got, err = s.CelebrationProfile("team1", "minji")
	require.NoError(t, err)
	require.Nil(t, got)

	require.NoError(t, s.DeleteCelebrationProfile("team1", "sora"))
	require.NoError(t, s.DeleteCelebrationProfile("team1", "nobody"), "deleting a missing profile is not an error")
	all, err = s.CelebrationProfiles("team1")
	require.NoError(t, err)
	require.Equal(t, []CelebrationProfile{profile("team1", "junho", 2, 29, "")}, all)

	other, err := s.CelebrationProfile("team2", "minji")
	require.NoError(t, err)
	require.Equal(t, profile("team2", "minji", 7, 1, ""), *other, "profiles are per team")

	empty, err := s.CelebrationProfiles("team3")
	require.NoError(t, err)
	require.NotNil(t, empty)
	require.Empty(t, empty)
}

func TestCelebrationProfileChecks(t *testing.T) {
	s := newTestStore(t)
	for name, stmt := range map[string]string{
		"month without day":     `INSERT INTO rr_celebration_profiles (team_id, user_id, birth_month, updated_by, updated_at) VALUES ('t', 'a', 3, 'hr', 1)`,
		"day without month":     `INSERT INTO rr_celebration_profiles (team_id, user_id, birth_day, updated_by, updated_at) VALUES ('t', 'b', 3, 'hr', 1)`,
		"month 13":              `INSERT INTO rr_celebration_profiles (team_id, user_id, birth_month, birth_day, updated_by, updated_at) VALUES ('t', 'c', 13, 1, 'hr', 1)`,
		"day 32":                `INSERT INTO rr_celebration_profiles (team_id, user_id, birth_month, birth_day, updated_by, updated_at) VALUES ('t', 'd', 1, 32, 'hr', 1)`,
		"hire date before 1900": `INSERT INTO rr_celebration_profiles (team_id, user_id, hire_date, updated_by, updated_at) VALUES ('t', 'e', '1899-12-31', 'hr', 1)`,
	} {
		_, err := s.db.Exec(stmt)
		require.Error(t, err, name)
	}
	_, err := s.db.Exec(`INSERT INTO rr_celebration_profiles (team_id, user_id, hire_date, updated_by, updated_at) VALUES ('t', 'f', '1900-01-01', 'hr', 1)`)
	require.NoError(t, err, "1900-01-01 is allowed")
}

// createPreferencesTable makes the columns of the host table CelebrationPeople reads.
func createPreferencesTable(t *testing.T, s *SQLStore) {
	t.Helper()
	_, err := s.db.Exec(`CREATE TABLE Preferences (UserId varchar(26) NOT NULL, Category varchar(32) NOT NULL,
		Name varchar(32) NOT NULL, Value text, PRIMARY KEY (UserId, Category, Name))`)
	require.NoError(t, err)
}

func addPreference(t *testing.T, s *SQLStore, userID, category, name, value string) {
	t.Helper()
	_, err := s.db.Exec(`INSERT INTO preferences (userid, category, name, value) VALUES ($1, $2, $3, $4)`, userID, category, name, value)
	require.NoError(t, err)
}

func TestCelebrationPeople(t *testing.T) {
	s := newTestStore(t)
	createCoreMemberTables(t, s)
	createPreferencesTable(t, s)
	const cat = "pp_com.okrbest.badges"
	yes, no := true, false

	for _, u := range []string{"minji", "junho", "sora", "hana", "left", "gone", "guest", "bot", "other"} {
		del := int64(0)
		if u == "gone" {
			del = 9000
		}
		addCoreUser(t, s, u, u, del)
	}
	for _, u := range []string{"minji", "junho", "sora", "hana", "gone", "bot"} {
		addTeamMember(t, s, "team1", u, &no, 1000, 0)
	}
	addTeamMember(t, s, "team1", "left", &no, 1000, 5000)
	addTeamMember(t, s, "team1", "guest", &yes, 1000, 0)
	addTeamMember(t, s, "team2", "other", &no, 1000, 0)
	_, err := s.db.Exec(`INSERT INTO bots (userid) VALUES ('bot')`)
	require.NoError(t, err)

	addPreference(t, s, "minji", cat, "celebrate_birthday", "on")
	addPreference(t, s, "junho", cat, "celebrate_birthday", "off")
	addPreference(t, s, "junho", cat, "celebrate_anniversary", "off")
	addPreference(t, s, "sora", cat, "celebrate_anniversary", "on")
	addPreference(t, s, "hana", "pp_other.plugin", "celebrate_birthday", "on")
	addPreference(t, s, "hana", cat, "notify_weekly_summary", "on")

	got, err := s.CelebrationPeople("team1", cat)
	require.NoError(t, err)
	require.Equal(t, []CelebrationPerson{
		{UserID: "hana", Username: "hana", BirthdayOn: false, AnniversaryOn: true},
		{UserID: "junho", Username: "junho", BirthdayOn: false, AnniversaryOn: false},
		{UserID: "minji", Username: "minji", BirthdayOn: true, AnniversaryOn: true},
		{UserID: "sora", Username: "sora", BirthdayOn: false, AnniversaryOn: true},
	}, got, "active members only; birthday is off and the anniversary on unless the person set them")

	empty, err := s.CelebrationPeople("team3", cat)
	require.NoError(t, err)
	require.NotNil(t, empty)
	require.Empty(t, empty)
}
