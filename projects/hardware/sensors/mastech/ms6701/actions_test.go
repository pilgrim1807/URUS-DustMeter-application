package ms6701

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/blinker/actions"
)

func TestBindedActionSequence(t *testing.T) {
	r := require.New(t)
	ctx := context.Background()

	action1M := &actionMock{}
	action2M := &actionMock{}

	ar1M := &actionReceiverMock{}
	ar2M := &actionReceiverMock{}

	defer action1M.AssertExpectations(t)
	defer action2M.AssertExpectations(t)
	defer ar1M.AssertExpectations(t)
	defer ar2M.AssertExpectations(t)

	action1M.On("String").Return("action1").Once()
	action2M.On("String").Return("action2").Once()

	action1M.On("Do", ar1M).Return(nil).Once()
	action2M.On("Do", ar2M).Return(nil).Once()

	seq := Sequence(
		Bind(action1M, ar1M),
		Bind(action2M, ar2M),
	)

	r.Equal(
		"Sequence(action1=>action2)",
		seq.String(),
	)

	err := seq.Do(ctx)
	r.NoError(err)
}

func TestBindedActionRepeat(t *testing.T) {
	r := require.New(t)
	ctx := context.Background()

	actionM := &actionMock{}

	arM := &actionReceiverMock{}

	defer actionM.AssertExpectations(t)
	defer arM.AssertExpectations(t)

	actionM.On("Do", arM).Return(nil).Times(3)

	seq := Repeat(Bind(actionM, arM), 3)

	err := seq.Do(ctx)
	r.NoError(err)
}

type actionMock struct {
	mock.Mock
}

func (m *actionMock) Do(_ context.Context, ar actions.ActionReceiver) error {
	args := m.Called(ar)
	return args.Error(0)
}

func (m *actionMock) String() string {
	args := m.Called()
	return args.String(0)
}

type actionReceiverMock struct {
	mock.Mock
}

func (m *actionReceiverMock) SwitchOn(_ context.Context, dt time.Duration) error {
	args := m.Called(dt)
	return args.Error(0)
}

func (m *actionReceiverMock) SwitchOff(_ context.Context, dt time.Duration) error {
	args := m.Called(dt)
	return args.Error(0)
}

func (m *actionReceiverMock) Sleep(_ context.Context, dt time.Duration) error {
	args := m.Called(dt)
	return args.Error(0)
}
