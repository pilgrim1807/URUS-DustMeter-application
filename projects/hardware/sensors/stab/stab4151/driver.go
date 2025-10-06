package stab4151

import (
	"context"
	"time"

	"github.com/pkg/errors"

	"urus.city/projects/hardware/devices/stab/stab4151"
	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
	"urus.city/projects/hardware/engine/source"
	"urus.city/projects/hardware/sensors/modbus"
)

type driver struct {
	addr   uint8
	client modbus.Client
}

var _ source.PollableSource = (*driver)(nil)

// New creates new pollable source for stab 4151 sensor.
func New(addr uint8, client modbus.Client) (source.PollableSource, error) {
	return &driver{
		addr:   addr,
		client: client,
	}, nil
}

// Poll implements source.PollableSource interface.
func (d *driver) Poll(ctx context.Context) (data.Values, error) {
	ctx, cancel := context.WithTimeout(ctx, 1000*time.Millisecond)
	defer cancel()

	registers, err := d.client.ReadHoldingRegisters(ctx, d.addr, 0, 6)
	if err != nil {
		return nil, errors.Wrap(err, "failed to get data from device")
	}

	var decodedData stab4151.Data
	err = decodedData.UnmarshalBinary(registers)
	if err != nil {
		return nil, errors.Wrap(err, "failed to decode data")
	}

	readings := data.Values{
		ChannelOxygen:      decodedData.GetNormalizedOxygen(),
		ChannelTemperature: decodedData.GetNormalizedTemperature(),
	}

	return readings, nil
}

// OutputChannels implements source.PollableSource interface.
func (d *driver) OutputChannels() []schema.Channel {
	return []string{
		ChannelOxygen,
		ChannelTemperature,
	}
}
