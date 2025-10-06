package urusgas

import (
	"bytes"
	"context"
	"encoding/binary"
	"time"

	"github.com/pkg/errors"
	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
	"urus.city/projects/hardware/engine/source"
	"urus.city/projects/hardware/sensors/modbus"
)

type driver struct {
	sensorAddress uint8
	client        modbus.Client
}

var _ source.PollableSource = (*driver)(nil)

func New(sensorAddress uint8, client modbus.Client) (source.PollableSource, error) {
	return &driver{
		sensorAddress: sensorAddress,
		client:        client,
	}, nil
}

func (d *driver) Poll(ctx context.Context) (data.Values, error) {
	ctx, cancel := context.WithTimeout(ctx, 1*time.Second)
	defer cancel()

	raw, err := d.client.ReadHoldingRegisters(ctx, d.sensorAddress, 0, 1)
	if err != nil {
		return nil, errors.Wrap(err, "read input register 0")
	}

	var val uint16
	err = binary.Read(bytes.NewReader(raw), binary.BigEndian, &val)
	if err != nil {
		return nil, errors.Wrap(err, "decode data")
	}

	raw, err = d.client.ReadHoldingRegisters(ctx, d.sensorAddress, 0x12, 1)
	if err != nil {
		return nil, errors.Wrap(err, "read input register 0")
	}

	var adc uint16
	err = binary.Read(bytes.NewReader(raw), binary.BigEndian, &adc)
	if err != nil {
		return nil, errors.Wrap(err, "decode data")
	}

	return data.Values{
		ChannelValue:    float64(val),
		ChannelValueADC: float64(adc),
	}, nil
}

func (d *driver) OutputChannels() []schema.Channel {
	return []schema.Channel{
		ChannelValue,
		ChannelValueADC,
	}
}
