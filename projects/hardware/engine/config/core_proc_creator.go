package config

import (
	th "urus.city/projects/hardware/common/go/types/time_helpers"
	"urus.city/projects/hardware/engine/processor"
)

type procCreatorImpl struct{}

var _ coreProcCreator = (*procCreatorImpl)(nil)

func (*procCreatorImpl) NewFanout(provs ...processor.Provider) processor.Provider {
	return processor.NewFanoutProvider(provs...)
}

func (*procCreatorImpl) NewPipeline(provs ...processor.Provider) processor.Provider {
	return processor.NewPipelineProvider(provs...)
}

func (*procCreatorImpl) NewWindow(wnd th.Window, ap processor.AggregateProvider) processor.Provider {
	return processor.NewWindowProvider(wnd, ap)
}

func (*procCreatorImpl) NewShuffle(rules ...processor.ShuffleRule) processor.Provider {
	return processor.NewShuffleProvider(rules...)
}

func (*procCreatorImpl) NewMap(exprBindings []processor.ExprBinding) (processor.Provider, error) {
	return processor.NewMapProvider(exprBindings)
}

func (*procCreatorImpl) NewFilter(predExpr string) (processor.Provider, error) {
	return processor.NewFilterProvider(predExpr)
}
