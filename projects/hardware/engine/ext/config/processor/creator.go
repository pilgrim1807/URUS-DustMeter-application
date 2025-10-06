package processor

import (
	"urus.city/projects/hardware/engine/ext/debug"
	eproc "urus.city/projects/hardware/engine/ext/ecology/processor"
	mproc "urus.city/projects/hardware/engine/ext/math/processor"
	"urus.city/projects/hardware/engine/processor"
)

type procCreatorImpl struct{}

var _ procCreator = (*procCreatorImpl)(nil)

func (*procCreatorImpl) NewCartesianToPolar(params mproc.CartesianToPolarParams) (processor.Provider, error) {
	return mproc.NewCartesianToPolarProvider(params)
}

func (*procCreatorImpl) NewPolarToCartesian(params mproc.PolarToCartesianParams) (processor.Provider, error) {
	return mproc.NewPolarToCartesianProvider(params)
}

func (*procCreatorImpl) NewWindAvg(params eproc.WindAvgParams) (processor.Provider, error) {
	return eproc.NewWindAvgProvider(params)
}

func (*procCreatorImpl) NewPPMToMgM3(params eproc.PPMToMgM3Params) (processor.Provider, error) {
	return eproc.NewPPMToMgM3Provider(params)
}

func (*procCreatorImpl) NewDebugPeek() processor.Provider {
	return debug.NewPeekProcessorProvider()
}
