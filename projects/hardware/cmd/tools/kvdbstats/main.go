// Package main is a binary for getting stats about a bbolt DB and NSDB on top
// of it.
package main

import (
	"database/sql"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	badgerdb "github.com/dgraph-io/badger/v4"
	_ "github.com/mattn/go-sqlite3"
	"github.com/pkg/errors"
	"github.com/samber/lo"
	log "github.com/sirupsen/logrus"
	bboltdb "go.etcd.io/bbolt"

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
		kvdbBackendS string
		dbPath       string
		analyzeNSDB  bool
		showExpired  bool
	)

	// using a local flagset here, because something in badger
	// ot its dependencies sets a lot of global flags for some reason
	flagset := flag.NewFlagSet(os.Args[0], flag.ExitOnError)

	flagset.StringVar(&kvdbBackendS, "kvdb-backend", string(kvdbBackendBbolt), "kvdb backend: one of {bbolt, badger}")
	flagset.StringVar(&dbPath, "db", "", "bbolt database file or badger database dir (required)")
	flagset.BoolVar(&analyzeNSDB, "nsdb", false, "analyze NSDB database")
	flagset.BoolVar(&showExpired, "show-expired", false, "show expired entries (works only with bbolt)")
	flagset.Parse(os.Args[1:])

	if dbPath == "" {
		flagset.Usage()
		os.Exit(1)
	}

	if !lo.Contains(
		[]kvdbBackend{kvdbBackendBbolt, kvdbBackendBadger, kvdbBackendSQLite},
		kvdbBackend(kvdbBackendS),
	) {

		flagset.Usage()
		log.Fatalf("unknown kvdb backend: %v", kvdbBackendS)
	}

	switch kvdbBackend(kvdbBackendS) {
	case kvdbBackendBbolt:
		err := analyze(dbPath, analyzeNSDB, showExpired)
		if err != nil {
			log.Panicf("%v", err)
		}
	case kvdbBackendBadger:
		err := analyzeBadger(dbPath, analyzeNSDB)
		if err != nil {
			log.Panicf("%v", err)
		}
	case kvdbBackendSQLite:
		err := analyzeSQLite(dbPath, analyzeNSDB, showExpired)
		if err != nil {
			log.Panicf("%v", err)
		}
	default:
		log.Panicf("unknown db kind: %v", kvdbBackendS)
	}
}

func analyze(dbPath string, analyzeNSDB bool, showExpired bool) error {
	log.Infof("analyzing DB: %v", dbPath)

	size, err := getFilesize(dbPath)
	if err != nil {
		return errors.Wrapf(err, "get db file size")
	}

	log.Infof("file size: %v", byteCountIEC(size))

	bdb, err := bboltdb.Open(dbPath, 0o644, nil)
	if err != nil {
		return errors.Wrapf(err, "open bbolt DB")
	}
	defer bdb.Close()

	timeNow := time.Now
	if showExpired {
		timeNow = func() time.Time {
			return lo.Must(time.Parse(time.RFC3339, "2000-05-10T12:45:09Z"))
		}
	}

	db, err := bbolt.NewWithTimeNow(bdb, timeNow)
	if err != nil {
		return errors.Wrapf(err, "create bbolt KV Database")
	}

	kvdbStats, err := db.StatsString(size)
	if err != nil {
		return errors.Wrapf(err, "get kvdb (bbolt) stats")
	}
	fmt.Println("KVDB (bbolt) STATS:")
	fmt.Println(kvdbStats)

	if !analyzeNSDB {
		return nil
	}

	ndb, err := nsdb.New(db)
	if err != nil {
		return err
	}

	nsdbStats, err := ndb.StatsString()
	if err != nil {
		return errors.Wrapf(err, "get nsdb stats")
	}

	fmt.Println("NSDB STATS:")
	fmt.Println(nsdbStats)

	return nil
}

func analyzeBadger(dbPath string, analyzeNSDB bool) error {
	log.Infof("analyzing badger DB: %v", dbPath)

	size, err := getDirSize(dbPath)
	if err != nil {
		return errors.Wrapf(err, "get db dir size")
	}

	log.Infof("file size: %v", byteCountIEC(size))

	baopts := badgerdb.
		DefaultOptions(dbPath).
		WithLogger(nil)

	badb, err := badgerdb.Open(baopts)
	if err != nil {
		return errors.Wrapf(err, "open badger DB")
	}
	defer func() {
		log.Info("closing badger db")

		err := badb.Close()
		if err != nil {
			log.Panicf("close badger DB: %v", err)
		}
	}()

	bakvdb, err := badger.New(badb)
	if err != nil {
		return errors.Wrapf(err, "create badger KV Database")
	}

	if !analyzeNSDB {
		return nil
	}

	ndb, err := nsdb.New(bakvdb)
	if err != nil {
		return err
	}

	nsdbStats, err := ndb.StatsString()
	if err != nil {
		return errors.Wrapf(err, "get nsdb stats")
	}

	fmt.Println("NSDB STATS:")
	fmt.Println(nsdbStats)

	return nil
}

func analyzeSQLite(dbPath string, analyzeNSDB bool, showExpired bool) error {
	log.Infof("analyzing SQLite DB: %v", dbPath)

	size, err := getDirSize(dbPath)
	if err != nil {
		return errors.Wrapf(err, "get db dir size")
	}

	log.Infof("file size: %v", byteCountIEC(size))

	sqldb, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return errors.Wrapf(err, "open SQLite DB")
	}

	timeNow := time.Now
	if showExpired {
		timeNow = func() time.Time {
			return lo.Must(time.Parse(time.RFC3339, "2000-05-10T12:45:09Z"))
		}
	}

	kvdb, err := sqlite.NewWithTimeNow(sqldb, timeNow)
	if err != nil {
		return errors.Wrapf(err, "create SQLite KV Database")
	}
	defer func() {
		log.Info("closing SQLite db")

		err := sqldb.Close()
		if err != nil {
			log.Panicf("close SQLite DB: %v", err)
		}
	}()

	if !analyzeNSDB {
		return nil
	}

	ndb, err := nsdb.New(kvdb)
	if err != nil {
		return err
	}

	nsdbStats, err := ndb.StatsString()
	if err != nil {
		return errors.Wrapf(err, "get nsdb stats")
	}

	fmt.Println("NSDB STATS:")
	fmt.Println(nsdbStats)

	return nil
}

func getFilesize(path string) (int64, error) {
	fi, err := os.Stat(path)
	if err != nil {
		return 0, errors.Wrapf(err, "stat file")
	}

	return fi.Size(), nil
}

func getDirSize(path string) (int64, error) {
	var size int64
	err := filepath.Walk(path, func(_ string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() {
			size += info.Size()
		}
		return err
	})
	return size, err
}

func byteCountIEC(b int64) string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := int64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB",
		float64(b)/float64(div), "KMGTPE"[exp])
}
