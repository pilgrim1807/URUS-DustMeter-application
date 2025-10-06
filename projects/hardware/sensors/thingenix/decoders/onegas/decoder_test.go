package onegas

import (
	"testing"

	"github.com/stretchr/testify/require"

	gt "urus.city/projects/hardware/devices/thingenix/common/gas_type"
	"urus.city/projects/hardware/devices/thingenix/onegas"
	"urus.city/projects/hardware/engine/data"
)

func TestDecoder(t *testing.T) {
	r := require.New(t)

	sensorData := onegas.Data{
		TemperatureRaw: 1234,
		GasType:        gt.GasTypeCO,
		GasValueRaw:    111,
	}

	raw, err := sensorData.MarshalBinary()
	r.NoError(err)
	r.Equal(sensorResponseLength, len(raw))

	decoder := NewDecoder()
	values, err := decoder.Decode(raw)
	r.NoError(err)

	r.Equal(data.Values{
		"CO":          1.11,
		"temperature": 12.34,
	}, values)
	r.Equal(decoder.RawResponseLength(), sensorResponseLength)
}

func TestDecoderExt(t *testing.T) {
	r := require.New(t)

	sensorData := onegas.DataExt{
		TemperatureRaw:  1234,
		GasType:         gt.GasTypeCO,
		GasValueRaw:     5678,
		GasValueMgM3Raw: 8765,
	}

	raw, err := sensorData.MarshalBinary()
	r.NoError(err)
	r.Equal(sensorResponseExtLength, len(raw))

	decoder := NewDecoderExt()
	values, err := decoder.Decode(raw)
	r.NoError(err)

	r.Equal(data.Values{
		"CO":          56.78,
		"CO_mgm3":     87.65,
		"temperature": 12.34,
	}, values)
	r.Equal(decoder.RawResponseLength(), sensorResponseExtLength)
}
