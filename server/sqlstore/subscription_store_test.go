package sqlstore

import (
	"testing"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/stretchr/testify/require"

	"github.com/larkox/mattermost-plugin-badges/badgesmodel"
)

func TestSubscriptionAddQueryDelete(t *testing.T) {
	s := newTestStore(t)

	typeA := badgesmodel.BadgeType(model.NewId())
	typeB := badgesmodel.BadgeType(model.NewId())
	channel1 := model.NewId()
	channel2 := model.NewId()

	require.NoError(t, s.InsertSubscription(typeA, channel1))
	require.NoError(t, s.InsertSubscription(typeA, channel2))
	require.NoError(t, s.InsertSubscription(typeB, channel1))

	channels, err := s.GetTypeSubscriptionChannels(typeA)
	require.NoError(t, err)
	require.ElementsMatch(t, []string{channel1, channel2}, channels)

	types, err := s.GetChannelSubscriptionTypes(channel1)
	require.NoError(t, err)
	require.ElementsMatch(t, []badgesmodel.BadgeType{typeA, typeB}, types)

	require.NoError(t, s.DeleteSubscription(typeA, channel1))

	channels, err = s.GetTypeSubscriptionChannels(typeA)
	require.NoError(t, err)
	require.ElementsMatch(t, []string{channel2}, channels)

	types, err = s.GetChannelSubscriptionTypes(channel1)
	require.NoError(t, err)
	require.ElementsMatch(t, []badgesmodel.BadgeType{typeB}, types)
}
