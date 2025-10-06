package supervisor

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/require"
)

func TestSupervisorSimpleRuns(t *testing.T) {
	r := require.New(t)

	rnbl := &testRunnable{}
	ctrl := New(rnbl, false)

	start := time.Now().UTC()

	ctx, cancel := context.WithCancel(context.Background())

	time.AfterFunc(7*time.Second, cancel)

	// run it at t+1 for 2 seconds; [t+1; t+3]
	time.AfterFunc(1*time.Second, func() {
		ctrl.RunFor(ctx, 2*time.Second)
	})

	// run it at t+5 for 1 second;  [t+5; t+6]
	time.AfterFunc(5*time.Second, func() {
		ctrl.RunFor(ctx, 1*time.Second)
	})

	err := ctrl.Supervise(ctx)
	r.Error(err)
	r.ErrorIs(err, context.Canceled)

	requireEqualRuns(
		r,
		[]runInfo{
			{
				start: start.Add(1 * time.Second),
				end:   start.Add(3 * time.Second),
			},
			{
				start: start.Add(5 * time.Second),
				end:   start.Add(6 * time.Second),
			},
		},
		rnbl.runs,
		100*time.Millisecond,
	)
}

func TestSupervisorRunExtension(t *testing.T) {
	r := require.New(t)

	rnbl := &testRunnable{}
	ctrl := New(rnbl, false)

	start := time.Now().UTC()

	ctx, cancel := context.WithCancel(context.Background())

	time.AfterFunc(6*time.Second, cancel)

	// run it at t+1 for 2 seconds; [t+1; t+3] (should be merged with the next run)
	time.AfterFunc(1*time.Second, func() {
		ctrl.RunFor(ctx, 2*time.Second)
	})

	// run it at t+2 for 3 seconds; [t+1; t+3] U [t+2; t+5] = [t+1; t+5]
	time.AfterFunc(2*time.Second, func() {
		ctrl.RunFor(ctx, 3*time.Second)
	})

	err := ctrl.Supervise(ctx)
	r.Error(err)
	r.ErrorIs(err, context.Canceled)

	requireEqualRuns(
		r,
		[]runInfo{
			{
				start: start.Add(1 * time.Second),
				end:   start.Add(5 * time.Second),
			},
		},
		rnbl.runs,
		100*time.Millisecond,
	)
}

func TestSupervisorAutorun(t *testing.T) {
	r := require.New(t)

	rnbl := &testRunnable{}
	ctrl := New(rnbl, true)

	start := time.Now().UTC()

	ctx, cancel := context.WithCancel(context.Background())

	time.AfterFunc(3*time.Second, cancel)

	// this should be ignored, bc it's already running "forever"
	time.AfterFunc(1*time.Second, func() {
		ctrl.RunFor(ctx, 30*time.Second)
	})

	err := ctrl.Supervise(ctx)
	r.Error(err)
	r.ErrorIs(err, context.Canceled)

	requireEqualRuns(
		r,
		[]runInfo{
			// there's the only run which has the same boundaries as the ctx's lifetime
			// (started at t=0, cancelled at t+3)
			{
				start: start.Add(0 * time.Second),
				end:   start.Add(3 * time.Second),
			},
		},
		rnbl.runs,
		100*time.Millisecond,
	)
}

func TestSupervisorRunnableRetryOnError(t *testing.T) {
	r := require.New(t)

	rnbl := &testRunnable{
		returnError: errTestError,
	}
	ctrl := New(rnbl, true)

	start := time.Now().UTC()

	ctx, cancel := context.WithCancel(context.Background())

	time.AfterFunc(8*time.Second, cancel)

	err := ctrl.Supervise(ctx)
	r.Error(err)
	r.ErrorIs(err, context.Canceled)

	requireEqualRuns(
		r,
		[]runInfo{
			// first attempt
			{
				start: start.Add(0 * time.Second),
				end:   start.Add(0 * time.Second),
			},
			// backoff = 1 sec
			{
				start: start.Add(1 * time.Second),
				end:   start.Add(1 * time.Second),
			},
			// backoff = 2 sec
			{
				start: start.Add(3 * time.Second),
				end:   start.Add(3 * time.Second),
			},
			// backoff = 4 sec
			{
				start: start.Add(7 * time.Second),
				end:   start.Add(7 * time.Second),
			},
		},
		rnbl.runs,
		100*time.Millisecond,
	)
}

func TestSupervisorRunnableRetryOnPrematureStop(t *testing.T) {
	r := require.New(t)

	rnbl := &testRunnable{
		stopImmediately: true,
	}
	ctrl := New(rnbl, true)

	start := time.Now().UTC()

	ctx, cancel := context.WithCancel(context.Background())

	time.AfterFunc(2*time.Second, cancel)

	err := ctrl.Supervise(ctx)
	r.Error(err)
	r.ErrorIs(err, context.Canceled)

	requireEqualRuns(
		r,
		[]runInfo{
			// first attempt
			{
				start: start.Add(0 * time.Second),
				end:   start.Add(0 * time.Second),
			},
			// backoff = 1 sec
			{
				start: start.Add(1 * time.Second),
				end:   start.Add(1 * time.Second),
			},
		},
		rnbl.runs,
		100*time.Millisecond,
	)
}

func TestSupervisorRunnableRetryOnReturnedContextError(t *testing.T) {
	r := require.New(t)

	rnbl := &testRunnable{
		returnError: context.Canceled,
	}
	ctrl := New(rnbl, true)

	start := time.Now().UTC()

	ctx, cancel := context.WithCancel(context.Background())

	time.AfterFunc(2*time.Second, cancel)

	err := ctrl.Supervise(ctx)
	r.Error(err)
	r.ErrorIs(err, context.Canceled)

	requireEqualRuns(
		r,
		[]runInfo{
			// first attempt
			{
				start: start.Add(0 * time.Second),
				end:   start.Add(0 * time.Second),
			},
			// backoff = 1 sec
			{
				start: start.Add(1 * time.Second),
				end:   start.Add(1 * time.Second),
			},
		},
		rnbl.runs,
		100*time.Millisecond,
	)
}

func requireEqualRuns(
	r *require.Assertions,
	expRuns []runInfo,
	actualRuns []runInfo,
	delta time.Duration,
) {
	r.Equal(
		len(expRuns),
		len(actualRuns),
		"number of runs differ; exp = %v; act = %v",
		formatRuns(expRuns),
		formatRuns(actualRuns),
	)

	for i := range expRuns {
		expRun := expRuns[i]
		actRun := actualRuns[i]

		r.InDelta(
			expRun.start.UnixMilli(),
			actRun.start.UnixMilli(),
			float64(delta.Milliseconds()),
			"run #%v start time differs: %v vs %v",
			i,
			expRun.start.Format(time.StampMilli),
			actRun.start.Format(time.StampMilli),
		)

		r.InDelta(
			expRun.end.UnixMilli(),
			actRun.end.UnixMilli(),
			float64(delta.Milliseconds()),
			"run #%v end time differs: %v vs %v",
			i,
			expRun.end.Format(time.StampMilli),
			actRun.end.Format(time.StampMilli),
		)
	}
}

func formatRuns(runs []runInfo) []string {
	return lo.Map(runs, func(r runInfo, _ int) string {
		return fmt.Sprintf("[%v - %v]", r.start.Format(time.StampMilli), r.end.Format(time.StampMilli))
	})
}

type runInfo struct {
	start, end time.Time
}

type testRunnable struct {
	runs            []runInfo
	returnError     error
	stopImmediately bool
}

var errTestError = fmt.Errorf("test error")

func (r *testRunnable) Run(ctx context.Context) error {
	if r.stopImmediately {
		now := time.Now().UTC()

		r.runs = append(r.runs, runInfo{
			start: now,
			end:   now,
		})

		return nil
	}

	if r.returnError != nil {
		now := time.Now().UTC()

		r.runs = append(r.runs, runInfo{
			start: now,
			end:   now,
		})

		return r.returnError
	}

	start := time.Now().UTC()

	<-ctx.Done()

	r.runs = append(r.runs, runInfo{
		start: start,
		end:   time.Now().UTC(),
	})

	return nil
}
