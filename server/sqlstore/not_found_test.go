package sqlstore

import (
	"errors"
	"testing"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/stretchr/testify/require"

	"github.com/larkox/mattermost-plugin-badges/badgesmodel"
)

// The plugin turns these errors into translated messages, so callers must be
// able to recognize them. The English text stays as it was.
func TestNotFoundErrorsAreRecognizable(t *testing.T) {
	s := newTestStore(t)

	_, err := s.GetBadge(badgesmodel.BadgeID(model.NewId()))
	require.True(t, errors.Is(err, ErrBadgeNotFound), "GetBadge: %v", err)
	require.EqualError(t, err, "badge not found")

	err = s.UpdateBadge(&badgesmodel.Badge{ID: badgesmodel.BadgeID(model.NewId()), Name: "x", Type: "t"})
	require.True(t, errors.Is(err, ErrBadgeNotFound), "UpdateBadge: %v", err)

	_, err = s.GetType(badgesmodel.BadgeType(model.NewId()))
	require.True(t, errors.Is(err, ErrTypeNotFound), "GetType: %v", err)
	require.EqualError(t, err, "type not found")

	err = s.UpdateType(&badgesmodel.BadgeTypeDefinition{ID: badgesmodel.BadgeType(model.NewId()), Name: "x"})
	require.True(t, errors.Is(err, ErrTypeNotFound), "UpdateType: %v", err)
}
