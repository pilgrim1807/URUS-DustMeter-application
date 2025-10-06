package blinker

import (
	"context"
	"time"

	"github.com/pkg/errors"
	"golang.org/x/sync/errgroup"

	"urus.city/projects/hardware/common/go/sync/timers"
	a "urus.city/projects/hardware/blinker/actions"
)

// DriveWithPoller creates a Blinker, periodically polls the current status
// and calls HandleNewStatus() on the blinker with it.
func DriveWithPoller[T Status[T]](
	ctx context.Context,
	cases map[T]a.Action,
	statusPoller StatusPoller[T],
	pollInterval time.Duration,
	actRecv a.ActionReceiver,
) error {
	eg, ctx := errgroup.WithContext(ctx)

	bl := New(actRecv, cases)

	eg.Go(func() error {
		err := runPoller(ctx, statusPoller, pollInterval, bl)
		return errors.Wrapf(err, "status poller")
	})

	eg.Go(func() error {
		err := bl.Run(ctx)

		return errors.Wrapf(err, "run blinker")
	})

	return eg.Wait()
}

func runPoller[T Status[T]](
	ctx context.Context,
	statusPoller StatusPoller[T],
	evalCondPeriod time.Duration,
	w *Blinker[T],
) error {
	return timers.TickWithContext(ctx, evalCondPeriod, true, func(time.Time) error {
		newStatus, err := statusPoller.PollStatus(ctx)
		if err != nil {
			return errors.Wrapf(err, "poll status")
		}

		err = w.HandleNewStatus(ctx, newStatus)
		if err != nil {
			return errors.Wrapf(err, "worker handle new status")
		}

		return nil
	})
}
