package stab4151

import (
	"bytes"

	"github.com/pkg/errors"

	"urus.city/projects/hardware/devices/data"
	"urus.city/projects/hardware/devices/helpers"
)

// Data ...
type Data struct {
	Oxygen      float32
	Temperature float32
}

var _ data.Data = (*Data)(nil)

// GetNormalizedOxygen ...
func (d *Data) GetNormalizedOxygen() float64 {
	return float64(d.Oxygen)
}

// GetNormalizedTemperature ...
func (d *Data) GetNormalizedTemperature() float64 {
	return float64(d.Temperature)
}

// UnmarshalBinary ...
func (d *Data) UnmarshalBinary(data []byte) error {
	rdr := bytes.NewBuffer(data)
	res := Data{}

	if err := helpers.ReadFloat32(rdr, &res.Oxygen); err != nil {
		return helpers.WrapErrWithEOF(err, "read oxygen")
	}

	if err := helpers.SkipBytes(rdr, 4); err != nil {
		return helpers.WrapErrWithEOF(err, "skip bytes")
	}

	if err := helpers.ReadFloat32(rdr, &res.Temperature); err != nil {
		return helpers.WrapErrWithEOF(err, "read oxygen")
	}

	*d = res

	return nil
}

// MarshalBinary ...
func (d *Data) MarshalBinary() ([]byte, error) {
	wrtr := &bytes.Buffer{}

	if err := helpers.WriteFloat32(wrtr, d.Oxygen); err != nil {
		return nil, errors.Wrap(err, "write pH")
	}

	if err := helpers.WriteFloat32(wrtr, 0); err != nil {
		return nil, errors.Wrap(err, "write zero")
	}

	if err := helpers.WriteFloat32(wrtr, d.Temperature); err != nil {
		return nil, errors.Wrap(err, "write temperature")
	}

	return wrtr.Bytes(), nil
}
