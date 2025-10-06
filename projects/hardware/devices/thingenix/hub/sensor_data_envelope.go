package hub

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"

	"github.com/pkg/errors"

	"urus.city/projects/hardware/devices/data"
	"urus.city/projects/hardware/devices/helpers"
	"urus.city/projects/hardware/sensors/thingenix/sensors"
)

// SensorDataEnvelope wraps data from a particular sensor
type SensorDataEnvelope struct {
	Port        uint8
	SensorType  sensors.SensorID
	PayloadSize uint8
	Payload     []byte
}

var _ data.Data = (*SensorDataEnvelope)(nil)

// UnmarshalBinary ...
func (sde *SensorDataEnvelope) UnmarshalBinary(data []byte) error {
	return sde.readFromBuf(bytes.NewBuffer(data))
}

func (sde *SensorDataEnvelope) readFromBuf(rdr *bytes.Buffer) error {
	res := SensorDataEnvelope{}

	if err := binary.Read(rdr, binary.LittleEndian, &res.Port); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read Port")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.SensorType); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read SensorType")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.PayloadSize); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read PayloadSize")
	}

	res.Payload = make([]byte, res.PayloadSize)
	if _, err := io.ReadFull(rdr, res.Payload); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read Payload")
	}

	*sde = res

	return nil
}

// MarshalBinary ...
func (sde *SensorDataEnvelope) MarshalBinary() ([]byte, error) {
	wrtr := &bytes.Buffer{}

	if err := binary.Write(wrtr, binary.LittleEndian, sde.Port); err != nil {
		return nil, errors.Wrapf(err, "failed to write Port")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, sde.SensorType); err != nil {
		return nil, errors.Wrapf(err, "failed to write SensorType")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, sde.PayloadSize); err != nil {
		return nil, errors.Wrapf(err, "failed to write PayloadSize")
	}

	if len(sde.Payload) != int(sde.PayloadSize) {
		return nil, fmt.Errorf("size of Payload does not match to Size (%v != %v)", len(sde.Payload), int(sde.PayloadSize))
	}
	if _, err := wrtr.Write(sde.Payload); err != nil {
		return nil, errors.Wrapf(err, "failed to write Payload")
	}

	return wrtr.Bytes(), nil
}
