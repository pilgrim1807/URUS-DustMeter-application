package airxd

import (
	"bytes"
	"encoding/binary"

	"github.com/pkg/errors"
	"urus.city/projects/hardware/devices/data"
	"urus.city/projects/hardware/devices/helpers"
)

// Data represents the data provided by the hub's internal sensors
type Data struct {
	Counts                        [24]uint16 // 24 bins with counts
	SamplingPeriodRaw             uint16     // seconds * 100
	SampleFlowRateRaw             uint16     // ml/s * 100
	TemperatureRaw                int16      // C * 100
	HumidityRaw                   uint16     // % * 100
	PMASizeRaw                    uint32     // PM1,    mug/m3 * 100
	PMBSizeRaw                    uint32     // PM2.5,  mug/m3 * 100
	PMCSizeRaw                    uint32     // PM4.25, mug/m3 * 100
	PMDSizeRaw                    uint32     // PM10,   mug/m3 * 100
	TotalSuspendedParticulatesRaw uint32     // mug/m3 * 100
	SupplyVoltageRaw              uint16     // mV
	LaserCurrentRaw               uint16     // mA
	FanCurrentRaw                 uint16     // mA
	Status                        uint16
}

var _ data.Data = (*Data)(nil)

// GetSamplingPeriodNormalized returns sampling period in seconds
func (d *Data) GetSamplingPeriodNormalized() float64 {
	return float64(d.SamplingPeriodRaw) / 100.0
}

// GetSampleFlowRateNormalized returns sample flow rate in ml/s
func (d *Data) GetSampleFlowRateNormalized() float64 {
	return float64(d.SampleFlowRateRaw) / 100.0
}

// GetTemperatureNormalized returns temperature in °C
func (d *Data) GetTemperatureNormalized() float64 {
	return float64(d.TemperatureRaw) / 100.0
}

// GetHumidityNormalized returns humidity in %
func (d *Data) GetHumidityNormalized() float64 {
	return float64(d.HumidityRaw) / 100.0
}

// GetPMASizeNormalized returns PM1 in mug/m3
func (d *Data) GetPMASizeNormalized() float64 {
	return float64(d.PMASizeRaw) / 100.0
}

// GetPMBSizeNormalized returns PM2.5 in mug/m3
func (d *Data) GetPMBSizeNormalized() float64 {
	return float64(d.PMBSizeRaw) / 100.0
}

// GetPMCSizeNormalized returns PM4.5 in mug/m3
func (d *Data) GetPMCSizeNormalized() float64 {
	return float64(d.PMCSizeRaw) / 100.0
}

// GetPMDSizeNormalized returns PM10 in mug/m3
func (d *Data) GetPMDSizeNormalized() float64 {
	return float64(d.PMDSizeRaw) / 100.0
}

// GetTotalSuspendedParticulatesNormalized returns in mug/m3
func (d *Data) GetTotalSuspendedParticulatesNormalized() float64 {
	return float64(d.TotalSuspendedParticulatesRaw) / 100.0
}

// GetSupplyVoltageNormalized returns supply voltage in V
func (d *Data) GetSupplyVoltageNormalized() float64 {
	return float64(d.SupplyVoltageRaw) / 1000.0
}

// GetLaserCurrentNormalized laser current in mA
func (d *Data) GetLaserCurrentNormalized() float64 {
	return float64(d.LaserCurrentRaw)
}

// GetFanCurrentNormalized fan current in mA
func (d *Data) GetFanCurrentNormalized() float64 {
	return float64(d.FanCurrentRaw)
}

// UnmarshalBinary ...
func (d *Data) UnmarshalBinary(data []byte) error {
	rdr := bytes.NewBuffer(data)

	res := Data{}

	for i := range res.Counts {
		if err := binary.Read(rdr, binary.LittleEndian, &res.Counts[i]); err != nil {
			return helpers.WrapErrWithEOF(err, "failed to read Counts[%v]", i)
		}
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.SamplingPeriodRaw); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read SamplingPeriod")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.SampleFlowRateRaw); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read SampleFlowRate")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.TemperatureRaw); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read SensorTemperature")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.HumidityRaw); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read SensorHumidity")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.PMASizeRaw); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read PMASize")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.PMBSizeRaw); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read PMBSize")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.PMCSizeRaw); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read PMCSize")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.PMDSizeRaw); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read PMDSize")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.TotalSuspendedParticulatesRaw); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read TotalSuspendedParticulates")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.SupplyVoltageRaw); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read SupplyVoltage")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.LaserCurrentRaw); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read LaserCurrent")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.FanCurrentRaw); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read FanCurrent")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.Status); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read Status")
	}

	*d = res

	return nil
}

// MarshalBinary ...
func (d *Data) MarshalBinary() ([]byte, error) {
	wrtr := &bytes.Buffer{}

	for i := range d.Counts {
		if err := binary.Write(wrtr, binary.LittleEndian, d.Counts[i]); err != nil {
			return nil, errors.Wrapf(err, "failed to write Counts[%v]", i)
		}
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.SamplingPeriodRaw); err != nil {
		return nil, errors.Wrapf(err, "failed to write SamplingPeriod")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.SampleFlowRateRaw); err != nil {
		return nil, errors.Wrapf(err, "failed to write SampleFlowRate")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.TemperatureRaw); err != nil {
		return nil, errors.Wrapf(err, "failed to write SensorTemperature")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.HumidityRaw); err != nil {
		return nil, errors.Wrapf(err, "failed to write SensorHumidity")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.PMASizeRaw); err != nil {
		return nil, errors.Wrapf(err, "failed to write PMASize")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.PMBSizeRaw); err != nil {
		return nil, errors.Wrapf(err, "failed to write PMBSize")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.PMCSizeRaw); err != nil {
		return nil, errors.Wrapf(err, "failed to write PMCSize")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.PMDSizeRaw); err != nil {
		return nil, errors.Wrapf(err, "failed to write PMDSize")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.TotalSuspendedParticulatesRaw); err != nil {
		return nil, errors.Wrapf(err, "failed to write TotalSuspendedParticulates")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.SupplyVoltageRaw); err != nil {
		return nil, errors.Wrapf(err, "failed to write SupplyVoltage")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.LaserCurrentRaw); err != nil {
		return nil, errors.Wrapf(err, "failed to write LaserCurrent")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.FanCurrentRaw); err != nil {
		return nil, errors.Wrapf(err, "failed to write FanCurrent")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.Status); err != nil {
		return nil, errors.Wrapf(err, "failed to write Status")
	}

	return wrtr.Bytes(), nil
}
