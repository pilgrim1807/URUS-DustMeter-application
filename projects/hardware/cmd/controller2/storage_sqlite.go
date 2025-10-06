package main

import (
	"database/sql"
	"fmt"
	"path"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"github.com/pkg/errors"
	log "github.com/sirupsen/logrus"

	"urus.city/projects/hardware/common/go/runmain"
	"urus.city/projects/hardware/common/go/sync/timers"
	"urus.city/projects/hardware/kv"
	"urus.city/projects/hardware/kv/backends/sqlite"
	"urus.city/projects/hardware/kv/nsdb"
)

func initSQLiteStorage(app runmain.Context, dataDir string) (*storage, error) {
	initSQLiteNsdb := func(filename string) (*nsdb.Database, error) {
		dbPath := path.Join(dataDir, filename)
		sqliteDB, err := initSQLiteDB(app, dbPath)
		if err != nil {
			return nil, errors.Wrapf(err, "init sqlite DB: %v", dbPath)
		}

		sqliteNsdb, err := initNSDB(app, sqliteDB, dbPath)
		if err != nil {
			return nil, errors.Wrapf(err, "init nsdb: %v", sqliteDB)
		}

		return sqliteNsdb, nil
	}

	// aggr state
	aggrStateDB, err := initSQLiteNsdb(sqliteAggrStateDBFilename)
	if err != nil {
		return nil, errors.Wrapf(err, "init aggregate state DB")
	}

	// timeseries
	timeseriesDB, err := initSQLiteNsdb(sqliteTimeseriesDBFilename)
	if err != nil {
		return nil, errors.Wrapf(err, "init timeseries DB")
	}

	// queues
	queuesDB, err := initSQLiteNsdb(sqliteQueuesDBFilename)
	if err != nil {
		return nil, errors.Wrapf(err, "init timeseries DB")
	}

	return &storage{
		AggregateState: aggrStateDB.Namespace([]byte("aggregate")),
		TimeseriesData: timeseriesDB.Namespace([]byte("scalar")),
		RetryQueues:    queuesDB.Namespace([]byte("retry")),
	}, nil
}

func initSQLiteDB(app runmain.Context, dbPath string) (kv.Database, error) {
	log.Infof("opening SQLite DB (%v)", dbPath)

	sqldb, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, errors.Wrapf(err, "open sqlite DB")
	}

	app.Go(fmt.Sprintf("sqlite-close-db-on-stop (%v)", dbPath), func() error {
		<-app.Context().Done()
		log.Infof("closing sqlite database (%v)", dbPath)
		return sqldb.Close()
	})

	db, err := sqlite.New(sqldb)
	if err != nil {
		return nil, errors.Wrapf(err, "create sqlite KV Database")
	}

	app.Go(fmt.Sprintf("sqlite-manage-TTL (%v)", dbPath), func() error {
		return timers.TickWithContext(
			app.Context(),
			sqliteTTLCleanupInterval,
			true,
			func(time.Time) error {
				numCleanedUp, err := db.CleanupExpiredRecords()
				if err != nil {
					return err
				}
				log.Infof("sqlite-ttl (%v): number expired records cleaned-up: %v", dbPath, numCleanedUp)

				return nil
			},
		)
	})

	return db, nil
}
