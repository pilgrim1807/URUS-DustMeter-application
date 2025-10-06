package debug

import (
	"urus.city/projects/hardware/common/go/types/hashable"
	"urus.city/projects/hardware/engine/processor"
	"urus.city/projects/hardware/engine/schema"
)

type peekProcessorProvider struct {
	procProvs []processor.Provider
}

var _ processor.Provider = (*peekProcessorProvider)(nil)

// NewPeekProcessorProvider creates a provider whose processor pretty-prints all the
// data channels (and values) it sees. It passes the data along without changing it.
func NewPeekProcessorProvider() processor.Provider {
	return &peekProcessorProvider{}
}

func (*peekProcessorProvider) NewProcessor(ktx processor.Context) (processor.Processor, []schema.ChannelWithSyncGroups, error) {
	return newPeekProcessor(ktx), ktx.CurrentSchema(), nil
}

func (*peekProcessorProvider) HashableParams() hashable.Hashable {
	return hashable.Unit()
}

func (*peekProcessorProvider) Name() string {
	return "peek"
}
