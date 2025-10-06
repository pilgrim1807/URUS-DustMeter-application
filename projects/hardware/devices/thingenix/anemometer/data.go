package anemometer

import (
	"bytes"
	"encoding/binary"

	"github.com/pkg/errors"
	"urus.city/projects/hardware/devices/helpers"
)

// Data used to decode/encode raw data from the thingenix anemometer sensor.
type Data struct {
	WindSpeed     uint16
	WindDirection uint16
}

// GetNormalizedWindSpeed ...
func (d *Data) GetNormalizedWindSpeed() float64 {
	return float64(d.WindSpeed) / 100
}

// GetNormalizedWindDirection ...
func (d *Data) GetNormalizedWindDirection() float64 {
	return float64(d.WindDirection)
}

// UnmarshalBinary ...
func (d *Data) UnmarshalBinary(data []byte) error {
	rdr := bytes.NewReader(data)

	res := Data{}

	if err := binary.Read(rdr, binary.LittleEndian, &res.WindSpeed); err != nil {
		return helpers.WrapErrWithEOF(err, "read WindSpeed")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.WindDirection); err != nil {
		return helpers.WrapErrWithEOF(err, "read WindDirection")
	}

	*d = res

	return nil
}

// MarshalBinary ...
func (d *Data) MarshalBinary() ([]byte, error) {
	wrtr := &bytes.Buffer{}

	if err := binary.Write(wrtr, binary.LittleEndian, d.WindSpeed); err != nil {
		return nil, errors.Wrap(err, "write WindSpeed")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.WindDirection); err != nil {
		return nil, errors.Wrap(err, "write WindDirection")
	}

	return wrtr.Bytes(), nil
}
