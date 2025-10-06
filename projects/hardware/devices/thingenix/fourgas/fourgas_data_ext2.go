package fourgas

import (
	"bytes"
	"encoding/binary"

	"github.com/pkg/errors"
	"github.com/samber/lo"

	"urus.city/projects/hardware/devices/data"
	"urus.city/projects/hardware/devices/helpers"
)

// DataExt2 ...
type DataExt2 struct {
	TemperatureRaw int16
	HumidityRaw    uint16
	AtmPressureRaw uint32
	GasReadings    [4]GasReadingV2
	SensorStatus   uint8
}

var _ data.Data = (*DataExt2)(nil)

// GetTemperatureNormalized returns temperature in °C
func (d *DataExt2) GetTemperatureNormalized() float64 {
	return float64(d.TemperatureRaw) / 100.0
}

// GetHumidityNormalized returns humidity in percents
func (d *DataExt2) GetHumidityNormalized() float64 {
	return float64(d.HumidityRaw) / 100.0
}

// GetAtmPressureNormalized returns pressure in Pa
func (d *DataExt2) GetAtmPressureNormalized() float64 {
	return float64(d.AtmPressureRaw) / 100.0
}

// GetGasReadings returns gas readings
func (d *DataExt2) GetGasReadings() []GasReading {
	return lo.Map(d.GasReadings[:], func(r GasReadingV2, _ int) GasReading {
		return &r
	})
}

// UnmarshalBinary ...
func (d *DataExt2) UnmarshalBinary(data []byte) error {
	rdr := bytes.NewBuffer(data)

	res := DataExt2{}

	if err := binary.Read(rdr, binary.LittleEndian, &res.TemperatureRaw); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read Temperature")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.HumidityRaw); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read Humidity")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.AtmPressureRaw); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read AtmPressure")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.SensorStatus); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read AtmPressure")
	}

	for i := range res.GasReadings {
		if err := binary.Read(rdr, binary.LittleEndian, &res.GasReadings[i].GasType); err != nil {
			return helpers.WrapErrWithEOF(err, "failed to read gas%v GasType", i)
		}

		if err := binary.Read(rdr, binary.LittleEndian, &res.GasReadings[i].ValueRaw); err != nil {
			return helpers.WrapErrWithEOF(err, "failed to read gas%v Value", i)
		}

		if err := binary.Read(rdr, binary.LittleEndian, &res.GasReadings[i].CurrentRaw); err != nil {
			return helpers.WrapErrWithEOF(err, "failed to read gas%v Current", i)
		}

		if err := binary.Read(rdr, binary.LittleEndian, &res.GasReadings[i].ValueMgM3Raw); err != nil {
			return helpers.WrapErrWithEOF(err, "failed to read gas%v Value mg/m3", i)
		}
	}

	*d = res

	return nil
}

// MarshalBinary ...
func (d *DataExt2) MarshalBinary() ([]byte, error) {
	wrtr := &bytes.Buffer{}

	if err := binary.Write(wrtr, binary.LittleEndian, d.TemperatureRaw); err != nil {
		return nil, errors.Wrapf(err, "failed to write Temperature")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.HumidityRaw); err != nil {
		return nil, errors.Wrapf(err, "failed to write Humidity")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.AtmPressureRaw); err != nil {
		return nil, errors.Wrapf(err, "failed to write AtmPressure")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.SensorStatus); err != nil {
		return nil, errors.Wrapf(err, "failed to write SensorStatus")
	}

	for i := range d.GasReadings {
		if err := binary.Write(wrtr, binary.LittleEndian, d.GasReadings[i].GasType); err != nil {
			return nil, errors.Wrapf(err, "failed to write gas%v GasType", i)
		}

		if err := binary.Write(wrtr, binary.LittleEndian, d.GasReadings[i].ValueRaw); err != nil {
			return nil, errors.Wrapf(err, "failed to write gas%v Value", i)
		}

		if err := binary.Write(wrtr, binary.LittleEndian, d.GasReadings[i].CurrentRaw); err != nil {
			return nil, errors.Wrapf(err, "failed to write gas%v Current", i)
		}

		if err := binary.Write(wrtr, binary.LittleEndian, d.GasReadings[i].ValueMgM3Raw); err != nil {
			return nil, errors.Wrapf(err, "failed to write gas%v ValueMgM3Raw", i)
		}
	}

	return wrtr.Bytes(), nil
}
