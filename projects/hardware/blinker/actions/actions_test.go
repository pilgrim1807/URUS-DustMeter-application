package actions

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/require"
)

func TestSwitchOn(t *testing.T) {
	var (
		r        = require.New(t)
		mockCtrl = gomock.NewController(t)
	)

	arM := NewMockActionReceiver(mockCtrl)

	arM.
		EXPECT().
		SwitchOn(gomock.Any(), 147*time.Millisecond)

	a := SwitchOn(147 * time.Millisecond)
	err := a.Do(context.Background(), arM)
	r.NoError(err)
}

func TestSwitchOff(t *testing.T) {
	var (
		r        = require.New(t)
		mockCtrl = gomock.NewController(t)
	)

	arM := NewMockActionReceiver(mockCtrl)

	arM.
		EXPECT().
		SwitchOff(gomock.Any(), 100*time.Millisecond)

	a := SwitchOff(100 * time.Millisecond)
	err := a.Do(context.Background(), arM)
	r.NoError(err)
}

func TestSleep(t *testing.T) {
	var (
		r        = require.New(t)
		mockCtrl = gomock.NewController(t)
	)

	arM := NewMockActionReceiver(mockCtrl)

	arM.
		EXPECT().
		Sleep(gomock.Any(), 147*time.Millisecond)

	a := Sleep(147 * time.Millisecond)
	err := a.Do(context.Background(), arM)
	r.NoError(err)
}

func TestSequence(t *testing.T) {
	var (
		r        = require.New(t)
		mockCtrl = gomock.NewController(t)
	)

	arM := NewMockActionReceiver(mockCtrl)

	switchCall := arM.
		EXPECT().
		SwitchOn(gomock.Any(), 10*time.Millisecond)

	arM.
		EXPECT().
		Sleep(gomock.Any(), 147*time.Millisecond).
		After(switchCall)

	a := Sequence(
		SwitchOn(10*time.Millisecond),
		Sleep(147*time.Millisecond),
	)
	err := a.Do(context.Background(), arM)
	r.NoError(err)
}

func TestLoop(t *testing.T) {
	r := require.New(t)

	a := Loop(&maxThreeTimesAction{})
	err := a.Do(context.Background(), nil)
	r.Error(err)
	r.ErrorIs(err, errThreeTimes)
}

var errThreeTimes = fmt.Errorf("can call its Do() only three times")

type maxThreeTimesAction struct {
	counter int
}

var _ Action = (*maxThreeTimesAction)(nil)

func (a *maxThreeTimesAction) Do(context.Context, ActionReceiver) error {
	a.counter++
	if a.counter > 3 {
		return errThreeTimes
	}

	return nil
}

func (a *maxThreeTimesAction) String() string {
	return "three times"
}
