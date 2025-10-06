package davisws

import (
	"bytes"
	"encoding/binary"

	"github.com/pkg/errors"

	"urus.city/projects/hardware/devices/data"
	"urus.city/projects/hardware/devices/helpers"
)

// Data ...
type Data struct {
	Pressure               uint32 // Pa
	IndoorTemperatureRaw   int16  // °C * 100
	IndoorHumidity         uint8  // RH%
	TemperatureRaw         int16  // °C * 100
	Humidity               uint8  // RH%
	WindDirection          uint16 // deg
	WindSpeedRaw           uint16 // m/s * 10
	Avg10minWindSpeedRaw   uint16 // m/s * 10
	Avg2minWindSpeedRaw    uint16 // m/s * 10
	Gust10minWindSpeedRaw  uint16 // m/s * 10
	Gust10minWindDirection uint16 // deg
	RainRateRaw            uint16 // mm/h * 10
}

var _ data.Data = (*Data)(nil)

// GetIndoorTemperatureNormalized returns it in °C
func (d *Data) GetIndoorTemperatureNormalized() float64 {
	return float64(d.IndoorTemperatureRaw) / 100
}

// GetTemperatureNormalized returns it in °C
func (d *Data) GetTemperatureNormalized() float64 {
	return float64(d.TemperatureRaw) / 100
}

// GetWindSpeedNormalized returns it in m/s
func (d *Data) GetWindSpeedNormalized() float64 {
	return float64(d.WindSpeedRaw) / 10
}

// GetAvg10minWindSpeedNormalized returns it in m/s
func (d *Data) GetAvg10minWindSpeedNormalized() float64 {
	return float64(d.Avg10minWindSpeedRaw) / 10
}

// GetAvg2minWindSpeedNormalized returns it in m/s
func (d *Data) GetAvg2minWindSpeedNormalized() float64 {
	return float64(d.Avg2minWindSpeedRaw) / 10
}

// GetGust10minWindSpeedNormalized returns it in m/s
func (d *Data) GetGust10minWindSpeedNormalized() float64 {
	return float64(d.Gust10minWindSpeedRaw) / 10
}

// GetRainRateNormalized returns it in mm/h
func (d *Data) GetRainRateNormalized() float64 {
	return float64(d.RainRateRaw) / 10
}

// UnmarshalBinary ...
func (d *Data) UnmarshalBinary(data []byte) error {
	rdr := bytes.NewBuffer(data)

	res := Data{}

	if err := binary.Read(rdr, binary.LittleEndian, &res.Pressure); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read Pressure")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.IndoorTemperatureRaw); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read IndoorTemperature")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.IndoorHumidity); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read IndoorHumidity")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.TemperatureRaw); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read Temperature")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.Humidity); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read Humidity")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.WindDirection); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read WindDirection")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.WindSpeedRaw); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read WindSpeed")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.Avg10minWindSpeedRaw); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read Avg10minWindSpeed")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.Avg2minWindSpeedRaw); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read Avg2minWindSpeed")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.Gust10minWindSpeedRaw); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read Gust10minWindSpeed")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.Gust10minWindDirection); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read Gust10minWindDirection")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.RainRateRaw); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read RainRate")
	}

	*d = res

	return nil
}

// MarshalBinary ...
func (d *Data) MarshalBinary() ([]byte, error) {
	wrtr := &bytes.Buffer{}

	if err := binary.Write(wrtr, binary.LittleEndian, &d.Pressure); err != nil {
		return nil, errors.Wrapf(err, "failed to write Pressure")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, &d.IndoorTemperatureRaw); err != nil {
		return nil, errors.Wrapf(err, "failed to write IndoorTemperature")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, &d.IndoorHumidity); err != nil {
		return nil, errors.Wrapf(err, "failed to write IndoorHumidity")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, &d.TemperatureRaw); err != nil {
		return nil, errors.Wrapf(err, "failed to write Temperature")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, &d.Humidity); err != nil {
		return nil, errors.Wrapf(err, "failed to write Humidity")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, &d.WindDirection); err != nil {
		return nil, errors.Wrapf(err, "failed to write WindDirection")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, &d.WindSpeedRaw); err != nil {
		return nil, errors.Wrapf(err, "failed to write WindSpeed")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, &d.Avg10minWindSpeedRaw); err != nil {
		return nil, errors.Wrapf(err, "failed to write Avg10minWindSpeed")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, &d.Avg2minWindSpeedRaw); err != nil {
		return nil, errors.Wrapf(err, "failed to write Avg2minWindSpeed")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, &d.Gust10minWindSpeedRaw); err != nil {
		return nil, errors.Wrapf(err, "failed to write Gust10minWindSpeed")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, &d.Gust10minWindDirection); err != nil {
		return nil, errors.Wrapf(err, "failed to write Gust10minWindDirection")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, &d.RainRateRaw); err != nil {
		return nil, errors.Wrapf(err, "failed to write RainRate")
	}

	return wrtr.Bytes(), nil
}
