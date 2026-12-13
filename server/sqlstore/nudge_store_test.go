package sqlstore

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// createCoreMemberTables makes the columns of the host tables NudgeMembers reads. They live in the
// test schema, which is dropped with the test. TeamMembers.CreateAt is nullable, as in the host.
func createCoreMemberTables(t *testing.T, s *SQLStore) {
	t.Helper()
	for _, stmt := range []string{
		`CREATE TABLE TeamMembers (TeamID varchar(26) NOT NULL, UserID varchar(26) NOT NULL,
			DeleteAt bigint NOT NULL DEFAULT 0, SchemeGuest boolean, CreateAt bigint DEFAULT 0,
			PRIMARY KEY (TeamID, UserID))`,
		`CREATE TABLE Users (Id varchar(26) PRIMARY KEY, Username varchar(64) NOT NULL, DeleteAt bigint NOT NULL DEFAULT 0)`,
		`CREATE TABLE Bots (UserId varchar(26) PRIMARY KEY, DeleteAt bigint NOT NULL DEFAULT 0)`,
	} {
		_, err := s.db.Exec(stmt)
		require.NoError(t, err)
	}
}

func addCoreUser(t *testing.T, s *SQLStore, id, username string, deleteAt int64) {
	t.Helper()
	_, err := s.db.Exec(`INSERT INTO users (id, username, deleteat) VALUES ($1, $2, $3)`, id, username, deleteAt)
	require.NoError(t, err)
}

func addTeamMember(t *testing.T, s *SQLStore, teamID, userID string, guest *bool, createAt, deleteAt int64) {
	t.Helper()
	_, err := s.db.Exec(`INSERT INTO teammembers (teamid, userid, schemeguest, createat, deleteat) VALUES ($1, $2, $3, $4, $5)`,
		teamID, userID, guest, createAt, deleteAt)
	require.NoError(t, err)
}

func TestNudgeMembers(t *testing.T) {
	s := newTestStore(t)
	createCoreMemberTables(t, s)
	yes, no := true, false

	addCoreUser(t, s, "minji", "minji", 0)
	addTeamMember(t, s, "team1", "minji", &no, 1000, 0)
	addCoreUser(t, s, "junho", "junho", 0)
	addTeamMember(t, s, "team1", "junho", nil, 0, 0) // no guest flag and no join time recorded
	addCoreUser(t, s, "left", "left", 0)
	addTeamMember(t, s, "team1", "left", &no, 1000, 5000)
	addCoreUser(t, s, "gone", "gone", 9000)
	addTeamMember(t, s, "team1", "gone", &no, 1000, 0)
	addCoreUser(t, s, "guest", "guest", 0)
	addTeamMember(t, s, "team1", "guest", &yes, 1000, 0)
	addCoreUser(t, s, "bot", "bot", 0)
	addTeamMember(t, s, "team1", "bot", &no, 1000, 0)
	_, err := s.db.Exec(`INSERT INTO bots (userid) VALUES ('bot')`)
	require.NoError(t, err)
	addCoreUser(t, s, "null", "null", 0)
	_, err = s.db.Exec(`INSERT INTO teammembers (teamid, userid, schemeguest, createat, deleteat) VALUES ('team1', 'null', false, NULL, 0)`)
	require.NoError(t, err)
	addCoreUser(t, s, "other", "other", 0)
	addTeamMember(t, s, "team2", "other", &no, 1000, 0)

	got, err := s.NudgeMembers("team1")
	require.NoError(t, err)
	require.Equal(t, []NudgeMember{
		{UserID: "junho", Username: "junho", JoinedAt: 0},
		{UserID: "minji", Username: "minji", JoinedAt: 1000},
		{UserID: "null", Username: "null", JoinedAt: 0},
	}, got, "active members only: no one who left, deactivated users, guests, bots or other teams")

	empty, err := s.NudgeMembers("team3")
	require.NoError(t, err)
	require.Empty(t, empty)
	require.NotNil(t, empty)
}
