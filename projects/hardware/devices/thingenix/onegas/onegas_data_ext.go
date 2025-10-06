package onegas

import (
	"bytes"
	"encoding/binary"

	"github.com/pkg/errors"

	"urus.city/projects/hardware/devices/helpers"
	gt "urus.city/projects/hardware/devices/thingenix/common/gas_type"
)

// DataExt ...
type DataExt struct {
	TemperatureRaw  int16
	GasType         gt.GasType
	GasValueRaw     uint32
	GasValueMgM3Raw uint32
}

// GetTemperatureNormalized returns temperature in °C
func (d *DataExt) GetTemperatureNormalized() float64 {
	return float64(d.TemperatureRaw) / 100.0
}

// GetGasValueNormalized returns normalized concentration in PPM
func (d *DataExt) GetGasValueNormalized() float64 {
	return float64(d.GasValueRaw) / 100.0
}

// GetGasValueNormalizedMgM3 returns normalized concentration in mg/m3
func (d *DataExt) GetGasValueNormalizedMgM3() float64 {
	return float64(d.GasValueMgM3Raw) / 100.0
}

// UnmarshalBinary ...
func (d *DataExt) UnmarshalBinary(data []byte) error {
	rdr := bytes.NewBuffer(data)

	res := DataExt{}

	if err := binary.Read(rdr, binary.LittleEndian, &res.GasType); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read GasType")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.GasValueRaw); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read GasValueRaw")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.TemperatureRaw); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read TemperatureRaw")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.GasValueMgM3Raw); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read GasValueMgM3Raw")
	}

	*d = res

	return nil
}

// MarshalBinary ...
func (d *DataExt) MarshalBinary() ([]byte, error) {
	wrtr := &bytes.Buffer{}

	if err := binary.Write(wrtr, binary.LittleEndian, d.GasType); err != nil {
		return nil, errors.Wrap(err, "failed to write GasType")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.GasValueRaw); err != nil {
		return nil, errors.Wrap(err, "failed to write GasValueRaw")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.TemperatureRaw); err != nil {
		return nil, errors.Wrap(err, "failed to write TemperatureRaw")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.GasValueMgM3Raw); err != nil {
		return nil, errors.Wrap(err, "failed to write ValueMgM3Raw")
	}

	return wrtr.Bytes(), nil
}
