package bbolt

import (
	"fmt"

	bboltdb "go.etcd.io/bbolt"

	"urus.city/projects/hardware/kv"
)

// Sequence implements `kv.Sequence`.
type Sequence struct {
	db  *Database
	key kv.Key
}

var _ kv.Sequence = (*Sequence)(nil)

// Next implements `kv.Sequence`.
// If `tx` is nil, it initializes a transaction on its own. Always pass the
// transaction object if you are in a transaction to avoid deadlocks.
func (seq *Sequence) Next(tx kv.RWTransaction) (uint64, error) {
	nextWithTX := func(tx *bboltdb.Tx) (uint64, error) {
		bucket, err := tx.CreateBucketIfNotExists(
			append(
				[]byte(sequenceBucketPrefix),
				seq.key...,
			),
		)
		if err != nil {
			return 0, err
		}

		return bucket.NextSequence()
	}

	// it's a hack to get the original implementation-specific Transaction
	// to use bbolt's sequence functionality
	tx = getInnerTX(tx)

	if tx != nil {
		txx, ok := tx.(*Transaction)
		if !ok {
			return 0, fmt.Errorf("unexpected transaction type: %T", tx)
		}

		return nextWithTX(txx.tx)
	}

	var res uint64

	err := seq.db.db.Update(func(tx *bboltdb.Tx) error {
		next, err := nextWithTX(tx)
		res = next
		return err
	})
	if err != nil {
		return 0, err
	}

	return res, nil
}

// Release implements `kv.Sequence`.
func (seq *Sequence) Release() error {
	return nil
}

func getInnerTX(tx kv.RWTransaction) kv.RWTransaction {
	type hasInnerTX interface {
		InnerTX() kv.RWTransaction
	}

	for tx != nil {
		innerTX, ok := tx.(hasInnerTX)
		if !ok {
			break
		}
		tx = innerTX.InnerTX()
	}

	return tx
}
