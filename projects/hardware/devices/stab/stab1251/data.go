package stab1251

import (
	"bytes"

	"github.com/pkg/errors"

	"urus.city/projects/hardware/devices/data"
	"urus.city/projects/hardware/devices/helpers"
)

// Data ...
type Data struct {
	PH          float32
	Temperature float32
}

var _ data.Data = (*Data)(nil)

// GetNormalizedPH ...
func (d *Data) GetNormalizedPH() float64 {
	return float64(d.PH)
}

// GetNormalizedTemperature ...
func (d *Data) GetNormalizedTemperature() float64 {
	return float64(d.Temperature)
}

// UnmarshalBinary ...
func (d *Data) UnmarshalBinary(data []byte) error {
	rdr := bytes.NewBuffer(data)
	res := Data{}

	if err := helpers.ReadFloat32(rdr, &res.PH); err != nil {
		return helpers.WrapErrWithEOF(err, "read pH")
	}

	if err := helpers.ReadFloat32(rdr, &res.Temperature); err != nil {
		return helpers.WrapErrWithEOF(err, "read temperature")
	}

	*d = res

	return nil
}

// MarshalBinary ...
func (d *Data) MarshalBinary() ([]byte, error) {
	wrtr := &bytes.Buffer{}

	if err := helpers.WriteFloat32(wrtr, d.PH); err != nil {
		return nil, errors.Wrap(err, "write pH")
	}

	if err := helpers.WriteFloat32(wrtr, d.Temperature); err != nil {
		return nil, errors.Wrap(err, "write temperature")
	}

	return wrtr.Bytes(), nil
}
