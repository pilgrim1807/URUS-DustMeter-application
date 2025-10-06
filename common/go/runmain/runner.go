package runmain

import (
	"context"
	"fmt"
	"time"

	"github.com/pkg/errors"
	log "github.com/sirupsen/logrus"
	"golang.org/x/sync/errgroup"
)

// TaskRunner ...
type TaskRunner interface {
	Go(string, func() error)
	Context() context.Context
	OnContextDone(func(context.Context))
	Stop()
	Wait() error
}

// NewTaskRunner ....
func NewTaskRunner(ctx context.Context, exitTimeout time.Duration) TaskRunner {
	rootCtx, cancel := context.WithCancel(ctx)
	group, groupCtx := errgroup.WithContext(rootCtx)

	return &taskRunner{
		rootCtx:  rootCtx,
		groupCtx: groupCtx,
		cancel:   cancel,
		group:    group,
		timeout:  exitTimeout,
	}
}

type taskRunner struct {
	rootCtx  context.Context
	groupCtx context.Context
	cancel   func()
	group    *errgroup.Group
	timeout  time.Duration
}

// Go runs goroutine in error group
func (r *taskRunner) Go(name string, fn func() error) {
	log.Infof("starting goroutine %s", name)
	r.group.Go(func() error {
		defer log.Infof("goroutine %s finished", name)

		return errors.Wrapf(fn(), "error executing goroutine `%s`", name)
	})
}

// OnContextDone ...
func (r *taskRunner) OnContextDone(fn func(context.Context)) {
	go func() {
		<-r.groupCtx.Done()

		ctx, cancel := context.WithTimeout(context.Background(), r.timeout)
		defer cancel()
		fn(ctx)
	}()
}

// Context returns context for error group
func (r *taskRunner) Context() context.Context {
	return r.groupCtx
}

// Cancel root context effectively canceling error group context
func (r *taskRunner) Stop() {
	r.cancel()
}

// Wait for error goup context to be closed.
// Then wait completition of goroutines started by error group for specified timeout.
func (r *taskRunner) Wait() error {
	c := make(chan error)
	go func() {
		defer close(c)
		c <- r.group.Wait()
	}()

	<-r.groupCtx.Done()

	select {
	case err := <-c:
		return err
	case <-time.After(r.timeout):
		return fmt.Errorf("wait timeout")
	}
}
