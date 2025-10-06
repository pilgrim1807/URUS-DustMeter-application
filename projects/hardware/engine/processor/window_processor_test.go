package processor

import (
	"context"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	th "urus.city/projects/hardware/common/go/types/time_helpers"
	"urus.city/projects/hardware/engine/data"
	pproto "urus.city/projects/hardware/engine/processor/proto"
)

func TestWindowProcessorProcessNoPreviousState(t *testing.T) {
	r := require.New(t)

	storeM := newStoreMock()
	defer storeM.AssertExpectations(t)

	apM := newAggrProviderMock()
	defer apM.AssertExpectations(t)

	p, err := newWindowProcessor(
		NewContext(storeM),
		th.WindowOfSize(10*time.Millisecond),
		apM,
	)
	r.NoError(err)

	ctx := context.Background()

	// 1. first data frame

	// a new aggregate will be created
	window1AggrM := newAggrMock()
	defer window1AggrM.AssertExpectations(t)
	apM.On("NewAggregate").Return(window1AggrM).Once()

	// it will try to load previous state; none found
	storeM.On("Get", "window_state").Return([]byte{}, false, nil)

	// the aggr will be updated once
	window1AggrM.On("Update", data.Values{"v": 1}).Once()

	// the aggr state will be serialized
	window1AggrM.On("MarshalState").Return([]byte("some_state1"), nil).Once()

	// the window state will be stored
	storeM.
		On(
			"Put",
			"window_state",
			lo.Must(proto.Marshal(&pproto.WindowState{
				StartMs:        10,
				AggregateState: []byte("some_state1"),
			})),
			defaultWindowStateTTL,
		).
		Return(nil).
		Once()

	res, err := p.Process(ctx, data.Data{
		TimestampMS: 11,
		Values:      data.Values{"v": 1},
	}.ToImmutable())
	r.NoError(err)
	// there's no output after the first data frame because only a data frame from
	// the next window will trigger value emission
	r.Equal(
		[]data.Data{},
		toMutData(res),
	)

	// 2. second data frame (the same window as the first one)

	// the aggr will be updated once
	window1AggrM.On("Update", data.Values{"v": 2}).Once()

	// the aggr state will be serialized
	window1AggrM.On("MarshalState").Return([]byte("some_state2"), nil).Once()

	// the window state will be stored
	storeM.
		On(
			"Put",
			"window_state",
			lo.Must(proto.Marshal(&pproto.WindowState{
				StartMs:        10,
				AggregateState: []byte("some_state2"),
			})),
			defaultWindowStateTTL,
		).
		Return(nil).
		Once()

	res, err = p.Process(ctx, data.Data{
		TimestampMS: 12,
		Values:      data.Values{"v": 2},
	}.ToImmutable())
	r.NoError(err)
	r.Equal(
		// there's no output after the secind data frame because only a data frame from
		// the next window will trigger value emission
		[]data.Data{},
		toMutData(res),
	)

	// 3. third data frame (from a window in the past)
	// it will be ignored completely

	res, err = p.Process(ctx, data.Data{
		TimestampMS: 1,
		Values:      data.Values{"v": 3},
	}.ToImmutable())
	r.NoError(err)
	r.Equal(
		[]data.Data{},
		toMutData(res),
	)

	// 4. fourth data frame (from a window in the future)

	// values from the current aggregate will be dumped
	window1AggrM.On("CurrentValues").Return(data.Values{"res": 147}).Once()

	// a new aggr will be created
	window2AggrM := newAggrMock()
	defer window2AggrM.AssertExpectations(t)
	apM.On("NewAggregate").Return(window2AggrM).Once()

	// the new aggr will be updated once
	window2AggrM.On("Update", data.Values{"v": 3}).Once()

	// the aggr state will be serialized
	window2AggrM.On("MarshalState").Return([]byte("some_state3"), nil).Once()

	// the window state will be stored
	storeM.
		On(
			"Put",
			"window_state",
			lo.Must(proto.Marshal(&pproto.WindowState{
				StartMs:        120,
				AggregateState: []byte("some_state3"),
			})),
			defaultWindowStateTTL,
		).
		Return(nil).
		Once()

	res, err = p.Process(ctx, data.Data{
		TimestampMS: 121,
		Values:      data.Values{"v": 3},
	}.ToImmutable())
	r.NoError(err)
	r.Equal(
		// the values are dumped from window1's aggregate
		// the timestamp it window1's start timestamp
		[]data.Data{
			{TimestampMS: 10, Values: data.Values{"res": 147}},
		},
		toMutData(res),
	)
}

func TestWindowProcessorProcessWithPreviousState(t *testing.T) {
	r := require.New(t)

	storeM := newStoreMock()
	defer storeM.AssertExpectations(t)

	apM := newAggrProviderMock()
	defer apM.AssertExpectations(t)

	p, err := newWindowProcessor(
		NewContext(storeM),
		th.WindowOfSize(10*time.Millisecond),
		apM,
	)
	r.NoError(err)

	ctx := context.Background()

	// 1. first data frame

	// a new aggregate will be created
	window1AggrM := newAggrMock()
	defer window1AggrM.AssertExpectations(t)
	apM.On("NewAggregate").Return(window1AggrM).Once()

	// it will try to load previous state; found
	storeM.
		On("Get", "window_state").
		Return(
			lo.Must(proto.Marshal(&pproto.WindowState{
				StartMs:        10,
				AggregateState: []byte("some_saved_state"),
			})),
			true,
			nil,
		)

	// the state will be unmashalled
	window1AggrM.On("UnmarshalState", []byte("some_saved_state")).Return(nil)

	// the aggr will be updated once
	window1AggrM.On("Update", data.Values{"v": 1}).Once()

	// the aggr state will be serialized
	window1AggrM.On("MarshalState").Return([]byte("some_state1"), nil).Once()

	// the window state will be stored
	storeM.
		On(
			"Put",
			"window_state",
			lo.Must(proto.Marshal(&pproto.WindowState{
				StartMs:        10,
				AggregateState: []byte("some_state1"),
			})),
			defaultWindowStateTTL,
		).
		Return(nil).
		Once()

	res, err := p.Process(ctx, data.Data{
		TimestampMS: 11,
		Values:      data.Values{"v": 1},
	}.ToImmutable())
	r.NoError(err)
	// there's no output after the first data frame because only a data frame from
	// the next window will trigger value emission
	r.Equal(
		[]data.Data{},
		toMutData(res),
	)

	// 2. secondfourth data frame (from a window in the future)

	// values from the current aggregate will be dumped
	window1AggrM.On("CurrentValues").Return(data.Values{"res": 147}).Once()

	// a new aggr will be created
	window2AggrM := newAggrMock()
	defer window2AggrM.AssertExpectations(t)
	apM.On("NewAggregate").Return(window2AggrM).Once()

	// the new aggr will be updated once
	window2AggrM.On("Update", data.Values{"v": 3}).Once()

	// the aggr state will be serialized
	window2AggrM.On("MarshalState").Return([]byte("some_state3"), nil).Once()

	// the window state will be stored
	storeM.
		On(
			"Put",
			"window_state",
			lo.Must(proto.Marshal(&pproto.WindowState{
				StartMs:        120,
				AggregateState: []byte("some_state3"),
			})),
			defaultWindowStateTTL,
		).
		Return(nil).
		Once()

	res, err = p.Process(ctx, data.Data{
		TimestampMS: 121,
		Values:      data.Values{"v": 3},
	}.ToImmutable())
	r.NoError(err)
	r.Equal(
		// the values are dumped from window1's aggregate
		// the timestamp it window1's start timestamp
		[]data.Data{
			{TimestampMS: 10, Values: data.Values{"res": 147}},
		},
		toMutData(res),
	)
}

type aggrMock struct {
	mock.Mock
}

func newAggrMock() *aggrMock {
	return &aggrMock{}
}

func (m *aggrMock) Update(vals data.Values) {
	_ = m.Called(vals)
}

func (m *aggrMock) CurrentValues() data.Values {
	args := m.Called()
	return args.Get(0).(data.Values)
}

func (m *aggrMock) UnmarshalState(bs []byte) error {
	args := m.Called(bs)
	return args.Error(0)
}

func (m *aggrMock) MarshalState() ([]byte, error) {
	args := m.Called()
	return args.Get(0).([]byte), args.Error(1)
}

type storeMock struct {
	mock.Mock
}

func newStoreMock() *storeMock {
	return &storeMock{}
}

func (m *storeMock) Get(k string) ([]byte, bool, error) {
	args := m.Called(k)
	return args.Get(0).([]byte), args.Bool(1), args.Error(2)
}

func (m *storeMock) Put(k string, v []byte, ttl time.Duration) error {
	args := m.Called(k, v, defaultWindowStateTTL)
	return args.Error(0)
}
