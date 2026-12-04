package sqlstore

import (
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
