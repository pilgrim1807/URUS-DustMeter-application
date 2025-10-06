package sensors

import (
	"bytes"
	"encoding/binary"

	"github.com/pkg/errors"
	"urus.city/projects/hardware/devices/helpers"
)

// SensorInfo contains information about thingenix device
type SensorInfo struct {
	SensorType         SensorID
	SensorCapabilities uint8
	SensorRunPeriod    uint8
	SensorSerialNumber [8]uint8
}

// UnmarshalBinary ...
func (si *SensorInfo) UnmarshalBinary(data []byte) error {
	rdr := bytes.NewBuffer(data)

	res := SensorInfo{}

	if err := binary.Read(rdr, binary.LittleEndian, &res.SensorType); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read SensorType")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.SensorCapabilities); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read SensorCapabilities")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.SensorRunPeriod); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read SensorRunPeriod")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.SensorSerialNumber); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read SensorStatus")
	}

	*si = res

	return nil
}

// MarshalBinary ...
func (si *SensorInfo) MarshalBinary() ([]byte, error) {
	wrtr := &bytes.Buffer{}

	if err := binary.Write(wrtr, binary.LittleEndian, si.SensorType); err != nil {
		return nil, errors.Wrap(err, "failed to write SensorType")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, si.SensorCapabilities); err != nil {
		return nil, errors.Wrap(err, "failed to write SensorCapabilities")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, si.SensorRunPeriod); err != nil {
		return nil, errors.Wrap(err, "failed to write SensorRunPeriod")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, si.SensorSerialNumber); err != nil {
		return nil, errors.Wrap(err, "failed to write SensorStatus")
	}

	return wrtr.Bytes(), nil
}
