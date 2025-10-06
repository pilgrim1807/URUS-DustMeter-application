package fourgas

import (
	"testing"

	"github.com/stretchr/testify/require"

	gt "urus.city/projects/hardware/devices/thingenix/common/gas_type"
	"urus.city/projects/hardware/devices/thingenix/fourgas"
	"urus.city/projects/hardware/engine/data"
)

func TestDecoder(t *testing.T) {
	r := require.New(t)

	sensorData := fourgas.Data{
		TemperatureRaw: 1234,
		HumidityRaw:    3215,
		AtmPressureRaw: 4440,
		GasReadings: [4]fourgas.GasReadingV1{
			{
				GasType:  gt.GasTypeCH2O,
				ValueRaw: 111,
			},
			{
				GasType:  gt.GasTypeCO,
				ValueRaw: 444,
			},
			{
				GasType:  gt.GasTypeH2S,
				ValueRaw: 777,
			},
			{
				GasType:  gt.GasTypeHCl,
				ValueRaw: 1111,
			},
		},
		SensorStatus: 255,
	}

	raw, err := sensorData.MarshalBinary()
	r.NoError(err)
	r.Equal(lenReadingsResponse, len(raw))

	decoder := NewDecoder()
	values, err := decoder.Decode(raw)
	r.NoError(err)

	r.Equal(data.Values{
		"CH2O":        1.11,
		"CO":          4.44,
		"H2S":         7.77,
		"HCL":         11.11,
		"humidity":    32.15,
		"pressure":    44.4,
		"temperature": 12.34,
	}, values)
	r.Equal(decoder.RawResponseLength(), lenReadingsResponse)
}

func TestDecoderExt(t *testing.T) {
	r := require.New(t)

	sensorData := fourgas.DataExt{
		TemperatureRaw: 1234,
		HumidityRaw:    3215,
		AtmPressureRaw: 4440,
		GasReadings: [4]fourgas.GasReadingV1{
			{
				GasType:      gt.GasTypeCH2O,
				ValueRaw:     111,
				CurrentRaw:   222,
				ValueMgM3Raw: 333,
			},
			{
				GasType:      gt.GasTypeCO,
				ValueRaw:     444,
				CurrentRaw:   555,
				ValueMgM3Raw: 666,
			},
			{
				GasType:      gt.GasTypeH2S,
				ValueRaw:     777,
				CurrentRaw:   888,
				ValueMgM3Raw: 999,
			},
			{
				GasType:      gt.GasTypeHCl,
				ValueRaw:     1111,
				CurrentRaw:   2222,
				ValueMgM3Raw: 3333,
			},
		},
		SensorStatus: 255,
	}

	raw, err := sensorData.MarshalBinary()
	r.NoError(err)
	r.Equal(lenReadingsResponseExt, len(raw))

	decoder := NewDecoderExt()
	values, err := decoder.Decode(raw)
	r.NoError(err)

	r.Equal(data.Values{
		"CH2O":         1.11,
		"CH2O_current": 2.22,
		"CH2O_mgm3":    3.33,

		"CO":         4.44,
		"CO_current": 5.55,
		"CO_mgm3":    6.66,

		"H2S":         7.77,
		"H2S_current": 8.88,
		"H2S_mgm3":    9.99,

		"HCL":         11.11,
		"HCL_current": 22.22,
		"HCL_mgm3":    33.33,

		"humidity":    32.15,
		"pressure":    44.4,
		"temperature": 12.34,
	}, values)
	r.Equal(decoder.RawResponseLength(), lenReadingsResponseExt)
}

func TestDecoderExt2(t *testing.T) {
	r := require.New(t)

	sensorData := fourgas.DataExt2{
		TemperatureRaw: 1234,
		HumidityRaw:    3215,
		AtmPressureRaw: 4440,
		GasReadings: [4]fourgas.GasReadingV2{
			{
				GasType:      gt.GasTypeCH2O,
				ValueRaw:     1.11,
				CurrentRaw:   2.22,
				ValueMgM3Raw: 3.33,
			},
			{
				GasType:      gt.GasTypeCO,
				ValueRaw:     4.44,
				CurrentRaw:   5.55,
				ValueMgM3Raw: 6.66,
			},
			{
				GasType:      gt.GasTypeH2S,
				ValueRaw:     7.77,
				CurrentRaw:   8.88,
				ValueMgM3Raw: 9.99,
			},
			{
				GasType:      gt.GasTypeHCl,
				ValueRaw:     11.11,
				CurrentRaw:   22.22,
				ValueMgM3Raw: 33.33,
			},
		},
		SensorStatus: 255,
	}

	raw, err := sensorData.MarshalBinary()
	r.NoError(err)
	r.Equal(lenReadingsResponseExt, len(raw))

	decoder := NewDecoderExt2()
	values, err := decoder.Decode(raw)
	r.NoError(err)

	r.Equal(data.Values{
		"CH2O":         float64(float32(1.11)),
		"CH2O_current": float64(float32(2.22)),
		"CH2O_mgm3":    float64(float32(3.33)),

		"CO":         float64(float32(4.44)),
		"CO_current": float64(float32(5.55)),
		"CO_mgm3":    float64(float32(6.66)),

		"H2S":         float64(float32(7.77)),
		"H2S_current": float64(float32(8.88)),
		"H2S_mgm3":    float64(float32(9.99)),

		"HCL":         float64(float32(11.11)),
		"HCL_current": float64(float32(22.22)),
		"HCL_mgm3":    float64(float32(33.33)),

		"humidity":    32.15,
		"pressure":    44.4,
		"temperature": 12.34,
	}, values)
	r.Equal(decoder.RawResponseLength(), lenReadingsResponseExt)
}
