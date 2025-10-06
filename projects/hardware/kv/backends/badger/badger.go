package badger

import (
	badgerdb "github.com/dgraph-io/badger/v4"
	"github.com/pkg/errors"

	"urus.city/projects/hardware/kv"
)

// Database is a `kv.Database` backend for badgerdb.
// Badger has TTL out of the box, we don't need to do anything about it.
// So the wrapper is quite thin.
type Database struct {
	db *badgerdb.DB
}

var _ kv.Database = (*Database)(nil)

// New ...
func New(db *badgerdb.DB) (*Database, error) {
	return &Database{db: db}, nil
}

// Update implements `kv.Database`.
func (db *Database) Update(fn func(kv.RWTransaction) error) error {
	return retryTransaction(func() error {
		return db.db.Update(func(tx *badgerdb.Txn) error {
			return fn(&Transaction{tx})
		})
	})
}

// View implements `kv.Database`.
func (db *Database) View(fn func(kv.ReadTransaction) error) error {
	return db.db.View(func(tx *badgerdb.Txn) error {
		return fn(&Transaction{tx})
	})
}

// GetSequence implements `kv.Database`.
func (db *Database) GetSequence(k kv.Key, alloc int) (kv.Sequence, error) {
	innerSeq, err := db.db.GetSequence(k, uint64(alloc))
	if err != nil {
		return nil, errors.Wrapf(err, "badger get seq")
	}

	return &Sequence{innerSeq}, nil
}
