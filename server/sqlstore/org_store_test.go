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
