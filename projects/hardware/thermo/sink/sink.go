package sink

import (
	"context"
	"time"

	"github.com/pkg/errors"
	log "github.com/sirupsen/logrus"

	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/processor"
	"urus.city/projects/hardware/engine/schema"
	"urus.city/projects/hardware/thermo/conditions"
)

type timeNowFn func() time.Time

// HeaterControlSink is the sink used to control a heater
type HeaterControlSink struct {
	heater             Heater
	condition          conditions.Condition
	tickerCh           string
	lastDataReceivedAt time.Time
	noDataTimeout      time.Duration

	timeNow func() time.Time
}

var _ processor.Sink = (*HeaterControlSink)(nil)

// NewSink creates a new sink.
func NewSink(heater Heater, condition conditions.Condition, tickerChannel string, noDataTimeout time.Duration) *HeaterControlSink {
	return newSinkWithTimeNow(
		time.Now,
		heater,
		condition,
		tickerChannel,
		noDataTimeout,
	)
}

func newSinkWithTimeNow(now timeNowFn, heater Heater, condition conditions.Condition, tickerChannel string, noDataTimeout time.Duration) *HeaterControlSink {
	return &HeaterControlSink{
		heater:             heater,
		condition:          condition,
		tickerCh:           tickerChannel,
		lastDataReceivedAt: now(),
		noDataTimeout:      noDataTimeout,
		timeNow:            now,
	}
}

// Process implements processor.Sink.
func (s *HeaterControlSink) Process(ctx context.Context, d *data.ImmutableData) error {
	var state bool

	vals := d.Values().PickChannels(
		s.condition.Channels(),
	)

	if vals.Len() > 0 {
		s.lastDataReceivedAt = s.timeNow()
		state = s.condition.Check(vals)
	} else {
		timeDiff := s.timeNow().Sub(s.lastDataReceivedAt)
		if timeDiff < s.noDataTimeout {
			log.Warn("no data received for heater sink")
			return nil
		}
		log.Errorf("disabling heater as no data has been received for %s", timeDiff)
		state = false
	}

	err := s.heater.Switch(state)
	if err != nil {
		return errors.Wrap(err, "heater switch")
	}

	return nil
}

// CheckSchema implements processor.Sink.
func (s *HeaterControlSink) CheckSchema(inputSchema []schema.ChannelWithSyncGroups) error {
	_, err := schema.Check(
		inputSchema,
		schema.SameGroup(s.condition.Channels()...),
		schema.Independent(s.tickerCh),
	)
	return err
}
