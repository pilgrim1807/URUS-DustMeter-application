package sink

import (
	"urus.city/projects/hardware/engine/ext/debug"
	"urus.city/projects/hardware/engine/ext/sink"
	"urus.city/projects/hardware/engine/processor"
)

type sinkCreatorImpl struct{}

var _ sinkCreator = (*sinkCreatorImpl)(nil)

func (sc *sinkCreatorImpl) NewThingenixSink(params sink.ThingenixSinkParams) (processor.Sink, error) {
	return sink.NewThingenixSink(params)
}

func (sc *sinkCreatorImpl) NewDebugPeek() processor.Sink {
	return debug.NewPeekSink()
}
