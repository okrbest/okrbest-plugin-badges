package sqlstore

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/mattermost/mattermost/server/public/plugin/plugintest"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/larkox/mattermost-plugin-badges/badgesmodel"
)

// kvFixture is the data an older plugin version kept in the KV store, in the shapes it stored them.
type kvFixture struct {
	types         []*badgesmodel.BadgeTypeDefinition
	badges        []*badgesmodel.Badge
	ownership     badgesmodel.OwnershipList
	subscriptions []badgesmodel.Subscription
}

func newKVFixture() kvFixture {
	typeID := badgesmodel.BadgeType(model.NewId())
	single := &badgesmodel.Badge{
		ID:          badgesmodel.BadgeID(model.NewId()),
		Name:        "Welcome",
		Description: "Joined the team",
		Image:       "wave",
		ImageType:   badgesmodel.ImageTypeEmoji,
		Multiple:    false,
		Type:        typeID,
		CreatedBy:   model.NewId(),
	}
	repeatable := &badgesmodel.Badge{
		ID:          badgesmodel.BadgeID(model.NewId()),
		Name:        "Helper",
		Description: "Helped a teammate",
		Image:       "/static/helper.png",
		ImageType:   badgesmodel.ImageTypeRelativeURL,
		Multiple:    true,
		Type:        typeID,
		CreatedBy:   model.NewId(),
	}
	userID := model.NewId()
	granterID := model.NewId()
	return kvFixture{
		types: []*badgesmodel.BadgeTypeDefinition{{
			ID:        typeID,
			Name:      "Team",
			Frame:     "gold",
			CreatedBy: model.NewId(),
			CanGrant:  badgesmodel.PermissionScheme{Everyone: true},
			CanCreate: badgesmodel.PermissionScheme{AllowList: map[string]bool{"user1": true}},
		}},
		badges: []*badgesmodel.Badge{single, repeatable},
		ownership: badgesmodel.OwnershipList{
			{User: userID, GrantedBy: granterID, Badge: repeatable.ID, Reason: "Fixed the build", Time: time.UnixMilli(1_700_000_000_123).UTC()},
			{User: userID, GrantedBy: granterID, Badge: repeatable.ID, Reason: "", Time: time.UnixMilli(1_700_000_500_456).UTC()},
		},
		subscriptions: []badgesmodel.Subscription{{TypeID: typeID, ChannelID: model.NewId()}},
	}
}

func mustJSON(t *testing.T, v any) []byte {
	t.Helper()
	data, err := json.Marshal(v)
	require.NoError(t, err)
	return data
}

// newKVAPI returns a plugin API whose KV store holds f. A nil f means every key is empty.
func newKVAPI(t *testing.T, f *kvFixture) *plugintest.API {
	api := &plugintest.API{}
	values := map[string][]byte{kvKeyTypes: nil, kvKeyBadges: nil, kvKeyOwnership: nil, kvKeySubscriptions: nil}
	if f != nil {
		values[kvKeyTypes] = mustJSON(t, f.types)
		values[kvKeyBadges] = mustJSON(t, f.badges)
		values[kvKeyOwnership] = mustJSON(t, f.ownership)
		values[kvKeySubscriptions] = mustJSON(t, f.subscriptions)
	}
	for key, value := range values {
		api.On("KVGet", key).Return(value, (*model.AppError)(nil)).Once()
	}
	return api
}

func countRows(t *testing.T, s *SQLStore) map[string]int {
	t.Helper()
	counts := map[string]int{}
	for _, table := range []string{"badge_types", "badges", "badge_ownership", "badge_subscriptions"} {
		var n int
		require.NoError(t, s.db.Get(&n, "SELECT COUNT(*) FROM "+table))
		counts[table] = n
	}
	return counts
}

func TestMigrateFromKVCopiesAllData(t *testing.T) {
	s := newTestStore(t)
	f := newKVFixture()
	api := newKVAPI(t, &f)

	require.NoError(t, s.MigrateFromKV(api))
	api.AssertExpectations(t)

	// Types, including the permission schemes stored as JSONB (lost under binary parameters in 0-3).
	kvType := f.types[0]
	gotType, err := s.GetType(kvType.ID)
	require.NoError(t, err)
	require.Equal(t, kvType.Name, gotType.Name)
	require.Equal(t, kvType.Frame, gotType.Frame)
	require.Equal(t, kvType.CreatedBy, gotType.CreatedBy)
	require.Equal(t, kvType.CanGrant, gotType.CanGrant)
	require.Equal(t, kvType.CanCreate, gotType.CanCreate)

	for _, kvBadge := range f.badges {
		gotBadge, getErr := s.GetBadge(kvBadge.ID)
		require.NoError(t, getErr)
		require.Equal(t, kvBadge, gotBadge)
	}

	// Ownership rows get new ids, NULL for an empty reason and the grant time in milliseconds.
	rows, err := s.GetUserOwnership(f.ownership[0].User)
	require.NoError(t, err)
	require.Len(t, rows, 2)
	newest, oldest := rows[0], rows[1]
	require.NotEmpty(t, newest.ID)
	require.NotEmpty(t, oldest.ID)
	require.NotEqual(t, newest.ID, oldest.ID)
	require.Equal(t, int64(1_700_000_500_456), newest.GrantedAt)
	require.Nil(t, newest.Reason)
	require.Equal(t, int64(1_700_000_000_123), oldest.GrantedAt)
	require.NotNil(t, oldest.Reason)
	require.Equal(t, "Fixed the build", *oldest.Reason)
	for _, row := range rows {
		require.Equal(t, string(f.ownership[0].Badge), row.BadgeID)
		require.Equal(t, f.ownership[0].GrantedBy, row.GrantedBy)
	}

	sub := f.subscriptions[0]
	channels, err := s.GetTypeSubscriptionChannels(sub.TypeID)
	require.NoError(t, err)
	require.Equal(t, []string{sub.ChannelID}, channels)

	done, err := s.getSystemValue(s.db, kvMigrationDoneKey)
	require.NoError(t, err)
	require.Equal(t, kvMigrationDoneVal, done)

	require.Equal(t, map[string]int{"badge_types": 1, "badges": 2, "badge_ownership": 2, "badge_subscriptions": 1}, countRows(t, s))
}

// A row the new schema rejects is skipped; it must not abort the rows after it or the commit.
func TestMigrateFromKVSkipsRejectedRow(t *testing.T) {
	s := newTestStore(t)
	f := newKVFixture()
	tooLong := &badgesmodel.Badge{
		ID:        badgesmodel.BadgeID(model.NewId()),
		Name:      strings.Repeat("x", 129), // badges.name is VARCHAR(128)
		Image:     "x",
		ImageType: badgesmodel.ImageTypeEmoji,
		Type:      f.types[0].ID,
		CreatedBy: model.NewId(),
	}
	f.badges = []*badgesmodel.Badge{f.badges[0], tooLong, f.badges[1]}
	api := newKVAPI(t, &f)

	require.NoError(t, s.MigrateFromKV(api))
	api.AssertExpectations(t)

	_, err := s.GetBadge(tooLong.ID)
	require.Error(t, err)
	for _, kvBadge := range []*badgesmodel.Badge{f.badges[0], f.badges[2]} {
		_, getErr := s.GetBadge(kvBadge.ID)
		require.NoError(t, getErr)
	}

	done, err := s.getSystemValue(s.db, kvMigrationDoneKey)
	require.NoError(t, err)
	require.Equal(t, kvMigrationDoneVal, done)
	require.Equal(t, map[string]int{"badge_types": 1, "badges": 2, "badge_ownership": 2, "badge_subscriptions": 1}, countRows(t, s))
}

func TestMigrateFromKVSkipsWhenAlreadyDone(t *testing.T) {
	s := newTestStore(t)
	f := newKVFixture()
	require.NoError(t, s.MigrateFromKV(newKVAPI(t, &f)))
	before := countRows(t, s)

	rerunAPI := &plugintest.API{}
	require.NoError(t, s.MigrateFromKV(rerunAPI))

	rerunAPI.AssertNotCalled(t, "KVGet", mock.Anything)
	require.Equal(t, before, countRows(t, s))
}

func TestMigrateFromKVWithEmptyKV(t *testing.T) {
	s := newTestStore(t)
	api := newKVAPI(t, nil)

	require.NoError(t, s.MigrateFromKV(api))
	api.AssertExpectations(t)

	done, err := s.getSystemValue(s.db, kvMigrationDoneKey)
	require.NoError(t, err)
	require.Equal(t, kvMigrationDoneVal, done)
	require.Equal(t, map[string]int{"badge_types": 0, "badges": 0, "badge_ownership": 0, "badge_subscriptions": 0}, countRows(t, s))
}
