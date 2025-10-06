package conditions

import (
	"testing"

	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
)

func TestCondition(t *testing.T) {
	pred := func(val float64) bool { return val != 0 }
	panicPred := func(float64) bool {
		panic("should not be called")
	}

	cases := []struct {
		name        string
		inputValues data.Values
		cond        Condition
		expRes      bool
		expChannels []schema.Channel
	}{
		{
			name: "required value present (match)",
			inputValues: data.Values{
				"test_ch": 1,
			},
			cond:        Channel("test_ch", true, pred),
			expRes:      true,
			expChannels: []schema.Channel{"test_ch"},
		},
		{
			name: "required value present (no match)",
			inputValues: data.Values{
				"test_ch": 0,
			},
			cond:        Channel("test_ch", true, pred),
			expRes:      false,
			expChannels: []schema.Channel{"test_ch"},
		},
		{
			name:        "required value absent",
			inputValues: data.Values{},
			cond:        Channel("test_ch", true, panicPred),
			expRes:      false,
			expChannels: []schema.Channel{"test_ch"},
		},
		{
			name: "optional value present (match)",
			inputValues: data.Values{
				"test_ch": 1,
			},
			cond:        Channel("test_ch", false, pred),
			expRes:      true,
			expChannels: []schema.Channel{"test_ch"},
		},
		{
			name: "optional value present (no match)",
			inputValues: data.Values{
				"test_ch": 0,
			},
			cond:        Channel("test_ch", false, pred),
			expRes:      false,
			expChannels: []schema.Channel{"test_ch"},
		},
		{
			name:        "optional value absent",
			inputValues: data.Values{},
			cond:        Channel("test_ch", false, panicPred),
			expRes:      true,
			expChannels: []schema.Channel{"test_ch"},
		},
		{
			name:        "and: empty (vacuous truth)",
			inputValues: data.Values{},
			cond:        And(),
			expRes:      true,
			expChannels: []schema.Channel{},
		},
		{
			name: "AND: all required and present (all match)",
			inputValues: data.Values{
				"test_ch1": 1,
				"test_ch2": 1,
			},
			cond: And(
				Channel("test_ch1", true, pred),
				Channel("test_ch2", true, pred),
			),
			expRes: true,
			expChannels: []schema.Channel{
				"test_ch1",
				"test_ch2",
			},
		},
		{
			name: "AND: all required and present (some match)",
			inputValues: data.Values{
				"test_ch1": 1,
				"test_ch2": 0,
				"test_ch3": 1,
			},
			cond: And(
				Channel("test_ch1", true, pred),
				Channel("test_ch2", true, pred),
				Channel("test_ch3", true, pred),
			),
			expRes: false,
			expChannels: []schema.Channel{
				"test_ch1",
				"test_ch2",
				"test_ch3",
			},
		},
		{
			name: "AND: some required absent",
			inputValues: data.Values{
				"test_ch1": 1,
			},
			cond: And(
				Channel("test_ch1", true, pred),
				Channel("test_ch2", true, pred),
			),
			expRes: false,
			expChannels: []schema.Channel{
				"test_ch1",
				"test_ch2",
			},
		},
		{
			name: "AND: some optional absent",
			inputValues: data.Values{
				"test_ch1": 1,
			},
			cond: And(
				Channel("test_ch1", true, pred),
				Channel("test_ch2", false, pred),
			),
			expRes: true,
			expChannels: []schema.Channel{
				"test_ch1",
				"test_ch2",
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)

			res := tc.cond.Check(tc.inputValues.ToImmutable())
			r.Equal(tc.expRes, res)

			r.ElementsMatch(tc.expChannels, tc.cond.Channels())
		})
	}
}
