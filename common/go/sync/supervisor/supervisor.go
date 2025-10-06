// Package supervisor provides a simple controller/supervisor for runnable things.
package supervisor

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/pkg/errors"
	log "github.com/sirupsen/logrus"
)

// Supervisor implements supervision on a given Runnable.
// Run its control loop with Supervise() and send commands
// with methods like RunFor() (now it's the only control method,
// but there can be more in the future).
type Supervisor struct {
	autorun  bool
	startQ   chan time.Time
	runnable Runnable

	logger log.FieldLogger
}

// Runnable is the interface for things that Supervisor can control
// and supervise.
// A thing implementing it should block on a Run(context) call until the
// passed context is Done() (and return ASAP when it's done).
// If Run() returns anything but {context.Canceled, context.DeadlineExceeded},
// it will be treated as a failure, and the superviser will try to run it again
// (retry with increasing backoff).
type Runnable interface {
	Run(context.Context) error
}

// New constructs a new superviser.
func New(runnable Runnable, autorun bool) *Supervisor {
	return NewWithLogger(runnable, autorun, log.WithFields(nil))
}

// NewWithLogger constructs a new superviser with a custom logger.
func NewWithLogger(runnable Runnable, autorun bool, logger log.FieldLogger) *Supervisor {
	return &Supervisor{
		autorun:  autorun,
		runnable: runnable,
		startQ:   make(chan time.Time),

		logger: logger,
	}
}

// RunFor runs the supervised Runnable for a specified amount of time.
// It calls the runnable's Run() method with a context that will be cancelled
// when the time is up.
// If the runnable is already running, it will either extend the current run span
// or do nothing (if (time.Now() + dt) is less than the current run span's deadline).
// It's thread-safe and it's safe to call this method at any moment any number of times.
func (sc *Supervisor) RunFor(ctx context.Context, dt time.Duration) error {
	select {
	case <-ctx.Done():
		return ctx.Err()

	case sc.startQ <- time.Now().Add(dt):
		return nil
	}
}

// IsAutorun tells if if was configured to start the runnable automatically.
func (sc *Supervisor) IsAutorun() bool {
	return sc.autorun
}

// Supervise runs the main supervision control loop.
// It serializes and debounces control commands (RunFor(), etc), making
// it thread-safe and race free to control a runnable.
// It blocks until the passed context is done.
func (sc *Supervisor) Supervise(ctx context.Context) error {
	firstTime := true
	for {
		var deadline time.Time
		var err error

		if sc.autorun && firstTime {
			sc.logger.Infof("autostarting runnable")
			deadline = never()
		} else {
			sc.logger.Infof("waiting for start command")
			deadline, err = sc.waitForStart(ctx)
			if err != nil {
				return errors.Wrapf(err, "failed while waiting for start")
			}
		}

		firstTime = false

		sc.runUntilDeadlineWithRetries(ctx, deadline)

		sc.logger.Infof("runnable has stopped")
	}
}

func (sc *Supervisor) waitForStart(ctx context.Context) (time.Time, error) {
	select {
	case <-ctx.Done():
		return time.Time{}, ctx.Err()

	case deadline := <-sc.startQ:
		return deadline, nil
	}
}

func (sc *Supervisor) runUntilDeadlineWithRetries(ctx context.Context, deadline time.Time) {
	backoff := firstBackoff()
	for {
		sc.logger.Infof("running until deadline")

		err := sc.runUntilDeadline(ctx, deadline)
		if err == nil {
			return
		}

		select {
		case <-ctx.Done():
			return
		default:
		}

		sc.logger.WithError(err).Errorf("runnable stopped with error")
		sc.logger.Warnf("sleeping %v before retrying", backoff)

		canceledDuringSleep := sleepWithContext(ctx, backoff)
		if canceledDuringSleep {
			sc.logger.Infof("context cancelled during sleep before retry")
			return
		}

		backoff = nextBackoff(backoff)
	}
}

func (sc *Supervisor) runUntilDeadline(ctx context.Context, deadline time.Time) error {
	cancel, doneCh, errCh := sc.runInner(ctx)
	defer func() {
		cancel()
		<-doneCh
	}()

	timer := time.NewTimer(time.Until(deadline))
	defer timer.Stop()

	resetTimer := func(newDeadline time.Time) {
		if !timer.Stop() {
			<-timer.C
		}
		timer.Reset(time.Until(newDeadline))
	}

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()

		case runErr := <-errCh:
			return errors.Wrapf(runErr, "run inner")

		case <-timer.C:
			return nil

		case newDeadline := <-sc.startQ:
			if newDeadline.After(deadline) {
				resetTimer(newDeadline)
			}
		}
	}
}

func (sc *Supervisor) runInner(ctx context.Context) (cancel func(), doneCh chan struct{}, errCh chan error) {
	errCh = make(chan error, 1)
	doneCh = make(chan struct{})

	runCtx, cancel := context.WithCancel(ctx)
	go func() {
		start := time.Now()
		err := sc.runnable.Run(runCtx)
		if err == nil {
			err = fmt.Errorf("premature exit after %v", time.Since(start))
		}
		if err != nil {
			errCh <- err
		}
		close(doneCh)
	}()

	return cancel, doneCh, errCh
}

func never() time.Time {
	return time.Date(3000, 1, 1, 1, 0, 0, 0, time.UTC)
}

func firstBackoff() time.Duration {
	return 1 * time.Second
}

func nextBackoff(curBackoff time.Duration) time.Duration {
	return time.Duration(
		math.Min(float64(curBackoff.Milliseconds())*2, 30000),
	) * time.Millisecond
}

func sleepWithContext(ctx context.Context, d time.Duration) bool {
	timer := time.NewTimer(d)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return true

	case <-timer.C:
		return false
	}
}
