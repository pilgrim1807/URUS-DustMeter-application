package migrate

import (
	"github.com/golang-migrate/migrate"
	"github.com/golang-migrate/migrate/database"
	_ "github.com/golang-migrate/migrate/source/file"
	"github.com/pkg/errors"

	"fmt"
)

type direction string

const (
	none direction = ""
	up   direction = "up"
	down direction = "down"
)

// MaybeMigrate is a function that performs two tasks:
// 1. If it's passed a specific option (either UpWithMigrations(..) or DownWithMigrations(..)),
//    it migrates using migration files in the directory specified in this option.
// 2. Then it verifies that the currently applied migration version is equal to `assertVersion`.
//    If it's told to migrate down, the verification is not performed, because it makes no sense.
func MaybeMigrate(assertVersion Version, dbName string, driver database.Driver, opts ...Option) error {
	options := NewOptions(assertVersion, opts...)

	m, err := migrate.NewWithDatabaseInstance(
		fmt.Sprintf("file://%v", options.migrationsPath),
		dbName,
		driver,
	)

	if err != nil {
		return errors.Wrap(err, "failed to init migrations")
	}

	// this will migrate if `options.dir` is either `up` or `down`
	// otherwise will do nothing
	err = doMigrate(options.dir, m)
	if err != nil {
		return errors.Wrapf(err, "failed to apply migrations (migrations path=%v)", options.migrationsPath)
	}

	// verify the applied migration version
	if options.dir != down {
		return errors.Wrap(assertMigrationVersion(options.assertVersion, m), "migration version assertion failed")
	}

	return nil
}

func doMigrate(dir direction, m *migrate.Migrate) error {
	var err error

	switch dir {
	case up:
		err = m.Up()
	case down:
		err = m.Down()
	default:
		// no change needed
	}

	if err == migrate.ErrNoChange {
		return nil
	}

	return err
}

func assertMigrationVersion(version Version, m *migrate.Migrate) error {
	v, d, err := m.Version()
	if err != nil {
		return err
	}

	if d {
		return fmt.Errorf("migration is in a dirty state")
	}

	if v != uint(version) {
		return fmt.Errorf("migration version is not the one expected: (expected) %v != (actual) %v", version, v)
	}

	return nil
}
