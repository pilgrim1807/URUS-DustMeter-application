package parallel

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"urus.city/common/go/sync/tasks"
)

func TestRunner(t *testing.T) {
	r := require.New(t)

	rnr := NewRunner()

	tsks := []tasks.Task{}

	ress := make([]int, 5)

	for i := 0; i < 5; i++ {
		i := i
		tsks = append(tsks, tasks.TaskFunc(func(_ context.Context) error {
			time.Sleep(10 * time.Millisecond)
			ress[i] = i
			return nil
		}))
	}

	start := time.Now()
	err := rnr.Run(context.Background(), tsks)
	dt := time.Since(start)

	r.NoError(err)
	r.Equal([]int{0, 1, 2, 3, 4}, ress)

	r.GreaterOrEqual(dt, 10*time.Millisecond)
	r.Less(dt, 20*time.Millisecond)
}

func TestRunnerWithMaxParallel(t *testing.T) {
	r := require.New(t)

	rnr := NewRunner(WithMaxParallel(1))

	tsks := []tasks.Task{}

	ress := make([]int, 5)

	for i := 0; i < 5; i++ {
		i := i
		tsks = append(tsks, tasks.TaskFunc(func(_ context.Context) error {
			time.Sleep(10 * time.Millisecond)
			ress[i] = i
			return nil
		}))
	}

	start := time.Now()
	err := rnr.Run(context.Background(), tsks)
	dt := time.Since(start)

	r.NoError(err)
	r.Equal([]int{0, 1, 2, 3, 4}, ress)

	r.GreaterOrEqual(dt, 50*time.Millisecond)
	r.Less(dt, 70*time.Millisecond)
}

func TestRunnerErrorPropagation(t *testing.T) {
	r := require.New(t)

	rnr := NewRunner()

	tsks := []tasks.Task{}

	errToReturn := fmt.Errorf("crap")

	for i := 0; i < 5; i++ {
		i := i
		tsks = append(tsks, tasks.TaskFunc(func(_ context.Context) error {
			if i == 3 {
				return errToReturn
			}

			return nil
		}))
	}

	err := rnr.Run(context.Background(), tsks)

	r.Error(err)
	r.Equal(errToReturn, err)
}

func TestRunnerHooks(t *testing.T) {
	r := require.New(t)

	res := []string{}

	rnr := NewRunner(
		WithHooks(&testHooks{
			onTasksEnqueuedFn: func(tsks []tasks.Task) {
				res = append(res, fmt.Sprintf("wait%d", len(tsks)))
			},
			onTaskStartedFn: func(_ tasks.Task) {
				res = append(res, "start")
			},
			onTaskFinishedFn: func(_ tasks.Task) {
				res = append(res, "finish")
			},
		}),
		WithMaxParallel(1),
	)

	err := rnr.Run(context.Background(), []tasks.Task{
		tasks.TaskFunc(func(_ context.Context) error {
			res = append(res, "task")
			return nil
		}),
		tasks.TaskFunc(func(_ context.Context) error {
			res = append(res, "task")
			return nil
		}),
	})

	r.NoError(err)
	r.Equal(res, []string{"wait2", "start", "task", "finish", "start", "task", "finish"})
}

type testHooks struct {
	onTasksEnqueuedFn func([]tasks.Task)
	onTaskStartedFn   func(tasks.Task)
	onTaskFinishedFn  func(tasks.Task)
}

func (h *testHooks) OnTasksEnqueued(tsks []tasks.Task) {
	h.onTasksEnqueuedFn(tsks)
}

func (h *testHooks) OnTaskStarted(t tasks.Task) {
	h.onTaskStartedFn(t)
}

func (h *testHooks) OnTaskFinished(t tasks.Task) {
	h.onTaskFinishedFn(t)
}
