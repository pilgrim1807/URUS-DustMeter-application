package uruspm

import (
	"context"
	"fmt"
	"time"

	"github.com/pkg/errors"

	"urus.city/projects/hardware/devices/urus/uruspm"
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

// New ...
func New(sensorAddress uint8, client modbus.Client) (source.PollableSource, error) {
	return &driver{
		sensorAddress: sensorAddress,
		client:        client,
	}, nil
}

func (d *driver) Poll(ctx context.Context) (data.Values, error) {
	ctx, cancel := context.WithTimeout(ctx, 1*time.Second)
	defer cancel()

	status, err := d.client.ReadInputStatus(ctx, d.sensorAddress, 0, 1)
	if err != nil {
		return nil, errors.Wrap(err, "failed to read input status")
	}

	if len(status) < 1 {
		return nil, errors.New("no status registers data received")
	}

	dataValid := status[0]
	if dataValid == 0 {
		return data.Values{}, nil
	}

	registers, err := d.client.ReadInputRegisters(ctx, d.sensorAddress, 0, 51)
	fmt.Printf("Requested 51 registers, received: %d bytes\n", len(registers))

	if err != nil {
		return nil, errors.Wrap(err, "failed to get data from device")
	}

	var decoded uruspm.Data
	err = decoded.UnmarshalBinary(registers)

	if err != nil {
		return nil, errors.Wrap(err, "unmarshal data")
	}

	readings := data.Values{
		ChannelBin1Mtof:              decoded.GetNormalizedBin1Mtof(),
		ChannelBin3Mtof:              decoded.GetNormalizedBin3Mtof(),
		ChannelBin5Mtof:              decoded.GetNormalizedBin5Mtof(),
		ChannelBin7Mtof:              decoded.GetNormalizedBin7Mtof(),
		ChannelSamplingPeriod:        decoded.GetNormalizedSamplingPeriod(),
		ChannelSampleFlowRate:        decoded.GetNormalizedSampleFlowRate(),
		ChannelTemperature:           decoded.GetNormalizedTemperature(),
		ChannelHumidity:              decoded.GetNormalizedHumidity(),
		ChannelPMA:                   decoded.GetNormalizedPMA(),
		ChannelPMB:                   decoded.GetNormalizedPMB(),
		ChannelPMC:                   decoded.GetNormalizedPMC(),
		ChannelRejectCountGlitch:     decoded.GetNormalizedRejectCountGlitch(),
		ChannelRejectCountLongTof:    decoded.GetNormalizedRejectCountLongTof(),
		ChannelRejectCountRatio:      decoded.GetNormalizedRejectCountRatio(),
		ChannelRejectCountOutOfRange: decoded.GetNormalizedRejectCountOutOfRange(),
		ChannelFanRevCount:           decoded.GetNormalizedFanRevCount(),
		ChannelLaserStatus:           decoded.GetNormalizedLaserStatus(),
		ChannelRawPM10:               decoded.GetNormalizedRaw10PM(),
		ChannelRawPM25:               decoded.GetNormalizedRaw25PM(),
	}

	for i, val := range decoded.Bins {
		key := fmt.Sprintf("bin%d", i)
		readings[key] = float64(val)
	}

	return readings, nil
}

func (d *driver) OutputChannels() []schema.Channel {
	channels := []schema.Channel{
		ChannelBin1Mtof,
		ChannelBin3Mtof,
		ChannelBin5Mtof,
		ChannelBin7Mtof,
		ChannelSamplingPeriod,
		ChannelSampleFlowRate,
		ChannelTemperature,
		ChannelHumidity,
		ChannelPMA,
		ChannelPMB,
		ChannelPMC,
		ChannelRejectCountGlitch,
		ChannelRejectCountLongTof,
		ChannelRejectCountRatio,
		ChannelRejectCountOutOfRange,
		ChannelFanRevCount,
		ChannelLaserStatus,
		ChannelRawPM10,
		ChannelRawPM25,
	}

	for i := 0; i < 24; i++ {
		channels = append(channels, fmt.Sprintf("bin%d", i))
	}

	return channels
}
