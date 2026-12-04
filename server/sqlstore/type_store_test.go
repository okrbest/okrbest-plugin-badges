package sqlstore

import (
	"testing"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/stretchr/testify/require"

	"github.com/larkox/mattermost-plugin-badges/badgesmodel"
)

func TestInsertAndUpdateTypeStoresPermissionSchemes(t *testing.T) {
	s := newTestStore(t)

	bt := &badgesmodel.BadgeTypeDefinition{
		ID:        badgesmodel.BadgeType(model.NewId()),
		Name:      "QA type",
		CreatedBy: model.NewId(),
		CanGrant:  badgesmodel.PermissionScheme{Everyone: true},
		CanCreate: badgesmodel.PermissionScheme{AllowList: map[string]bool{"user1": true}},
	}
	require.NoError(t, s.InsertType(bt))

	got, err := s.GetType(bt.ID)
	require.NoError(t, err)
	require.True(t, got.CanGrant.Everyone)
	require.True(t, got.CanCreate.AllowList["user1"])

	bt.CanGrant = badgesmodel.PermissionScheme{Roles: map[string]bool{"system_admin": true}}
	require.NoError(t, s.UpdateType(bt))

	got, err = s.GetType(bt.ID)
	require.NoError(t, err)
	require.False(t, got.CanGrant.Everyone)
	require.True(t, got.CanGrant.Roles["system_admin"])
}
