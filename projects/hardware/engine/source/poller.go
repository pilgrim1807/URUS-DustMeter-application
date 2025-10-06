package source

import (
	"context"
	"fmt"
	"time"

	"github.com/pkg/errors"
	"github.com/samber/lo"
	log "github.com/sirupsen/logrus"

	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
)

// Poller polls multiple passive (pollable) sources and sends the resulting
// values to its output channel.
// The channel names in the output are prefixed with the origin source's name.
// It's like Multiplexer but for passive sources.
type Poller struct {
	sources     map[string]PollableSource
	interval    time.Duration
	stopOnError bool
	out         chan data.Values

	logger log.FieldLogger
}

var _ RunnableSource = (*Poller)(nil)

// NewPoller creates a new Poller from a map of pollable sources (name=>PollableSource)
// and a poll interval (which must be greater than zero).
func NewPoller(sources map[string]PollableSource, interval time.Duration, stopOnError bool) (*Poller, error) {
	if interval <= 0 {
		return nil, fmt.Errorf("invalid poll interval: %v", interval)
	}

	return &Poller{
		sources:     sources,
		interval:    interval,
		stopOnError: stopOnError,
		out:         make(chan data.Values),

		logger: log.WithFields(log.Fields{
			"sys":    "source",
			"subsys": "poller",
		}),
	}, nil
}

// Run implements superviser.Runnable.
// It polls the inner sources every tick of timer, prefixes the channel names
// with the origin source name and sends it to the output channel.
// It returns on the first error from an inner source. Supervision (retries) must
// be conducted externally (for example, using supervisor.Supervisor).
func (s *Poller) Run(ctx context.Context) error {
	// TODO: [later] poll deadline?
	// TODO: [later] sequential/parallel poll strategies?

	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()

	err := s.pollOnce(ctx)
	if err != nil {
		return err
	}

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()

		case <-ticker.C:
			err := s.pollOnce(ctx)
			if err != nil {
				return err
			}
		}
	}
}

func (s *Poller) pollOnce(ctx context.Context) error {
	allVals := data.Values{}

	for name, ps := range s.sources {
		s.logger.WithField("source", name).Infof("polling source")

		vals, err := ps.Poll(ctx)
		if err != nil {
			err = errors.Wrapf(err, "inner source '%v' poll failed", name)
			s.logger.WithField("source", name).Error(err)

			if s.stopOnError {
				return err
			}
			continue
		}

		allVals.Merge(vals.PrefixChannels(name))
	}

	if len(allVals) == 0 {
		return nil
	}

	select {
	case <-ctx.Done():
		return ctx.Err()

	case s.out <- allVals:
		return nil
	}
}

// Out ...
func (s *Poller) Out() <-chan data.Values {
	return s.out
}

// OutputChannels returns a combined list of all inner source channels prefixed
// with the names of the sources.
func (s *Poller) OutputChannels() []schema.Channel {
	return mapFlatMap(s.sources, func(name string, ps PollableSource) []schema.Channel {
		return lo.Map(ps.OutputChannels(), func(ch schema.Channel, _ int) schema.Channel {
			return schema.ChanPath(name, ch)
		})
	})
}
