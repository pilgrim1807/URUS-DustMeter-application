package data

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDataPrefixChannels(t *testing.T) {
	r := require.New(t)

	d := Data{
		TimestampMS: 1,
		Values: Values{
			"a": 10,
			"b": 20,
		},
	}

	r.Equal(
		Data{
			TimestampMS: 1,
			Values: Values{
				"x/a": 10,
				"x/b": 20,
			},
		},
		d.PrefixChannels("x"),
	)
}

func TestValuesPrefixChannels(t *testing.T) {
	r := require.New(t)

	v := Values{
		"a": 10,
		"b": 20,
	}

	r.Equal(
		Values{
			"x/a": 10,
			"x/b": 20,
		},
		v.PrefixChannels("x"),
	)
}

func TestValuesMerge(t *testing.T) {
	r := require.New(t)

	v := Values{
		"a": 10,
		"b": 20,
	}

	other := Values{
		"a": 100,
		"c": 30,
	}

	v.Merge(other)

	r.Equal(
		Values{
			"a": 100,
			"b": 20,
			"c": 30,
		},
		v,
	)
}

func TestValuesToImmutable(t *testing.T) {
	r := require.New(t)

	vals := Values{
		"a": 10,
		"b": 20,
	}.ToImmutable()

	r.Equal(2, vals.Len())
	r.Equal(10.0, vals.GetWithDefault("a", -1))
	r.Equal(20.0, vals.GetWithDefault("b", -1))
}
