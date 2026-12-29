package sqlstore

import (
	"fmt"
	"sort"
	"strings"

	"github.com/pkg/errors"
)

// What an operator reads to see that an upload went through and that the scheduled jobs run
// (spec-docs/operations.md, specs/033-operations).

// SchemaState is the migrations the database has against the ones this release brings.
type SchemaState struct {
	// Applied is how many migrations the database records, Latest the name of the newest.
	Applied int    `json:"applied"`
	Latest  string `json:"latest"`
	// Expected is how many this release has, ExpectedLatest the name of its newest.
	Expected       int    `json:"expected"`
	ExpectedLatest string `json:"expected_latest"`
}

// Current says the database has exactly the migrations of this release.
func (s SchemaState) Current() bool {
	return s.Applied == s.Expected && s.Latest == s.ExpectedLatest
}

// SchemaState reads the migration record and the migrations built into this release.
func (s *SQLStore) SchemaState() (SchemaState, error) {
	var state SchemaState
	entries, err := Assets.ReadDir("migrations")
	if err != nil {
		return state, errors.Wrap(err, "failed to read migration assets")
	}
	var names []string
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".up.sql") {
			names = append(names, strings.TrimSuffix(e.Name(), ".up.sql"))
		}
	}
	sort.Strings(names)
	state.Expected = len(names)
	if len(names) > 0 {
		state.ExpectedLatest = names[len(names)-1]
	}

	var rows []struct {
		Version int    `db:"version"`
		Name    string `db:"name"`
	}
	query := fmt.Sprintf(`SELECT version, name FROM %s_schema_migrations ORDER BY version`, migrationTablePrefix)
	if err := s.db.Select(&rows, query); err != nil {
		return state, errors.Wrap(err, "failed to read the migration record")
	}
	state.Applied = len(rows)
	if len(rows) > 0 {
		last := rows[len(rows)-1]
		// The record keeps the name without its number; the files carry both.
		state.Latest = fmt.Sprintf("%06d_%s", last.Version, last.Name)
	}
	return state, nil
}

// JobRuns is when a kind of scheduled job last finished in any team, and how many of its runs
// finished since a given time. It names no team.
type JobRuns struct {
	Kind           string `db:"kind" json:"kind"`
	LastFinishedAt int64  `db:"last_finished_at" json:"last_finished_at"`
	Recent         int    `db:"recent" json:"recent"`
}

// NotificationRunsByKind sums up the finished runs by kind. Runs are kept for 120 days, so a
// kind that has not run in that time is not listed.
func (s *SQLStore) NotificationRunsByKind(since int64) ([]JobRuns, error) {
	runs := []JobRuns{}
	err := s.db.Select(&runs, `
		SELECT kind, MAX(finished_at) AS last_finished_at, COUNT(*) FILTER (WHERE finished_at >= $1) AS recent
		  FROM rr_notification_runs GROUP BY kind ORDER BY kind`, since)
	return runs, errors.Wrap(err, "failed to read the scheduled job runs")
}
