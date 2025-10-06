package sink

import (
	"context"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/go-ozzo/ozzo-validation/v4/is"
	"github.com/pkg/errors"
	"github.com/samber/lo"
	log "github.com/sirupsen/logrus"

	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/processor"
	"urus.city/projects/hardware/engine/schema"
	"urus.city/projects/hardware/locators"
	"urus.city/projects/hardware/senders"
	"urus.city/projects/hardware/senders/thingenix"
	"urus.city/projects/hardware/sensors"
)

var _ processor.Sink = (*thingenixSink)(nil)

// ThingenixSinkParams ...
type ThingenixSinkParams struct {
	Endpoint         string
	Token            string
	DeviceExtID      string
	Context          string
	LongitudeChannel schema.Channel
	LatitudeChannel  schema.Channel
}

// Validate ...
func (c ThingenixSinkParams) Validate() error {
	return validation.ValidateStruct(
		&c,
		validation.Field(&c.Endpoint, validation.Required, is.URL),
		validation.Field(&c.Token, validation.Required),
		validation.Field(&c.DeviceExtID, validation.Required),
		validation.Field(&c.Context, validation.Required),
		validation.Field(&c.LongitudeChannel, validation.Required),
		validation.Field(&c.LatitudeChannel, validation.Required),
	)
}

type thingenixSink struct {
	sender     senders.Sender
	latChannel schema.Channel
	lonChannel schema.Channel
}

// NewThingenixSink creates sink which sends data using thingenix protocol
func NewThingenixSink(params ThingenixSinkParams) (processor.Sink, error) {
	err := params.Validate()
	if err != nil {
		return nil, errors.Wrap(err, "params validation failed")
	}

	sender, err := thingenix.New(thingenix.Config{
		Endpoint:    params.Endpoint,
		Token:       params.Token,
		DeviceExtID: params.DeviceExtID,
		Context:     params.Context,
	})
	if err != nil {
		return nil, errors.Wrap(err, "failed to create thingenix sender")
	}

	return newThingenixSinkWithSender(sender, params.LatitudeChannel, params.LongitudeChannel)
}

func newThingenixSinkWithSender(sender senders.Sender, latChannel schema.Channel, lonChannel schema.Channel) (processor.Sink, error) {
	return &thingenixSink{
		sender:     sender,
		latChannel: latChannel,
		lonChannel: lonChannel,
	}, nil
}

// CheckSchema ...
func (s *thingenixSink) CheckSchema(inputSchema []schema.ChannelWithSyncGroups) error {
	rules := lo.Map(inputSchema, func(ch schema.ChannelWithSyncGroups, _ int) schema.CheckRule {
		return schema.SameGroup(ch.Channel, s.latChannel, s.lonChannel)
	})

	_, err := schema.Check(inputSchema, rules...)
	return err
}

// Process ...
func (s *thingenixSink) Process(ctx context.Context, d *data.ImmutableData) error {
	vals := d.Values()

	lat, ok := vals.Get(s.latChannel)
	if !ok {
		return errors.New("no latitude channel in data")
	}

	lon, ok := vals.Get(s.lonChannel)
	if !ok {
		return errors.New("no longitude channel in data")
	}

	safe, unsafe := vals.SplitSafe()
	if unsafe.Len() > 0 {
		log.
			WithField("data", unsafe.ToMutable()).
			Warn("dropping some data which can't be serialized to JSON")
	}

	readings := make([]sensors.Reading, 0, safe.Len())
	safe.
		OmitChannels([]schema.Channel{s.latChannel, s.lonChannel}).
		Iterate(func(ch schema.Channel, val float64) bool {
			readings = append(readings, sensors.Reading{
				Name:  ch,
				Value: val,
			})

			return true
		})

	err := s.sender.Send(ctx,
		d.TimestampMS().Time(),
		&locators.LocationInfo{
			Latitude:  lat,
			Longitude: lon,
		},
		readings,
	)
	return errors.Wrap(err, "failed to send data")
}
