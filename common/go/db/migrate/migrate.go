package migrate

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/gocql/gocql"
	"github.com/golang-migrate/migrate"
	"github.com/golang-migrate/migrate/database/cassandra"
	"github.com/golang-migrate/migrate/database/postgres"
	_ "github.com/golang-migrate/migrate/source/file"
	"github.com/prometheus/client_golang/prometheus"
	log "github.com/sirupsen/logrus"
)

type Migrator struct {
	*migrate.Migrate
	actualVersion uint
}

func NewWithPGInstance(db *sql.DB, migrationsPath string, actualVersion uint) (*Migrator, error) {
	driver, err := postgres.WithInstance(db, &postgres.Config{})
	if err != nil {
		return nil, err
	}

	m, err := migrate.NewWithDatabaseInstance(
		fmt.Sprintf("file://%v", migrationsPath),
		"postgres",
		driver,
	)

	if err != nil {
		return nil, err
	}

	return &Migrator{m, actualVersion}, nil
}

func NewWithScyllaClusterConfig(cfg *gocql.ClusterConfig, migrationsPath string, actualVersion uint) (*Migrator, error) {
	c := new(cassandra.Cassandra)
	url := fmt.Sprintf("cassandra://%v:%v/%v?timeout=%v&x-multi-statement=true", cfg.Hosts[0], cfg.Port, cfg.Keyspace, cfg.Timeout)

	driver, err := c.Open(url)
	if err != nil {
		return nil, err
	}

	m, err := migrate.NewWithDatabaseInstance(
		fmt.Sprintf("file://%v", migrationsPath),
		"cassandra",
		driver,
	)

	if err != nil {
		return nil, err
	}

	return &Migrator{m, actualVersion}, nil
}

// Up migrates up to the `actualVersion` specified in the constructor
func (m *Migrator) Up() error {
	return m.UpTo(m.actualVersion)
}

// UpTo migrates up to requested version
// It errors if requested version number is less than current
func (m *Migrator) UpTo(version uint) error {
	v, d, err := m.Version()
	if err != nil && err != migrate.ErrNilVersion {
		return err
	}

	if d {
		return fmt.Errorf("migration is in a dirty state")
	}

	if version < v {
		return fmt.Errorf("requested version is less than current version: %v < %v", version, v)
	}

	err = m.Migrate.Migrate(version)
	if err == migrate.ErrNoChange {
		return nil
	}

	return err
}

func (m *Migrator) EnsureVersion(version uint) error {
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

func (m *Migrator) RunVersionChecker(
	ctx context.Context,
	intvl time.Duration,
	gauge prometheus.Gauge,
) {
	gauge.Set(-1)
	ticker := time.NewTicker(intvl)
	for {
		select {
		case <-ticker.C:
			err := m.EnsureVersion(m.actualVersion)
			if err != nil {
				log.Errorf("Required migration version check failure: %v", err)
				gauge.Set(1)
			} else {
				gauge.Set(0)
			}
		case <-ctx.Done():
			ticker.Stop()
			return
		}
	}
}
