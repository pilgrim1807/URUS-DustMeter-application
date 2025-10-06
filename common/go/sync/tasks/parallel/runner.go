package parallel

import (
	"context"

	"github.com/pkg/errors"
	"golang.org/x/sync/errgroup"
	"golang.org/x/sync/semaphore"

	"urus.city/common/go/sync/tasks"
)

// Runner is a parallel task runner with an ability to limit the maximum number of tasks running at the same time
type Runner struct {
	sem     *semaphore.Weighted
	options *Options
}

// RunnerHooks is used to subscribe to some lifecycle events
type RunnerHooks interface {
	OnTasksEnqueued([]tasks.Task)
	OnTaskStarted(tasks.Task)
	OnTaskFinished(tasks.Task)
}

var _ tasks.Runner = (*Runner)(nil)

// NewRunner ...
func NewRunner(opts ...Option) *Runner {
	options := NewOptions(opts...)

	var sem *semaphore.Weighted
	if options.maxParallel > 0 {
		sem = semaphore.NewWeighted(options.maxParallel)
	}

	return &Runner{
		sem:     sem,
		options: options,
	}
}

// Run runs a bunch of tasks in parallel
func (r *Runner) Run(ctx context.Context, tasks []tasks.Task) error {
	grp, egCtx := errgroup.WithContext(ctx)

	if r.options.hooks != nil {
		r.options.hooks.OnTasksEnqueued(tasks)
	}

	for _, t := range tasks {
		t := t // NB: loop var capture fix

		if r.sem != nil {
			if err := r.sem.Acquire(ctx, 1); err != nil {
				return errors.Wrap(err, "failed to acquire semaphore")
			}
		}

		grp.Go(func() error {
			if r.sem != nil {
				defer r.sem.Release(1)
			}

			if r.options.hooks != nil {
				r.options.hooks.OnTaskStarted(t)
				defer r.options.hooks.OnTaskFinished(t)
			}

			return t.Run(egCtx)
		})
	}

	return grp.Wait()
}
