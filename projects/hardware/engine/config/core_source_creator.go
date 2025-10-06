package config

import (
	"time"

	"urus.city/projects/hardware/engine/source"
)

type sourceCreatorImpl struct{}

var _ coreSourceCreator = (*sourceCreatorImpl)(nil)

func (*sourceCreatorImpl) NewPoller(
	sources map[string]source.PollableSource,
	interval time.Duration,
	stopOnError bool,
) (source.RunnableSource, error) {
	return source.NewPoller(sources, interval, stopOnError)
}
