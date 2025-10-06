package source

import (
	"context"
	"time"

	log "github.com/sirupsen/logrus"

	"urus.city/projects/hardware/common/go/sync/supervisor"
	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
)

// SupervisedSource wraps an active source and conducts supervision
// with supervisor.Supervisor.
type SupervisedSource struct {
	inner Source
	ctrl  *supervisor.Supervisor
}

var _ RunnableSource = (*SupervisedSource)(nil)

// NewSupervisedSource creates a new SupervisedSource.
// sourceName is provided for logging purposes.
func NewSupervisedSource(inner RunnableSource, autorun bool, sourceName string) *SupervisedSource {
	return &SupervisedSource{
		inner: inner,
		ctrl: supervisor.NewWithLogger(inner, autorun, log.WithFields(log.Fields{
			"sys":    "source",
			"subsys": "controller",
			"source": sourceName,
		})),
	}
}

// Run ...
func (cs *SupervisedSource) Run(ctx context.Context) error {
	return cs.ctrl.Supervise(ctx)
}

// RunFor ...
func (cs *SupervisedSource) RunFor(ctx context.Context, dt time.Duration) error {
	return cs.ctrl.RunFor(ctx, dt)
}

// IsAutorun ...
func (cs *SupervisedSource) IsAutorun() bool {
	return cs.ctrl.IsAutorun()
}

// Out ...
func (cs *SupervisedSource) Out() <-chan data.Values {
	return cs.inner.Out()
}

// OutputChannels ...
func (cs *SupervisedSource) OutputChannels() []schema.Channel {
	return cs.inner.OutputChannels()
}
