package actions

import (
	"context"
	"testing"
	"time"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/require"
)

func TestReceiverSwitchOn(t *testing.T) {
	t.Run("no context cancellation", func(t *testing.T) {
		var (
			r        = require.New(t)
			mockCtrl = gomock.NewController(t)
		)

		switcherM := NewMockSwitcher(mockCtrl)

		var (
			timeOn  time.Time
			timeOff time.Time
		)

		switchOnCall := switcherM.
			EXPECT().
			Switch(true).
			Do(func(bool) {
				timeOn = time.Now()
			})

		switcherM.
			EXPECT().
			Switch(false).
			After(switchOnCall).
			Do(func(bool) {
				timeOff = time.Now()
			})

		ar := NewActionReceiver(switcherM, WithSleepPrecision(0))

		err := ar.SwitchOn(context.Background(), 100*time.Millisecond)
		r.NoError(err)

		r.NotZero(timeOn)
		r.NotZero(timeOff)
		r.InDelta(
			ms(100*time.Millisecond),
			ms(timeOff.Sub(timeOn)),
			ms(10*time.Millisecond),
		)
	})

	t.Run("context cancelled during the action", func(t *testing.T) {
		var (
			r        = require.New(t)
			mockCtrl = gomock.NewController(t)
		)

		switcherM := NewMockSwitcher(mockCtrl)

		var (
			timeOn  time.Time
			timeOff time.Time
		)

		switchOnCall := switcherM.
			EXPECT().
			Switch(true).
			Do(func(bool) {
				timeOn = time.Now()
			})

		switcherM.
			EXPECT().
			Switch(false).
			After(switchOnCall).
			Do(func(bool) {
				timeOff = time.Now()
			})

		ar := NewActionReceiver(switcherM, WithSleepPrecision(0))

		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		time.AfterFunc(50*time.Millisecond, cancel)

		err := ar.SwitchOn(ctx, 100*time.Millisecond)
		r.Error(err)
		r.ErrorIs(err, context.Canceled)

		r.NotZero(timeOn)
		r.NotZero(timeOff)
		r.InDelta(
			ms(50*time.Millisecond),
			ms(timeOff.Sub(timeOn)),
			ms(10*time.Millisecond),
		)
	})
}

func TestReceiverSwitchOff(t *testing.T) {
	t.Run("no context cancellation", func(t *testing.T) {
		var (
			r        = require.New(t)
			mockCtrl = gomock.NewController(t)
		)

		switcherM := NewMockSwitcher(mockCtrl)

		var (
			timeOff time.Time
			timeOn  time.Time
		)

		switchOffCall := switcherM.
			EXPECT().
			Switch(false).
			Do(func(bool) {
				timeOff = time.Now()
			})

		switcherM.
			EXPECT().
			Switch(true).
			After(switchOffCall).
			Do(func(bool) {
				timeOn = time.Now()
			})

		ar := NewActionReceiver(switcherM, WithSleepPrecision(0))

		err := ar.SwitchOff(context.Background(), 100*time.Millisecond)
		r.NoError(err)

		r.NotZero(timeOff)
		r.NotZero(timeOn)
		r.InDelta(
			ms(100*time.Millisecond),
			ms(timeOn.Sub(timeOff)),
			ms(10*time.Millisecond),
		)
	})

	t.Run("context cancelled during the action", func(t *testing.T) {
		var (
			r        = require.New(t)
			mockCtrl = gomock.NewController(t)
		)

		switcherM := NewMockSwitcher(mockCtrl)

		var (
			timeOff time.Time
			timeOn  time.Time
		)

		switchOffCall := switcherM.
			EXPECT().
			Switch(false).
			Do(func(bool) {
				timeOff = time.Now()
			})

		switcherM.
			EXPECT().
			Switch(true).
			After(switchOffCall).
			Do(func(bool) {
				timeOn = time.Now()
			})

		ar := NewActionReceiver(switcherM, WithSleepPrecision(0))

		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		time.AfterFunc(50*time.Millisecond, cancel)

		err := ar.SwitchOff(ctx, 100*time.Millisecond)
		r.Error(err)
		r.ErrorIs(err, context.Canceled)

		r.NotZero(timeOff)
		r.NotZero(timeOn)
		r.InDelta(
			ms(50*time.Millisecond),
			ms(timeOn.Sub(timeOff)),
			ms(10*time.Millisecond),
		)
	})
}

func TestReceiverSleep(t *testing.T) {
	t.Run("long sleep (interruptible)", func(t *testing.T) {
		ar := NewActionReceiver(nil, WithSleepPrecision(100*time.Millisecond))

		t.Run("no context cancellation", func(t *testing.T) {
			r := require.New(t)

			start := time.Now()

			err := ar.Sleep(context.Background(), 150*time.Millisecond)
			r.NoError(err)
			r.InDelta(
				ms(150*time.Millisecond),
				ms(time.Since(start)),
				ms(10*time.Millisecond),
			)
		})

		t.Run("context cancelled during the action", func(t *testing.T) {
			r := require.New(t)

			start := time.Now()

			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			time.AfterFunc(50*time.Millisecond, cancel)

			err := ar.Sleep(ctx, 150*time.Millisecond)
			r.Error(err)
			r.ErrorIs(err, context.Canceled)

			r.InDelta(
				ms(50*time.Millisecond),
				ms(time.Since(start)),
				ms(10*time.Millisecond),
			)
		})
	})

	t.Run("short sleep (uninterruptible)", func(t *testing.T) {
		ar := NewActionReceiver(nil, WithSleepPrecision(100*time.Millisecond))

		t.Run("no context cancellation", func(t *testing.T) {
			r := require.New(t)

			start := time.Now()

			err := ar.Sleep(context.Background(), 99*time.Millisecond)
			r.NoError(err)
			r.InDelta(
				ms(99*time.Millisecond),
				ms(time.Since(start)),
				ms(10*time.Millisecond),
			)
		})

		t.Run("context cancelled during the action", func(t *testing.T) {
			r := require.New(t)

			start := time.Now()

			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			time.AfterFunc(1*time.Millisecond, cancel)

			err := ar.Sleep(ctx, 99*time.Millisecond)
			r.Error(err)
			r.ErrorIs(err, context.Canceled)

			r.InDelta(
				ms(99*time.Millisecond),
				ms(time.Since(start)),
				ms(10*time.Millisecond),
			)
		})
	})

	t.Run("time speed", func(t *testing.T) {
		// time will pass 10x faster
		ar := NewActionReceiver(nil, WithTimeScale(10))

		r := require.New(t)

		start := time.Now()

		err := ar.Sleep(context.Background(), 1500*time.Millisecond)
		r.NoError(err)
		r.InDelta(
			ms(150*time.Millisecond),
			ms(time.Since(start)),
			ms(10*time.Millisecond),
		)
	})
}

func ms(dt time.Duration) float64 {
	return float64(dt.Milliseconds())
}
