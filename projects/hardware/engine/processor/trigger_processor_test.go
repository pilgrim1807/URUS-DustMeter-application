package processor

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/engine/data"
)

func TestTriggerProcessorProcess(t *testing.T) {
	r := require.New(t)

	ctrlM := newsourceControllerMock()
	defer ctrlM.AssertExpectations(t)

	ctrlM.
		On("RunFor", 17*time.Millisecond).
		Return(nil).
		Times(2)

	p := newTriggerProcessor(
		NewContext(nil),
		TriggerParams{
			ControlledSources: []SourceController{ctrlM},
			Channels:          []string{"a", "b"},
			Duration:          17 * time.Millisecond,
		},
	)

	ds := []data.Data{
		// triggers a run (1)
		{
			TimestampMS: 1,
			Values: data.Values{
				"a": 10,
				"c": 30,
			},
		},
		// triggers a run (2)
		{
			TimestampMS: 2,
			Values: data.Values{
				"b": 0,
			},
		},
		// doesn't trigger a run
		{
			TimestampMS: 3,
			Values: data.Values{
				"d": 1000,
			},
		},
	}

	for _, d := range ds {
		res, err := p.Process(context.Background(), d.ToImmutable())
		r.NoError(err)
		r.Empty(res)
	}
}
