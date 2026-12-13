package sqlstore

import "github.com/pkg/errors"

// NudgeMember is a team member who can appear in a leader nudge (specs/015-leader-nudge/data-model.md).
type NudgeMember struct {
	UserID   string `db:"user_id"`
	Username string `db:"username"`
	// JoinedAt is when the person joined the team, in ms. 0 means the host has no record (the host column is nullable).
	JoinedAt int64 `db:"joined_at"`
}

// NudgeMembers lists the team's active members who are not guests, bots or deactivated users,
// ordered by username. It only reads the host tables.
func (s *SQLStore) NudgeMembers(teamID string) ([]NudgeMember, error) {
	members := []NudgeMember{}
	err := s.db.Select(&members,
		`SELECT tm.userid AS user_id, u.username, COALESCE(tm.createat, 0) AS joined_at
		 FROM teammembers tm
		 JOIN users u ON u.id = tm.userid
		 WHERE tm.teamid = $1 AND tm.deleteat = 0 AND u.deleteat = 0
		   AND NOT COALESCE(tm.schemeguest, false)
		   AND NOT EXISTS (SELECT 1 FROM bots b WHERE b.userid = tm.userid)
		 ORDER BY u.username, tm.userid`, teamID)
	return members, errors.Wrap(err, "failed to list team members for the leader nudge")
}
