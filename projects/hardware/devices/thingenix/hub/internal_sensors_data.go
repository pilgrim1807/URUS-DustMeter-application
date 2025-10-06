package hub

import (
	"bytes"
	"encoding/binary"

	"github.com/pkg/errors"
	"urus.city/projects/hardware/devices/data"
	"urus.city/projects/hardware/devices/helpers"
)

// InternalSensorsData represents the data provided by the hub's internal sensors
type InternalSensorsData struct {
	BatteryVoltageRaw     uint16
	BatteryChargeLevelRaw uint8
	Flags                 Flags
	TemperatureRaw        int16
	GXRaw                 int8
	GYRaw                 int8
	GZRaw                 int8
}

var _ data.Data = (*InternalSensorsData)(nil)

// GetBatteryVoltageNormalized returns battery voltage in Volts
func (isd *InternalSensorsData) GetBatteryVoltageNormalized() float64 {
	return float64(isd.BatteryVoltageRaw) / 1000.0
}

// GetBatteryChargeLevelNormalized returns battery charge level in percents
func (isd *InternalSensorsData) GetBatteryChargeLevelNormalized() float64 {
	return float64(isd.BatteryChargeLevelRaw)
}

// GetTemperatureNormalized returns temperature in °C
func (isd *InternalSensorsData) GetTemperatureNormalized() float64 {
	return float64(isd.TemperatureRaw) / 100.0
}

// GetGXNormalized returns normalized GX
func (isd *InternalSensorsData) GetGXNormalized() float64 {
	return float64(isd.GXRaw) / 100.0
}

// GetGYNormalized returns normalized GX
func (isd *InternalSensorsData) GetGYNormalized() float64 {
	return float64(isd.GYRaw) / 100.0
}

// GetGZNormalized returns normalized GX
func (isd *InternalSensorsData) GetGZNormalized() float64 {
	return float64(isd.GZRaw) / 100.0
}

// UnmarshalBinary ...
func (isd *InternalSensorsData) UnmarshalBinary(data []byte) error {
	rdr := bytes.NewBuffer(data)

	res := InternalSensorsData{}

	if err := binary.Read(rdr, binary.LittleEndian, &res.BatteryVoltageRaw); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read BatteryVoltage")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.BatteryChargeLevelRaw); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read BatteryChargeLevel")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.Flags); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read Flags")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.TemperatureRaw); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read Temperature")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.GXRaw); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read GX")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.GYRaw); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read GY")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.GZRaw); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read GZ")
	}

	*isd = res

	return nil
}

// MarshalBinary ...
func (isd *InternalSensorsData) MarshalBinary() ([]byte, error) {
	wrtr := &bytes.Buffer{}

	if err := binary.Write(wrtr, binary.LittleEndian, isd.BatteryVoltageRaw); err != nil {
		return nil, errors.Wrapf(err, "failed to write BatteryVoltage")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, isd.BatteryChargeLevelRaw); err != nil {
		return nil, errors.Wrapf(err, "failed to write BatteryChargeLevel")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, isd.Flags); err != nil {
		return nil, errors.Wrapf(err, "failed to write flags")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, isd.TemperatureRaw); err != nil {
		return nil, errors.Wrapf(err, "failed to write Temperature")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, isd.GXRaw); err != nil {
		return nil, errors.Wrapf(err, "failed to write GX")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, isd.GYRaw); err != nil {
		return nil, errors.Wrapf(err, "failed to write GY")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, isd.GZRaw); err != nil {
		return nil, errors.Wrapf(err, "failed to write GZ")
	}

	return wrtr.Bytes(), nil
}
