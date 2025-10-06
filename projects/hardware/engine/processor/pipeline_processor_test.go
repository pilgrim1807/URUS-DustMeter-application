package processor

import (
	"context"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/engine/data"
)

func TestPipelineProcessorProcess(t *testing.T) {
	r := require.New(t)

	proc1M := newProcessorMock()
	defer proc1M.AssertExpectations(t)
	proc2M := newProcessorMock()
	defer proc2M.AssertExpectations(t)

	p := newPipelineProcessor(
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
				Values:      data.Values{"p1_1": 1},
			},
			{
				TimestampMS: 1,
				Values:      data.Values{"p1_2": 1},
			},
		}, nil)

	// so the second one's process will be called twice: for each data frame
	proc2M.
		On("Process", data.Data{
			TimestampMS: 1,
			Values:      data.Values{"p1_1": 1},
		}).
		Return([]data.Data{
			{
				TimestampMS: 2,
				Values:      data.Values{"p2_1": 2},
			},
		}, nil)

	proc2M.
		On("Process", data.Data{
			TimestampMS: 1,
			Values:      data.Values{"p1_2": 1},
		}).
		Return([]data.Data{
			{
				TimestampMS: 2,
				Values:      data.Values{"p2_2": 2},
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
				TimestampMS: 2,
				Values:      data.Values{"p2_1": 2},
			},
			{
				TimestampMS: 2,
				Values:      data.Values{"p2_2": 2},
			},
		},
		toMutData(res),
	)
}

type processorMock struct {
	mock.Mock
}

var _ Processor = (*processorMock)(nil)

func newProcessorMock() *processorMock {
	return &processorMock{}
}

func (m *processorMock) Process(_ context.Context, d *data.ImmutableData) ([]*data.ImmutableData, error) {
	args := m.Called(d.ToMutable())
	return toImmutData(args.Get(0).([]data.Data)), args.Error(1)
}
