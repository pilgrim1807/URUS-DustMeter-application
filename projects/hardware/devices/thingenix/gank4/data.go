package gank4

import (
	"bytes"
	"encoding/binary"

	"github.com/pkg/errors"
	"github.com/samber/lo"
	"urus.city/projects/hardware/devices/data"
	"urus.city/projects/hardware/devices/helpers"
)

type Data struct {
	ResultCode        uint8
	PM1Total          int32
	PM25Total         int32
	PM10Total         int32
	StatusRegister    uint16
	PM1Average        int32
	PM25Average       int32
	PM10Average       int32
	SensorTemperature int32
	SensorHumidity    int32
	SampleFlowRate    uint16
	Bins              [24]uint16
	LaserStatus       uint16
	SamplingPeriod    uint16
}

var _ data.Data = (*Data)(nil)

// GetNormalizedResultCode ...
func (d *Data) GetNormalizedResultCode() float64 {
	return float64(d.ResultCode)
}

// GetNormalizedStatusRegister ...
func (d *Data) GetNormalizedStatusRegister() float64 {
	return float64(d.StatusRegister)
}

// GetNormalizedPM1Total ...
func (d *Data) GetNormalizedPM1Total() float64 {
	return float64(d.PM1Total)
}

// GetNormalizedPM25Total ...
func (d *Data) GetNormalizedPM25Total() float64 {
	return float64(d.PM25Total)
}

// GetNormalizedPM10Total ...
func (d *Data) GetNormalizedPM10Total() float64 {
	return float64(d.PM10Total)
}

// GetNormalizedPM1Average ...
func (d *Data) GetNormalizedPM1Average() float64 {
	return float64(d.PM1Average)
}

// GetNormalizedPM25Average ...
func (d *Data) GetNormalizedPM25Average() float64 {
	return float64(d.PM25Average)
}

// GetNormalizedPM10Average ...
func (d *Data) GetNormalizedPM10Average() float64 {
	return float64(d.PM10Average)
}

// GetNormalizedSensorTemperature ...
func (d *Data) GetNormalizedSensorTemperature() float64 {
	return float64(d.SensorTemperature) / 100
}

// GetNormalizedSensorHumidity ...
func (d *Data) GetNormalizedSensorHumidity() float64 {
	return float64(d.SensorHumidity) / 100
}

// GetNormalizedSamplingPeriod ...
func (d *Data) GetNormalizedSamplingPeriod() float64 {
	return float64(d.SamplingPeriod)
}

// GetNormalizedSampleFlowRate ...
func (d *Data) GetNormalizedSampleFlowRate() float64 {
	return float64(d.SampleFlowRate) / 100
}

// GetNormalizedLaserStatus ...
func (d *Data) GetNormalizedLaserStatus() float64 {
	return float64(d.LaserStatus)
}

// GetNormalizedBins ...
func (d *Data) GetNormalizedBins() []float64 {
	return lo.Map(d.Bins[:], func(bin uint16, _ int) float64 {
		return float64(bin)
	})
}

// UnmarshalBinary ...
func (d *Data) UnmarshalBinary(data []byte) error {
	rdr := bytes.NewBuffer(data)
	res := Data{}

	if err := binary.Read(rdr, binary.LittleEndian, &res.ResultCode); err != nil {
		return helpers.WrapErrWithEOF(err, "read ResultCode")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.PM1Total); err != nil {
		return helpers.WrapErrWithEOF(err, "read PM1Total")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.PM25Total); err != nil {
		return helpers.WrapErrWithEOF(err, "read PM25Total")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.PM10Total); err != nil {
		return helpers.WrapErrWithEOF(err, "read PM10Total")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.StatusRegister); err != nil {
		return helpers.WrapErrWithEOF(err, "read StatusRegister")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.PM1Average); err != nil {
		return helpers.WrapErrWithEOF(err, "read PM1Average")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.PM25Average); err != nil {
		return helpers.WrapErrWithEOF(err, "read PM25Average")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.PM10Average); err != nil {
		return helpers.WrapErrWithEOF(err, "read PM10Average")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.SensorTemperature); err != nil {
		return helpers.WrapErrWithEOF(err, "read SensorTemperature")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.SensorHumidity); err != nil {
		return helpers.WrapErrWithEOF(err, "read SensorHumidity")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.SampleFlowRate); err != nil {
		return helpers.WrapErrWithEOF(err, "read SampleFlowRate")
	}

	for i := 0; i < 24; i++ {
		if err := binary.Read(rdr, binary.LittleEndian, &res.Bins[i]); err != nil {
			return helpers.WrapErrWithEOF(err, "failed to read Bins[%d]", i)
		}
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.LaserStatus); err != nil {
		return helpers.WrapErrWithEOF(err, "read LaserStatus")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.SamplingPeriod); err != nil {
		return helpers.WrapErrWithEOF(err, "read SamplingPeriod")
	}

	*d = res

	return nil
}

// MarshalBinary ...
func (d *Data) MarshalBinary() ([]byte, error) {
	wrtr := &bytes.Buffer{}

	if err := binary.Write(wrtr, binary.LittleEndian, d.ResultCode); err != nil {
		return nil, errors.Wrap(err, "write ResultCode")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.PM1Total); err != nil {
		return nil, errors.Wrap(err, "write PM1Total")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.PM25Total); err != nil {
		return nil, errors.Wrap(err, "write PM25Total")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.PM10Total); err != nil {
		return nil, errors.Wrap(err, "write PM10Total")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.StatusRegister); err != nil {
		return nil, errors.Wrap(err, "write StatusRegister")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.PM1Average); err != nil {
		return nil, errors.Wrap(err, "write PM1Average")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.PM25Average); err != nil {
		return nil, errors.Wrap(err, "write PM25Average")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.PM10Average); err != nil {
		return nil, errors.Wrap(err, "write PM10Average")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.SensorTemperature); err != nil {
		return nil, errors.Wrap(err, "write SensorTemperature")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.SensorHumidity); err != nil {
		return nil, errors.Wrap(err, "write SensorHumidity")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.SampleFlowRate); err != nil {
		return nil, errors.Wrap(err, "write SampleFlowRate")
	}

	for i := 0; i < 24; i++ {
		if err := binary.Write(wrtr, binary.LittleEndian, d.Bins[i]); err != nil {
			return nil, errors.Wrapf(err, "failed to write Bins[%d]", i)
		}
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.LaserStatus); err != nil {
		return nil, errors.Wrap(err, "write LaserStatus")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.SamplingPeriod); err != nil {
		return nil, errors.Wrap(err, "write SamplingPeriod")
	}

	return wrtr.Bytes(), nil
}
