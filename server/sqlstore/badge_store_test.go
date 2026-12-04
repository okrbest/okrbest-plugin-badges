package sqlstore

import (
	"testing"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/stretchr/testify/require"

	"github.com/larkox/mattermost-plugin-badges/badgesmodel"
)

func TestBadgeLifecycle(t *testing.T) {
	s := newTestStore(t)

	bt := &badgesmodel.BadgeTypeDefinition{
		ID:        badgesmodel.BadgeType(model.NewId()),
		Name:      "Team",
		CreatedBy: model.NewId(),
	}
	require.NoError(t, s.InsertType(bt))

	b := &badgesmodel.Badge{
		ID:          badgesmodel.BadgeID(model.NewId()),
		Name:        "Helper",
		Description: "Helped a teammate",
		Image:       "/static/helper.png",
		ImageType:   badgesmodel.ImageTypeRelativeURL,
		Multiple:    true,
		Type:        bt.ID,
		CreatedBy:   model.NewId(),
	}
	require.NoError(t, s.InsertBadge(b))

	got, err := s.GetBadge(b.ID)
	require.NoError(t, err)
	require.Equal(t, b, got)

	byType, err := s.GetBadgesByType(bt.ID)
	require.NoError(t, err)
	require.Equal(t, []*badgesmodel.Badge{b}, byType)

	b.Name = "Great helper"
	b.Description = "Helped many teammates"
	b.Image = "star"
	b.ImageType = badgesmodel.ImageTypeEmoji
	b.Multiple = false
	require.NoError(t, s.UpdateBadge(b))

	got, err = s.GetBadge(b.ID)
	require.NoError(t, err)
	require.Equal(t, b, got)

	require.NoError(t, s.DeleteBadge(b.ID))

	_, err = s.GetBadge(b.ID)
	require.Error(t, err)

	byType, err = s.GetBadgesByType(bt.ID)
	require.NoError(t, err)
	require.Empty(t, byType)
}
