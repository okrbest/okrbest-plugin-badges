package sqlstore

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSystemValueSetGetOverwrite(t *testing.T) {
	s := newTestStore(t)

	value, err := s.getSystemValue(s.db, "missing")
	require.NoError(t, err)
	require.Equal(t, "", value)

	require.NoError(t, s.setSystemValue(s.db, "TestKey", "first"))

	value, err = s.getSystemValue(s.db, "TestKey")
	require.NoError(t, err)
	require.Equal(t, "first", value)

	require.NoError(t, s.setSystemValue(s.db, "TestKey", "second"))

	value, err = s.getSystemValue(s.db, "TestKey")
	require.NoError(t, err)
	require.Equal(t, "second", value)

	var rows int
	require.NoError(t, s.db.Get(&rows, `SELECT COUNT(*) FROM Badges_System WHERE SKey = $1`, "TestKey"))
	require.Equal(t, 1, rows)
}
