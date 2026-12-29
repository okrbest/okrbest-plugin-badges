package sqlstore

import (
	"fmt"
	"sort"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// What spec-docs/operations.md says about going back, kept true (specs/033-operations FR-004,
// FR-005).

// upMigrations are the names of the migrations, oldest first, without the direction.
func upMigrations(t *testing.T) []string {
	t.Helper()
	entries, err := Assets.ReadDir("migrations")
	require.NoError(t, err)
	var names []string
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".up.sql") {
			names = append(names, strings.TrimSuffix(e.Name(), ".up.sql"))
		}
	}
	sort.Strings(names)
	return names
}

// schemaShape lists what the plugin made in its schema: columns, indexes, triggers, functions.
func schemaShape(t *testing.T, s *SQLStore) []string {
	t.Helper()
	var shape []string
	for _, q := range []string{
		`SELECT 'column ' || table_name || '.' || column_name || ' ' || data_type || ' ' || is_nullable || ' ' || COALESCE(column_default, '')
		   FROM information_schema.columns WHERE table_schema = current_schema() AND table_name <> 'badges_schema_migrations'`,
		`SELECT 'index ' || indexdef FROM pg_indexes WHERE schemaname = current_schema() AND tablename <> 'badges_schema_migrations'`,
		`SELECT 'trigger ' || event_object_table || '.' || trigger_name || ' ' || event_manipulation
		   FROM information_schema.triggers WHERE trigger_schema = current_schema()`,
		`SELECT 'function ' || routine_name FROM information_schema.routines WHERE routine_schema = current_schema()`,
		`SELECT 'constraint ' || conrelid::regclass::text || ' ' || pg_get_constraintdef(oid)
		   FROM pg_constraint WHERE connamespace = current_schema()::regnamespace AND conrelid::regclass::text <> 'badges_schema_migrations'`,
	} {
		var rows []string
		require.NoError(t, s.db.Select(&rows, q))
		shape = append(shape, rows...)
	}
	sort.Strings(shape)
	return shape
}

// Every migration after the first can be taken back, newest first, and brought up again to the
// same schema. The first one made the tables of the original badges and its down does nothing
// (it shipped that way), so what is left is the schema release 0.3.0 runs on. This is the order
// the operations document gives.
func TestEveryRecognitionMigrationReverses(t *testing.T) {
	s := newTestStore(t)
	before := schemaShape(t, s)
	require.NotEmpty(t, before)
	seedForReversal(t, s)

	names := upMigrations(t)
	require.Equal(t, "000001_init", names[0])
	for i := len(names) - 1; i >= 1; i-- {
		name := names[i]
		down, err := Assets.ReadFile("migrations/" + name + ".down.sql")
		require.NoError(t, err, name)
		_, err = s.db.Exec(string(down))
		require.NoError(t, err, "down of %s", name)

		// The record of the migration goes with it, as the document says.
		var version int
		_, err = fmt.Sscanf(name, "%06d_", &version)
		require.NoError(t, err)
		res, err := s.db.Exec(`DELETE FROM badges_schema_migrations WHERE version = $1`, version)
		require.NoError(t, err)
		n, err := res.RowsAffected()
		require.NoError(t, err)
		require.EqualValues(t, 1, n, "the record of %s", name)
	}

	// Only the original badge tables are left, as the first migration made them (and the
	// migration library's own record and lock tables).
	var tables []string
	require.NoError(t, s.db.Select(&tables, `SELECT table_name FROM information_schema.tables
		WHERE table_schema = current_schema() AND table_name NOT IN ('badges_schema_migrations', 'db_lock') ORDER BY table_name`))
	require.Equal(t, []string{"badge_ownership", "badge_subscriptions", "badge_types", "badges", "badges_system"}, tables)
	for _, line := range schemaShape(t, s) {
		require.NotContains(t, line, "rr_", "nothing of the recognition features is left")
		require.NotContains(t, line, "recognition_id")
		require.False(t, strings.HasPrefix(line, "trigger ") || strings.HasPrefix(line, "function "), line)
	}

	// The original badges are still there: the type, the badge and who was given it.
	for table, want := range map[string]int{"badge_types": 1, "badges": 1, "badge_ownership": 1} {
		var n int
		require.NoError(t, s.db.Get(&n, "SELECT COUNT(*) FROM "+table))
		require.Equal(t, want, n, table)
	}

	// Release 0.3.0, with its one migration, starts on what is left.
	require.NoError(t, s.runMigrations(func(name string) bool { return name == names[0] }))

	require.NoError(t, s.RunMigrations())
	require.Equal(t, before, schemaShape(t, s))
}

// An older release has fewer migrations than the database has applied. The migration library
// lets it start as long as the applied ones are not more than its migration files (up and down,
// so twice its migrations); past that it refuses and the plugin does not start. 0.3.0 has one
// migration, so it starts on a schema of at most two.
func TestAnOlderReleaseOpensANewerSchemaUpToTwiceItsMigrations(t *testing.T) {
	s := newTestStore(t)
	names := upMigrations(t)
	applied := len(names)

	for _, has := range []int{1, applied/2 - 1 + applied%2, (applied + 1) / 2, applied - 1} {
		older := map[string]bool{}
		for _, name := range names[:has] {
			older[name] = true
		}
		err := s.runMigrations(func(name string) bool { return older[name] })
		if applied <= 2*has {
			require.NoError(t, err, "a release with %d migrations on a schema of %d", has, applied)
		} else {
			require.ErrorContains(t, err, "migration mismatch", "a release with %d migrations on a schema of %d", has, applied)
		}
	}

	// Nothing was changed by trying.
	var n int
	require.NoError(t, s.db.Get(&n, `SELECT COUNT(*) FROM badges_schema_migrations`))
	require.Equal(t, applied, n)
}

// seedForReversal puts rows where the downs do more than drop a table: every kind of ledger
// line and every category of audit line (the downs put back narrower checks, which the rows
// left must pass), and an original badge given through a recognition.
func seedForReversal(t *testing.T, s *SQLStore) {
	t.Helper()
	exec := func(query string, args ...any) {
		t.Helper()
		_, err := s.db.Exec(query, args...)
		require.NoError(t, err, query)
	}
	exec(`INSERT INTO badge_types (id, name, created_by) VALUES ('type1', 'kind', 'bot')`)
	exec(`INSERT INTO badges (id, name, image, type_id, created_by) VALUES ('badge1', 'star', 'star', 'type1', 'bot')`)
	exec(`INSERT INTO badge_ownership (id, user_id, badge_id, granted_by, granted_at, recognition_id) VALUES ('own1', 'user1', 'badge1', 'bot', 1, 'rec1')`)

	total := 0
	for i, kind := range []string{"recognition", "recognition_cancel", "redemption", "redemption_refund", "adjustment", "departed_settlement", "award_bonus"} {
		delta := 10 + i
		total += delta
		exec(`INSERT INTO rr_point_ledger (id, team_id, user_id, kind, delta, idempotency_key, created_at) VALUES ($1, 'team1', 'user1', $2, $3, $4, 1)`,
			fmt.Sprintf("ledger%d", i), kind, delta, "key-"+kind)
	}
	exec(`INSERT INTO rr_point_balances (team_id, user_id, balance, updated_at) VALUES ('team1', 'user1', $1, 1)`, total)

	for i, line := range [][2]string{
		{"adjustment", "points_adjusted"}, {"settings", "points_settings_changed"}, {"settings", "settlement_manager_added"},
		{"reward", "reward_created"}, {"redemption", "redemption_requested"}, {"recognition", "recognition_hidden"},
		{"review", "mutual_reviewed"}, {"departure", "departed_settled"}, {"award", "award_bonus_paid"},
	} {
		exec(`INSERT INTO rr_audit_log (id, team_id, category, action, entity_type, entity_id, created_at) VALUES ($1, 'team1', $2, $3, 'thing', 'thing1', 1)`,
			fmt.Sprintf("audit%d", i), line[0], line[1])
	}
}
