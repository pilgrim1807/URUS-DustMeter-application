package data

import (
	"math"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/engine/schema"
)

func TestImmutableValuesCRUD(t *testing.T) {
	r := require.New(t)

	initVals := NewImmutableValues()
	vals := initVals
	r.Equal(Values{}, vals.ToMutable())
	r.Equal(0, vals.Len())

	vals = vals.Set("a", 1)
	vals = vals.Set("b", 2)
	vals = vals.Set("c", 3)
	r.Equal(Values{"a": 1, "b": 2, "c": 3}, vals.ToMutable())
	r.Equal(3, vals.Len())

	vals = vals.Delete("b")
	r.Equal(Values{"a": 1, "c": 3}, vals.ToMutable())
	r.Equal(2, vals.Len())

	_, ok := vals.Get("xxx")
	r.False(ok)

	x, ok := vals.Get("a")
	r.True(ok)
	r.Equal(1.0, x)

	x = vals.GetWithDefault("xxx", -1)
	r.Equal(-1.0, x)

	collected := []lo.Tuple2[schema.Channel, float64]{}
	vals.Iterate(func(ch schema.Channel, val float64) bool {
		collected = append(collected, lo.T2(ch, val))
		return true
	})
	r.ElementsMatch(
		[]lo.Tuple2[schema.Channel, float64]{
			lo.T2("a", 1.0),
			lo.T2("c", 3.0),
		},
		collected,
	)

	r.ElementsMatch(
		[]schema.Channel{"a", "c"},
		vals.Schema(),
	)

	r.Equal(Values{}, initVals.ToMutable())
}

func TestImmutableFilters(t *testing.T) {
	r := require.New(t)

	vals := BuildImmutableValues(func(b *ImmutableValuesBuilder) {
		b.Set("a", 1)
		b.Set("b", 2)
		b.Set("c", 3)
		b.Set("d", 4)
	})

	filtered := vals.Filter(func(ch schema.Channel, val float64) bool {
		return int(val)%2 == 0 && ch != "b"
	})
	r.Equal(Values{"d": 4}, filtered.ToMutable())

	filtered = vals.PickChannels([]schema.Channel{"a", "c"})
	r.Equal(Values{"a": 1, "c": 3}, filtered.ToMutable())

	filtered = vals.OmitChannels([]schema.Channel{"a", "c"})
	r.Equal(Values{"b": 2, "d": 4}, filtered.ToMutable())
}

func TestImmutableValuesBuilder(t *testing.T) {
	r := require.New(t)

	vals := BuildImmutableValues(func(b *ImmutableValuesBuilder) {
		b.Set("a", 1)
		b.Set("b", 2)
	})

	exp := Values{"a": 1, "b": 2}

	r.Equal(exp, vals.ToMutable())

	b := NewImmutableValuesBuilder()
	b.Set("a", 1)
	b.Set("b", 2)
	r.Equal(exp, b.Build().ToMutable())
}

func TestImmutableValuesSplitSafe(t *testing.T) {
	r := require.New(t)

	values := Values{
		"a": 1,
		"b": 10,
		"c": math.NaN(),
		"d": 100,
		"e": math.Inf(-1),
		"f": math.Inf(1),
	}.ToImmutable()

	safe, unsafe := values.SplitSafe()
	r.Equal(
		Values{
			"a": 1,
			"b": 10,
			"d": 100,
		},
		safe.ToMutable(),
	)

	r.ElementsMatch([]string{"c", "e", "f"}, unsafe.Schema())
	r.True(math.IsNaN(unsafe.GetWithDefault("c", 0)))
	r.True(math.IsInf(unsafe.GetWithDefault("e", 0), -1))
	r.True(math.IsInf(unsafe.GetWithDefault("f", 0), 1))
}
