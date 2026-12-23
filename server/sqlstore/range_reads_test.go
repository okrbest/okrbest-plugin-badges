package sqlstore

import (
	"testing"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/stretchr/testify/require"
)

// The rows under a recognition carry its team and time, so a range is read from them directly
// (specs/029-performance, migration 000019).

type rangeFacts struct {
	TeamID       *string `db:"team_id"`
	RecognizedAt *int64  `db:"recognized_at"`
}

func recipientFacts(t *testing.T, s *SQLStore, recognitionID string) rangeFacts {
	t.Helper()
	var got rangeFacts
	require.NoError(t, s.db.Get(&got, `SELECT team_id, recognized_at FROM rr_recognition_recipients WHERE recognition_id = $1 LIMIT 1`, recognitionID))
	return got
}

func valueFacts(t *testing.T, s *SQLStore, recognitionID string) rangeFacts {
	t.Helper()
	var got rangeFacts
	require.NoError(t, s.db.Get(&got, `SELECT team_id, recognized_at FROM rr_recognition_values WHERE recognition_id = $1 LIMIT 1`, recognitionID))
	return got
}

type cosignFacts struct {
	TeamID     *string `db:"team_id"`
	Visibility *string `db:"visibility"`
}

func cosignFactsOf(t *testing.T, s *SQLStore, recognitionID string) cosignFacts {
	t.Helper()
	var got cosignFacts
	require.NoError(t, s.db.Get(&got, `SELECT team_id, visibility FROM rr_recognition_cosigns WHERE recognition_id = $1 LIMIT 1`, recognitionID))
	return got
}

func TestRowsUnderARecognitionCarryItsTeamAndTime(t *testing.T) {
	s := newTestStore(t)
	v := addValue(t, s, "team1", "Ownership")
	id := putRecognition(t, s, "team1", "a", RecognitionPublic, 1234, []string{"b"}, []string{v.ID}, "m")
	added, err := s.AddCosign(id, "c", 5678)
	require.NoError(t, err)
	require.True(t, added)

	team, at, public := "team1", int64(1234), RecognitionPublic
	require.Equal(t, rangeFacts{TeamID: &team, RecognizedAt: &at}, recipientFacts(t, s, id))
	require.Equal(t, rangeFacts{TeamID: &team, RecognizedAt: &at}, valueFacts(t, s, id))
	require.Equal(t, cosignFacts{TeamID: &team, Visibility: &public}, cosignFactsOf(t, s, id), "the cosign keeps its own time")
}

func TestRowsAddedBySQLCarryTheTeamAndTimeToo(t *testing.T) {
	s := newTestStore(t)
	v := addValue(t, s, "team1", "Ownership")
	id := model.NewId()
	require.NoError(t, insertRawRecognition(s, id, RecognitionPrivate))
	for _, stmt := range []string{
		`INSERT INTO rr_recognition_recipients (recognition_id, user_id) VALUES ($1, 'u1')`,
		`INSERT INTO rr_recognition_cosigns (recognition_id, user_id, created_at) VALUES ($1, 'u2', 99)`,
	} {
		_, err := s.db.Exec(stmt, id)
		require.NoError(t, err)
	}
	_, err := s.db.Exec(`INSERT INTO rr_recognition_values (recognition_id, value_id) VALUES ($1, $2)`, id, v.ID)
	require.NoError(t, err)

	var want rangeFacts
	require.NoError(t, s.db.Get(&want, `SELECT team_id, created_at AS recognized_at FROM rr_recognitions WHERE id = $1`, id))
	require.NotNil(t, want.RecognizedAt)
	require.Equal(t, want, recipientFacts(t, s, id))
	require.Equal(t, want, valueFacts(t, s, id))
	private := RecognitionPrivate
	require.Equal(t, cosignFacts{TeamID: want.TeamID, Visibility: &private}, cosignFactsOf(t, s, id))
}

func TestRangeReadsMigrationFillsRowsFromBeforeIt(t *testing.T) {
	s := newTestStore(t)
	down, err := Assets.ReadFile("migrations/000019_range_reads.down.sql")
	require.NoError(t, err)
	up, err := Assets.ReadFile("migrations/000019_range_reads.up.sql")
	require.NoError(t, err)

	_, err = s.db.Exec(string(down))
	require.NoError(t, err)
	var n int
	require.NoError(t, s.db.Get(&n,
		`SELECT COUNT(*) FROM information_schema.columns
		 WHERE table_schema = current_schema()
		   AND table_name IN ('rr_recognition_recipients', 'rr_recognition_values', 'rr_recognition_cosigns')
		   AND column_name IN ('team_id', 'recognized_at', 'visibility')`))
	require.Zero(t, n, "down removes the columns")
	require.NoError(t, s.db.Get(&n,
		`SELECT COUNT(*) FROM information_schema.triggers WHERE trigger_schema = current_schema() AND trigger_name LIKE 'rr_copy_recognition_facts%'`))
	require.Zero(t, n, "down removes the triggers")
	require.NoError(t, s.db.Get(&n,
		`SELECT COUNT(*) FROM pg_proc p JOIN pg_namespace ns ON ns.oid = p.pronamespace
		 WHERE ns.nspname = current_schema() AND p.proname = 'rr_copy_recognition_facts'`))
	require.Zero(t, n, "down removes the function")

	// Rows written by the version before this migration.
	v := addValue(t, s, "team1", "Ownership")
	id := model.NewId()
	require.NoError(t, insertRawRecognition(s, id, RecognitionPublic))
	_, err = s.db.Exec(`INSERT INTO rr_recognition_recipients (recognition_id, user_id) VALUES ($1, 'u1')`, id)
	require.NoError(t, err)
	_, err = s.db.Exec(`INSERT INTO rr_recognition_values (recognition_id, value_id) VALUES ($1, $2)`, id, v.ID)
	require.NoError(t, err)
	_, err = s.db.Exec(`INSERT INTO rr_recognition_cosigns (recognition_id, user_id, created_at) VALUES ($1, 'u2', 99)`, id)
	require.NoError(t, err)

	_, err = s.db.Exec(string(up))
	require.NoError(t, err)
	var want rangeFacts
	require.NoError(t, s.db.Get(&want, `SELECT team_id, created_at AS recognized_at FROM rr_recognitions WHERE id = $1`, id))
	require.Equal(t, want, recipientFacts(t, s, id))
	require.Equal(t, want, valueFacts(t, s, id))
	public := RecognitionPublic
	require.Equal(t, cosignFacts{TeamID: want.TeamID, Visibility: &public}, cosignFactsOf(t, s, id))

	// Running it again changes nothing.
	_, err = s.db.Exec(string(up))
	require.NoError(t, err)
	require.Equal(t, want, recipientFacts(t, s, id))
}
