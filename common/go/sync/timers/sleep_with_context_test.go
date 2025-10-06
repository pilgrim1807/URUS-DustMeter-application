package timers

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestSleepWithContext(t *testing.T) {
	t.Run("not cancelled", func(t *testing.T) {
		r := require.New(t)

		ctx, cancel := context.WithTimeout(context.Background(), 1000*time.Millisecond)
		defer cancel()

		start := time.Now()
		cancelledDuringSleep := SleepWithContext(ctx, 500*time.Millisecond)
		dt := time.Since(start)
		expDT := 500 * time.Millisecond
		r.False(cancelledDuringSleep)
		r.InDelta(expDT, dt, float64(50*time.Millisecond), "exp: %v; got: %v", expDT, dt)
	})

	t.Run("cancelled", func(t *testing.T) {
		r := require.New(t)

		ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
		defer cancel()

		start := time.Now()
		cancelledDuringSleep := SleepWithContext(ctx, 1000*time.Millisecond)
		dt := time.Since(start)
		expDT := 500 * time.Millisecond
		r.True(cancelledDuringSleep)
		r.InDelta(expDT, dt, float64(50*time.Millisecond), "exp: %v; got: %v", expDT, dt)
	})
}
