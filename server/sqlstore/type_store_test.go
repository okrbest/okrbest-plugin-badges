package sqlstore

import (
	"database/sql"
	"net/url"
	"os"
	"testing"

	sq "github.com/Masterminds/squirrel"
	"github.com/jmoiron/sqlx"
	"github.com/larkox/mattermost-plugin-badges/badgesmodel"
	"github.com/mattermost/mattermost/server/public/model"
	"github.com/stretchr/testify/require"
)

// testDSNEnv names a PostgreSQL URL DSN (postgres://...) for store tests. Tests are skipped when it is unset.
const testDSNEnv = "BADGES_TEST_POSTGRES_DSN"

// newTestStore runs the migrations in a throwaway schema. The DSN always has
// binary_parameters=yes, which Mattermost server DSNs commonly use and which makes
// lib/pq send []byte arguments in binary format.
func newTestStore(t *testing.T) *SQLStore {
	t.Helper()
	dsn := os.Getenv(testDSNEnv)
	if dsn == "" {
		t.Skipf("%s is not set", testDSNEnv)
	}

	u, err := url.Parse(dsn)
	require.NoError(t, err)
	if u.Scheme != "postgres" && u.Scheme != "postgresql" {
		t.Fatalf("%s must be a URL DSN (postgres://...)", testDSNEnv)
	}
	q := u.Query()
	q.Set("binary_parameters", "yes")
	u.RawQuery = q.Encode()

	admin, err := sql.Open("postgres", u.String())
	require.NoError(t, err)
	t.Cleanup(func() { _ = admin.Close() })

	schema := "badgestest_" + model.NewId()
	_, err = admin.Exec("CREATE SCHEMA " + schema)
	require.NoError(t, err)
	t.Cleanup(func() {
		if _, dropErr := admin.Exec("DROP SCHEMA " + schema + " CASCADE"); dropErr != nil {
			t.Errorf("failed to drop test schema %s: %v", schema, dropErr)
		}
	})

	q.Set("search_path", schema)
	u.RawQuery = q.Encode()
	db, err := sql.Open("postgres", u.String())
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	s := &SQLStore{
		db:      sqlx.NewDb(db, model.DatabaseDriverPostgres),
		builder: sq.StatementBuilder.PlaceholderFormat(sq.Dollar),
	}
	require.NoError(t, s.RunMigrations())
	return s
}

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
