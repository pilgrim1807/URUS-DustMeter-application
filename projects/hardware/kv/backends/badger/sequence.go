package badger

import (
	badgerdb "github.com/dgraph-io/badger/v4"
	"github.com/pkg/errors"

	"urus.city/projects/hardware/kv"
)

// Sequence implements `kv.Sequence`.
type Sequence struct {
	seq *badgerdb.Sequence
}

var _ kv.Sequence = (*Sequence)(nil)

// Next implements `kv.Sequence`.
// The argument is ignored here, because seqences in badger live outside of
// transacitons (at least we can't control the behavior from the outside).
func (seq *Sequence) Next(kv.RWTransaction) (uint64, error) {
	next, err := seq.seq.Next()
	if err != nil {
		return 0, errors.Wrapf(err, "badger seq next")
	}

	return next + 1, err
}

// Release implements `kv.Sequence`.
// From the badger docs:
// Release the leased sequence to avoid wasted integers. This should be done right
// before closing the associated DB. However it is valid to use the sequence after
// it was released, causing a new lease with full bandwidth.
func (seq *Sequence) Release() error {
	err := seq.seq.Release()
	if err != nil {
		return errors.Wrapf(err, "badger seq release")
	}

	return nil
}
