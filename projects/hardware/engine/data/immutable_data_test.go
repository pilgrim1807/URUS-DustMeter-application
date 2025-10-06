package data

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/require"
)

func TestMergeByTimestamp(t *testing.T) {
	r := require.New(t)

	ds := toImmutData([]Data{
		{
			TimestampMS: 10,
			Values: Values{
				"a": 10,
				"b": 20,
			},
		},
		{
			TimestampMS: 10,
			Values: Values{
				"a": 100,
				"c": 30,
			},
		},
		{
			TimestampMS: 5,
			Values: Values{
				"a": 11,
				"c": 22,
			},
		},
	})

	r.Equal(
		[]Data{
			{
				TimestampMS: 5,
				Values: Values{
					"a": 11,
					"c": 22,
				},
			},
			{
				TimestampMS: 10,
				Values: Values{
					"a": 100,
					"b": 20,
					"c": 30,
				},
			},
		},
		toMutData(MergeByTimestamp(ds)),
	)
}

func toMutData(ds []*ImmutableData) []Data {
	return lo.Map(ds, func(d *ImmutableData, _ int) Data {
		return d.ToMutable()
	})
}

func toImmutData(ds []Data) []*ImmutableData {
	return lo.Map(ds, func(d Data, _ int) *ImmutableData {
		return d.ToImmutable()
	})
}
