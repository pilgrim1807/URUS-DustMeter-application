package hub

import (
	"bytes"

	"urus.city/projects/hardware/devices/data"
)

// SensorDataEnvelopeBulk is a helper type for unmarshalling contiguous slice of bytes
// which contains data from multiple sensors and is not length prefixed or stuff.
type SensorDataEnvelopeBulk []SensorDataEnvelope

var _ data.Data = (*SensorDataEnvelopeBulk)(nil)

// UnmarshalBinary ...
func (sdes *SensorDataEnvelopeBulk) UnmarshalBinary(data []byte) error {
	res := []SensorDataEnvelope{}
	buf := bytes.NewBuffer(data)
	for buf.Len() > 0 {
		sde := SensorDataEnvelope{}
		err := sde.readFromBuf(buf)
		if err != nil {
			return err
		}

		res = append(res, sde)
	}

	*sdes = res

	return nil
}

// MarshalBinary ...
func (sdes SensorDataEnvelopeBulk) MarshalBinary() ([]byte, error) {
	res := []byte{}

	for _, sde := range sdes {
		sdeB, err := sde.MarshalBinary()
		if err != nil {
			return nil, err
		}
		res = append(res, sdeB...)
	}

	return res, nil
}
