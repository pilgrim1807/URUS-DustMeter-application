package uruspm

import (
	"bytes"
	"encoding/binary"
	"fmt"

	"urus.city/projects/hardware/devices/data"
	"urus.city/projects/hardware/devices/helpers"
)

// Data ...
type Data struct {
	Bins                  [24]uint16
	Bin1Mtof              uint16 // Эти параметры представляют uint8 (но хранятся в uint16)
	Bin3Mtof              uint16
	Bin5Mtof              uint16
	Bin7Mtof              uint16
	SamplingPeriod        uint16
	SampleFlowRate        uint16
	Temperature           uint16
	Humidity              uint16
	PMA                   float32
	PMB                   float32
	PMC                   float32
	RejectCountGlitch     uint16
	RejectCountLongTof    uint16
	RejectCountRatio      uint16
	RejectCountOutOfRange uint16
	FanRevCount           uint16
	LaserStatus           uint16
	SerialNumber          uint32
	FirmwareVersion       uint16
	RawPM10               float32
	RawPM25               float32 // Сырой PM2.5
}

var _ data.Data = (*Data)(nil)

// GetNormalizedBin1Mtof ...
func (d *Data) GetNormalizedBin1Mtof() float64 {
	return float64(d.Bin1Mtof & 0xFF)
}

// GetNormalizedBin3Mtof ...
func (d *Data) GetNormalizedBin3Mtof() float64 {
	return float64(d.Bin3Mtof & 0xFF)
}

// GetNormalizedBin5Mtof ...
func (d *Data) GetNormalizedBin5Mtof() float64 {
	return float64(d.Bin5Mtof & 0xFF)
}

// GetNormalizedBin7Mtof ...
func (d *Data) GetNormalizedBin7Mtof() float64 {
	return float64(d.Bin7Mtof & 0xFF)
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
	return -45 + 175*(float64(d.Temperature)/65535)
}

// GetNormalizedHumidity ...
func (d *Data) GetNormalizedHumidity() float64 {
	return 100 * (float64(d.Humidity) / 65535)
}

// GetNormalizedPMA ...
func (d *Data) GetNormalizedPMA() float64 {
	// Переводим из микрограммов в миллиграммы
	return float64(d.PMA) * 1000
}

// GetNormalizedPMB ...
func (d *Data) GetNormalizedPMB() float64 {
	// Переводим из микрограммов в миллиграммы
	return float64(d.PMB) * 1000
}

// GetNormalizedPMC ...
func (d *Data) GetNormalizedPMC() float64 {
	// Переводим из микрограммов в миллиграммы
	return float64(d.PMC) * 1000
}

// GetNormalizedRejectCountGlitch ...
func (d *Data) GetNormalizedRejectCountGlitch() float64 {
	return float64(d.RejectCountGlitch)
}

// GetNormalizedRejectCountLongTof ...
func (d *Data) GetNormalizedRejectCountLongTof() float64 {
	return float64(d.RejectCountLongTof)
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

// GetNormalizedRaw10PM ...
func (d *Data) GetNormalizedRaw10PM() float64 {
	// Переводим из микрограммов в миллиграммы
	return float64(d.RawPM10) * 1000
}

// GetNormalizedRaw25PM ...
func (d *Data) GetNormalizedRaw25PM() float64 {
	// Переводим из микрограммов в миллиграммы
	return float64(d.RawPM25) * 1000
}

// UnmarshalBinary ...
func (d *Data) UnmarshalBinary(data []byte) error {

	rdr := bytes.NewBuffer(data)
	res := Data{}

	for i := 0; i < len(d.Bins); i++ {

		if err := binary.Read(rdr, binary.BigEndian, &res.Bins[i]); err != nil {
			return helpers.WrapErrWithEOF(err, "failed to read Bins[%d]", i)
		}
	}

	if err := binary.Read(rdr, binary.BigEndian, &res.Bin1Mtof); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read Bin1Mtof")
	}

	if err := binary.Read(rdr, binary.BigEndian, &res.Bin3Mtof); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read Bin3Mtof")
	}

	if err := binary.Read(rdr, binary.BigEndian, &res.Bin5Mtof); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read Bin5Mtof")
	}

	if err := binary.Read(rdr, binary.BigEndian, &res.Bin7Mtof); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read Bin7Mtof")
	}

	if err := binary.Read(rdr, binary.BigEndian, &res.SamplingPeriod); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read SamplingPeriod")
	}

	if err := binary.Read(rdr, binary.BigEndian, &res.SampleFlowRate); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read SampleFlowRate")
	}

	if err := binary.Read(rdr, binary.BigEndian, &res.Temperature); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read Temperature")
	}

	if err := binary.Read(rdr, binary.BigEndian, &res.Humidity); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read Humidity")
	}

	if err := readFloat32WordSwapped(rdr, &res.PMA); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read PMA")
	}

	if err := readFloat32WordSwapped(rdr, &res.PMB); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read PMB")
	}

	if err := readFloat32WordSwapped(rdr, &res.PMC); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read PMC")
	}

	if err := binary.Read(rdr, binary.BigEndian, &res.RejectCountGlitch); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read RejectCountGlitch")
	}

	if err := binary.Read(rdr, binary.BigEndian, &res.RejectCountLongTof); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read RejectCountLongTof")
	}

	if err := binary.Read(rdr, binary.BigEndian, &res.RejectCountRatio); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read RejectCountRatio")
	}

	if err := binary.Read(rdr, binary.BigEndian, &res.RejectCountOutOfRange); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read RejectCountOutOfRange")
	}

	if err := binary.Read(rdr, binary.BigEndian, &res.FanRevCount); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read FanRevCount")
	}

	if err := binary.Read(rdr, binary.BigEndian, &res.LaserStatus); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read LaserStatus")
	}

	if err := binary.Read(rdr, binary.BigEndian, &res.SerialNumber); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read SerialNumber")
	}

	if err := binary.Read(rdr, binary.BigEndian, &res.FirmwareVersion); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read FirmwareVersion")
	}

	if err := binary.Read(rdr, binary.BigEndian, &res.RawPM10); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read RawPM10")
	}

	if err := binary.Read(rdr, binary.BigEndian, &res.RawPM25); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read RawPM25")
	}

	*d = res

	return nil
}

// MarshalBinary ...
func (d *Data) MarshalBinary() ([]byte, error) {
	wrtr := &bytes.Buffer{}

	for i := 0; i < len(d.Bins); i++ {
		if err := binary.Write(wrtr, binary.BigEndian, d.Bins[i]); err != nil {
			return nil, helpers.WrapErrWithEOF(err, "failed to write Bins[%d]", i)
		}
	}

	if err := binary.Write(wrtr, binary.BigEndian, d.Bin1Mtof); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write Bin1Mtof")
	}

	if err := binary.Write(wrtr, binary.BigEndian, d.Bin3Mtof); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write Bin3Mtof")
	}

	if err := binary.Write(wrtr, binary.BigEndian, d.Bin5Mtof); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write Bin5Mtof")
	}

	if err := binary.Write(wrtr, binary.BigEndian, d.Bin7Mtof); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write Bin7Mtof")
	}

	if err := binary.Write(wrtr, binary.BigEndian, d.SamplingPeriod); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write SamplingPeriod")
	}

	if err := binary.Write(wrtr, binary.BigEndian, d.SampleFlowRate); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write SampleFlowRate")
	}

	if err := binary.Write(wrtr, binary.BigEndian, d.Temperature); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write Temperature")
	}

	if err := binary.Write(wrtr, binary.BigEndian, d.Humidity); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write Humidity")
	}

	if err := writeFloat32WordSwapped(wrtr, d.PMA); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write PMA")
	}

	if err := writeFloat32WordSwapped(wrtr, d.PMB); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write PMB")
	}

	if err := writeFloat32WordSwapped(wrtr, d.PMC); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write PMC")
	}

	if err := binary.Write(wrtr, binary.BigEndian, d.RejectCountGlitch); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write RejectCountGlitch")
	}

	if err := binary.Write(wrtr, binary.BigEndian, d.RejectCountLongTof); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write RejectCountLongTof")
	}

	if err := binary.Write(wrtr, binary.BigEndian, d.RejectCountRatio); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write RejectCountRatio")
	}

	if err := binary.Write(wrtr, binary.BigEndian, d.RejectCountOutOfRange); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write RejectCountOutOfRange")
	}

	if err := binary.Write(wrtr, binary.BigEndian, d.FanRevCount); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write FanRevCount")
	}

	if err := binary.Write(wrtr, binary.BigEndian, d.LaserStatus); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write LaserStatus")
	}

	if err := binary.Write(wrtr, binary.BigEndian, d.SerialNumber); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write SerialNumber")
	}

	if err := binary.Write(wrtr, binary.BigEndian, d.FirmwareVersion); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write FirmwareVersion")
	}

	if err := binary.Write(wrtr, binary.BigEndian, d.RawPM10); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write RawPM10")
	}

	if err := binary.Write(wrtr, binary.BigEndian, d.RawPM25); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write RawPM25")
	}

	return wrtr.Bytes(), nil
}

func readFloat32WordSwapped(rdr *bytes.Buffer, dest *float32) error {
	raw := make([]byte, 4)
	n, err := rdr.Read(raw)
	if err != nil {
		return err
	}
	if n != 4 {
		return fmt.Errorf("failed to read full float32: expected 4 bytes, got %d", n)
	}
	// Из [a, b, c, d] получаем [c, d, a, b]
	swapped := []byte{raw[2], raw[3], raw[0], raw[1]}
	return binary.Read(bytes.NewBuffer(swapped), binary.BigEndian, dest)
}

func writeFloat32WordSwapped(wrtr *bytes.Buffer, val float32) error {
	// Сначала запишем значение в буфер стандартным способом (big-endian)
	var buf bytes.Buffer
	if err := binary.Write(&buf, binary.BigEndian, val); err != nil {
		return err
	}
	raw := buf.Bytes() // raw = [a, b, c, d]
	// Выполняем swap: получаем [c, d, a, b]
	swapped := []byte{raw[2], raw[3], raw[0], raw[1]}
	// Записываем преобразованные байты в конечный буфер
	_, err := wrtr.Write(swapped)
	return err
}
