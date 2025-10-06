package data

import (
	"github.com/samber/lo"
	"golang.org/x/exp/slices"

	tsms "urus.city/projects/hardware/common/go/types/timestamp_ms"
	"urus.city/projects/hardware/engine/schema"
)

// ImmutableData is an immutable structure which consists of a timestamp
// and an immutable set of values.
type ImmutableData struct {
	timestampMS tsms.TimestampMS
	values      *ImmutableValues
}

// NewImmutableData ...
func NewImmutableData(ts tsms.TimestampMS, values *ImmutableValues) *ImmutableData {
	return &ImmutableData{
		timestampMS: ts,
		values:      values,
	}
}

// TimestampMS returns the timestamp.
func (id *ImmutableData) TimestampMS() tsms.TimestampMS {
	return id.timestampMS
}

// Values returns the immutable values.
func (id *ImmutableData) Values() *ImmutableValues {
	return id.values
}

// WithTimestampMS creates a copy of the data with the new timestamp.
func (id *ImmutableData) WithTimestampMS(ts tsms.TimestampMS) *ImmutableData {
	return NewImmutableData(ts, id.values)
}

// WithValues creates a copy of the data with the new set of values.
func (id *ImmutableData) WithValues(vs *ImmutableValues) *ImmutableData {
	return NewImmutableData(id.timestampMS, vs)
}

// ToMutable creates a mutable copy of the data.
func (id *ImmutableData) ToMutable() Data {
	return Data{
		TimestampMS: id.timestampMS,
		Values:      id.Values().ToMutable(),
	}
}

// MergeByTimestamp takes a list of ImmutableData objects and merges
// items with the same timestamp into one.
// The result is ordered by timestamp.
func MergeByTimestamp(data []*ImmutableData) []*ImmutableData {
	valuesByTS := lo.MapValues(
		lo.GroupBy(data, func(d *ImmutableData) tsms.TimestampMS {
			return d.TimestampMS()
		}),
		func(d []*ImmutableData, ts tsms.TimestampMS) []*ImmutableValues {
			return lo.Map(d, func(d *ImmutableData, _ int) *ImmutableValues {
				return d.Values()
			})
		},
	)

	allTSs := lo.Keys(valuesByTS)

	// ✅ Исправленный компаратор (должен возвращать int, а не bool)
	slices.SortStableFunc(allTSs, func(a, b tsms.TimestampMS) int {
		if a < b {
			return -1
		} else if a > b {
			return 1
		}
		return 0
	})

	return lo.Map(allTSs, func(ts tsms.TimestampMS, _ int) *ImmutableData {
		return NewImmutableData(ts, mergeValues(valuesByTS[ts]))
	})
}

func mergeValues(valuess []*ImmutableValues) *ImmutableValues {
	return BuildImmutableValues(func(b *ImmutableValuesBuilder) {
		for _, vs := range valuess {
			vs.Iterate(func(ch schema.Channel, val float64) bool {
				b.Set(ch, val)
				return true
			})
		}
	})
}
