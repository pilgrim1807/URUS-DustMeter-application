package processor

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/engine/data"
)

func TestFanoutProcessorProcess(t *testing.T) {
	r := require.New(t)

	proc1M := newProcessorMock()
	defer proc1M.AssertExpectations(t)
	proc2M := newProcessorMock()
	defer proc2M.AssertExpectations(t)

	p := newFanoutProcessor(
		NewContext(nil),
		[]Processor{proc1M, proc2M},
	)

	ctx := context.Background()

	// first processor returns 2 data frames
	proc1M.
		On("Process", data.Data{
			TimestampMS: 0,
			Values:      data.Values{"in": -1},
		}).
		Return([]data.Data{
			{
				TimestampMS: 1,
				Values:      data.Values{"p1_1": 11},
			},
			{
				TimestampMS: 2,
				Values:      data.Values{"p1_2": 12},
			},
		}, nil)

	// secod processor returns 1 data frame
	proc2M.
		On("Process", data.Data{
			TimestampMS: 0,
			Values:      data.Values{"in": -1},
		}).
		Return([]data.Data{
			{
				TimestampMS: 1,
				Values:      data.Values{"p2_1": 21},
			},
		}, nil)

	res, err := p.Process(ctx, data.Data{
		TimestampMS: 0,
		Values:      data.Values{"in": -1},
	}.ToImmutable())
	r.NoError(err)
	r.Equal(
		[]data.Data{
			{
				TimestampMS: 1,
				Values: data.Values{
					"p1_1": 11,
					"p2_1": 21,
				},
			},
			{
				TimestampMS: 2,
				Values: data.Values{
					"p1_2": 12,
				},
			},
		},
		toMutData(res),
	)
}
