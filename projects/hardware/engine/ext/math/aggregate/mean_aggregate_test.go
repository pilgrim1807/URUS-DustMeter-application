package aggregate

import (
	"testing"

	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/processor"
	tu "urus.city/projects/hardware/engine/testutils"
)

func TestMeanAggregate(t *testing.T) {
	tu.TestAggregateFlow(t, tu.AggregateTest{
		MkInstance: func() processor.Aggregate {
			return newMeanAggregate(
				[]MeanChannelConfig{
					{In: "a", Out: "a_avg"},
					{In: "b", Out: "b_avg"},
				},
				2,
			)
		},
		Steps: []tu.AggregateTestStep{
			{
				Name: "first sample; not enough samples (minSamples=2)",
				UpdateWith: data.Values{
					"a": 1.0,
					"b": 10.0,
				},
				ExpCurrentValues: data.Values{},
			},
			{
				Name: "2nd sample; got some values",
				UpdateWith: data.Values{
					"a": 2.0,
					"b": 20.0,
				},
				ExpCurrentValues: data.Values{
					"a_avg": (1.0 + 2.0) / 2,
					"b_avg": (10.0 + 20.0) / 2,
				},
			},
			{
				Name: "3rd sample; update only one channel",
				UpdateWith: data.Values{
					"b": 30.0,
				},
				ExpCurrentValues: data.Values{
					"a_avg": (1.0 + 2.0) / 2,
					"b_avg": (10.0 + 20.0 + 30.0) / 3,
				},
			},
			{
				Name:       "update with no data channels; no change in current values",
				UpdateWith: data.Values{},
				ExpCurrentValues: data.Values{
					"a_avg": (1.0 + 2.0) / 2,
					"b_avg": (10.0 + 20.0 + 30.0) / 3,
				},
			},
		},
	})
}
