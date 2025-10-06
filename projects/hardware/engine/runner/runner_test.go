package runner

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	tsms "urus.city/projects/hardware/common/go/types/timestamp_ms"
	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/processor"
)

func TestRunnerNormalFlow(t *testing.T) {
	r := require.New(t)

	src := newTestSource(400*time.Millisecond, 0, 0)
	proc := newTestProc(nil)

	rnr := newWithTimeNow(src, proc, incrTime())

	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(1*time.Second, cancel)

	err := rnr.Run(ctx)
	r.ErrorIs(err, context.Canceled)

	r.Equal(
		[]data.Data{
			{
				TimestampMS: 1,
				Values: data.Values{
					"test_chan": 10,
				},
			},
			{
				TimestampMS: 2,
				Values: data.Values{
					"test_chan": 20,
				},
			},
		},
		proc.collected,
	)
}

func TestRunnerStopsOnSourceStop(t *testing.T) {
	r := require.New(t)

	src := newTestSource(400*time.Millisecond, 0, 1)
	proc := newTestProc(nil)

	rnr := newWithTimeNow(src, proc, incrTime())

	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(1*time.Second, cancel)

	err := rnr.Run(ctx)
	r.ErrorContains(err, "source exited")

	r.Equal(
		[]data.Data{
			{
				TimestampMS: 1,
				Values: data.Values{
					"test_chan": 10,
				},
			},
		},
		proc.collected,
	)
}

func TestRunnerStopsOnSourceClose(t *testing.T) {
	r := require.New(t)

	src := newTestSource(400*time.Millisecond, 1, 0)
	proc := newTestProc(nil)

	rnr := newWithTimeNow(src, proc, incrTime())

	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(1*time.Second, cancel)

	err := rnr.Run(ctx)
	r.ErrorContains(err, "source closed its out channel")

	r.Equal(
		[]data.Data{
			{
				TimestampMS: 1,
				Values: data.Values{
					"test_chan": 10,
				},
			},
		},
		proc.collected,
	)
}

func TestRunnerDoesntStopOnProcError(t *testing.T) {
	r := require.New(t)

	src := newTestSource(400*time.Millisecond, 0, 0)
	proc := newTestProc(func(d data.Data) error {
		if d.TimestampMS == 1 {
			return fmt.Errorf("test proc error")
		}
		return nil
	})

	rnr := newWithTimeNow(src, proc, incrTime())

	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(1*time.Second, cancel)

	err := rnr.Run(ctx)
	r.ErrorIs(err, context.Canceled)

	r.Equal(
		[]data.Data{
			{
				TimestampMS: 2,
				Values: data.Values{
					"test_chan": 20,
				},
			},
		},
		proc.collected,
	)
}

type testSource struct {
	interval   time.Duration
	closeAfter int
	stopAfter  int
	outCh      chan data.Values
}

var _ RunnableSource = (*testSource)(nil)

func newTestSource(interval time.Duration, closeAfter int, stopAfter int) *testSource {
	return &testSource{
		interval:   interval,
		closeAfter: closeAfter,
		stopAfter:  stopAfter,
		outCh:      make(chan data.Values),
	}
}

func (s *testSource) Run(ctx context.Context) error {
	tk := time.NewTicker(s.interval)

	counter := 1

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()

		case <-tk.C:
			select {
			case <-ctx.Done():
				return ctx.Err()

			case s.outCh <- data.Values{
				"test_chan": float64(counter * 10),
			}:
				if s.stopAfter > 0 && counter >= s.stopAfter {
					return nil
				}
				if s.closeAfter > 0 && counter >= s.closeAfter {
					close(s.outCh)
				}
				counter++
			}

		}
	}
}

func (s *testSource) Out() <-chan data.Values {
	return s.outCh
}

type testProc struct {
	errorMaker func(s data.Data) error
	collected  []data.Data
}

var _ processor.Processor = (*testProc)(nil)

func newTestProc(errorMaker func(s data.Data) error) *testProc {
	return &testProc{
		errorMaker: errorMaker,
	}
}

func (p *testProc) Process(_ context.Context, d *data.ImmutableData) ([]*data.ImmutableData, error) {
	if p.errorMaker != nil {
		if err := p.errorMaker(d.ToMutable()); err != nil {
			return nil, err
		}
	}

	p.collected = append(p.collected, d.ToMutable())
	return nil, nil
}

func incrTime() func() tsms.TimestampMS {
	counter := 0
	return func() tsms.TimestampMS {
		counter++
		return tsms.TimestampMS(counter)
	}
}
