package bbolt

import (
	"fmt"

	"github.com/pkg/errors"
	bboltdb "go.etcd.io/bbolt"
	"golang.org/x/exp/slices"

	"urus.city/projects/hardware/kv"
)

// Transaction implements `kv.Transaction`.
type Transaction struct {
	db *Database
	tx *bboltdb.Tx
}

var _ kv.RWTransaction = (*Transaction)(nil)

// Set implements `kv.Transaction`.
func (tx *Transaction) Set(e *kv.Entry) error {
	if len(e.Key) == 0 {
		return fmt.Errorf("key is required")
	}

	err := tx.deleteTTLRecord(e.Key)
	if err != nil {
		return errors.Wrapf(err, "delete TTL record")
	}

	if e.ExpiresAt > 0 {
		err := tx.addTTLRecord(e.Key, e.ExpiresAt)
		if err != nil {
			return errors.Wrapf(err, "add TTL record")
		}
	}

	itemBS := marshalDataItem(dataItem{
		value:     e.Value,
		expiresAt: e.ExpiresAt,
	})

	return tx.dataBucket().Put(e.Key, itemBS)
}

// Delete implements `kv.Transaction`.
func (tx *Transaction) Delete(k kv.Key) error {
	err := tx.deleteTTLRecord(k)
	if err != nil {
		return errors.Wrapf(err, "delete TTL record")
	}

	err = tx.dataBucket().Delete(k)
	return mapError(err)
}

// Get implements `kv.Transaction`.
func (tx *Transaction) Get(k kv.Key) (*kv.Entry, error) {
	v := tx.dataBucket().Get(k)
	if len(v) == 0 {
		return nil, kv.ErrNotFound
	}

	item, err := unmarshalDataItem(v)
	if err != nil {
		return nil, errors.Wrapf(err, "unmarshal data item")
	}

	if item.isExpired(uint64(tx.db.timeNow().Unix())) {
		return nil, kv.ErrNotFound
	}

	return &kv.Entry{
		Key:       k,
		Value:     item.value,
		ExpiresAt: item.expiresAt,
	}, nil
}

// ScanFromPrefix implements `kv.Transaction`.
func (tx *Transaction) ScanFromPrefix(prefix kv.Key, iter kv.ScanIterator) error {
	c := tx.dataBucket().Cursor()

	now := uint64(tx.db.timeNow().Unix())

	for k, v := c.Seek(prefix); k != nil; k, v = c.Next() {
		item, err := unmarshalDataItem(v)
		if err != nil {
			return errors.Wrapf(err, "unmarshal data item")
		}

		if item.isExpired(now) {
			continue
		}

		e := &kv.Entry{
			Key:       slices.Clone(k),
			Value:     item.value,
			ExpiresAt: item.expiresAt,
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

func (tx *Transaction) addTTLRecord(k kv.Key, expiresAt uint64) error {
	return tx.ttlBucket().Put(marshalTTLKey(ttlKey{
		expiresAt: expiresAt,
		dataKey:   k,
	}), []byte{})
}

func (tx *Transaction) deleteTTLRecord(k kv.Key) error {
	prev := tx.dataBucket().Get(k)
	if prev != nil {
		item, err := unmarshalDataItem(prev)
		if err != nil {
			return errors.Wrapf(err, "unmarshal data item")
		}

		if item.hasTTL() {
			err := tx.ttlBucket().Delete(item.toTTLKey(k))
			if err != nil {
				return errors.Wrapf(err, "delete TTL record")
			}
		}
	}

	return nil
}

func (tx *Transaction) dataBucket() *bboltdb.Bucket {
	return dataBucket(tx.tx)
}

func (tx *Transaction) ttlBucket() *bboltdb.Bucket {
	return ttlBucket(tx.tx)
}
