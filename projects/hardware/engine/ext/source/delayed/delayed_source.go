package delayed

import (
	"context"
	"time"

	"urus.city/projects/hardware/common/go/sync/timers"
	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
	"urus.city/projects/hardware/engine/source"
)

type delayedSource struct {
	inner source.PollableSource
	delay time.Duration
}

var _ source.PollableSource = (*delayedSource)(nil)

// New creates new delayed source.
func New(inner source.PollableSource, delay time.Duration) (source.PollableSource, error) {
	return &delayedSource{
		inner: inner,
		delay: delay,
	}, nil
}

func (s *delayedSource) OutputChannels() []schema.Channel {
	return s.inner.OutputChannels()
}

func (s *delayedSource) Poll(ctx context.Context) (data.Values, error) {
	if timers.SleepWithContext(ctx, s.delay) {
		return nil, ctx.Err()
	}

	return s.inner.Poll(ctx)
}
