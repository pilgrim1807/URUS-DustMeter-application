package tx8005

import (
	"bytes"
	"encoding/binary"
	"fmt"

	"github.com/pkg/errors"
	"golang.org/x/exp/utf8string"
	"urus.city/projects/hardware/devices/data"
	"urus.city/projects/hardware/devices/helpers"
)

// FirmwareVersion ...
type FirmwareVersion struct {
	Major uint16
	Minor uint16
	Patch uint16
}

// String ...
func (ver *FirmwareVersion) String() string {
	return fmt.Sprintf("%d.%d.%d", ver.Major, ver.Minor, ver.Patch)
}

// Data ...
type Data struct {
	ProductTXNumber                 uint16
	FirmwareVersion                 FirmwareVersion
	SerialNumber                    string
	Bins                            [24]uint16
	SamplingPeriod                  uint16
	SampleFlowRate                  uint16
	SensorTemperature               uint16
	SensorHumidity                  uint16
	PMSizeA                         float32
	PMSizeB                         float32
	PMSizeC                         float32
	PMSizeD                         float32
	TotalSuspendedParticles         float32
	PMAverageA1                     float32
	PMAverageB1                     float32
	PMAverageC1                     float32
	PMAverageD1                     float32
	TotalSuspendedParticlesAverage1 float32
	PMAverageA2                     float32
	PMAverageB2                     float32
	PMAverageC2                     float32
	PMAverageD2                     float32
	TotalSuspendedParticlesAverage2 float32
	AirXDSupplyVoltage              uint16
	LaserCurrent                    uint16
	FanCurrent                      uint16
	StatusRegister                  uint16
}

var _ data.Data = (*Data)(nil)

// GetNormalizedSamplingPeriod ...
func (d *Data) GetNormalizedSamplingPeriod() float64 {
	return float64(d.SamplingPeriod)
}

// GetNormalizedSampleFlowRate ...
func (d *Data) GetNormalizedSampleFlowRate() float64 {
	return float64(d.SampleFlowRate)
}

// GetNormalizedSensorTemperature ...
func (d *Data) GetNormalizedSensorTemperature() float64 {
	return float64(d.SensorTemperature) / 100
}

// GetNormalizedSensorHumidity ...
func (d *Data) GetNormalizedSensorHumidity() float64 {
	return float64(d.SensorHumidity)
}

// GetNormalizedPMSizeA ...
func (d *Data) GetNormalizedPMSizeA() float64 {
	return float64(d.PMSizeA)
}

// GetNormalizedPMSizeB ...
func (d *Data) GetNormalizedPMSizeB() float64 {
	return float64(d.PMSizeB)
}

// GetNormalizedPMSizeC ...
func (d *Data) GetNormalizedPMSizeC() float64 {
	return float64(d.PMSizeC)
}

// GetNormalizedPMSizeD ...
func (d *Data) GetNormalizedPMSizeD() float64 {
	return float64(d.PMSizeD)
}

// GetNormalizedTotalSuspendedParticles ...
func (d *Data) GetNormalizedTotalSuspendedParticles() float64 {
	return float64(d.TotalSuspendedParticles)
}

// GetNormalizedPMAverageA1 ...
func (d *Data) GetNormalizedPMAverageA1() float64 {
	return float64(d.PMAverageA1)
}

// GetNormalizedPMAverageB1 ...
func (d *Data) GetNormalizedPMAverageB1() float64 {
	return float64(d.PMAverageB1)
}

// GetNormalizedPMAverageC1 ...
func (d *Data) GetNormalizedPMAverageC1() float64 {
	return float64(d.PMAverageC1)
}

// GetNormalizedPMAverageD1 ...
func (d *Data) GetNormalizedPMAverageD1() float64 {
	return float64(d.PMAverageD1)
}

// GetNormalizedTotalSuspendedParticlesAverage1 ...
func (d *Data) GetNormalizedTotalSuspendedParticlesAverage1() float64 {
	return float64(d.TotalSuspendedParticlesAverage1)
}

// GetNormalizedPMAverageA2 ...
func (d *Data) GetNormalizedPMAverageA2() float64 {
	return float64(d.PMAverageA2)
}

// GetNormalizedPMAverageB2 ...
func (d *Data) GetNormalizedPMAverageB2() float64 {
	return float64(d.PMAverageB2)
}

// GetNormalizedPMAverageC2 ...
func (d *Data) GetNormalizedPMAverageC2() float64 {
	return float64(d.PMAverageC2)
}

// GetNormalizedPMAverageD2 ...
func (d *Data) GetNormalizedPMAverageD2() float64 {
	return float64(d.PMAverageD2)
}

// GetNormalizedTotalSuspendedParticlesAverage2 ...
func (d *Data) GetNormalizedTotalSuspendedParticlesAverage2() float64 {
	return float64(d.TotalSuspendedParticlesAverage2)
}

// GetNormalizedSupplyVoltage ...
func (d *Data) GetNormalizedSupplyVoltage() float64 {
	return float64(d.AirXDSupplyVoltage) / 1000
}

// GetNormalizedStatusRegister ...
func (d *Data) GetNormalizedStatusRegister() float64 {
	return float64(d.StatusRegister)
}

// GetNormalizedLaserCurrent ...
func (d *Data) GetNormalizedLaserCurrent() float64 {
	return float64(d.LaserCurrent)
}

// GetNormalizedFanCurrent ...
func (d *Data) GetNormalizedFanCurrent() float64 {
	return float64(d.FanCurrent)
}

// UnmarshalBinary ...
func (d *Data) UnmarshalBinary(data []byte) error {
	rdr := bytes.NewBuffer(data)
	res := Data{}

	if err := binary.Read(rdr, binary.BigEndian, &res.ProductTXNumber); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read ProductTXNumber")
	}

	if res.ProductTXNumber != 8005 {
		return errors.New("invalid device id")
	}

	if err := binary.Read(rdr, binary.BigEndian, &res.FirmwareVersion.Major); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read FirmwareVersion.Major")
	}

	if err := binary.Read(rdr, binary.BigEndian, &res.FirmwareVersion.Minor); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read FirmwareVersion.Minor")
	}

	if err := binary.Read(rdr, binary.BigEndian, &res.FirmwareVersion.Patch); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read FirmwareVersion.Patch")
	}

	if err := readString(rdr, 10, &res.SerialNumber); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read SerialNumber")
	}

	for i := 0; i < 24; i++ {
		if err := binary.Read(rdr, binary.BigEndian, &res.Bins[i]); err != nil {
			return helpers.WrapErrWithEOF(err, "failed to read Bins[%v]", i)
		}
	}

	if err := binary.Read(rdr, binary.BigEndian, &res.SamplingPeriod); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read SamplingPeriod")
	}

	if err := binary.Read(rdr, binary.BigEndian, &res.SampleFlowRate); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read SampleFlowRate")
	}

	if err := binary.Read(rdr, binary.BigEndian, &res.SensorTemperature); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read SensorTemperature")
	}

	if err := binary.Read(rdr, binary.BigEndian, &res.SensorHumidity); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read SensorHumidity")
	}

	if err := readFloat32(rdr, &res.PMSizeA); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read PMSizeA")
	}

	if err := readFloat32(rdr, &res.PMSizeB); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read PMSizeB")
	}

	if err := readFloat32(rdr, &res.PMSizeC); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read PMSizeC")
	}

	if err := readFloat32(rdr, &res.PMSizeD); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read PMSizeD")
	}

	if err := readFloat32(rdr, &res.TotalSuspendedParticles); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read TotalSuspendedParticles")
	}

	if err := readFloat32(rdr, &res.PMAverageA1); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read PMAverageA1")
	}

	if err := readFloat32(rdr, &res.PMAverageB1); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read PMAverageB1")
	}

	if err := readFloat32(rdr, &res.PMAverageC1); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read PMAverageC1")
	}

	if err := readFloat32(rdr, &res.PMAverageD1); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read PMAverageD1")
	}

	if err := readFloat32(rdr, &res.TotalSuspendedParticlesAverage1); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read TotalSuspendedParticlesAverage1")
	}

	if err := readFloat32(rdr, &res.PMAverageA2); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read PMAverageA2")
	}

	if err := readFloat32(rdr, &res.PMAverageB2); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read PMAverageB2")
	}

	if err := readFloat32(rdr, &res.PMAverageC2); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read PMAverageC2")
	}

	if err := readFloat32(rdr, &res.PMAverageD2); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read PMAverageD2")
	}

	if err := readFloat32(rdr, &res.TotalSuspendedParticlesAverage2); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read TotalSuspendedParticlesAverage2")
	}

	if err := binary.Read(rdr, binary.BigEndian, &res.AirXDSupplyVoltage); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read AirXDSupplyVoltage")
	}

	if err := binary.Read(rdr, binary.BigEndian, &res.LaserCurrent); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read LaserCurrent")
	}

	if err := binary.Read(rdr, binary.BigEndian, &res.FanCurrent); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read FanCurrent")
	}

	if err := binary.Read(rdr, binary.BigEndian, &res.StatusRegister); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read StatusRegister")
	}

	*d = res

	return nil
}

// MarshalBinary ...
func (d *Data) MarshalBinary() ([]byte, error) {
	wrtr := &bytes.Buffer{}

	if err := binary.Write(wrtr, binary.BigEndian, d.ProductTXNumber); err != nil {
		return nil, errors.Wrap(err, "failed to write ProductTXNumber")
	}

	if err := binary.Write(wrtr, binary.BigEndian, d.FirmwareVersion.Major); err != nil {
		return nil, errors.Wrap(err, "failed to write FirmwareVersion.Major")
	}

	if err := binary.Write(wrtr, binary.BigEndian, d.FirmwareVersion.Minor); err != nil {
		return nil, errors.Wrap(err, "failed to write FirmwareVersion.Minor")
	}

	if err := binary.Write(wrtr, binary.BigEndian, d.FirmwareVersion.Patch); err != nil {
		return nil, errors.Wrap(err, "failed to write FirmwareVersion.Patch")
	}

	if !utf8string.NewString(d.SerialNumber).IsASCII() {
		return nil, errors.New("serial number must be ASCII string")
	}

	if len(d.SerialNumber) != 10 {
		return nil, errors.New("serial number must be 10 bytes long")
	}

	if err := writeString(wrtr, d.SerialNumber); err != nil {
		return nil, errors.Wrap(err, "failed to write SerialNumber")
	}

	for i := 0; i < 24; i++ {
		if err := binary.Write(wrtr, binary.BigEndian, d.Bins[i]); err != nil {
			return nil, errors.Wrapf(err, "failed to write Bins[%v]", i)
		}
	}

	if err := binary.Write(wrtr, binary.BigEndian, d.SamplingPeriod); err != nil {
		return nil, errors.Wrap(err, "failed to write SamplingPeriod")
	}

	if err := binary.Write(wrtr, binary.BigEndian, d.SampleFlowRate); err != nil {
		return nil, errors.Wrap(err, "failed to write SampleFlowRate")
	}

	if err := binary.Write(wrtr, binary.BigEndian, d.SensorTemperature); err != nil {
		return nil, errors.Wrap(err, "failed to write SensorTemperature")
	}

	if err := binary.Write(wrtr, binary.BigEndian, d.SensorHumidity); err != nil {
		return nil, errors.Wrap(err, "failed to write SensorHumidity")
	}

	if err := writeFloat32(wrtr, d.PMSizeA); err != nil {
		return nil, errors.Wrap(err, "failed to write PMSizeA")
	}

	if err := writeFloat32(wrtr, d.PMSizeB); err != nil {
		return nil, errors.Wrap(err, "failed to write PMSizeB")
	}

	if err := writeFloat32(wrtr, d.PMSizeC); err != nil {
		return nil, errors.Wrap(err, "failed to write PMSizeC")
	}

	if err := writeFloat32(wrtr, d.PMSizeD); err != nil {
		return nil, errors.Wrap(err, "failed to write PMSizeD")
	}

	if err := writeFloat32(wrtr, d.TotalSuspendedParticles); err != nil {
		return nil, errors.Wrap(err, "failed to write TotalSuspendedParticles")
	}

	if err := writeFloat32(wrtr, d.PMAverageA1); err != nil {
		return nil, errors.Wrap(err, "failed to write PMAverageA1")
	}

	if err := writeFloat32(wrtr, d.PMAverageB1); err != nil {
		return nil, errors.Wrap(err, "failed to write PMAverageB1")
	}

	if err := writeFloat32(wrtr, d.PMAverageC1); err != nil {
		return nil, errors.Wrap(err, "failed to write PMAverageC1")
	}

	if err := writeFloat32(wrtr, d.PMAverageD1); err != nil {
		return nil, errors.Wrap(err, "failed to write PMAverageD1")
	}

	if err := writeFloat32(wrtr, d.TotalSuspendedParticlesAverage1); err != nil {
		return nil, errors.Wrap(err, "failed to write TotalSuspendedParticlesAverage1")
	}

	if err := writeFloat32(wrtr, d.PMAverageA2); err != nil {
		return nil, errors.Wrap(err, "failed to write PMAverageA2")
	}

	if err := writeFloat32(wrtr, d.PMAverageB2); err != nil {
		return nil, errors.Wrap(err, "failed to write PMAverageB2")
	}

	if err := writeFloat32(wrtr, d.PMAverageC2); err != nil {
		return nil, errors.Wrap(err, "failed to write PMAverageC2")
	}

	if err := writeFloat32(wrtr, d.PMAverageD2); err != nil {
		return nil, errors.Wrap(err, "failed to write PMAverageD2")
	}

	if err := writeFloat32(wrtr, d.TotalSuspendedParticlesAverage2); err != nil {
		return nil, errors.Wrap(err, "failed to write TotalSuspendedParticlesAverage2")
	}

	if err := binary.Write(wrtr, binary.BigEndian, d.AirXDSupplyVoltage); err != nil {
		return nil, errors.Wrap(err, "failed to write AirXDSupplyVoltage")
	}

	if err := binary.Write(wrtr, binary.BigEndian, d.LaserCurrent); err != nil {
		return nil, errors.Wrap(err, "failed to write LaserCurrent")
	}

	if err := binary.Write(wrtr, binary.BigEndian, d.FanCurrent); err != nil {
		return nil, errors.Wrap(err, "failed to write FanCurrent")
	}

	if err := binary.Write(wrtr, binary.BigEndian, d.StatusRegister); err != nil {
		return nil, errors.Wrap(err, "failed to write StatusRegister")
	}

	return wrtr.Bytes(), nil
}
