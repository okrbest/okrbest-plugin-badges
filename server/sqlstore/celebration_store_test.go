package sqlstore

import (
	"fmt"
	"time"

	"strings"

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

func TestCelebrationPostClaim(t *testing.T) {
	s := newTestStore(t)
	key := CelebrationPostKey{TeamID: "team1", UserID: "minji", Kind: "birthday", Year: 2026}

	ok, err := s.ClaimCelebrationPost(key, "2026-12-19", 1000)
	require.NoError(t, err)
	require.True(t, ok, "the first claim wins")
	ok, err = s.ClaimCelebrationPost(key, "2026-12-19", 2000)
	require.NoError(t, err)
	require.False(t, ok, "a pending card is not claimed again")

	require.NoError(t, s.MarkCelebrationPosted(key, "post1"))
	require.NoError(t, s.ReleaseCelebrationPost(key), "releasing a posted card does nothing")
	ok, err = s.ClaimCelebrationPost(key, "2026-12-26", 3000)
	require.NoError(t, err)
	require.False(t, ok, "a posted card is not claimed again that year, even for a new date")

	var status, postID, date string
	require.NoError(t, s.db.QueryRow(`SELECT status, post_id, to_char(celebration_date, 'YYYY-MM-DD') FROM rr_celebration_posts
		WHERE team_id = 'team1' AND user_id = 'minji' AND kind = 'birthday' AND year = 2026`).Scan(&status, &postID, &date))
	require.Equal(t, []string{"posted", "post1", "2026-12-19"}, []string{status, postID, date})

	// A failed post releases its claim, and the next cycle claims it again.
	failed := CelebrationPostKey{TeamID: "team1", UserID: "junho", Kind: "anniversary", Year: 2026}
	ok, err = s.ClaimCelebrationPost(failed, "2026-12-19", 1000)
	require.NoError(t, err)
	require.True(t, ok)
	require.NoError(t, s.ReleaseCelebrationPost(failed))
	ok, err = s.ClaimCelebrationPost(failed, "2026-12-19", 1500)
	require.NoError(t, err)
	require.True(t, ok)

	// Other years, kinds and teams are separate cards.
	for _, other := range []CelebrationPostKey{
		{TeamID: "team1", UserID: "minji", Kind: "birthday", Year: 2027},
		{TeamID: "team1", UserID: "minji", Kind: "anniversary", Year: 2026},
		{TeamID: "team2", UserID: "minji", Kind: "birthday", Year: 2026},
	} {
		ok, err = s.ClaimCelebrationPost(other, "2026-12-19", 1000)
		require.NoError(t, err)
		require.True(t, ok, "%+v", other)
	}
}

func TestCelebrationPostClaimRace(t *testing.T) {
	s := newTestStore(t)
	key := CelebrationPostKey{TeamID: "team1", UserID: "minji", Kind: "birthday", Year: 2026}
	const n = 8
	wins := make(chan bool, n)
	for i := 0; i < n; i++ {
		go func() {
			ok, err := s.ClaimCelebrationPost(key, "2026-12-19", 1000)
			wins <- err == nil && ok
		}()
	}
	won := 0
	for i := 0; i < n; i++ {
		if <-wins {
			won++
		}
	}
	require.Equal(t, 1, won, "only one of the overlapping cycles claims the card")
}

func TestCelebrationPostPruneAndStale(t *testing.T) {
	s := newTestStore(t)
	old := CelebrationPostKey{TeamID: "team1", UserID: "a", Kind: "birthday", Year: 2025}
	stale := CelebrationPostKey{TeamID: "team1", UserID: "b", Kind: "birthday", Year: 2026}
	fresh := CelebrationPostKey{TeamID: "team1", UserID: "c", Kind: "birthday", Year: 2026}
	for k, at := range map[CelebrationPostKey]int64{old: 100, stale: 5000, fresh: 9000} {
		ok, err := s.ClaimCelebrationPost(k, "2026-01-01", at)
		require.NoError(t, err)
		require.True(t, ok)
	}
	require.NoError(t, s.MarkCelebrationPosted(old, "p"))

	pending, err := s.PendingCelebrationPostsBetween(0, 6000)
	require.NoError(t, err)
	require.Equal(t, []CelebrationPostKey{stale}, pending, "only pending rows in the window")
	pending, err = s.PendingCelebrationPostsBetween(5001, 9001)
	require.NoError(t, err)
	require.Equal(t, []CelebrationPostKey{fresh}, pending, "the window's start is included and its end is not")

	require.NoError(t, s.DeleteCelebrationPostsBefore(1000))
	var n int
	require.NoError(t, s.db.Get(&n, `SELECT count(*) FROM rr_celebration_posts`))
	require.Equal(t, 2, n, "rows older than the cutoff are deleted")
}

func TestCelebrationManagersAreSavedWithTheSettings(t *testing.T) {
	s := newTestStore(t)

	ids, err := s.CelebrationManagerIDs("t1")
	require.NoError(t, err)
	require.Empty(t, ids)
	require.NotNil(t, ids, "an empty list, not null")

	settings := &TeamRecognitionSettings{TeamID: "t1", Timezone: "UTC", UpdatedBy: "admin", UpdatedAt: 5,
		CelebrationManagerIDs: &[]string{"u2", "u1"}}
	require.NoError(t, s.SaveTeamRecognitionSettingsWithLeaders(settings, nil))
	require.NoError(t, s.SaveTeamRecognitionSettingsWithLeaders(
		&TeamRecognitionSettings{TeamID: "t2", Timezone: "UTC", UpdatedBy: "admin", UpdatedAt: 5, CelebrationManagerIDs: &[]string{"u9"}}, nil))

	ids, err = s.CelebrationManagerIDs("t1")
	require.NoError(t, err)
	require.Equal(t, []string{"u1", "u2"}, ids, "sorted")

	settings.CelebrationManagerIDs = nil
	settings.Timezone = "Asia/Seoul"
	require.NoError(t, s.SaveTeamRecognitionSettingsWithLeaders(settings, &[]string{"d1"}))
	ids, err = s.CelebrationManagerIDs("t1")
	require.NoError(t, err)
	require.Equal(t, []string{"u1", "u2"}, ids, "nil keeps the managers")
	duties, err := s.LeaderDutyIDs("t1")
	require.NoError(t, err)
	require.Equal(t, []string{"d1"}, duties, "leader duties save alongside")

	settings.CelebrationManagerIDs = &[]string{}
	require.NoError(t, s.SaveTeamRecognitionSettingsWithLeaders(settings, nil))
	ids, err = s.CelebrationManagerIDs("t1")
	require.NoError(t, err)
	require.Empty(t, ids, "an empty list clears them")

	other, err := s.CelebrationManagerIDs("t2")
	require.NoError(t, err)
	require.Equal(t, []string{"u9"}, other, "another team keeps its own")
}

func TestCelebrationManagersRollBackWithTheSettings(t *testing.T) {
	s := newTestStore(t)
	require.NoError(t, s.SaveTeamRecognitionSettingsWithLeaders(&TeamRecognitionSettings{TeamID: "t1", Timezone: "UTC",
		UpdatedBy: "admin", UpdatedAt: 5, CelebrationManagerIDs: &[]string{"u1"}}, nil))

	// A manager id longer than the column fails the save; the settings change rolls back too.
	long := strings.Repeat("x", 27)
	err := s.SaveTeamRecognitionSettingsWithLeaders(&TeamRecognitionSettings{TeamID: "t1", Timezone: "Asia/Seoul",
		UpdatedBy: "admin", UpdatedAt: 6, CelebrationManagerIDs: &[]string{long}}, nil)
	require.Error(t, err)

	ids, err := s.CelebrationManagerIDs("t1")
	require.NoError(t, err)
	require.Equal(t, []string{"u1"}, ids)
	saved, err := s.GetTeamRecognitionSettings("t1")
	require.NoError(t, err)
	require.Equal(t, "UTC", saved.Timezone)
}

func TestCelebrationCSVUsers(t *testing.T) {
	s := newTestStore(t)
	createCoreMemberTables(t, s)
	_, err := s.db.Exec(`ALTER TABLE Users ADD COLUMN Email varchar(128) NOT NULL DEFAULT ''`)
	require.NoError(t, err)
	yes, no := true, false
	add := func(id, username, email string, deleteAt int64) {
		addCoreUser(t, s, id, username, deleteAt)
		_, err := s.db.Exec(`UPDATE users SET email = $2 WHERE id = $1`, id, email)
		require.NoError(t, err)
	}
	add("minji", "Minji", "Minji@Example.com", 0)
	addTeamMember(t, s, "team1", "minji", &no, 1000, 0)
	add("junho", "junho", "junho@example.com", 0)
	addTeamMember(t, s, "team1", "junho", nil, 0, 0)
	add("left", "left", "left@example.com", 0)
	addTeamMember(t, s, "team1", "left", &no, 1000, 5000)
	add("guest", "guest", "guest@example.com", 0)
	addTeamMember(t, s, "team1", "guest", &yes, 1000, 0)
	add("bot", "helperbot", "bot@example.com", 0)
	addTeamMember(t, s, "team1", "bot", &no, 1000, 0)
	_, err = s.db.Exec(`INSERT INTO bots (userid) VALUES ('bot')`)
	require.NoError(t, err)
	add("gone", "gone", "gone@example.com", 9000)
	addTeamMember(t, s, "team1", "gone", &no, 1000, 0)
	add("other", "other", "other@example.com", 0)
	addTeamMember(t, s, "team2", "other", &no, 1000, 0)

	users, err := s.CelebrationCSVUsers("team1",
		[]string{"minji", "left", "guest", "helperbot", "gone", "other", "nobody"},
		[]string{"junho@example.com", "minji@example.com", "nobody@example.com"})
	require.NoError(t, err)
	require.ElementsMatch(t, []CelebrationCSVUser{
		{UserID: "minji", Username: "minji", Email: "minji@example.com", Member: true},
		{UserID: "junho", Username: "junho", Email: "junho@example.com", Member: true},
		{UserID: "left", Username: "left", Email: "left@example.com"},
		{UserID: "guest", Username: "guest", Email: "guest@example.com"},
		{UserID: "bot", Username: "helperbot", Email: "bot@example.com"},
		{UserID: "gone", Username: "gone", Email: "gone@example.com"},
		{UserID: "other", Username: "other", Email: "other@example.com"},
	}, users, "lowercase names and emails; only active members who are not guests or bots count")

	none, err := s.CelebrationCSVUsers("team1", nil, nil)
	require.NoError(t, err)
	require.Empty(t, none)
}

func TestSaveCelebrationProfilesInOneTransaction(t *testing.T) {
	s := newTestStore(t)
	require.NoError(t, s.SaveCelebrationProfile(profile("team1", "junho", 5, 1, "2020-01-01")))

	require.NoError(t, s.SaveCelebrationProfiles([]CelebrationProfile{
		profile("team1", "minji", 3, 14, ""),
		profile("team1", "junho", 5, 2, "2020-01-01"),
	}))
	all, err := s.CelebrationProfiles("team1")
	require.NoError(t, err)
	require.Equal(t, []CelebrationProfile{profile("team1", "junho", 5, 2, "2020-01-01"), profile("team1", "minji", 3, 14, "")}, all)

	err = s.SaveCelebrationProfiles([]CelebrationProfile{
		profile("team1", "sora", 7, 7, ""),
		profile("team1", "hana", 0, 0, "1899-12-31"), // the check constraint refuses it
	})
	require.Error(t, err)
	all, err = s.CelebrationProfiles("team1")
	require.NoError(t, err)
	require.Len(t, all, 2, "a failed import saves nothing")

	require.NoError(t, s.SaveCelebrationProfiles(nil))
}

// TestCelebrationImportOfAHundredPeople times the lookup and save of a 100-person import (SC-005).
func TestCelebrationImportOfAHundredPeople(t *testing.T) {
	s := newTestStore(t)
	createCoreMemberTables(t, s)
	_, err := s.db.Exec(`ALTER TABLE Users ADD COLUMN Email varchar(128) NOT NULL DEFAULT ''`)
	require.NoError(t, err)
	no := false
	names := make([]string, 100)
	profiles := make([]CelebrationProfile, 100)
	for i := range names {
		names[i] = fmt.Sprintf("user%03d", i)
		addCoreUser(t, s, names[i], names[i], 0)
		addTeamMember(t, s, "team1", names[i], &no, 1000, 0)
		profiles[i] = profile("team1", names[i], 1+i%12, 1+i%28, "2020-01-01")
	}
	start := time.Now()
	users, err := s.CelebrationCSVUsers("team1", names, nil)
	require.NoError(t, err)
	require.Len(t, users, 100)
	require.NoError(t, s.SaveCelebrationProfiles(profiles))
	t.Logf("100-person import: lookup and save took %s", time.Since(start))
}

func TestCelebrationPostKeysFor(t *testing.T) {
	s := newTestStore(t)
	keys := []CelebrationPostKey{
		{TeamID: "team1", UserID: "minji", Kind: "birthday", Year: 2026},
		{TeamID: "team1", UserID: "junho", Kind: "anniversary", Year: 2027},
		{TeamID: "team1", UserID: "sora", Kind: "birthday", Year: 2025},
		{TeamID: "team2", UserID: "minji", Kind: "birthday", Year: 2026},
	}
	for _, k := range keys {
		ok, err := s.ClaimCelebrationPost(k, "2026-12-19", 1000)
		require.NoError(t, err)
		require.True(t, ok)
	}
	require.NoError(t, s.MarkCelebrationPosted(keys[0], "post1"))

	got, err := s.CelebrationPostKeysFor("team1", 2026, 2027)
	require.NoError(t, err)
	require.ElementsMatch(t, keys[:2], got, "posted and pending cards of the team in those years")

	got, err = s.CelebrationPostKeysFor("team3", 2026, 2027)
	require.NoError(t, err)
	require.Empty(t, got)
}
