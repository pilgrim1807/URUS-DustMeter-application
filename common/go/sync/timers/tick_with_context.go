package timers

import (
	"context"
	"time"
)

// TickWithContext runs the given function with the specified interval and
// stops either when the context is cancelled or the function returns an error.
// If `firstTickImmediately` is true, the first tick happens right away, at the
// start. If not, it happend after `interval`.
func TickWithContext(
	ctx context.Context,
	interval time.Duration,
	firstTickImmediately bool,
	fn func(time.Time) error,
) error {
	if firstTickImmediately {
		err := fn(time.Now())
		if err != nil {
			return err
		}
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case tm := <-ticker.C:
			err := fn(tm)
			if err != nil {
				return err
			}

		case <-ctx.Done():
			return ctx.Err()
		}
	}
}
