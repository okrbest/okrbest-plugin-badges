package sqlstore

import (
	"database/sql"
	"testing"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/stretchr/testify/require"

	"github.com/larkox/mattermost-plugin-badges/badgesmodel"
)

func TestOwnershipGrantAndRevokeByGrantTime(t *testing.T) {
	s := newTestStore(t)

	badge := &badgesmodel.Badge{
		ID:        badgesmodel.BadgeID(model.NewId()),
		Name:      "Repeatable",
		Image:     "star",
		ImageType: badgesmodel.ImageTypeEmoji,
		Multiple:  true,
		Type:      badgesmodel.BadgeType(model.NewId()),
		CreatedBy: model.NewId(),
	}
	require.NoError(t, s.InsertBadge(badge))

	userID := model.NewId()
	granterID := model.NewId()
	reason := "Shipped the release"
	first := &OwnershipRow{
		ID:        s.NewOwnershipID(),
		UserID:    userID,
		BadgeID:   string(badge.ID),
		GrantedBy: granterID,
		Reason:    &reason,
		GrantedAt: 1_700_000_000_000,
	}
	second := &OwnershipRow{
		ID:        s.NewOwnershipID(),
		UserID:    userID,
		BadgeID:   string(badge.ID),
		GrantedBy: granterID,
		Reason:    nil,
		GrantedAt: 1_700_000_100_000,
	}
	require.NoError(t, s.InsertOwnership(first))

	owned, err := s.IsOwned(userID, badge.ID)
	require.NoError(t, err)
	require.True(t, owned)

	owned, err = s.IsOwned(model.NewId(), badge.ID)
	require.NoError(t, err)
	require.False(t, owned)

	require.NoError(t, s.InsertOwnership(second))

	// Both queries return the newest grant first.
	byUser, err := s.GetUserOwnership(userID)
	require.NoError(t, err)
	require.Equal(t, []*OwnershipRow{second, first}, byUser)

	byBadge, err := s.GetBadgeOwnership(badge.ID)
	require.NoError(t, err)
	require.Equal(t, []*OwnershipRow{second, first}, byBadge)

	require.NoError(t, s.DeleteOwnershipEntry(badge.ID, userID, first.GrantedAt))

	byUser, err = s.GetUserOwnership(userID)
	require.NoError(t, err)
	require.Equal(t, []*OwnershipRow{second}, byUser)

	owned, err = s.IsOwned(userID, badge.ID)
	require.NoError(t, err)
	require.True(t, owned)
}

func TestGrantRecognitionBadge(t *testing.T) {
	s := newTestStore(t)
	newBadge := func(multiple bool) badgesmodel.BadgeID {
		b := &badgesmodel.Badge{
			ID: badgesmodel.BadgeID(model.NewId()), Name: "Badge " + model.NewId(), Image: "star",
			ImageType: badgesmodel.ImageTypeEmoji, Multiple: multiple,
			Type: badgesmodel.BadgeType(model.NewId()), CreatedBy: model.NewId(),
		}
		require.NoError(t, s.InsertBadge(b))
		return b.ID
	}
	recognitionID := model.NewId()
	recognitionOf := func(userID string) []string {
		rows := []sql.NullString{}
		require.NoError(t, s.db.Select(&rows,
			`SELECT recognition_id FROM badge_ownership WHERE user_id = $1 ORDER BY granted_at`, userID))
		ids := []string{}
		for _, r := range rows {
			ids = append(ids, r.String)
		}
		return ids
	}

	repeatable := newBadge(true)
	for i := 0; i < 2; i++ {
		granted, err := s.GrantRecognitionBadge(repeatable, "u1", "sender1", recognitionID, int64(10+i))
		require.NoError(t, err)
		require.True(t, granted)
	}
	ids := recognitionOf("u1")
	require.Len(t, ids, 2)
	require.Equal(t, []string{recognitionID, recognitionID}, ids)

	once := newBadge(false)
	require.NoError(t, s.InsertOwnership(&OwnershipRow{ID: s.NewOwnershipID(), UserID: "u2", BadgeID: string(once), GrantedBy: "admin", GrantedAt: 1}))
	granted, err := s.GrantRecognitionBadge(once, "u2", "sender1", recognitionID, 20)
	require.NoError(t, err)
	require.False(t, granted, "a badge given once is not given again")
	require.Equal(t, []string{""}, recognitionOf("u2"))

	_, err = s.GrantRecognitionBadge(badgesmodel.BadgeID(model.NewId()), "u3", "sender1", recognitionID, 30)
	require.ErrorIs(t, err, ErrBadgeNotFound)
}
