package dust

import (
	"bytes"
	"encoding/binary"

	"github.com/pkg/errors"
	"github.com/samber/lo"
	"urus.city/projects/hardware/devices/helpers"
)

// Data used to decode/encode raw data from the thingenix dust sensor.
type Data struct {
	StatusCode            uint8
	Bins                  [24]uint16
	Bin1MToF              uint8
	Bin3MToF              uint8
	Bin5MToF              uint8
	Bin7MToF              uint8
	SamplingPeriod        uint16
	SampleFlowRate        uint16
	Temperature           uint16
	Humidity              uint16
	PM1                   float32
	PM25                  float32
	PM10                  float32
	RejectCountGlitch     uint16
	RejectCountTOF        uint16
	RejectCountRatio      uint16
	RejectCountOutOfRange uint16
	FanRevCount           uint16
	LaserStatus           uint16
}

// GetNormalizedStatusCode ...
func (d *Data) GetNormalizedStatusCode() float64 {
	return float64(d.StatusCode)
}

// GetNormalizedBins ...
func (d *Data) GetNormalizedBins() []float64 {
	return lo.Map(d.Bins[:], func(bin uint16, _ int) float64 {
		return float64(bin)
	})
}

// GetNormalizedBin1MToF ...
func (d *Data) GetNormalizedBin1MToF() float64 {
	return float64(d.Bin1MToF)
}

// GetNormalizedBin3MToF ...
func (d *Data) GetNormalizedBin3MToF() float64 {
	return float64(d.Bin3MToF)
}

// GetNormalizedBin5MToF ...
func (d *Data) GetNormalizedBin5MToF() float64 {
	return float64(d.Bin5MToF)
}

// GetNormalizedBin7MToF ...
func (d *Data) GetNormalizedBin7MToF() float64 {
	return float64(d.Bin7MToF)
}

// GetNormalizedSamplingPeriod ...
func (d *Data) GetNormalizedSamplingPeriod() float64 {
	return float64(d.SamplingPeriod)
}

// GetNormalizedSampleFlowRate ...
func (d *Data) GetNormalizedSampleFlowRate() float64 {
	return float64(d.SampleFlowRate)
}

// GetNormalizedTemperature ...
func (d *Data) GetNormalizedTemperature() float64 {
	return float64(d.Temperature) / 10
}

// GetNormalizedHumidity ...
func (d *Data) GetNormalizedHumidity() float64 {
	return float64(d.Humidity) / 10
}

// GetNormalizedPM1 ...
func (d *Data) GetNormalizedPM1() float64 {
	return float64(d.PM1)
}

// GetNormalizedPM25 ...
func (d *Data) GetNormalizedPM25() float64 {
	return float64(d.PM25)
}

// GetNormalizedPM10 ...
func (d *Data) GetNormalizedPM10() float64 {
	return float64(d.PM10)
}

// GetNormalizedRejectCountGlitch ...
func (d *Data) GetNormalizedRejectCountGlitch() float64 {
	return float64(d.RejectCountGlitch)
}

// GetNormalizedRejectCountTOF ...
func (d *Data) GetNormalizedRejectCountTOF() float64 {
	return float64(d.RejectCountTOF)
}

// GetNormalizedRejectCountRatio ...
func (d *Data) GetNormalizedRejectCountRatio() float64 {
	return float64(d.RejectCountRatio)
}

// GetNormalizedRejectCountOutOfRange ...
func (d *Data) GetNormalizedRejectCountOutOfRange() float64 {
	return float64(d.RejectCountOutOfRange)
}

// GetNormalizedFanRevCount ...
func (d *Data) GetNormalizedFanRevCount() float64 {
	return float64(d.FanRevCount)
}

// GetNormalizedLaserStatus ...
func (d *Data) GetNormalizedLaserStatus() float64 {
	return float64(d.LaserStatus)
}

// UnmarshalBinary ...
func (d *Data) UnmarshalBinary(data []byte) error {
	rdr := bytes.NewReader(data)

	res := Data{}

	if err := binary.Read(rdr, binary.LittleEndian, &res.StatusCode); err != nil {
		return helpers.WrapErrWithEOF(err, "read StatusCode")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.Bins); err != nil {
		return helpers.WrapErrWithEOF(err, "read Bins")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.Bin1MToF); err != nil {
		return helpers.WrapErrWithEOF(err, "read Bin1MToF")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.Bin3MToF); err != nil {
		return helpers.WrapErrWithEOF(err, "read Bin3MToF")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.Bin5MToF); err != nil {
		return helpers.WrapErrWithEOF(err, "read Bin5MToF")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.Bin7MToF); err != nil {
		return helpers.WrapErrWithEOF(err, "read Bin7MToF")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.SamplingPeriod); err != nil {
		return helpers.WrapErrWithEOF(err, "read SamplingPeriod")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.SampleFlowRate); err != nil {
		return helpers.WrapErrWithEOF(err, "read SampleFlowRate")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.Temperature); err != nil {
		return helpers.WrapErrWithEOF(err, "read Temperature")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.Humidity); err != nil {
		return helpers.WrapErrWithEOF(err, "read Humidity")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.PM1); err != nil {
		return helpers.WrapErrWithEOF(err, "read PM1")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.PM25); err != nil {
		return helpers.WrapErrWithEOF(err, "read PM25")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.PM10); err != nil {
		return helpers.WrapErrWithEOF(err, "read PM10")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.RejectCountGlitch); err != nil {
		return helpers.WrapErrWithEOF(err, "read RejectCountGlitch")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.RejectCountTOF); err != nil {
		return helpers.WrapErrWithEOF(err, "read RejectCountTOF")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.RejectCountRatio); err != nil {
		return helpers.WrapErrWithEOF(err, "read RejectCountRatio")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.RejectCountOutOfRange); err != nil {
		return helpers.WrapErrWithEOF(err, "read RejectCountOutOfRange")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.FanRevCount); err != nil {
		return helpers.WrapErrWithEOF(err, "read FanRevCount")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.LaserStatus); err != nil {
		return helpers.WrapErrWithEOF(err, "read LaserStatus")
	}

	*d = res

	return nil
}

// MarshalBinary ...
func (d *Data) MarshalBinary() ([]byte, error) {
	wrtr := &bytes.Buffer{}

	if err := binary.Write(wrtr, binary.LittleEndian, d.StatusCode); err != nil {
		return nil, errors.Wrap(err, "write StatusCode")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.Bins); err != nil {
		return nil, errors.Wrap(err, "write Bins")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.Bin1MToF); err != nil {
		return nil, errors.Wrap(err, "write Bin1MToF")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.Bin3MToF); err != nil {
		return nil, errors.Wrap(err, "write Bin3MToF")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.Bin5MToF); err != nil {
		return nil, errors.Wrap(err, "write Bin5MToF")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.Bin7MToF); err != nil {
		return nil, errors.Wrap(err, "write Bin7MToF")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.SamplingPeriod); err != nil {
		return nil, errors.Wrap(err, "write SamplingPeriod")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.SampleFlowRate); err != nil {
		return nil, errors.Wrap(err, "write SampleFlowRate")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.Temperature); err != nil {
		return nil, errors.Wrap(err, "write Temperature")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.Humidity); err != nil {
		return nil, errors.Wrap(err, "write Humidity")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.PM1); err != nil {
		return nil, errors.Wrap(err, "write PM1")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.PM25); err != nil {
		return nil, errors.Wrap(err, "write PM25")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.PM10); err != nil {
		return nil, errors.Wrap(err, "write PM10")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.RejectCountGlitch); err != nil {
		return nil, errors.Wrap(err, "write RejectCountGlitch")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.RejectCountTOF); err != nil {
		return nil, errors.Wrap(err, "write RejectCountTOF")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.RejectCountRatio); err != nil {
		return nil, errors.Wrap(err, "write RejectCountRatio")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.RejectCountOutOfRange); err != nil {
		return nil, errors.Wrap(err, "write RejectCountOutOfRange")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.FanRevCount); err != nil {
		return nil, errors.Wrap(err, "write FanRevCount")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.LaserStatus); err != nil {
		return nil, errors.Wrap(err, "write LaserStatus")
	}

	return wrtr.Bytes(), nil
}
