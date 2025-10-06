package data

import (
	"math"

	"github.com/benbjohnson/immutable"
	"github.com/samber/lo"

	"urus.city/projects/hardware/engine/schema"
)

// ImmutableValues is an immutable set of named floating point values.
// If there's a need in other datum types besides float64,
// it can be superseded by something more sophisticated
// like Apache Arrow record.
type ImmutableValues innerValues

type innerValues = immutable.Map[schema.Channel, float64]

// NewImmutableValues ...
func NewImmutableValues() *ImmutableValues {
	return (*ImmutableValues)(immutable.NewMap[schema.Channel, float64](nil))
}

// BuildImmutableValues is convenience method to build a bulk of values at
// once efficiently. It just creates a `ImmutableValuesBuilder` and passes it to the
// closure.
func BuildImmutableValues(fn func(*ImmutableValuesBuilder)) *ImmutableValues {
	b := NewImmutableValuesBuilder()

	fn(b)

	return b.Build()
}

// Get returns the value for a given channel. The flag tells if the values
// exists.
func (iv *ImmutableValues) Get(ch schema.Channel) (float64, bool) {
	return iv.inner().Get(ch)
}

// GetWithDefault is the same as `Get`, but returns the default value, if the
// value for a given channel doesn't exist.
func (iv *ImmutableValues) GetWithDefault(ch schema.Channel, deflt float64) float64 {
	val, ok := iv.Get(ch)
	if ok {
		return val
	}

	return deflt
}

// Set returns an `ImmutableValues` with the channel set to the new value.
func (iv *ImmutableValues) Set(ch schema.Channel, val float64) *ImmutableValues {
	return fromInner(iv.inner().Set(ch, val))
}

// Delete returns an `ImmutableValues` with the given channel removed.
func (iv *ImmutableValues) Delete(ch schema.Channel) *ImmutableValues {
	return fromInner(iv.inner().Delete(ch))
}

// Len returns the number values.
func (iv *ImmutableValues) Len() int {
	return iv.inner().Len()
}

// Iterate iterates the values, calling the `f` function with each channel and its value
// until the function returns false. The ordering is not guaratnteed in any way.
func (iv *ImmutableValues) Iterate(f func(ch schema.Channel, val float64) bool) {
	itr := iv.inner().Iterator()
	for !itr.Done() {
		ch, val, _ := itr.Next()
		needsMore := f(ch, val)
		if !needsMore {
			return
		}
	}
}

// Schema returns a list of channels (basically, keys of the map).
func (iv *ImmutableValues) Schema() []schema.Channel {
	res := make([]schema.Channel, 0, iv.Len())

	iv.Iterate(func(ch schema.Channel, _ float64) bool {
		res = append(res, ch)
		return true
	})

	return res
}

// Filter returns an `ImmutableValues` with channel-value pairs satisfying the
// `p` predicate.
func (iv *ImmutableValues) Filter(p func(ch schema.Channel, val float64) bool) *ImmutableValues {
	return BuildImmutableValues(func(b *ImmutableValuesBuilder) {
		iv.Iterate(func(ch schema.Channel, val float64) bool {
			if p(ch, val) {
				b.Set(ch, val)
			}
			return true
		})
	})
}

// PickChannels returns values containing only specified channels.
// Not all specified channels required to be present.
func (iv *ImmutableValues) PickChannels(channels []schema.Channel) *ImmutableValues {
	chSet := lo.Associate(channels, func(ch schema.Channel) (schema.Channel, bool) {
		return ch, true
	})
	return iv.Filter(func(ch schema.Channel, val float64) bool {
		return chSet[ch]
	})
}

// OmitChannels returns values containing all but the specified channels.
func (iv *ImmutableValues) OmitChannels(channels []schema.Channel) *ImmutableValues {
	chSet := lo.Associate(channels, func(ch schema.Channel) (schema.Channel, bool) {
		return ch, true
	})
	return iv.Filter(func(ch schema.Channel, val float64) bool {
		return !chSet[ch]
	})
}

// SplitSafe return values split on safe and unsafe.
// Safe values can't contain NaN, +Inf or -Inf, so they can be safely serialized via JSON or any
// other format which don't have support for it.
func (iv *ImmutableValues) SplitSafe() (*ImmutableValues, *ImmutableValues) {
	safeValsB := NewImmutableValuesBuilder()
	unsafeValsB := NewImmutableValuesBuilder()

	iv.Iterate(func(ch schema.Channel, val float64) bool {
		if math.IsInf(val, 0) || math.IsNaN(val) {
			unsafeValsB.Set(ch, val)
		} else {
			safeValsB.Set(ch, val)
		}

		return true
	})

	return safeValsB.Build(), unsafeValsB.Build()
}

// ToMutable creates a mutable copy of the values.
func (iv *ImmutableValues) ToMutable() Values {
	res := make(Values, iv.Len())

	iv.Iterate(func(ch schema.Channel, val float64) bool {
		res[ch] = val
		return true
	})

	return res
}

func (iv *ImmutableValues) inner() *innerValues {
	return (*innerValues)(iv)
}

func fromInner(inner *innerValues) *ImmutableValues {
	return (*ImmutableValues)(inner)
}

// ImmutableValuesBuilder allows efficient building of `ImmutableValues`.
// It should be used when you already have a bunch of values to insert instead
// of repeatingly calling `Set` on `ImmutableValues` itself.
type ImmutableValuesBuilder innerBuilder

type innerBuilder = immutable.MapBuilder[schema.Channel, float64]

// NewImmutableValuesBuilder ...
func NewImmutableValuesBuilder() *ImmutableValuesBuilder {
	return (*ImmutableValuesBuilder)(
		immutable.NewMapBuilder[schema.Channel, float64](nil),
	)
}

// Set sets the value for the given channel.
func (b *ImmutableValuesBuilder) Set(ch schema.Channel, val float64) {
	(*innerBuilder)(b).Set(ch, val)
}

// Build returns the underlying `ImmutableValues`. Only call once.
// Builder is invalid after this call. Will panic on second invocation.
func (b *ImmutableValuesBuilder) Build() *ImmutableValues {
	return fromInner((*innerBuilder)(b).Map())
}
