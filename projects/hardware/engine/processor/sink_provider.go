package processor

import (
	"strings"

	"urus.city/projects/hardware/common/go/types/hashable"
	"urus.city/projects/hardware/engine/schema"
)

type sinkProvider struct {
	inner Sink
}

var _ Provider = (*sinkProvider)(nil)

// NewSinkProvider makes a Sink processor provider.
//
// The provided processor simply passes the data to the inner Sink.
// it doesn't return any data. It's a termianl node.
func NewSinkProvider(inner Sink) Provider {
	return &sinkProvider{
		inner: inner,
	}
}

// NewProcessor implements Provider
func (pprov *sinkProvider) NewProcessor(ktx Context) (Processor, []schema.ChannelWithSyncGroups, error) {
	ktx.Logger().Infof("new proc %v%v", strings.Repeat("-", ktx.Depth()), pprov.Name())

	outSchema, err := pprov.checkSchema(ktx.CurrentSchema())
	if err != nil {
		return nil, nil, ktx.ContextualizeError(err)
	}

	return newSinkProcessor(pprov.inner), outSchema, nil
}

func (pprov *sinkProvider) HashableParams() hashable.Hashable {
	return hashable.Unit()
}

func (*sinkProvider) Name() string {
	return "sink"
}

func (pprov *sinkProvider) checkSchema(inputSchema []schema.ChannelWithSyncGroups) ([]schema.ChannelWithSyncGroups, error) {
	err := pprov.inner.CheckSchema(inputSchema)
	if err != nil {
		return nil, err
	}

	return nil, nil
}
