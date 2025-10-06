package main

import (
	"fmt"
	"os"
	"time"

	"github.com/pkg/errors"
	log "github.com/sirupsen/logrus"

	"urus.city/projects/hardware/common/go/runmain"
	"urus.city/projects/hardware/common/go/sync/timers"
	"urus.city/projects/hardware/kv"
	"urus.city/projects/hardware/kv/nsdb"
)

type kvdbBackend string

const (
	kvdbBackendBbolt  kvdbBackend = "bbolt"
	kvdbBackendBadger kvdbBackend = "badger"
	kvdbBackendSQLite kvdbBackend = "sqlite"
)

type storage struct {
	AggregateState *nsdb.Namespace
	TimeseriesData *nsdb.Namespace
	RetryQueues    *nsdb.Namespace
}

// TODO: find a nice place to release resources (sequence IDs used by
// nsdb and queues).
// It's not too important now, b.c. at worst we just waste (at most)
// 10 integers in each sequence (the hardcoded bandwidth value in both nsdb
// and queues) after every process restart.
// Applies only to badger. In bbolt we don't loose anything. So, until it's
// clear we keep badger as the db, it's just not worth it.

func initStorage(app runmain.Context, kvdbBackend kvdbBackend, dataDir string) (*storage, error) {
	err := os.MkdirAll(dataDir, 0o755)
	if err != nil {
		return nil, errors.Wrapf(err, "create data directory")
	}

	switch kvdbBackend {
	case kvdbBackendBbolt:
		return initBboltStorage(app, dataDir)
	case kvdbBackendBadger:
		return initBadgerStorage(app, dataDir)
	case kvdbBackendSQLite:
		return initSQLiteStorage(app, dataDir)
	default:
		return nil, fmt.Errorf("unknown kv backend: %v", kvdbBackend)
	}
}

func initNSDB(app runmain.Context, kvdb kv.Database, name string) (*nsdb.Database, error) {
	ndb, err := nsdb.New(kvdb)
	if err != nil {
		return nil, err
	}

	app.Go(fmt.Sprintf("nsdb-manage-namespaces (%v)", name), func() error {
		return timers.TickWithContext(
			app.Context(),
			namespaceCleanupInterval,
			true,
			func(time.Time) error {
				numCleanedUp, err := ndb.CleanupEmptyNamespaces()
				if err != nil {
					return err
				}
				log.Infof("nsdb-cleanup (%v): number empty namespaces cleaned-up: %v", name, numCleanedUp)

				return nil
			},
		)
	})

	return ndb, nil
}
