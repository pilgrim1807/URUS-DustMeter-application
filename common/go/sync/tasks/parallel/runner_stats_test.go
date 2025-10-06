package parallel

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"urus.city/common/go/sync/tasks"
)

func TestRunnerStats(t *testing.T) {
	r := require.New(t)

	statHooks := NewStatsHooks("test")

	rnr := NewRunner(WithHooks(statHooks), WithMaxParallel(2))

	err := rnr.Run(
		context.Background(),
		tasks.MakeN(5, func(i int) tasks.Task {
			return tasks.TaskFunc(func(_ context.Context) error {
				time.Sleep(20 * time.Millisecond)
				return nil
			})
		}),
	)
	r.NoError(err)

	stats := statHooks.GetStats()
	r.Equal(stats.CurOutstanding, 0)
	r.Equal(stats.MaxOutstanding, 5)
	r.Equal(stats.CurParallel, 0)
	r.Equal(stats.MaxParallel, 2)
}
