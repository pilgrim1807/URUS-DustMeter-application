package sqlite

import (
	"fmt"

	"github.com/pkg/errors"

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
	nextWithTX := func(tx *Transaction) (uint64, error) {
		var xx uint64

		err := tx.sq.
			Insert(seqTableName).
			Columns("k", "counter").
			Values(seq.key, 1).
			Suffix("ON CONFLICT DO UPDATE SET counter=counter+1 RETURNING counter").
			QueryRow().
			Scan(&xx)
		if err != nil {
			return 0, errors.Wrapf(err, "sql query row")
		}

		return xx, nil
	}

	// it's a hack to get the original implementation-specific Transaction
	// to use sqlite's sequence functionality
	tx = getInnerTX(tx)

	if tx != nil {
		txx, ok := tx.(*Transaction)
		if !ok {
			return 0, fmt.Errorf("unexpected transaction type: %T", tx)
		}

		return nextWithTX(txx)
	}

	var res uint64

	err := seq.db.runTX(func(tx *Transaction) error {
		xx, err := nextWithTX(tx)
		if err != nil {
			return err
		}
		res = xx
		return nil
	}, false)
	if err != nil {
		return 0, errors.Wrapf(err, "runTX")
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
