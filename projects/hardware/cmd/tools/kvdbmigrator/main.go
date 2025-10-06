// Package main provides an nsdb data migrator for moving data from a bbolt
// database to a badger database.
//
// NB: It doesn't copy sequences! Only namespaces and their data entries are
// migrated.
package main

import (
	"database/sql"
	"flag"
	"fmt"
	"os"
	"time"

	badgerdb "github.com/dgraph-io/badger/v4"
	_ "github.com/mattn/go-sqlite3"
	"github.com/pkg/errors"
	"github.com/samber/lo"
	log "github.com/sirupsen/logrus"
	bboltdb "go.etcd.io/bbolt"

	"urus.city/projects/hardware/kv"
	"urus.city/projects/hardware/kv/backends/badger"
	"urus.city/projects/hardware/kv/backends/bbolt"
	"urus.city/projects/hardware/kv/backends/sqlite"
	"urus.city/projects/hardware/kv/nsdb"
)

type kvdbBackend string

const (
	kvdbBackendBbolt  kvdbBackend = "bbolt"
	kvdbBackendBadger kvdbBackend = "badger"
	kvdbBackendSQLite kvdbBackend = "sqlite"
)

func main() {
	var (
		srcPath         string
		srcKVDBBackendS string
		dstPath         string
		dstKVDBBackendS string
		migrateExpired  bool
		batchSize       int
	)

	// using a local flagset here, because something in badger
	// ot its dependencies sets a lot of global flags for some reason
	flagset := flag.NewFlagSet(os.Args[0], flag.ExitOnError)

	flagset.StringVar(&srcPath, "src-path", "", "source database file (bbolt/sqlite) or database directory (badger) (required)")
	flagset.StringVar(&srcKVDBBackendS, "src-kvdb-backend", string(kvdbBackendBbolt), "source kvdb backend: one of {bbolt, badger, sqlite} (required)")
	flagset.StringVar(&dstPath, "dst-path", "", "destination database file (bbolt/sqlite) or database directory (badger) (required)")
	flagset.StringVar(&dstKVDBBackendS, "dst-kvdb-backend", string(kvdbBackendBbolt), "dst destination backend: one of {bbolt, badger, sqlite} (required)")
	flagset.IntVar(&batchSize, "batch-size", -1, "batch size (write transaction size) when copying data entries")
	flagset.BoolVar(&migrateExpired, "migrate-expired", false, "migrate expired entries")
	flagset.Parse(os.Args[1:])

	if srcPath == "" || dstPath == "" || batchSize < 0 {
		flagset.Usage()
		os.Exit(1)
	}

	if srcPath == dstPath {
		log.Panicf("src and dst paths must be different")
	}

	if !lo.Contains(
		[]kvdbBackend{kvdbBackendBbolt, kvdbBackendBadger, kvdbBackendSQLite},
		kvdbBackend(srcKVDBBackendS),
	) {

		flagset.Usage()
		log.Fatalf("unknown source kvdb backend: %v", srcKVDBBackendS)
	}

	if !lo.Contains(
		[]kvdbBackend{kvdbBackendBbolt, kvdbBackendBadger, kvdbBackendSQLite},
		kvdbBackend(dstKVDBBackendS),
	) {

		flagset.Usage()
		log.Fatalf("unknown destination kvdb backend: %v", dstKVDBBackendS)
	}

	err := migrateNSDB(
		srcPath,
		kvdbBackend(srcKVDBBackendS),
		dstPath,
		kvdbBackend(dstKVDBBackendS),
		batchSize,
		migrateExpired,
	)
	if err != nil {
		log.Panicf("migrate NSDB: %v", err)
	}
}

func migrateNSDB(
	srcPath string,
	srcKVDBBackend kvdbBackend,
	dstPath string,
	dstKVDBBackend kvdbBackend,
	batchSize int,
	migrateExpired bool,
) error {
	log.Infof(
		"migrating: %v [%v] -> %v [%v]  (batch size: %v; migrate expired: %v)",
		srcPath,
		srcKVDBBackend,
		dstPath,
		dstKVDBBackend,
		batchSize,
		migrateExpired,
	)

	// init source

	srcKVDB, srcClose, err := initKVDB(srcPath, srcKVDBBackend, migrateExpired)
	defer func() {
		if srcClose != nil {
			log.Infof("closing src DB")
			err := srcClose()
			if err != nil {
				log.Panicf("close src DB: %v", err)
			}
		}
	}()
	if err != nil {
		return errors.Wrapf(err, "init source DB")
	}

	srcNSDB, err := nsdb.New(srcKVDB)
	if err != nil {
		return errors.Wrapf(err, "new src NSDB")
	}

	// init destination

	dstKVDB, dstClose, err := initKVDB(dstPath, dstKVDBBackend, migrateExpired)
	defer func() {
		if dstClose != nil {
			log.Infof("closing dst DB")
			err := dstClose()
			if err != nil {
				log.Panicf("close dst DB: %v", err)
			}
		}
	}()
	if err != nil {
		return errors.Wrapf(err, "init destination DB")
	}

	dstNSDB, err := nsdb.New(dstKVDB)
	if err != nil {
		return errors.Wrapf(err, "new dst NSDB")
	}

	// do the stuff

	stats, err := srcNSDB.CopyTo(dstNSDB, batchSize)
	if err != nil {
		return errors.Wrapf(err, "nsdb copy to")
	}

	log.Infof("copy stats: %+v\n", stats)

	return nil
}

func initKVDB(dbPath string, backend kvdbBackend, migrateExpired bool) (kv.Database, func() error, error) {
	log.Infof("init DB [%v] at %v", backend, dbPath)

	timeNow := time.Now
	if migrateExpired {
		timeNow = func() time.Time {
			return lo.Must(time.Parse(time.RFC3339, "2000-05-10T12:45:09Z"))
		}
	}

	switch backend {
	case kvdbBackendBbolt:
		db, err := bboltdb.Open(dbPath, 0o644, nil)
		if err != nil {
			return nil, nil, errors.Wrapf(err, "open bbolt DB")
		}

		kvdb, err := bbolt.NewWithTimeNow(db, timeNow)
		if err != nil {
			return nil, db.Close, errors.Wrapf(err, "create bbolt KV Database")
		}

		return kvdb, db.Close, nil

	case kvdbBackendBadger:
		baopts := badgerdb.
			DefaultOptions(dbPath).
			WithLogger(nil)

		db, err := badgerdb.Open(baopts)
		if err != nil {
			return nil, nil, errors.Wrapf(err, "open badger DB")
		}

		kvdb, err := badger.New(db)
		if err != nil {
			return nil, db.Close, errors.Wrapf(err, "create badger KV Database")
		}

		return kvdb, db.Close, nil

	case kvdbBackendSQLite:
		db, err := sql.Open("sqlite3", dbPath)
		if err != nil {
			return nil, nil, errors.Wrapf(err, "open SQLite DB")
		}

		kvdb, err := sqlite.NewWithTimeNow(db, timeNow)
		if err != nil {
			return nil, db.Close, errors.Wrapf(err, "create SQLite KV Database")
		}

		return kvdb, db.Close, nil

	default:
		return nil, nil, fmt.Errorf("unknown kvdb backend: %v", backend)
	}
}
