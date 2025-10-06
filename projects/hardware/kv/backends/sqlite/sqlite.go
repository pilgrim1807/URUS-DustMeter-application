// Package sqlite provides a `kv.Database` backend implementation for SQLite.
package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"regexp"
	"time"

	sq "github.com/Masterminds/squirrel"
	"github.com/pkg/errors"
	log "github.com/sirupsen/logrus"

	"urus.city/projects/hardware/kv"
)

const (
	kvTableName  = "kv"
	seqTableName = "seq"
)

// Database is a `kv.Database` backend for SQLite.
// As SQLite doesn't have TTL support out of the box, it was added by hand.
// When using it, don't forget to call `CleanupExpiredRecords` every once in a while.
type Database struct {
	db      *sql.DB
	timeNow func() time.Time
}

var _ kv.Database = (*Database)(nil)

// New ...
func New(sqldb *sql.DB) (*Database, error) {
	return NewWithTimeNow(sqldb, time.Now)
}

// NewWithTimeNow allows creating a DB with a custom timeNow function.
// Useful for testing or debugging TTL-related issues.
func NewWithTimeNow(sqldb *sql.DB, timeNow func() time.Time) (*Database, error) {
	// NB: this is important. Otherwise there'll be 'database locked' errors.
	sqldb.SetMaxOpenConns(1)

	db := &Database{
		db:      sqldb,
		timeNow: timeNow,
	}

	err := db.tune()
	if err != nil {
		return nil, errors.Wrapf(err, "tune")
	}

	err = db.migrate()
	if err != nil {
		return nil, errors.Wrapf(err, "migrate")
	}

	return db, nil
}

func (db *Database) tune() error {
	// Instead of writing changes directly to the db file, write to a
	// write-ahead-log instead and regularily commit the changes. This allows
	// multiple concurrent readers even during an open write transaction, and
	// can significantly improve performance.
	_, err := db.db.Exec("pragma journal_mode = WAL")
	if err != nil {
		return errors.Wrapf(err, "journal_mode = WAL")
	}

	// The default is full, which means every single update has to wait for
	// FSYNC. Normal is still completely corruption safe in WAL mode, and means
	//  only WAL checkpoints have to wait for FSYNC.
	_, err = db.db.Exec("pragma synchronous = normal")
	if err != nil {
		return errors.Wrapf(err, "synchronous = normal")
	}

	return nil
}

func (db *Database) migrate() error {
	migrations := []struct {
		name string
		sql  string
		args []any
	}{
		{
			name: "create kv table",
			sql: `
				CREATE TABLE IF NOT EXISTS %s (
					k BLOB PRIMARY KEY,
					v BLOB,
					expires_at INTEGER
				)
			`,
			args: []any{kvTableName},
		},
		{
			name: "create expires_at index",
			sql: `
				CREATE INDEX IF NOT EXISTS expires_at_idx ON %s (expires_at)
			`,
			args: []any{kvTableName},
		},
		{
			name: "create seq table",
			sql: `
				CREATE TABLE IF NOT EXISTS %s (
					k BLOB PRIMARY KEY,
					counter INTEGER
				)
			`,
			args: []any{seqTableName},
		},
	}

	for i, mig := range migrations {
		finalSQL := fmt.Sprintf(mig.sql, mig.args...)

		log.Infof(
			"sqlite: running migration: [%03d] %s: %s",
			i,
			mig.name,
			printableSQL(finalSQL),
		)

		_, err := db.db.Exec(finalSQL)
		if err != nil {
			return errors.Wrapf(err, mig.name)
		}
	}

	return nil
}

// Update implements `kv.Database`.
func (db *Database) Update(fn func(kv.RWTransaction) error) error {
	return db.runTX(func(tx *Transaction) error {
		return fn(tx)
	}, false)
}

// View implements `kv.Database`.
func (db *Database) View(fn func(kv.ReadTransaction) error) error {
	return db.runTX(func(tx *Transaction) error {
		return fn(tx)
	}, true)
}

// GetSequence implements `kv.Database`.
func (db *Database) GetSequence(k kv.Key, alloc int) (kv.Sequence, error) {
	return &Sequence{db, k}, nil
}

func (db *Database) runTX(fn func(tx *Transaction) error, readOnly bool) error {
	return db.runSqliteTX(func(tx *sql.Tx) error {
		sqPrepared := sq.StatementBuilder.RunWith(tx)

		err := fn(&Transaction{db: db, sq: sqPrepared})
		if err != nil {
			return err
		}

		return nil
	}, readOnly)
}

func (db *Database) runSqliteTX(fn func(tx *sql.Tx) error, readOnly bool) error {
	tx, err := db.db.BeginTx(context.Background(), &sql.TxOptions{
		Isolation: sql.LevelSerializable,
		ReadOnly:  readOnly,
	})
	if err != nil {
		return errors.Wrapf(err, "begin transaction")
	}

	err = fn(tx)
	if err != nil {
		tx.Rollback()
		return err
	}

	err = tx.Commit()
	if err != nil {
		return errors.Wrapf(err, "commit transaction")
	}

	return nil
}

func (db *Database) tsNow() kv.UnixTimestamp {
	return kv.UnixTSFromTime(db.timeNow())
}

var indentRe = regexp.MustCompile(`[\t\n]+`)

func printableSQL(s string) string {
	return indentRe.ReplaceAllString(s, " ")
}
