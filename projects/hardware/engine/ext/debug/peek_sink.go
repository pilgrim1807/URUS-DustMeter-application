package debug

import (
	"context"

	log "github.com/sirupsen/logrus"

	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/processor"
	"urus.city/projects/hardware/engine/schema"
)

type peekSink struct{}

var _ processor.Sink = (*peekSink)(nil)

// NewPeekSink creates a sink which pretty-prints all the data channels
// (and values) it sees.
func NewPeekSink() processor.Sink {
	return &peekSink{}
}

func (*peekSink) Process(_ context.Context, d *data.ImmutableData) error {
	log.Warnf(renderPeekingSinkDataTable(d.ToMutable()))

	return nil
}

func (*peekSink) CheckSchema([]schema.ChannelWithSyncGroups) error {
	return nil
}
