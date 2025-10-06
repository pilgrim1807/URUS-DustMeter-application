package badger

import (
	badgerdb "github.com/dgraph-io/badger/v4"
	"github.com/pkg/errors"

	"urus.city/projects/hardware/kv"
)

// Transaction implements `kv.RWTransaction`.
type Transaction struct {
	tx *badgerdb.Txn
}

var _ kv.RWTransaction = (*Transaction)(nil)

// Set implements `kv.RWTransaction`.
func (tx *Transaction) Set(e *kv.Entry) error {
	be := &badgerdb.Entry{
		Key:       e.Key,
		Value:     e.Value,
		ExpiresAt: e.ExpiresAt,
	}

	err := tx.tx.SetEntry(be)
	if err != nil {
		return errors.Wrapf(err, "badger set entry")
	}

	return nil
}

// Delete implements `kv.RWTransaction`.
func (tx *Transaction) Delete(k kv.Key) error {
	err := tx.tx.Delete(k)
	if err != nil {
		return errors.Wrapf(err, "badger delete")
	}

	return nil
}

// Get implements `kv.RWTransaction`.
func (tx *Transaction) Get(k kv.Key) (*kv.Entry, error) {
	item, err := tx.tx.Get(k)
	if err != nil {
		return nil, errors.Wrapf(mapError(err), "badger get")
	}

	v, err := item.ValueCopy(nil)
	if err != nil {
		return nil, errors.Wrapf(err, "badger value copy")
	}

	e := &kv.Entry{
		Key:       item.KeyCopy(nil),
		Value:     v,
		ExpiresAt: item.ExpiresAt(),
	}

	return e, nil
}

// ScanFromPrefix implements `kv.RWTransaction`.
func (tx *Transaction) ScanFromPrefix(prefix kv.Key, iter kv.ScanIterator) error {
	it := tx.tx.NewIterator(badgerdb.DefaultIteratorOptions)
	defer it.Close()

	for it.Seek(prefix); it.Valid(); it.Next() {
		item := it.Item()

		v, err := item.ValueCopy(nil)
		if err != nil {
			return errors.Wrapf(err, "badger value copy")
		}

		e := &kv.Entry{
			Key:       item.KeyCopy(nil),
			Value:     v,
			ExpiresAt: item.ExpiresAt(),
		}

		needMore, err := iter.HandleNext(e)
		if err != nil {
			return err
		}
		if !needMore {
			break
		}
	}

	return nil
}

func retryTransaction(fn func() error) error {
	for {
		err := fn()

		if !errors.Is(err, badgerdb.ErrConflict) {
			return err
		}

	}
}

func mapError(err error) error {
	switch {
	case errors.Is(err, badgerdb.ErrKeyNotFound):
		return kv.ErrNotFound
	}

	return err
}
