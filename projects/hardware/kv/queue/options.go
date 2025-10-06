package queue

import (
	"time"

	log "github.com/sirupsen/logrus"
)

// Options ...
type Options struct {
	backoffCalc BackoffCalc
	timeNowFn   func() time.Time
	logger      log.FieldLogger
}

// Option ...
type Option = func(o *Options)

func newOptions(opts ...Option) Options {
	o := Options{
		backoffCalc: BackoffCalc{
			InitialBackoff:        3 * time.Second,
			NextBackoffMultiplier: 2.0,
			MaxBackoff:            60 * time.Second,
		},
		timeNowFn: time.Now,
		logger:    log.StandardLogger(),
	}

	for _, op := range opts {
		op(&o)
	}

	return o
}

// WithBackoffCalc allows to specify the backoff calculator to use.
func WithBackoffCalc(backoffCalc BackoffCalc) Option {
	return func(o *Options) {
		o.backoffCalc = backoffCalc
	}
}

// WithTimeNowFn allows to provide a custom function for getting the current
// time. Useful when you want to control time from the outside.
func WithTimeNowFn(timeNowFn func() time.Time) Option {
	return func(o *Options) {
		o.timeNowFn = timeNowFn
	}
}

// WithLogger allows to provide a custom logger.
func WithLogger(logger log.FieldLogger) Option {
	return func(o *Options) {
		o.logger = logger
	}
}
