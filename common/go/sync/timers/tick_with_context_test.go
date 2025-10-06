package timers

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestTickWithContext(t *testing.T) {
	t.Run("first tick immediate", func(t *testing.T) {
		r := require.New(t)

		ctx, cancel := context.WithTimeout(context.Background(), 1000*time.Millisecond)
		defer cancel()

		ticks := []time.Time{}
		lock := &sync.Mutex{}

		err := TickWithContext(ctx, 400*time.Millisecond, true, func(tm time.Time) error {
			lock.Lock()
			defer lock.Unlock()

			ticks = append(ticks, tm)

			return nil
		})
		r.Error(err)
		r.ErrorIs(err, context.DeadlineExceeded)
		r.Len(ticks, 3)
	})

	t.Run("first tick not immediate", func(t *testing.T) {
		r := require.New(t)

		ctx, cancel := context.WithTimeout(context.Background(), 1000*time.Millisecond)
		defer cancel()

		ticks := []time.Time{}
		lock := &sync.Mutex{}

		err := TickWithContext(ctx, 400*time.Millisecond, false, func(tm time.Time) error {
			lock.Lock()
			defer lock.Unlock()

			ticks = append(ticks, tm)

			return nil
		})
		r.Error(err)
		r.ErrorIs(err, context.DeadlineExceeded)
		r.Len(ticks, 2)
	})
}
