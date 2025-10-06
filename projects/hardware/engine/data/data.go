// Package data provides a collection of types and utilities
// for working with an abstraction we call here "Data".
// This is far from the most efficient implementation, huge
// optimizations are possible if there's a need.
package data

import (
	"github.com/samber/lo"

	tsms "urus.city/projects/hardware/common/go/types/timestamp_ms"
	"urus.city/projects/hardware/engine/schema"
)

// Data is a set of named floating point values and a timestamp.
type Data struct {
	TimestampMS tsms.TimestampMS
	Values      Values
}

// Values is a set of named floating point values.
// If there's a need in other datum types besides float64,
// it can be superseded by something more sophisticated
// like Apache Arrow record.
type Values map[string]float64

// PrefixChannels renames all the channels adding a prefix to their names.
// Doesn't mutate the original data.
func (d Data) PrefixChannels(pref string) Data {
	return Data{
		TimestampMS: d.TimestampMS,
		Values:      d.Values.PrefixChannels(pref),
	}
}

// ToImmutable returns an immutable copy of the data.
func (d Data) ToImmutable() *ImmutableData {
	return NewImmutableData(d.TimestampMS, d.Values.ToImmutable())
}

// PrefixChannels renames all the channels adding a prefix to their names.
// Doesn't mutate the original values.
func (vs Values) PrefixChannels(pref string) Values {
	return lo.MapKeys(vs, func(_ float64, ch string) string {
		return schema.ChanPath(pref, ch)
	})
}

// Merge merges in other set of values.
// Mutates the original values.
func (vs Values) Merge(other Values) {
	for k, v := range other {
		vs[k] = v
	}
}

// ToImmutable returns an immutable copy of the values.
func (vs Values) ToImmutable() *ImmutableValues {
	return BuildImmutableValues(func(b *ImmutableValuesBuilder) {
		for ch, val := range vs {
			b.Set(ch, val)
		}
	})
}
