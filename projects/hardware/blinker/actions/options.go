package actions

import "time"

type options struct {
	timeScale      float64
	sleepPrecision time.Duration
}

// Option is an ActionReceiver option.
type Option = func(o *options)

func newOptions(opts ...Option) options {
	o := options{
		timeScale:      -1,
		sleepPrecision: 1 * time.Second,
	}

	for _, op := range opts {
		op(&o)
	}

	return o
}

// WithTimeScale allows to specify how fast the time goes.
// For example WithTimeScale(10) will make time go 10x faster in a particular
// ActionReceiver's methods.
func WithTimeScale(scale float64) Option {
	return func(o *options) {
		o.timeScale = scale
	}
}

// WithSleepPrecision allows to specify a threshold for uninterruptible sleep.
//
// Actions trying to sleep for a duration less or equal to dt will use
// uninterruptible sleep as an optimisation (won't create extra timers).
//
// Actions trying to sleep for a duration longer than dt will use
// interruptible sleep (meaning, that the sleep will be interrupted if the
// context is cancelled).
func WithSleepPrecision(dt time.Duration) Option {
	return func(o *options) {
		o.sleepPrecision = dt
	}
}
