package actions

import (
	"context"
	"time"

	"github.com/pkg/errors"

	"urus.city/projects/hardware/common/go/sync/timers"
)

type actionReceiver struct {
	switcher Switcher
	options  options
}

// NewActionReceiver creates a new ActionReceiver – an object all actions are
// supposed to be run against. It implements the main switching and sleeping
// logic.
func NewActionReceiver(switcher Switcher, options ...Option) ActionReceiver {
	return &actionReceiver{
		switcher: switcher,
		options:  newOptions(options...),
	}
}

func (ar *actionReceiver) SwitchOn(ctx context.Context, dt time.Duration) error {
	err := ar.switcher.Switch(true)
	if err != nil {
		return errors.Wrapf(err, "switch on")
	}

	sleepErr := ar.Sleep(ctx, dt)

	// switch it off anyway (despite sleepErr)
	errSw := ar.switcher.Switch(false)
	if errSw != nil {
		return errors.Wrapf(err, "switch off")
	}

	return errors.Wrapf(sleepErr, "sleep")
}

func (ar *actionReceiver) SwitchOff(ctx context.Context, dt time.Duration) error {
	err := ar.switcher.Switch(false)
	if err != nil {
		return errors.Wrap(err, "switch off")
	}

	sleepErr := ar.Sleep(ctx, dt)

	errSw := ar.switcher.Switch(true)
	if errSw != nil {
		return errors.Wrap(err, "switch on")
	}

	return errors.Wrap(sleepErr, "sleep")
}

func (ar *actionReceiver) Sleep(ctx context.Context, dt time.Duration) error {
	dt = ar.scaledDuration(dt)

	if dt <= ar.scaledDuration(ar.options.sleepPrecision) {
		time.Sleep(dt)
	} else {
		timers.SleepWithContext(ctx, dt)
	}

	return ctx.Err()
}

func (ar *actionReceiver) scaledDuration(dt time.Duration) time.Duration {
	if dt == Forever {
		return dt
	}

	res := dt

	if ar.options.timeScale > 0 {
		res = time.Duration(float64(dt) / ar.options.timeScale)
	}

	return res
}
