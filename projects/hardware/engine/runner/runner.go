package runner

import (
	"context"
	"fmt"
	"time"

	"github.com/samber/lo"
	log "github.com/sirupsen/logrus"
	"golang.org/x/sync/errgroup"

	"urus.city/projects/hardware/common/go/errctx"
	"urus.city/projects/hardware/common/go/sync/supervisor"
	tsms "urus.city/projects/hardware/common/go/types/timestamp_ms"
	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/processor"
)

// Runner is basically acts like a data pump: it receives data from a source out
// channel and asks a processor to process it.
type Runner struct {
	rootSource RunnableSource
	rootProc   processor.Processor
	timeNow    func() tsms.TimestampMS

	logger log.FieldLogger
}

// RunnableSource represents the minimal source interface which is needed by Runner.
type RunnableSource interface {
	supervisor.Runnable
	Out() <-chan data.Values
}

// New ...
func New(
	rootSource RunnableSource,
	rootProc processor.Processor,
) *Runner {
	return NewWithTimeNow(rootSource, rootProc, time.Now)
}

// NewWithTimeNow ...
func NewWithTimeNow(
	rootSource RunnableSource,
	rootProc processor.Processor,
	timeNow func() time.Time,
) *Runner {
	return &Runner{
		rootSource: rootSource,
		rootProc:   rootProc,
		timeNow: func() tsms.TimestampMS {
			return tsms.FromTime(timeNow())
		},
		logger: log.WithField("sys", "runner"),
	}
}

func newWithTimeNow(
	rootSource RunnableSource,
	rootProc processor.Processor,
	timeNow func() tsms.TimestampMS,
) *Runner {
	return &Runner{
		rootSource: rootSource,
		rootProc:   rootProc,
		timeNow:    timeNow,
		logger:     log.WithField("sys", "runner"),
	}
}

// Run starts the source (calling its Run() method) in one goroutine
// and the data pump, which receives data from the source's out channel and
// pushing it to the processors's Process(), in another goroutine.
// Exits if
func (rnr *Runner) Run(ctx context.Context) error {
	eg, ctx := errgroup.WithContext(ctx)

	rnr.logger.Infof("starting root source")
	eg.Go(func() error {
		err := rnr.rootSource.Run(ctx)
		// NB: wrapping here manually, because premature exit with err==nil
		// is also a reason to stop the whole group and return.
		return fmt.Errorf("source exited: %w", err)
	})

	rnr.logger.Infof("starting data pump")
	eg.Go(func() error {
		err := rnr.pumpData(ctx)
		// NB: wrapping here manually, because premature exit with err==nil
		// is also a reason to stop the whole group and return.
		return fmt.Errorf("pump exited: %w", err)
	})

	return eg.Wait()
}

func (rnr *Runner) pumpData(ctx context.Context) error {
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()

		case vals, ok := <-rnr.rootSource.Out():
			if !ok {
				return fmt.Errorf("source closed its out channel")
			}
			rnr.processSourceData(ctx, vals)
		}
	}
}

func (rnr *Runner) processSourceData(ctx context.Context, vals data.Values) {
	now := rnr.timeNow()

	rnr.logger.Infof("got data from source (%v)", lo.Keys(vals))

	sourceData := data.NewImmutableData(
		now,
		vals.ToImmutable(),
	)

	_, err := rnr.rootProc.Process(ctx, sourceData)
	if err != nil {
		rnr.logger.
			WithField("path", procPathFromError(err)).
			WithError(err).
			Errorf("error processing data from source (%v)", lo.Keys(vals))
	}
}

func procPathFromError(err error) string {
	procPath := "n/a"
	spans := errctx.SpansByContext[*processor.ErrorContext](err)
	ec := spans[len(spans)-1].Context
	if ec != nil {
		procPath = ec.ProcPath
	}

	return procPath
}
