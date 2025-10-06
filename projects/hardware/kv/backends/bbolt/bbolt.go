// Package bbolt provides a `kv.Database` backend implementation for bboltdb.
package bbolt

import (
	"time"

	"github.com/pkg/errors"
	bboltdb "go.etcd.io/bbolt"

	"urus.city/projects/hardware/kv"
)

// Database is a `kv.Database` backend for bboltdb.
// As bboltdb doesn't have TTL support out of the box, it was added by hand.
// When using it, don't forget to call `CleanupExpiredRecords` every once in a while.
type Database struct {
	db      *bboltdb.DB
	timeNow func() time.Time
}

var _ kv.Database = (*Database)(nil)

const (
	dataBucketName       = "data"
	ttlBucketName        = "ttl"
	sequenceBucketPrefix = "sequences:"
)

// stats ?

// New ...
func New(db *bboltdb.DB) (*Database, error) {
	return NewWithTimeNow(db, time.Now)
}

// NewWithTimeNow allows creating a DB with a custom timeNow function.
// Useful for testing or debugging TTL-related issues.
func NewWithTimeNow(db *bboltdb.DB, timeNow func() time.Time) (*Database, error) {
	err := db.Update(func(tx *bboltdb.Tx) error {
		_, err := tx.CreateBucketIfNotExists([]byte(dataBucketName))
		if err != nil {
			return errors.Wrapf(err, "create data bucket")
		}

		_, err = tx.CreateBucketIfNotExists([]byte(ttlBucketName))
		if err != nil {
			return errors.Wrapf(err, "create TTL bucket")
		}

		return nil
	})
	if err != nil {
		return nil, errors.Wrapf(err, "create buckets")
	}
	return &Database{
		db:      db,
		timeNow: timeNow,
	}, nil
}

// Update implements `kv.Database`.
func (db *Database) Update(fn func(kv.RWTransaction) error) error {
	return db.db.Update(func(tx *bboltdb.Tx) error {
		return fn(&Transaction{db, tx})
	})
}

// View implements `kv.Database`.
func (db *Database) View(fn func(kv.ReadTransaction) error) error {
	return db.db.View(func(tx *bboltdb.Tx) error {
		return fn(&Transaction{db, tx})
	})
}

// GetSequence implements `kv.Database`.
func (db *Database) GetSequence(k kv.Key, alloc int) (kv.Sequence, error) {
	return &Sequence{db, k}, nil
}

func dataBucket(tx *bboltdb.Tx) *bboltdb.Bucket {
	bucket := tx.Bucket([]byte(dataBucketName))
	if bucket == nil {
		panic("BUG: data bucket should have been created in Database::New()")
	}

	return bucket
}

func ttlBucket(tx *bboltdb.Tx) *bboltdb.Bucket {
	bucket := tx.Bucket([]byte(ttlBucketName))
	if bucket == nil {
		panic("BUG: TTL bucket should have been created in Database::New()")
	}

	return bucket
}
