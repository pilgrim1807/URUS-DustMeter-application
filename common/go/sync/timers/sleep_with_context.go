package timers

import (
	"context"
	"time"
)

// SleepWithContext returns either when the `d` duration has passed or
// the context is cancelled. Returns true, if the context was cancelled before
// `d` has passed.
func SleepWithContext(ctx context.Context, d time.Duration) bool {
	timer := time.NewTimer(d)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return true

	case <-timer.C:
		return false
	}
}
