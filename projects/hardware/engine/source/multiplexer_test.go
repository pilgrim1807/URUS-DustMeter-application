package source

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"golang.org/x/sync/errgroup"

	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
)

func TestMultiplexerOutputChannels(t *testing.T) {
	r := require.New(t)

	src1 := newTestSource(
		[]schema.Channel{"ch1", "ch2"},
		nil,
	)
	src2 := newTestSource(
		[]schema.Channel{"ch2", "ch3"},
		nil,
	)

	ms := NewMultiplexer(map[string]RunnableSource{
		"src1": src1,
		"src2": src2,
	})

	r.ElementsMatch(
		[]schema.ChannelWithSyncGroups{
			{Channel: "src1/ch1", Groups: []schema.SyncGroup{"src1"}},
			{Channel: "src1/ch2", Groups: []schema.SyncGroup{"src1"}},
			{Channel: "src2/ch2", Groups: []schema.SyncGroup{"src2"}},
			{Channel: "src2/ch3", Groups: []schema.SyncGroup{"src2"}},
		},
		ms.OutputChannels(),
	)
}

func TestMultiplexerRun(t *testing.T) {
	r := require.New(t)

	src1 := newTestSource(
		[]schema.Channel{"ch1", "ch2"},
		[]data.Values{
			{
				"ch1": 101,
				"ch2": 102,
			},
			{
				"ch1": 103,
				"ch2": 104,
			},
		},
	)
	src2 := newTestSource(
		[]schema.Channel{"ch2", "ch3"},
		[]data.Values{
			{
				"ch2": 201,
				"ch3": 202,
			},
			{
				"ch2": 203,
				"ch3": 204,
			},
		},
	)

	ms := NewMultiplexer(map[string]RunnableSource{
		"src1": src1,
		"src2": src2,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	gotData := []data.Values{}

	eg, ctx := errgroup.WithContext(ctx)

	eg.Go(func() error {
		return ms.Run(ctx)
	})

	eg.Go(func() error {
		for {
			select {
			case <-ctx.Done():
				return ctx.Err()

			case d := <-ms.Out():
				gotData = append(gotData, d)
			}
		}
	})

	err := eg.Wait()
	r.Error(err)
	r.ErrorIs(err, context.DeadlineExceeded)

	r.ElementsMatch(
		[]data.Values{
			{
				"src1/ch1": 101.0,
				"src1/ch2": 102.0,
			},
			{
				"src2/ch2": 201.0,
				"src2/ch3": 202.0,
			},
			{
				"src1/ch1": 103.0,
				"src1/ch2": 104.0,
			},
			{
				"src2/ch2": 203.0,
				"src2/ch3": 204.0,
			},
		},
		gotData,
	)
}

type testSource struct {
	channels []schema.Channel
	data     []data.Values
	out      chan data.Values
	polls    []pollInfo
}

var _ RunnableSource = (*testSource)(nil)

func newTestSource(channels []schema.Channel, d []data.Values) *testSource {
	return &testSource{
		channels: channels,
		out:      make(chan data.Values),
		data:     d,
	}
}

func (s *testSource) OutputChannels() []schema.Channel {
	return s.channels
}

func (s *testSource) Run(ctx context.Context) error {
	for _, d := range s.data {
		select {
		case <-ctx.Done():
			return ctx.Err()

		case s.out <- d:
		}
	}

	<-ctx.Done()

	return ctx.Err()
}

// Out ...
func (s *testSource) Out() <-chan data.Values {
	return s.out
}
