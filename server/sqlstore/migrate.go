package sqlstore

import (
	"context"
	"fmt"
	"strings"

	"github.com/mattermost/morph"
	"github.com/mattermost/morph/drivers/postgres"
	"github.com/mattermost/morph/sources/embedded"
	"github.com/pkg/errors"

	_ "github.com/lib/pq"
)

const migrationTablePrefix = "badges"

func (s *SQLStore) RunMigrations() error {
	return s.runMigrations(func(string) bool { return true })
}

// runMigrations applies the migrations a release has: has says whether a migration, named
// without its direction, is one of them. Tests use it to stand in for an older release.
func (s *SQLStore) runMigrations(has func(name string) bool) error {
	driver, err := postgres.WithInstance(s.db.DB)
	if err != nil {
		return errors.Wrap(err, "failed to create migration driver")
	}

	assetsList, err := Assets.ReadDir("migrations")
	if err != nil {
		return errors.Wrap(err, "failed to read migration assets")
	}

	assetNames := make([]string, 0, len(assetsList))
	for _, entry := range assetsList {
		name := strings.TrimSuffix(strings.TrimSuffix(entry.Name(), ".up.sql"), ".down.sql")
		if has(name) {
			assetNames = append(assetNames, entry.Name())
		}
	}

	src, err := embedded.WithInstance(&embedded.AssetSource{
		Names: assetNames,
		AssetFunc: func(name string) ([]byte, error) {
			return Assets.ReadFile("migrations/" + name)
		},
	})
	if err != nil {
		return errors.Wrap(err, "failed to create migration source")
	}

	engine, err := morph.New(context.Background(), driver, src,
		morph.WithLock(fmt.Sprintf("%s-migration-lock", migrationTablePrefix)),
		morph.SetMigrationTableName(fmt.Sprintf("%s_schema_migrations", migrationTablePrefix)),
		morph.SetStatementTimeoutInSeconds(100000),
	)
	if err != nil {
		return errors.Wrap(err, "failed to create migration engine")
	}
	// A close error after the migrations ran does not change their result.
	defer func() { _ = engine.Close() }()

	if err := engine.ApplyAll(); err != nil {
		return errors.Wrap(err, "failed to apply migrations")
	}

	return nil
}
