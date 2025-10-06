// Package tsdb provides a simple time series database implementation on top
// of `nsdb.Namespace`.
package tsdb

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"time"

	"github.com/pkg/errors"

	"urus.city/projects/hardware/common/go/serde"
	tsms "urus.city/projects/hardware/common/go/types/timestamp_ms"
	"urus.city/projects/hardware/kv"
	"urus.city/projects/hardware/kv/nsdb"
)

// Database is a simple time series database with an arbitrary value type.
// Time precision is milliseconds.
// It utilizes `nsdb.Database` functionality to save space by keeping each
// metric as a separate namesapace in it (so there's no need to prefix the
// keys with long strings).
type Database[T any] struct {
	nsdb  *nsdb.Namespace
	serde serde.SerDe[T]
}

// New creates a new `Database` from a `nsdb.Namespace` instance and a `SerDe`
// instance.
func New[T any](nsdb *nsdb.Namespace, serde serde.SerDe[T]) *Database[T] {
	return &Database[T]{
		nsdb:  nsdb,
		serde: serde,
	}
}

// NewBytesDB creates a new []byte-valued `Database` from a `nsdb.Namespace`
// instance.
func NewBytesDB(nsdb *nsdb.Namespace) *Database[[]byte] {
	return New[[]byte](nsdb, &serde.Bytes{})
}

// NewStringDB creates a new string-valued `Database` from a `nsdb.Namespace`
// instance.
func NewStringDB(nsdb *nsdb.Namespace) *Database[string] {
	return New[string](nsdb, &serde.String{})
}

// NewFloat64DB creates a new float64-valued `Database` from a `nsdb.Namespace`
// instance.
func NewFloat64DB(nsdb *nsdb.Namespace) *Database[float64] {
	return New[float64](nsdb, &serde.Float64{})
}

// BulkItem contains neccessary information for a time series DB record to be
// inserted with `InsertBulk`.
type BulkItem[T any] struct {
	Metric string
	Reading[T]
	TTL time.Duration
}

// Reading represents a time series unit – a time-value pair.
type Reading[T any] struct {
	TimestampMS tsms.TimestampMS
	Value       T
}

// InsertBulk inserts multiple data points to multiple time series'.
// It does so in a single transaction, so be careful with the bulk size.
func (db *Database[T]) InsertBulk(items []BulkItem[T]) error {
	if len(items) == 0 {
		return nil
	}

	for _, item := range items {
		if err := validateTimestamp(item.TimestampMS); err != nil {
			return err
		}
	}

	now := time.Now()
	err := db.nsdb.MultiUpdate(func(tx *nsdb.RWTransaction) error {
		for _, item := range items {
			value, err := db.serde.Serialize(item.Value)
			if err != nil {
				return errors.Wrapf(err, "serialize value")
			}

			e := kv.NewEntry(marshalTS(item.TimestampMS), value)
			if item.TTL > 0 {
				e = e.WithExpiresAt(kv.UnixTSFromTime(now.Add(item.TTL)))
			}
			err = tx.Namespace(kv.Key(item.Metric)).Set(e)
			if err != nil {
				return errors.Wrapf(err, "kv set")
			}
		}

		return nil
	})
	if err != nil {
		return errors.Wrapf(err, "kv update")
	}

	return nil
}

// RangeReadings given a metric name a timestamp `Range` it returns a list of
// readings belonging to the range. The result is ordered by timestamp.
func (db *Database[T]) RangeReadings(metric string, rng Range[tsms.TimestampMS]) ([]Reading[T], error) {
	res := []Reading[T]{}

	if err := validateTimestamp(rng.Start.Value); err != nil {
		return nil, err
	}
	if err := validateTimestamp(rng.End.Value); err != nil {
		return nil, err
	}

	keyRange := db.mapRange(metric, rng)

	err := db.nsdb.Namespace(kv.Key(metric)).View(func(tx kv.ReadTransaction) error {
		return scanKeyRange(tx, keyRange, kv.ScanIteratorFunc(func(e *kv.Entry) (bool, error) {
			ts, err := unmarshalTS(e.Key)
			if err != nil {
				return false, errors.Wrapf(err, "umarshal ts")
			}

			value, err := db.serde.Deserialize(e.Value)
			if err != nil {
				return false, errors.Wrapf(err, "deserialize value")
			}

			res = append(res, Reading[T]{
				TimestampMS: ts,
				Value:       value,
			})

			return true, nil
		}))
	})
	if err != nil {
		return nil, errors.Wrapf(err, "kv view")
	}

	return res, err
}

func scanKeyRange(tx kv.ReadTransaction, rng Range[kv.Key], iter kv.ScanIterator) error {
	checkStart := rng.Start.IsOpen

	endComparison := 1
	if rng.End.IsOpen {
		endComparison = 0
	}

	err := tx.ScanFromPrefix(
		rng.Start.Value,
		kv.ScanIteratorFunc(func(e *kv.Entry) (bool, error) {
			if checkStart && kv.KeysEqual(e.Key, rng.Start.Value) {
				return true, nil
			}
			checkStart = false

			if bytes.Compare(e.Key, rng.End.Value) >= endComparison {
				return false, nil
			}

			return iter.HandleNext(e)
		}),
	)
	if err != nil {
		return errors.Wrapf(err, "kv scan")
	}

	return nil
}

func (db *Database[T]) mapRange(metric string, rng Range[tsms.TimestampMS]) Range[kv.Key] {
	return Range[kv.Key]{
		Start: Bound[kv.Key]{
			Value:  marshalTS(rng.Start.Value),
			IsOpen: rng.Start.IsOpen,
		},
		End: Bound[kv.Key]{
			Value:  marshalTS(rng.End.Value),
			IsOpen: rng.End.IsOpen,
		},
	}
}

func marshalTS(ts tsms.TimestampMS) []byte {
	res := make([]byte, 8)
	binary.BigEndian.PutUint64(res, uint64(ts))
	return res
}

func unmarshalTS(bs []byte) (tsms.TimestampMS, error) {
	if len(bs) != 8 {
		return 0, fmt.Errorf("invalid timestamp bytes size (%v != 8)", len(bs))
	}
	return tsms.TimestampMS(binary.BigEndian.Uint64(bs)), nil
}

func validateTimestamp(ts tsms.TimestampMS) error {
	if ts < 0 {
		return fmt.Errorf("invalid timestamp: '%v' (must be >= 0)", ts)
	}

	return nil
}
