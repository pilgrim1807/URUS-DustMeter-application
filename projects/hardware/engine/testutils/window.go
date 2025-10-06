package testutils

import (
	"testing"

	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/processor"
)

// AggregateTest ...
type AggregateTest struct {
	MkInstance func() processor.Aggregate
	Steps      []AggregateTestStep
}

// AggregateTestStep ...
type AggregateTestStep struct {
	Name             string
	UpdateWith       data.Values
	ExpCurrentValues data.Values
}

// TestAggregateFlow is a helper for table-testing processor.Aggregate
// implementations.
func TestAggregateFlow(t *testing.T, tc AggregateTest) {
	aggr := tc.MkInstance()

	t.Run("initial step", func(t *testing.T) {
		r := require.New(t)

		r.Equal(data.Values{}, aggr.CurrentValues())
		testAggrSerde(t, aggr, tc.MkInstance())
	})

	for _, step := range tc.Steps {
		t.Run(step.Name, func(t *testing.T) {
			r := require.New(t)

			aggr.Update(step.UpdateWith)

			r.Equal(step.ExpCurrentValues, aggr.CurrentValues())

			testAggrSerde(t, aggr, tc.MkInstance())
		})
	}
}

func testAggrSerde(t *testing.T, aggr, aggrToUnmarshal processor.Aggregate) {
	r := require.New(t)

	stateBs, err := aggr.MarshalState()
	r.NoError(err)

	err = aggrToUnmarshal.UnmarshalState(stateBs)
	r.NoError(err)

	r.Equal(aggr, aggrToUnmarshal)
}
