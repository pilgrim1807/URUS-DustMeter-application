package tx8005

import (
	"context"
	"fmt"
	"time"

	"github.com/pkg/errors"
	log "github.com/sirupsen/logrus"

	"urus.city/projects/hardware/devices/filters"
	"urus.city/projects/hardware/devices/trolex/tx8005"
	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
	"urus.city/projects/hardware/engine/source"
	"urus.city/projects/hardware/sensors/modbus"
)

type driver struct {
	sensorAddress uint8
	client        modbus.Client
	filter        filters.ValueFilter
}

// New creates a new sensor
func New(sensorAddress uint8, client modbus.Client) (source.PollableSource, error) {
	defaultThresholds := filters.ThresholdConfig{Min: 0, Max: 1500000}

	filter, err := filters.NewThresholdFilter(filters.ThresholdFilterConfig{
		ChannelPMA:     defaultThresholds,
		ChannelPMB:     defaultThresholds,
		ChannelPMC:     defaultThresholds,
		ChannelPMD:     defaultThresholds,
		ChannelPMAAvg1: defaultThresholds,
		ChannelPMAAvg2: defaultThresholds,
		ChannelPMBAvg1: defaultThresholds,
		ChannelPMBAvg2: defaultThresholds,
		ChannelPMCAvg1: defaultThresholds,
		ChannelPMCAvg2: defaultThresholds,
		ChannelPMDAvg1: defaultThresholds,
		ChannelPMDAvg2: defaultThresholds,
		ChannelTSP:     defaultThresholds,
		ChannelTSPAvg1: defaultThresholds,
		ChannelTSPAvg2: defaultThresholds,
	})
	if err != nil {
		return nil, errors.Wrap(err, "failed to initialize values filter")
	}

	return &driver{
		sensorAddress: sensorAddress,
		client:        client,
		filter:        filter,
	}, nil
}

// Poll ...
func (d *driver) Poll(ctx context.Context) (data.Values, error) {
	ctx, cancel := context.WithTimeout(ctx, 1000*time.Millisecond)
	defer cancel()

	registers, err := d.client.ReadInputRegisters(ctx, d.sensorAddress, 0, 71)
	if err != nil {
		return nil, errors.Wrap(err, "failed to get data from device")
	}

	var data tx8005.Data
	err = data.UnmarshalBinary(registers)
	if err != nil {
		return nil, errors.Wrap(err, "failed to decode data")
	}

	readings := map[string]float64{
		ChannelSamplingPeriod:     data.GetNormalizedSamplingPeriod(),
		ChannelSampleFlowRate:     data.GetNormalizedSampleFlowRate(),
		ChannelSensorTemperature:  data.GetNormalizedSensorTemperature(),
		ChannelSensorHumidity:     data.GetNormalizedSensorHumidity(),
		ChannelPMA:                data.GetNormalizedPMSizeA(),
		ChannelPMB:                data.GetNormalizedPMSizeB(),
		ChannelPMC:                data.GetNormalizedPMSizeC(),
		ChannelPMD:                data.GetNormalizedPMSizeD(),
		ChannelTSP:                data.GetNormalizedTotalSuspendedParticles(),
		ChannelPMAAvg1:            data.GetNormalizedPMAverageA1(),
		ChannelPMBAvg1:            data.GetNormalizedPMAverageB1(),
		ChannelPMCAvg1:            data.GetNormalizedPMAverageC1(),
		ChannelPMDAvg1:            data.GetNormalizedPMAverageD1(),
		ChannelTSPAvg1:            data.GetNormalizedTotalSuspendedParticlesAverage1(),
		ChannelPMAAvg2:            data.GetNormalizedPMAverageA2(),
		ChannelPMBAvg2:            data.GetNormalizedPMAverageB2(),
		ChannelPMCAvg2:            data.GetNormalizedPMAverageC2(),
		ChannelPMDAvg2:            data.GetNormalizedPMAverageD2(),
		ChannelTSPAvg2:            data.GetNormalizedTotalSuspendedParticlesAverage2(),
		ChannelAirxdSupplyVoltage: data.GetNormalizedSupplyVoltage(),
		ChannelStatusRegister:     data.GetNormalizedStatusRegister(),
		ChannelLaserCurrent:       data.GetNormalizedLaserCurrent(),
		ChannelFanCurrent:         data.GetNormalizedFanCurrent(),
	}

	for i, val := range data.Bins {
		key := fmt.Sprintf("bin%d", i)
		readings[key] = float64(val)
	}

	good, bad := d.filter.Process(readings)
	if len(bad) > 0 {
		log.
			WithField("data", bad).
			Warn("dropping some data outside of the valid value range")
	}

	return good, nil
}

// OutputChannels ...
func (d *driver) OutputChannels() []schema.Channel {
	channels := []string{
		ChannelSamplingPeriod,
		ChannelSampleFlowRate,
		ChannelSensorTemperature,
		ChannelSensorHumidity,
		ChannelPMA,
		ChannelPMB,
		ChannelPMC,
		ChannelPMD,
		ChannelTSP,
		ChannelPMAAvg1,
		ChannelPMBAvg1,
		ChannelPMCAvg1,
		ChannelPMDAvg1,
		ChannelTSPAvg1,
		ChannelPMAAvg2,
		ChannelPMBAvg2,
		ChannelPMCAvg2,
		ChannelPMDAvg2,
		ChannelTSPAvg2,
		ChannelAirxdSupplyVoltage,
		ChannelStatusRegister,
		ChannelLaserCurrent,
		ChannelFanCurrent,
	}

	for i := 0; i < 24; i++ {
		channels = append(channels, fmt.Sprintf("bin%d", i))
	}

	return channels
}
