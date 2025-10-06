package aggregate

import (
	maggr "urus.city/projects/hardware/engine/ext/math/aggregate"
	"urus.city/projects/hardware/engine/processor"
)

type aggrCreatorImpl struct{}

var _ aggrCreator = (*aggrCreatorImpl)(nil)

func (*aggrCreatorImpl) NewMean(params maggr.MeanParams) (processor.AggregateProvider, error) {
	return maggr.NewMeanAggregateProvider(params)
}

func (*aggrCreatorImpl) NewMinMax(params maggr.MinMaxParams) (processor.AggregateProvider, error) {
	return maggr.NewMinMaxAggregateProvider(params)
}
