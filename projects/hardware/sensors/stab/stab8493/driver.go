package stab8493

import (
	"context"
	"time"

	"github.com/pkg/errors"

	"urus.city/projects/hardware/devices/stab/stab8493"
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

// New creates new pollable source for stab 8493 sensor.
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

	registers, err := d.client.ReadHoldingRegisters(ctx, d.addr, 0x9004, 12)
	if err != nil {
		return nil, errors.Wrap(err, "failed to get data from device")
	}

	var decodedData stab8493.Data
	err = decodedData.UnmarshalBinary(registers)
	if err != nil {
		return nil, errors.Wrap(err, "failed to decode data")
	}

	readings := data.Values{
		ChannelCOD:     decodedData.GetNormalizedChemicalOxygenDemand(),
		ChannelTUR:     decodedData.GetNormalizedTurbidity(),
		ChannelNitrate: decodedData.GetNormalizedNitrate(),
		ChannelTOC:     decodedData.GetNormalizedTotalOrganicCarbon(),
		ChannelVoltage: decodedData.GetNormalizedVoltage(),
	}

	return readings, nil
}

// OutputChannels implements source.PollableSource interface.
func (d *driver) OutputChannels() []schema.Channel {
	return []string{
		ChannelCOD,
		ChannelTUR,
		ChannelNitrate,
		ChannelTOC,
		ChannelVoltage,
	}
}
