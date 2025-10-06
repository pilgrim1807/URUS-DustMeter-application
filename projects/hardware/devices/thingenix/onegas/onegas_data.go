package onegas

import (
	"bytes"
	"encoding/binary"

	"github.com/pkg/errors"

	"urus.city/projects/hardware/devices/helpers"
	gt "urus.city/projects/hardware/devices/thingenix/common/gas_type"
)

// Data ...
type Data struct {
	TemperatureRaw int16
	GasType        gt.GasType
	GasValueRaw    uint32
}

// GetTemperatureNormalized returns temperature in °C
func (d *Data) GetTemperatureNormalized() float64 {
	return float64(d.TemperatureRaw) / 100.0
}

// GetGasValueNormalized returns normalized concentration in PPM
func (d *Data) GetGasValueNormalized() float64 {
	return float64(d.GasValueRaw) / 100.0
}

// UnmarshalBinary ...
func (d *Data) UnmarshalBinary(data []byte) error {
	rdr := bytes.NewBuffer(data)

	res := Data{}

	if err := binary.Read(rdr, binary.LittleEndian, &res.GasType); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read GasType")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.GasValueRaw); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read gas Value")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.TemperatureRaw); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read Temperature")
	}

	*d = res

	return nil
}

// MarshalBinary ...
func (d *Data) MarshalBinary() ([]byte, error) {
	wrtr := &bytes.Buffer{}

	if err := binary.Write(wrtr, binary.LittleEndian, d.GasType); err != nil {
		return nil, errors.Wrap(err, "failed to write gas GasType")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.GasValueRaw); err != nil {
		return nil, errors.Wrap(err, "failed to write gas Value")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.TemperatureRaw); err != nil {
		return nil, errors.Wrap(err, "failed to write Temperature")
	}

	return wrtr.Bytes(), nil
}
