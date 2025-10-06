package sink

import (
	"context"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/pkg/errors"
	log "github.com/sirupsen/logrus"

	"urus.city/projects/hardware/blinker"
	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/processor"
	"urus.city/projects/hardware/engine/schema"
)

var _ processor.Sink = (*PowerLED)(nil)

// PowerLEDParams os the power LED sink configuration params.
// All the fields are required.
type PowerLEDParams struct {
	Blinker           Blinker[blinker.PowerStatus]
	ExpPowerChannel   schema.Channel
	LowBatteryChannel schema.Channel
}

// Validate ...
func (p PowerLEDParams) Validate() error {
	return validation.ValidateStruct(&p,
		validation.Field(&p.Blinker, validation.Required),
		validation.Field(&p.ExpPowerChannel, validation.Required),
		validation.Field(&p.LowBatteryChannel, validation.Required),
	)
}

// PowerLED is a processor.Sink which controls the power LED's blinker.
type PowerLED struct {
	params PowerLEDParams
}

// NewPowerLED ...
func NewPowerLED(params PowerLEDParams) (*PowerLED, error) {
	if err := params.Validate(); err != nil {
		return nil, errors.Wrapf(err, "validate params")
	}

	b := &PowerLED{
		params: params,
	}

	return b, nil
}

// CheckSchema implements processor.Sink.
func (bs *PowerLED) CheckSchema(inputSchema []schema.ChannelWithSyncGroups) error {
	_, err := schema.Check(
		inputSchema,
		schema.SameGroup(bs.params.ExpPowerChannel, bs.params.LowBatteryChannel),
	)

	return err
}

// Process implements processor.Sink.
func (bs *PowerLED) Process(ctx context.Context, d *data.ImmutableData) error {
	hasExtPower, ok := d.Values().Get(bs.params.ExpPowerChannel)
	if !ok {
		log.Warnf("channel '%v' is missing in the data, doing nothing", bs.params.ExpPowerChannel)
		return nil
	}

	lowBatt, ok := d.Values().Get(bs.params.LowBatteryChannel)
	if !ok {
		log.Warnf("channel '%v' is missing in the data, doing nothing", bs.params.LowBatteryChannel)
		return nil
	}

	err := bs.params.Blinker.HandleNewStatus(ctx, blinker.PowerStatus{
		ExtPower: floatToBool(hasExtPower),
		LowBatt:  floatToBool(lowBatt),
	})
	if err != nil {
		return errors.Wrapf(err, "worker handle new status")
	}

	return nil
}

func floatToBool(x float64) bool {
	return x != 0
}
