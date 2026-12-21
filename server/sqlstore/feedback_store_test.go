package sqlstore

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// Tests for peer feedback (specs/025-peer-feedback/data-model.md).

func TestFeedbackMigrationRoundTrip(t *testing.T) {
	s := newTestStore(t)
	down, err := Assets.ReadFile("migrations/000018_feedback.down.sql")
	require.NoError(t, err)
	up, err := Assets.ReadFile("migrations/000018_feedback.up.sql")
	require.NoError(t, err)
	tables := func() (n int) {
		require.NoError(t, s.db.Get(&n, `SELECT count(*) FROM information_schema.tables
			WHERE table_schema = current_schema() AND table_name IN ('rr_feedback_requests', 'rr_feedback_asks', 'rr_feedback')`))
		return n
	}
	require.Equal(t, 3, tables())
	_, err = s.db.Exec(string(up))
	require.NoError(t, err, "up can run twice")
	_, err = s.db.Exec(string(down))
	require.NoError(t, err)
	require.Equal(t, 0, tables())
	_, err = s.db.Exec(string(up))
	require.NoError(t, err)
	require.Equal(t, 3, tables())
}

func TestFeedbackTableRules(t *testing.T) {
	s := newTestStore(t)
	request := func(id, status string) error {
		_, err := s.db.Exec(`INSERT INTO rr_feedback_requests (id, team_id, requester_id, topic, due_on, due_until, status, created_at)
			VALUES ($1, 't1', 'a', '발표', '2027-01-08', 9, $2, 1)`, id, status)
		return err
	}
	require.NoError(t, request("q1", "open"))
	require.NoError(t, request("q2", "closed"))
	require.Error(t, request("q3", "done"))
	var status string
	_, err := s.db.Exec(`INSERT INTO rr_feedback_requests (id, team_id, requester_id, topic, due_on, due_until, created_at)
		VALUES ('q4', 't1', 'a', '발표', '2027-01-08', 9, 1)`)
	require.NoError(t, err)
	require.NoError(t, s.db.Get(&status, `SELECT status FROM rr_feedback_requests WHERE id = 'q4'`))
	require.Equal(t, "open", status)

	ask := func(request, user string) error {
		_, err := s.db.Exec(`INSERT INTO rr_feedback_asks (request_id, user_id) VALUES ($1, $2)`, request, user)
		return err
	}
	require.NoError(t, ask("q1", "b"))
	require.Error(t, ask("q1", "b"), "asked once")

	feedback := func(id string, request any, giver, receiver string, publish any) error {
		_, err := s.db.Exec(`INSERT INTO rr_feedback (id, team_id, request_id, giver_id, receiver_id, strengths, publish_state, created_at)
			VALUES ($1, 't1', $2, $3, $4, '좋았어요 정말로요', $5, 1)`, id, request, giver, receiver, publish)
		return err
	}
	require.NoError(t, feedback("f1", "q1", "b", "a", nil))
	require.Error(t, feedback("f2", "q1", "b", "a", nil), "one answer each")
	require.NoError(t, feedback("f3", nil, "b", "a", "asked"), "giving first more than once")
	require.NoError(t, feedback("f4", nil, "b", "a", "published"))
	require.Error(t, feedback("f5", nil, "a", "a", nil), "oneself")
	require.Error(t, feedback("f6", nil, "b", "a", "shown"))
	var suggestions string
	require.NoError(t, s.db.Get(&suggestions, `SELECT suggestions FROM rr_feedback WHERE id = 'f1'`))
	require.Equal(t, "", suggestions)
}
