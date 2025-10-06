package db

import (
	"context"
	"time"

	"github.com/pkg/errors"

	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/processor"
	"urus.city/projects/hardware/engine/schema"
	"urus.city/projects/hardware/kv/tsdb"
)

var _ processor.Sink = (*Sink)(nil)

// TSDBWriter is the interface the sink uses to write data to a DB.
type TSDBWriter[T any] interface {
	InsertBulk(items []tsdb.BulkItem[T]) error
}

// Sink stores data in a TSDB.
type Sink struct {
	scalarDB TSDBWriter[float64]
	ttl      time.Duration
}

// New creates a new `Sink`. The `ttl` parameter determines each written
// record's TTL.
func New(scalarDB TSDBWriter[float64], ttl time.Duration) *Sink {
	return &Sink{
		scalarDB: scalarDB,
		ttl:      ttl,
	}
}

// Process implements `processor.Sink`.
func (s *Sink) Process(ctx context.Context, d *data.ImmutableData) error {
	bulk := bulkFromData(d, s.ttl)

	err := s.scalarDB.InsertBulk(bulk)
	if err != nil {
		return errors.Wrapf(err, "TSDB insert bulk")
	}

	return nil
}

// CheckSchema implements `processor.Sink`.
func (s *Sink) CheckSchema([]schema.ChannelWithSyncGroups) error {
	return nil
}

func bulkFromData(d *data.ImmutableData, ttl time.Duration) []tsdb.BulkItem[float64] {
	bulk := make([]tsdb.BulkItem[float64], 0, d.Values().Len())
	d.Values().Iterate(func(ch schema.Channel, val float64) bool {
		bulk = append(bulk, tsdb.BulkItem[float64]{
			Metric: ch,
			Reading: tsdb.Reading[float64]{
				TimestampMS: d.TimestampMS(),
				Value:       val,
			},
			TTL: ttl,
		})

		return true
	})

	return bulk
}
