package processor

import (
	"context"

	log "github.com/sirupsen/logrus"

	"urus.city/projects/hardware/engine/data"
)

type sinkProcessor struct {
	inner Sink
}

var _ Processor = (*sinkProcessor)(nil)

func newSinkProcessor(inner Sink) Processor {
	return &sinkProcessor{
		inner: inner,
	}
}

func (pp *sinkProcessor) Process(ctx context.Context, d *data.ImmutableData) ([]*data.ImmutableData, error) {
	err := pp.inner.Process(ctx, d)
	if err != nil {
		log.WithField("data", d).Errorf("failed to send data through sink: %s", err)
	}

	return nil, nil
}
