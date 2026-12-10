package sqlstore

import (
	"testing"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/stretchr/testify/require"

	"github.com/larkox/mattermost-plugin-badges/badgesmodel"
)

// Tests for the recognition card schema and store (specs/009-recognition-cards/data-model.md).

func TestRecognitionCardMigrationCreatesTablesAndColumns(t *testing.T) {
	s := newTestStore(t)

	for _, column := range []struct{ table, name string }{
		{"rr_recognitions", "badge_id"},
		{"rr_recognitions", "post_missing_at"},
		{"badge_ownership", "recognition_id"},
		{"rr_recognition_cosigns", "recognition_id"},
		{"rr_recognition_cosigns", "user_id"},
		{"rr_recognition_cosigns", "created_at"},
		{"rr_recognition_posts", "post_id"},
		{"rr_recognition_posts", "recognition_id"},
		{"rr_recognition_posts", "kind"},
		{"rr_recognition_posts", "user_id"},
	} {
		var n int
		require.NoError(t, s.db.Get(&n,
			`SELECT COUNT(*) FROM information_schema.columns
			 WHERE table_schema = current_schema() AND table_name = $1 AND column_name = $2`,
			column.table, column.name))
		require.Equal(t, 1, n, column.table+"."+column.name)
	}

	recognitionID := model.NewId()
	require.NoError(t, insertRawRecognition(s, recognitionID, "public"))

	insertPost := func(postID, kind string) error {
		_, err := s.db.Exec(`INSERT INTO rr_recognition_posts (post_id, recognition_id, kind) VALUES ($1, $2, $3)`,
			postID, recognitionID, kind)
		return err
	}
	for _, kind := range []string{"card", "reply", "notice_dm", "cosign_dm", "private_card", "sender_copy", "badge_notice"} {
		require.NoError(t, insertPost(model.NewId(), kind), kind)
	}
	require.Error(t, insertPost(model.NewId(), "other"), "kind is one of the listed values")

	insertCosign := func() error {
		_, err := s.db.Exec(`INSERT INTO rr_recognition_cosigns (recognition_id, user_id, created_at) VALUES ($1, 'u1', 1)`,
			recognitionID)
		return err
	}
	require.NoError(t, insertCosign())
	require.Error(t, insertCosign(), "a member cosigns once")

	_, err := s.db.Exec(`DELETE FROM rr_recognitions WHERE id = $1`, recognitionID)
	require.NoError(t, err)
	var left int
	require.NoError(t, s.db.Get(&left,
		`SELECT (SELECT COUNT(*) FROM rr_recognition_cosigns) + (SELECT COUNT(*) FROM rr_recognition_posts)`))
	require.Zero(t, left, "cosigns and posts go with the recognition")
}

func TestRecognitionCardMigrationKeepsOwnershipQueries(t *testing.T) {
	s := newTestStore(t)
	row := &OwnershipRow{ID: s.NewOwnershipID(), UserID: "u1", BadgeID: "b1", GrantedBy: "g1", GrantedAt: 5}
	require.NoError(t, s.InsertOwnership(row))

	rows, err := s.GetUserOwnership("u1")
	require.NoError(t, err)
	require.Len(t, rows, 1)
	owned, err := s.IsOwned("u1", badgesmodel.BadgeID("b1"))
	require.NoError(t, err)
	require.True(t, owned)
}

func TestRecognitionCardMigrationDownAndUp(t *testing.T) {
	s := newTestStore(t)

	down, err := Assets.ReadFile("migrations/000004_recognition_cards.down.sql")
	require.NoError(t, err)
	up, err := Assets.ReadFile("migrations/000004_recognition_cards.up.sql")
	require.NoError(t, err)

	_, err = s.db.Exec(string(down))
	require.NoError(t, err)
	var exists bool
	require.NoError(t, s.db.Get(&exists, "SELECT to_regclass('rr_recognition_cosigns') IS NOT NULL"))
	require.False(t, exists)

	_, err = s.db.Exec(string(up))
	require.NoError(t, err)
	require.NoError(t, s.db.Get(&exists, "SELECT to_regclass('rr_recognition_posts') IS NOT NULL"))
	require.True(t, exists)
}
