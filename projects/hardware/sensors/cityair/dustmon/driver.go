package dustmon

import (
	"bufio"
	"context"
	"io"

	"github.com/pkg/errors"

	"urus.city/projects/hardware/common/adapters/serial"
	"urus.city/projects/hardware/devices/cityair/dustmon"
	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
	"urus.city/projects/hardware/engine/source"
)

type driver struct {
	port serial.Serial
	mode string
	cmd  string
}

var _ source.PollableSource = (*driver)(nil)

// New create the new pollable source for the CityAir Dust Sensor.
func New(cfg Config) (source.PollableSource, error) {
	var mode, cmd string

	err := cfg.Validate()
	if err != nil {
		return nil, errors.Wrap(err, "invalid config")
	}

	switch cfg.Mode {
	case "", DataModeDefault:
		mode = DataModeDefault
		cmd = "get\n"
	case DataModeExtended:
		mode = DataModeExtended
		cmd = "getall\n"
	default:
		// this must have been prevented by validation
		return nil, errors.Errorf("BUG: invalid data mode `%s`", cfg.Mode)
	}

	return &driver{
		port: cfg.Port,
		mode: mode,
		cmd:  cmd,
	}, nil
}

func (drv *driver) OutputChannels() []schema.Channel {
	return []schema.Channel{
		ChannelDeviceUptime,
		ChannelMainSensorUptime,
		ChannelReserveSensorUptime,
		ChannelVoltage,
		ChannelMainSensorCurrent,
		ChannelReserveSensorCurrent,
		ChannelHeaterCurrent,
		ChannelPM1Primary,
		ChannelPM1Reserve,
		ChannelPM25Primary,
		ChannelPM25Reserve,
		ChannelPM10Primary,
		ChannelPM10Reserve,
		ChannelPMTotalPrimary,
		ChannelPMTotalReserve,
		ChannelSensorTemperature0,
		ChannelSensorTemperature1,
		ChannelSensorTemperature2,
		ChannelSensorTemperature3,
		ChannelSensorTemperature4,
		ChannelCPUTemperature,
		ChannelTemperatureErrorFlagsPrimary,
		ChannelTemperatureErrorFlagsReserve,
		ChannelFanErrorFlags,
		ChannelHeaterFlags,
	}
}

func (drv *driver) Poll(ctx context.Context) (data.Values, error) {
	var resp dustmon.Data

	err := drv.port.Transaction(ctx, func(rw io.ReadWriter) error {
		if _, err := rw.Write([]byte(drv.cmd)); err != nil {
			return errors.Wrapf(err, "write `%s` command", drv.cmd)
		}

		scanner := bufio.NewScanner(rw)
		scanner.Scan()
		if scanner.Err() != nil {
			return errors.Wrap(scanner.Err(), "scan line")
		}

		if err := resp.UnmarshalBinary(scanner.Bytes()); err != nil {
			return errors.Wrap(err, "parse data")
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	switch drv.mode {
	case DataModeDefault:
		return data.Values{
			ChannelDeviceUptime:                 resp.DeviceUptime,
			ChannelMainSensorUptime:             resp.MainSensorUptime,
			ChannelReserveSensorUptime:          resp.ReserveSensorUptime,
			ChannelPM25Primary:                  resp.PM25Primary,
			ChannelPM10Primary:                  resp.PM10Primary,
			ChannelPMTotalPrimary:               resp.PMTotalPrimary,
			ChannelPM25Reserve:                  resp.PM25Reserve,
			ChannelPM10Reserve:                  resp.PM10Reserve,
			ChannelPMTotalReserve:               resp.PMTotalReserve,
			ChannelTemperatureErrorFlagsPrimary: resp.TemperatureErrorFlagsPrimary,
			ChannelTemperatureErrorFlagsReserve: resp.TemperatureErrorFlagsReserve,
		}, nil
	case DataModeExtended:
		return data.Values{
			ChannelDeviceUptime:                 resp.DeviceUptime,
			ChannelMainSensorUptime:             resp.MainSensorUptime,
			ChannelReserveSensorUptime:          resp.ReserveSensorUptime,
			ChannelVoltage:                      resp.Voltage,
			ChannelMainSensorCurrent:            resp.MainSensorCurrent,
			ChannelReserveSensorCurrent:         resp.ReserveSensorCurrent,
			ChannelHeaterCurrent:                resp.HeaterCurrent,
			ChannelPM1Primary:                   resp.PM1Primary,
			ChannelPM1Reserve:                   resp.PM1Reserve,
			ChannelPM25Primary:                  resp.PM25Primary,
			ChannelPM25Reserve:                  resp.PM25Reserve,
			ChannelPM10Primary:                  resp.PM10Primary,
			ChannelPM10Reserve:                  resp.PM10Reserve,
			ChannelPMTotalPrimary:               resp.PMTotalPrimary,
			ChannelPMTotalReserve:               resp.PMTotalReserve,
			ChannelSensorTemperature0:           resp.SensorTemperature0,
			ChannelSensorTemperature1:           resp.SensorTemperature1,
			ChannelSensorTemperature2:           resp.SensorTemperature2,
			ChannelSensorTemperature3:           resp.SensorTemperature3,
			ChannelSensorTemperature4:           resp.SensorTemperature4,
			ChannelCPUTemperature:               resp.CPUTemperature,
			ChannelTemperatureErrorFlagsPrimary: resp.TemperatureErrorFlagsPrimary,
			ChannelTemperatureErrorFlagsReserve: resp.TemperatureErrorFlagsReserve,
			ChannelFanErrorFlags:                resp.FanErrorFlags,
			ChannelHeaterFlags:                  resp.HeaterFlags,
		}, nil
	default:
		return nil, errors.New("BUG: invalid mode")
	}
}
