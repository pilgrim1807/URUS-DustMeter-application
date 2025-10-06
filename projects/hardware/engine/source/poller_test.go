package source

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/require"
	"golang.org/x/sync/errgroup"

	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
)

func TestPollerOutputChannels(t *testing.T) {
	r := require.New(t)

	pollable1 := &testPollable{
		channels: []schema.Channel{"ch1", "ch2"},
	}
	pollable2 := &testPollable{
		channels: []schema.Channel{"ch2", "ch3"},
	}

	pa, err := NewPoller(
		map[string]PollableSource{
			"src1": pollable1,
			"src2": pollable2,
		},
		1*time.Second,
		false,
	)
	r.NoError(err)
	r.ElementsMatch(
		[]schema.Channel{"src1/ch1", "src1/ch2", "src2/ch2", "src2/ch3"},
		pa.OutputChannels(),
	)
}

func TestPollerRun(t *testing.T) {
	r := require.New(t)

	// a-ok
	pollable1 := &testPollable{
		name:     "pollable1",
		channels: []schema.Channel{"ch1", "ch2"},
		data: []data.Values{
			// first poll
			{
				"ch1": 101.0,
				"ch2": 102.0,
			},
			// second poll
			{
				"ch1": 103.0,
				"ch2": 104.0,
			},
		},
	}
	pollable2 := &testPollable{
		name:     "pollable2",
		channels: []schema.Channel{"ch2", "ch3"},
		data: []data.Values{
			// first poll
			{
				"ch2": 201.0,
				"ch3": 202.0,
			},
			// second poll
			{
				"ch2": 203.0,
				"ch3": 204.0,
			},
		},
	}

	pa, err := NewPoller(
		map[string]PollableSource{
			"src1": pollable1,
			"src2": pollable2,
		},
		2*time.Second,
		true,
	)
	r.NoError(err)

	start := time.Now()

	gotData, err := runTestPoller(pa)
	r.Error(err)
	r.ErrorIs(err, context.DeadlineExceeded)

	r.Equal(
		[]data.Values{
			// first poll
			{
				"src1/ch1": 101.0,
				"src1/ch2": 102.0,
				"src2/ch2": 201.0,
				"src2/ch3": 202.0,
			},
			// second poll
			{
				"src1/ch1": 103.0,
				"src1/ch2": 104.0,
				"src2/ch2": 203.0,
				"src2/ch3": 204.0,
			},
		},
		gotData,
	)

	requireEqualPolls(
		r,
		[]pollInfo{
			// first poll
			{time: start.Add(0 * time.Second)},
			// second poll
			{time: start.Add(2 * time.Second)},
		},
		pollable1.polls,
		100*time.Millisecond,
	)

	requireEqualPolls(
		r,
		[]pollInfo{
			// first poll
			{time: start.Add(0 * time.Second)},
			// second poll
			{time: start.Add(2 * time.Second)},
		},
		pollable2.polls,
		100*time.Millisecond,
	)

	// poller stops on poll error
	pollable1 = &testPollable{
		name:        "pollable1",
		channels:    []schema.Channel{"err_ch"},
		returnError: errors.New("failure"),
	}

	pollable2 = &testPollable{
		name:     "pollable2",
		channels: []schema.Channel{"ch2", "ch3"},
		data: []data.Values{
			{
				"ch1": 111.0,
			},
		},
	}

	pa, err = NewPoller(
		map[string]PollableSource{
			"src1": pollable1,
			"src2": pollable2,
		},
		2*time.Second,
		true,
	)
	r.NoError(err)

	_, err = runTestPoller(pa)
	r.EqualError(err, "inner source 'src1' poll failed: failure")

	// poller skip poll errors
	pollable1 = &testPollable{
		name:     "pollable1",
		channels: []schema.Channel{"ch1", "ch2"},
		data: []data.Values{
			// first poll
			{
				"ch1": 201.0,
				"ch2": 202.0,
			},
			// second poll
			{
				"ch1": 203.0,
				"ch2": 204.0,
			},
		},
	}
	pollable2 = &testPollable{
		name:        "pollable2",
		channels:    []schema.Channel{"err_ch"},
		returnError: errors.New("failure"),
	}

	pa, err = NewPoller(
		map[string]PollableSource{
			"src1": pollable1,
			"src2": pollable2,
		},
		2*time.Second,
		false,
	)
	r.NoError(err)

	start = time.Now()

	gotData, err = runTestPoller(pa)
	r.Error(err)
	r.ErrorIs(err, context.DeadlineExceeded)

	r.Equal(
		[]data.Values{
			// first poll
			{
				"src1/ch1": 201.0,
				"src1/ch2": 202.0,
			},
			// second poll
			{
				"src1/ch1": 203.0,
				"src1/ch2": 204.0,
			},
		},
		gotData,
	)

	requireEqualPolls(
		r,
		[]pollInfo{
			// first poll
			{time: start.Add(0 * time.Second)},
			// second poll
			{time: start.Add(2 * time.Second)},
		},
		pollable1.polls,
		100*time.Millisecond,
	)
}

func runTestPoller(pa *Poller) ([]data.Values, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	gotData := []data.Values{}

	eg, ctx := errgroup.WithContext(ctx)
	eg.Go(func() error {
		return pa.Run(ctx)
	})
	eg.Go(func() error {
		for {
			select {
			case <-ctx.Done():
				return ctx.Err()

			case d := <-pa.Out():
				gotData = append(gotData, d)
			}
		}
	})

	return gotData, eg.Wait()
}

func requireEqualPolls(
	r *require.Assertions,
	expPolls []pollInfo,
	actualPolls []pollInfo,
	delta time.Duration,
) {
	r.Equal(
		len(expPolls),
		len(actualPolls),
		"number of polls differ; exp = %v; act = %v",
		formatPolls(expPolls),
		formatPolls(actualPolls),
	)

	for i := range expPolls {
		expPoll := expPolls[i]
		actPoll := actualPolls[i]

		r.InDelta(
			expPoll.time.UnixMilli(),
			actPoll.time.UnixMilli(),
			float64(delta.Milliseconds()),
			"poll #%v time differs: %v vs %v",
			i,
			expPoll.time.Format(time.StampMilli),
			actPoll.time.Format(time.StampMilli),
		)
	}
}

func formatPolls(polls []pollInfo) []string {
	return lo.Map(polls, func(r pollInfo, _ int) string {
		return fmt.Sprintf("[%v]", r.time.Format(time.StampMilli))
	})
}

type testPollable struct {
	name        string
	channels    []schema.Channel
	data        []data.Values
	returnError error
	polls       []pollInfo
}

var _ PollableSource = (*testPollable)(nil)

type pollInfo struct {
	time time.Time
}

func (p *testPollable) OutputChannels() []schema.Channel {
	return p.channels
}

func (p *testPollable) Poll(_ context.Context) (data.Values, error) {
	if p.returnError != nil {
		return nil, p.returnError
	}

	pollNum := len(p.polls)

	if pollNum > len(p.data)-1 {
		panic(fmt.Sprintf("testPollable '%v': out of data (poll num=%v)", p.name, pollNum))
	}

	p.polls = append(p.polls, pollInfo{
		time: time.Now().UTC(),
	})

	return p.data[pollNum], nil
}
