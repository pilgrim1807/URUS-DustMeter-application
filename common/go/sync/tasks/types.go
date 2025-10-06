package tasks

import (
	"context"
)

// Runner is a generic task runner interface
type Runner interface {
	Run(context.Context, []Task) error
}

// Task is a generic task interface, used by Runner
type Task interface {
	Run(context.Context) error
}

// TaskFunc permits using a standalone function as a Task
type TaskFunc func(context.Context) error

// Run ...
func (fn TaskFunc) Run(ctx context.Context) error { return fn(ctx) }
