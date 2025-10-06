package sequential

import (
	"context"

	"urus.city/common/go/sync/tasks"
)

// Runner is a trivial sequential task runner
type Runner struct {
}

var _ tasks.Runner = (*Runner)(nil)

// NewRunner ...
func NewRunner() *Runner {
	return &Runner{}
}

// Run runs a bunch of tasks one after another
func (r *Runner) Run(ctx context.Context, tasks []tasks.Task) error {
	for _, t := range tasks {
		err := t.Run(ctx)
		if err != nil {
			return err
		}
	}
	return nil
}
