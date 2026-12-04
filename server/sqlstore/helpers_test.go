package sqlstore

import (
	"database/sql"
	"net/url"
	"os"
	"testing"

	sq "github.com/Masterminds/squirrel"
	"github.com/jmoiron/sqlx"
	"github.com/mattermost/mattermost/server/public/model"
	"github.com/stretchr/testify/require"
)

// testDSNEnv names a PostgreSQL URL DSN (postgres://...) for store tests. Tests are skipped when it is unset,
// unless testRequireDBEnv is "true".
const testDSNEnv = "BADGES_TEST_POSTGRES_DSN"

// testRequireDBEnv makes store tests fail instead of skip when no DSN is set. CI sets it so that
// a missing database cannot turn the run green. Any value other than true, false or empty fails the tests.
const testRequireDBEnv = "BADGES_TEST_REQUIRE_DB"

// newTestStore runs the migrations in a throwaway schema. The DSN always has
// binary_parameters=yes, which Mattermost server DSNs commonly use and which makes
// lib/pq send []byte arguments in binary format.
func newTestStore(t *testing.T) *SQLStore {
	t.Helper()
	requireDB := os.Getenv(testRequireDBEnv)
	if requireDB != "" && requireDB != "true" && requireDB != "false" {
		// A value like TRUE or 1 would otherwise read as "not required" and let the tests skip.
		t.Fatalf("%s must be true, false or unset, got %q", testRequireDBEnv, requireDB)
	}
	dsn := os.Getenv(testDSNEnv)
	if dsn == "" {
		if requireDB == "true" {
			t.Fatalf("%s is not set and %s=true", testDSNEnv, testRequireDBEnv)
		}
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
