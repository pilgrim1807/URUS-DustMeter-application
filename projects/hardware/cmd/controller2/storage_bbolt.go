package main

import (
	"fmt"
	"path"
	"time"

	"github.com/pkg/errors"
	log "github.com/sirupsen/logrus"
	bboltdb "go.etcd.io/bbolt"

	"urus.city/projects/hardware/common/go/runmain"
	"urus.city/projects/hardware/common/go/sync/timers"
	"urus.city/projects/hardware/kv"
	"urus.city/projects/hardware/kv/backends/bbolt"
	"urus.city/projects/hardware/kv/nsdb"
)

func initBboltStorage(app runmain.Context, dataDir string) (*storage, error) {
	initBboltNsdb := func(filename string) (*nsdb.Database, error) {
		dbPath := path.Join(dataDir, filename)
		bboltDB, err := initBBoltDB(app, dbPath)
		if err != nil {
			return nil, errors.Wrapf(err, "init bbolt DB: %v", dbPath)
		}

		bboltNsdb, err := initNSDB(app, bboltDB, dbPath)
		if err != nil {
			return nil, errors.Wrapf(err, "init nsdb: %v", bboltDB)
		}

		return bboltNsdb, nil
	}

	// aggr state
	aggrStateDB, err := initBboltNsdb(bboltAggrStateDBFilename)
	if err != nil {
		return nil, errors.Wrapf(err, "init aggregate state DB")
	}

	// timeseries
	timeseriesDB, err := initBboltNsdb(bboltTimeseriesDBFilename)
	if err != nil {
		return nil, errors.Wrapf(err, "init timeseries DB")
	}

	// queues
	queuesDB, err := initBboltNsdb(bboltQueuesDBFilename)
	if err != nil {
		return nil, errors.Wrapf(err, "init timeseries DB")
	}

	return &storage{
		AggregateState: aggrStateDB.Namespace([]byte("aggregate")),
		TimeseriesData: timeseriesDB.Namespace([]byte("scalar")),
		RetryQueues:    queuesDB.Namespace([]byte("retry")),
	}, nil
}

func initBBoltDB(app runmain.Context, dbPath string) (kv.Database, error) {
	log.Infof("opening bbolt DB (%v)", dbPath)

	bdb, err := bboltdb.Open(
		dbPath,
		0o644,
		&bboltdb.Options{
			Timeout: 5 * time.Second,
		},
	)
	if err != nil {
		return nil, errors.Wrapf(err, "open bbolt DB")
	}

	app.Go(fmt.Sprintf("bbolt-close-db-on-stop (%v)", dbPath), func() error {
		<-app.Context().Done()
		log.Infof("closing bbolt database (%v)", dbPath)
		return bdb.Close()
	})

	db, err := bbolt.New(bdb)
	if err != nil {
		return nil, errors.Wrapf(err, "create bbolt KV Database")
	}

	app.Go(fmt.Sprintf("bbolt-manage-TTL (%v)", dbPath), func() error {
		return timers.TickWithContext(
			app.Context(),
			bboltTTLCleanupInterval,
			true,
			func(time.Time) error {
				numCleanedUp, err := db.CleanupExpiredRecords()
				if err != nil {
					return err
				}
				log.Infof("bbolt-ttl (%v): number expired records cleaned-up: %v", dbPath, numCleanedUp)

				return nil
			},
		)
	})

	return db, nil
}
