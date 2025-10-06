package processor

import (
	"errors"
	"time"

	"urus.city/projects/hardware/kv"
)

type kvDatabaseStore struct {
	db kv.Database
}

var _ Store = (*kvDatabaseStore)(nil)

// NewKVDatabaseStore returns a `Store` implemetation based on `kv.Database`.
func NewKVDatabaseStore(db kv.Database) Store {
	return &kvDatabaseStore{
		db: db,
	}
}

func (s *kvDatabaseStore) Get(key string) ([]byte, bool, error) {
	var val []byte
	var found bool

	err := s.db.View(func(tx kv.ReadTransaction) error {
		e, err := tx.Get(kv.Key(key))
		if err != nil {
			if errors.Is(err, kv.ErrNotFound) {
				found = false
				return nil
			}
			return err
		}

		val = e.Value
		found = true
		return nil
	})

	return val, found, err
}

func (s *kvDatabaseStore) Put(key string, val []byte, ttl time.Duration) error {
	return s.db.Update(func(tx kv.RWTransaction) error {
		return tx.Set(
			kv.NewEntry(key, val).
				WithExpiresAt(kv.UnixTSFromTime(time.Now().Add(ttl))),
		)
	})
}
