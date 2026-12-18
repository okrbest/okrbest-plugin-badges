package sqlstore

import (
	"encoding/json"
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

func TestRecognitionStoresBadgeAndMissingPost(t *testing.T) {
	s := newTestStore(t)
	r := newRecognition("team1")
	r.BadgeID = strPtr("badge1")
	require.NoError(t, s.CreateRecognition(r, []string{"u1"}, nil))

	got, err := s.GetRecognition(r.ID)
	require.NoError(t, err)
	require.Equal(t, "badge1", *got.BadgeID)
	require.Nil(t, got.PostMissingAt)

	require.NoError(t, s.MarkRecognitionPostMissing(r.ID, 77))
	got, err = s.GetRecognition(r.ID)
	require.NoError(t, err)
	require.Equal(t, int64(77), *got.PostMissingAt)
	require.ErrorIs(t, s.MarkRecognitionPostMissing(model.NewId(), 1), ErrRecognitionNotFound)
}

// recognitionAudit returns the team's recognition audit lines.
func recognitionAudit(t *testing.T, s *SQLStore, teamID string) []*AuditLine {
	t.Helper()
	lines, err := s.ListAuditLines(teamID, AuditFilter{Category: AuditCategoryRecognition}, nil, 50)
	require.NoError(t, err)
	return lines
}

func TestHidingARecognitionIsAudited(t *testing.T) {
	s := newTestStore(t)
	r := newRecognition("team1")
	require.NoError(t, s.CreateRecognition(r, []string{"u1", "u2"}, nil))

	require.NoError(t, s.MarkRecognitionPostMissing(r.ID, 77))

	lines := recognitionAudit(t, s, "team1")
	require.Len(t, lines, 2, "one line for each receiver")
	subjects := []string{}
	for _, l := range lines {
		subjects = append(subjects, l.SubjectID)
		require.Equal(t, AuditActionRecognitionHidden, l.Action)
		require.Empty(t, l.ActorID, "nobody in particular hid it")
		require.Equal(t, "recognition", l.EntityType)
		require.Equal(t, r.ID, l.EntityID)
		require.Equal(t, int64(77), l.CreatedAt)
		require.JSONEq(t, `{}`, string(l.Detail.(json.RawMessage)))
	}
	require.ElementsMatch(t, []string{"u1", "u2"}, subjects)

	require.NoError(t, s.MarkRecognitionPostMissing(r.ID, 99), "hiding it again is fine")
	require.Len(t, recognitionAudit(t, s, "team1"), 2, "but writes nothing more")
	got, err := s.GetRecognition(r.ID)
	require.NoError(t, err)
	require.Equal(t, int64(77), *got.PostMissingAt, "the first time stays")
}

func TestCancelingARecognitionIsNotAuditedAsHidden(t *testing.T) {
	s := newTestStore(t)
	r := newRecognition("team1")
	require.NoError(t, s.CreateRecognition(r, []string{"u1"}, nil))

	require.NoError(t, s.CancelRecognition(r.ID, 0))

	require.Empty(t, recognitionAudit(t, s, "team1"))
}

func TestRecognitionPosts(t *testing.T) {
	s := newTestStore(t)
	r := newRecognition("team1")
	require.NoError(t, s.CreateRecognition(r, []string{"u1", "u2"}, nil))

	require.NoError(t, s.AddRecognitionPost(r.ID, "card1", RecognitionPostCard, ""))
	require.NoError(t, s.AddRecognitionPost(r.ID, "dm1", RecognitionPostCosignDM, "u1"))
	require.NoError(t, s.AddRecognitionPost(r.ID, "dm2", RecognitionPostCosignDM, "u2"))

	posts, err := s.ListRecognitionPosts(r.ID)
	require.NoError(t, err)
	require.Len(t, posts, 3)

	found, err := s.FindRecognitionPost(r.ID, RecognitionPostCosignDM, "u2")
	require.NoError(t, err)
	require.Equal(t, "dm2", found.PostID)
	require.Equal(t, "u2", *found.UserID)
	card, err := s.FindRecognitionPost(r.ID, RecognitionPostCard, "")
	require.NoError(t, err)
	require.Equal(t, "card1", card.PostID)
	require.Nil(t, card.UserID)
	none, err := s.FindRecognitionPost(r.ID, RecognitionPostSenderCopy, "")
	require.NoError(t, err)
	require.Nil(t, none)

	byPost, err := s.GetRecognitionPost("dm1")
	require.NoError(t, err)
	require.Equal(t, r.ID, byPost.RecognitionID)
	require.Equal(t, RecognitionPostCosignDM, byPost.Kind)
	missing, err := s.GetRecognitionPost("nope")
	require.NoError(t, err)
	require.Nil(t, missing)

	require.NoError(t, s.DeleteRecognitionPost("dm1"))
	posts, err = s.ListRecognitionPosts(r.ID)
	require.NoError(t, err)
	require.Len(t, posts, 2)
}

func TestCosigns(t *testing.T) {
	s := newTestStore(t)
	r := newRecognition("team1")
	require.NoError(t, s.CreateRecognition(r, []string{"u1"}, nil))

	summary, err := s.GetCosignSummary(r.ID)
	require.NoError(t, err)
	require.Zero(t, summary.Count)
	require.Empty(t, summary.LatestUserID)

	added, err := s.AddCosign(r.ID, "c1", 10)
	require.NoError(t, err)
	require.True(t, added)
	added, err = s.AddCosign(r.ID, "c1", 11)
	require.NoError(t, err)
	require.False(t, added, "cosigning again changes nothing")
	_, err = s.AddCosign(r.ID, "c2", 20)
	require.NoError(t, err)

	summary, err = s.GetCosignSummary(r.ID)
	require.NoError(t, err)
	require.Equal(t, 2, summary.Count)
	require.Equal(t, "c2", summary.LatestUserID)

	has, err := s.HasCosigned(r.ID, "c1")
	require.NoError(t, err)
	require.True(t, has)
	has, err = s.HasCosigned(r.ID, "c3")
	require.NoError(t, err)
	require.False(t, has)

	removed, err := s.RemoveCosign(r.ID, "c2")
	require.NoError(t, err)
	require.True(t, removed)
	removed, err = s.RemoveCosign(r.ID, "c2")
	require.NoError(t, err)
	require.False(t, removed)
	summary, err = s.GetCosignSummary(r.ID)
	require.NoError(t, err)
	require.Equal(t, 1, summary.Count)
	require.Equal(t, "c1", summary.LatestUserID)

	_, err = s.AddCosign(model.NewId(), "c1", 1)
	require.ErrorIs(t, err, ErrRecognitionNotFound, "a canceled recognition takes no cosigns")
}

func TestUpdateRecognitionContent(t *testing.T) {
	s := newTestStore(t)
	kept := addValue(t, s, "team1", "Ownership")
	dropped := addValue(t, s, "team1", "Speed")
	added := addValue(t, s, "team1", "Care")
	switchedOff := addValue(t, s, "team1", "Old value")
	other := addValue(t, s, "team2", "Elsewhere")

	r := newRecognition("team1")
	require.NoError(t, s.CreateRecognition(r, []string{"u1"}, []string{kept.ID, dropped.ID}))
	// A value attached before it was switched off may stay.
	_, err := s.UpdateCompanyValue("team1", kept.ID, CompanyValuePatch{Active: boolPtr(false)}, "u1", 20)
	require.NoError(t, err)
	_, err = s.UpdateCompanyValue("team1", switchedOff.ID, CompanyValuePatch{Active: boolPtr(false)}, "u1", 20)
	require.NoError(t, err)

	require.NoError(t, s.UpdateRecognitionContent(r.ID, "a better message", []string{kept.ID, added.ID}))
	got, err := s.GetRecognition(r.ID)
	require.NoError(t, err)
	require.Equal(t, "a better message", got.Message)
	require.ElementsMatch(t, []string{kept.ID, added.ID}, got.ValueIDs)
	require.Equal(t, int64(100), got.CreatedAt, "editing keeps the send time")

	for name, bad := range map[string]string{"switched off": switchedOff.ID, "other team": other.ID, "unknown": model.NewId()} {
		t.Run(name, func(t *testing.T) {
			err := s.UpdateRecognitionContent(r.ID, "should not be saved", []string{added.ID, bad})
			require.ErrorIs(t, err, ErrValueNotUsable)
			var notUsable *ValueNotUsableError
			require.ErrorAs(t, err, &notUsable)
			require.Equal(t, bad, notUsable.ValueID)
			got, err := s.GetRecognition(r.ID)
			require.NoError(t, err)
			require.Equal(t, "a better message", got.Message, "nothing changes")
			require.ElementsMatch(t, []string{kept.ID, added.ID}, got.ValueIDs)
		})
	}

	require.ErrorIs(t, s.UpdateRecognitionContent(model.NewId(), "nobody here", nil), ErrRecognitionNotFound)
}

func TestCancelRecognitionTakesBackItsBadgesOnly(t *testing.T) {
	s := newTestStore(t)
	r := newRecognition("team1")
	require.NoError(t, s.CreateRecognition(r, []string{"u1"}, nil))
	require.NoError(t, s.AddRecognitionPost(r.ID, "card1", RecognitionPostCard, ""))
	_, err := s.AddCosign(r.ID, "c1", 10)
	require.NoError(t, err)

	fromRecognition := &OwnershipRow{ID: s.NewOwnershipID(), UserID: "u1", BadgeID: "b1", GrantedBy: "sender1", GrantedAt: 5}
	require.NoError(t, s.InsertOwnership(fromRecognition))
	_, err = s.db.Exec(`UPDATE badge_ownership SET recognition_id = $1 WHERE id = $2`, r.ID, fromRecognition.ID)
	require.NoError(t, err)
	elsewhere := &OwnershipRow{ID: s.NewOwnershipID(), UserID: "u1", BadgeID: "b1", GrantedBy: "admin", GrantedAt: 6}
	require.NoError(t, s.InsertOwnership(elsewhere))

	require.NoError(t, s.CancelRecognition(r.ID, 0))

	_, err = s.GetRecognition(r.ID)
	require.ErrorIs(t, err, ErrRecognitionNotFound)
	rows, err := s.GetUserOwnership("u1")
	require.NoError(t, err)
	require.Len(t, rows, 1)
	require.Equal(t, elsewhere.ID, rows[0].ID, "a badge given another way stays")
	var left int
	require.NoError(t, s.db.Get(&left,
		`SELECT (SELECT COUNT(*) FROM rr_recognition_cosigns) + (SELECT COUNT(*) FROM rr_recognition_posts)`))
	require.Zero(t, left)

	require.ErrorIs(t, s.CancelRecognition(r.ID, 0), ErrRecognitionNotFound)
}

func TestCancelRecognitionAfterItsBadgeWasTakenBack(t *testing.T) {
	s := newTestStore(t)
	r := newRecognition("team1")
	require.NoError(t, s.CreateRecognition(r, []string{"u1"}, nil))
	row := &OwnershipRow{ID: s.NewOwnershipID(), UserID: "u1", BadgeID: "b1", GrantedBy: "sender1", GrantedAt: 5}
	require.NoError(t, s.InsertOwnership(row))
	_, err := s.db.Exec(`UPDATE badge_ownership SET recognition_id = $1 WHERE id = $2`, r.ID, row.ID)
	require.NoError(t, err)
	// Taken back on the badge screen before the sender cancels.
	require.NoError(t, s.DeleteOwnershipEntry("b1", "u1", 5))

	require.NoError(t, s.CancelRecognition(r.ID, 0))
	_, err = s.GetRecognition(r.ID)
	require.ErrorIs(t, err, ErrRecognitionNotFound)
	rows, err := s.GetUserOwnership("u1")
	require.NoError(t, err)
	require.Empty(t, rows)
}
