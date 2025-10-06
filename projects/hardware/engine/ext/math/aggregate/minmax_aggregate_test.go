package aggregate

import (
	"testing"

	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/processor"
	tu "urus.city/projects/hardware/engine/testutils"
)

func TestMinMaxAggregate(t *testing.T) {
	tu.TestAggregateFlow(t, tu.AggregateTest{
		MkInstance: func() processor.Aggregate {
			return newMinMaxAggregate(
				[]MinMaxChannelConfig{
					{In: "a", OutMin: "a_min", OutMax: "a_max"},
					{In: "b", OutMin: "b_min", OutMax: "b_max"},
				},
			)
		},
		Steps: []tu.AggregateTestStep{
			{
				Name: "first sample",
				UpdateWith: data.Values{
					"a": 1,
					"b": 2,
				},
				ExpCurrentValues: data.Values{
					"a_min": 1,
					"a_max": 1,
					"b_min": 2,
					"b_max": 2,
				},
			},
			{
				Name: "second sample, update some values",
				UpdateWith: data.Values{
					"a": -1,
					"b": 5,
				},
				ExpCurrentValues: data.Values{
					"a_min": -1,
					"a_max": 1,
					"b_min": 2,
					"b_max": 5,
				},
			},
			{
				Name: "update only one channel",
				UpdateWith: data.Values{
					"a": 10,
				},
				ExpCurrentValues: data.Values{
					"a_min": -1,
					"a_max": 10,
					"b_min": 2,
					"b_max": 5,
				},
			},
			{
				Name:       "update with no data",
				UpdateWith: data.Values{},
				ExpCurrentValues: data.Values{
					"a_min": -1,
					"a_max": 10,
					"b_min": 2,
					"b_max": 5,
				},
			},
		},
	})
}
