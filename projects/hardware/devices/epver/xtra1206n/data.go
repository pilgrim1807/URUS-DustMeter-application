package xtra1206n

import (
	"bytes"
	"encoding/binary"

	"github.com/pkg/errors"
	"urus.city/projects/hardware/devices/data"
	"urus.city/projects/hardware/devices/helpers"
)

// RatedData contains data from group of input registers starting at 0x3000 address.
type RatedData struct {
	// Rated Data
	PVArrayVoltage         int16
	PVArrayCurrent         int16
	PVArrayPower           uint32
	BatteryVoltage         int16
	BatteryChargingCurrent int16
	BatteryChargingPower   uint32
	ChargingMode           int16
	OutputLoadCurrent      int16
}

var _ data.Data = (*RatedData)(nil)

// GetNormalizedPVArrayVoltage ...
func (d *RatedData) GetNormalizedPVArrayVoltage() float64 {
	return float64(d.PVArrayVoltage) / 100
}

// GetNormalizedPVArrayCurrent ...
func (d *RatedData) GetNormalizedPVArrayCurrent() float64 {
	return float64(d.PVArrayCurrent)
}

// GetNormalizedPVArrayPower ...
func (d *RatedData) GetNormalizedPVArrayPower() float64 {
	return float64(d.PVArrayPower)
}

// GetNormalizedBatteryVoltage ...
func (d *RatedData) GetNormalizedBatteryVoltage() float64 {
	return float64(d.BatteryVoltage) / 100
}

// GetNormalizedBatteryChargingCurrent ...
func (d *RatedData) GetNormalizedBatteryChargingCurrent() float64 {
	return float64(d.BatteryChargingCurrent)
}

// GetNormalizedBatteryChargingPower ...
func (d *RatedData) GetNormalizedBatteryChargingPower() float64 {
	return float64(d.BatteryChargingPower)
}

// GetNormalizedChargingMode ...
func (d *RatedData) GetNormalizedChargingMode() float64 {
	return float64(d.ChargingMode)
}

// GetNormalizedRatedOutputLoadCurrent ...
func (d *RatedData) GetNormalizedRatedOutputLoadCurrent() float64 {
	return float64(d.OutputLoadCurrent)
}

// UnmarshalBinary ...
func (d *RatedData) UnmarshalBinary(data []byte) error {
	rdr := bytes.NewBuffer(data)
	res := RatedData{}

	if err := binary.Read(rdr, binary.BigEndian, &res.PVArrayVoltage); err != nil {
		return helpers.WrapErrWithEOF(err, "read PVArrayVoltage")
	}

	if err := binary.Read(rdr, binary.BigEndian, &res.PVArrayCurrent); err != nil {
		return helpers.WrapErrWithEOF(err, "read PVArrayCurrent")
	}

	if err := readUInt32(rdr, &res.PVArrayPower); err != nil {
		return helpers.WrapErrWithEOF(err, "read PVArrayPower")
	}

	if err := binary.Read(rdr, binary.BigEndian, &res.BatteryVoltage); err != nil {
		return helpers.WrapErrWithEOF(err, "read BatteryVoltage")
	}

	if err := binary.Read(rdr, binary.BigEndian, &res.BatteryChargingCurrent); err != nil {
		return helpers.WrapErrWithEOF(err, "read BatteryChargingCurrent")
	}

	if err := readUInt32(rdr, &res.BatteryChargingPower); err != nil {
		return helpers.WrapErrWithEOF(err, "read BatteryChargingPower")
	}

	if err := binary.Read(rdr, binary.BigEndian, &res.ChargingMode); err != nil {
		return helpers.WrapErrWithEOF(err, "read ChargingMode")
	}

	if err := helpers.SkipBytes(rdr, 10); err != nil {
		return helpers.WrapErrWithEOF(err, "read skip bytes")
	}

	if err := binary.Read(rdr, binary.BigEndian, &res.OutputLoadCurrent); err != nil {
		return helpers.WrapErrWithEOF(err, "read OutputLoadCurrent")
	}

	*d = res

	return nil
}

// MarshalBinary ...
func (d *RatedData) MarshalBinary() ([]byte, error) {
	wrtr := &bytes.Buffer{}

	if err := binary.Write(wrtr, binary.BigEndian, d.PVArrayVoltage); err != nil {
		return nil, errors.Wrap(err, "write PVArrayVoltage")
	}

	if err := binary.Write(wrtr, binary.BigEndian, d.PVArrayCurrent); err != nil {
		return nil, errors.Wrap(err, "write PVArrayCurrent")
	}

	if err := writeUInt32(wrtr, d.PVArrayPower); err != nil {
		return nil, errors.Wrap(err, "write PVArrayPower")
	}

	if err := binary.Write(wrtr, binary.BigEndian, d.BatteryVoltage); err != nil {
		return nil, errors.Wrap(err, "write BatteryVoltage")
	}

	if err := binary.Write(wrtr, binary.BigEndian, d.BatteryChargingCurrent); err != nil {
		return nil, errors.Wrap(err, "write BatteryChargingCurrent")
	}

	if err := writeUInt32(wrtr, d.BatteryChargingPower); err != nil {
		return nil, errors.Wrap(err, "write BatteryChargingPower")
	}

	if err := binary.Write(wrtr, binary.BigEndian, d.ChargingMode); err != nil {
		return nil, errors.Wrap(err, "write ChargingMode")
	}

	if err := writePadding(wrtr, 10); err != nil {
		return nil, errors.Wrap(err, "write padding")
	}

	if err := binary.Write(wrtr, binary.BigEndian, d.OutputLoadCurrent); err != nil {
		return nil, errors.Wrap(err, "write OutputLoadCurrent")
	}

	return wrtr.Bytes(), nil
}

// RTData contains realtime data from input registers starting at 0x3100
type RTData struct {
	InputVoltage             int16
	InputCurrent             int16
	InputPower               uint32
	OutputVoltage            int16
	OutputCurrent            int16
	OutputPower              uint32
	DischargingOutputVoltage int16
	DischargingOutputCurrent int16
	DischargingOutputPower   uint32
	BatteryTemp              int16
	CaseTemp                 int16
	HeatSinkTemp             int16
	BatteryRemaingPercent    int16
	BatteryTempRemoteSensor  int16
	BatteryVoltage           int16
}

var _ data.Data = (*RTData)(nil)

// GetNormalizedInputVoltage ...
func (d *RTData) GetNormalizedInputVoltage() float64 {
	return float64(d.InputVoltage) / 100
}

// GetNormalizedInputCurrent ...
func (d *RTData) GetNormalizedInputCurrent() float64 {
	return float64(d.InputCurrent)
}

// GetNormalizedInputPower ...
func (d *RTData) GetNormalizedInputPower() float64 {
	return float64(d.InputPower)
}

// GetNormalizedOutputVoltage ...
func (d *RTData) GetNormalizedOutputVoltage() float64 {
	return float64(d.OutputVoltage) / 100
}

// GetNormalizedOutputCurrent ...
func (d *RTData) GetNormalizedOutputCurrent() float64 {
	return float64(d.OutputCurrent)
}

// GetNormalizedOutputPower ...
func (d *RTData) GetNormalizedOutputPower() float64 {
	return float64(d.OutputPower)
}

// GetNormalizedDischargingOutputVoltage ...
func (d *RTData) GetNormalizedDischargingOutputVoltage() float64 {
	return float64(d.DischargingOutputVoltage) / 100
}

// GetNormalizedDischargingOutputCurrent ...
func (d *RTData) GetNormalizedDischargingOutputCurrent() float64 {
	return float64(d.DischargingOutputCurrent)
}

// GetNormalizedDischargingOutputPower ...
func (d *RTData) GetNormalizedDischargingOutputPower() float64 {
	return float64(d.DischargingOutputPower)
}

// GetNormalizedBatteryTemp ...
func (d *RTData) GetNormalizedBatteryTemp() float64 {
	return float64(d.BatteryTemp) / 100
}

// GetNormalizedCaseTemp ...
func (d *RTData) GetNormalizedCaseTemp() float64 {
	return float64(d.CaseTemp) / 100
}

// GetNormalizedHeatSinkTemp ...
func (d *RTData) GetNormalizedHeatSinkTemp() float64 {
	return float64(d.HeatSinkTemp) / 100
}

// GetNormalizedBatteryRemainingPercent ...
func (d *RTData) GetNormalizedBatteryRemainingPercent() float64 {
	return float64(d.BatteryRemaingPercent)
}

// GetNormalizedBatteryTempRemoteSensor ...
func (d *RTData) GetNormalizedBatteryTempRemoteSensor() float64 {
	return float64(d.BatteryTempRemoteSensor) / 100
}

// GetNormalizedBatteryVoltage ...
func (d *RTData) GetNormalizedBatteryVoltage() float64 {
	return float64(d.BatteryVoltage) / 100
}

// UnmarshalBinary ...
func (d *RTData) UnmarshalBinary(data []byte) error {
	rdr := bytes.NewBuffer(data)
	res := RTData{}

	if err := binary.Read(rdr, binary.BigEndian, &res.InputVoltage); err != nil {
		return helpers.WrapErrWithEOF(err, "read InputVoltage")
	}

	if err := binary.Read(rdr, binary.BigEndian, &res.InputCurrent); err != nil {
		return helpers.WrapErrWithEOF(err, "read InputCurrent")
	}

	if err := readUInt32(rdr, &res.InputPower); err != nil {
		return helpers.WrapErrWithEOF(err, "read InputPower")
	}

	if err := binary.Read(rdr, binary.BigEndian, &res.OutputVoltage); err != nil {
		return helpers.WrapErrWithEOF(err, "read OutputVoltage")
	}

	if err := binary.Read(rdr, binary.BigEndian, &res.OutputCurrent); err != nil {
		return helpers.WrapErrWithEOF(err, "read OutputCurrent")
	}

	if err := readUInt32(rdr, &res.OutputPower); err != nil {
		return helpers.WrapErrWithEOF(err, "read OutputPower")
	}

	if err := helpers.SkipBytes(rdr, 8); err != nil {
		return helpers.WrapErrWithEOF(err, "skip bytes")
	}

	if err := binary.Read(rdr, binary.BigEndian, &res.DischargingOutputVoltage); err != nil {
		return helpers.WrapErrWithEOF(err, "read DischargingOutputVoltage")
	}

	if err := binary.Read(rdr, binary.BigEndian, &res.DischargingOutputCurrent); err != nil {
		return helpers.WrapErrWithEOF(err, "read DischargingOutputCurrent")
	}

	if err := readUInt32(rdr, &res.DischargingOutputPower); err != nil {
		return helpers.WrapErrWithEOF(err, "read DischargingOutputPower")
	}

	if err := binary.Read(rdr, binary.BigEndian, &res.BatteryTemp); err != nil {
		return helpers.WrapErrWithEOF(err, "read BatteryTemp")
	}

	if err := binary.Read(rdr, binary.BigEndian, &res.CaseTemp); err != nil {
		return helpers.WrapErrWithEOF(err, "read CaseTemp")
	}

	if err := binary.Read(rdr, binary.BigEndian, &res.HeatSinkTemp); err != nil {
		return helpers.WrapErrWithEOF(err, "read HeatSinkTemp")
	}

	if err := helpers.SkipBytes(rdr, 14); err != nil {
		return helpers.WrapErrWithEOF(err, "skip bytes")
	}

	if err := binary.Read(rdr, binary.BigEndian, &res.BatteryRemaingPercent); err != nil {
		return helpers.WrapErrWithEOF(err, "read BatteryRemaingPercent")
	}

	if err := binary.Read(rdr, binary.BigEndian, &res.BatteryTempRemoteSensor); err != nil {
		return helpers.WrapErrWithEOF(err, "read BatteryTempRemoteSensor")
	}

	if err := helpers.SkipBytes(rdr, 2); err != nil {
		return helpers.WrapErrWithEOF(err, "skip bytes")
	}

	if err := binary.Read(rdr, binary.BigEndian, &res.BatteryVoltage); err != nil {
		return helpers.WrapErrWithEOF(err, "read BatteryVoltage")
	}

	*d = res

	return nil
}

// MarshalBinary ...
func (d *RTData) MarshalBinary() ([]byte, error) {
	wrtr := &bytes.Buffer{}

	if err := binary.Write(wrtr, binary.BigEndian, d.InputVoltage); err != nil {
		return nil, errors.Wrap(err, "write InputVoltage")
	}

	if err := binary.Write(wrtr, binary.BigEndian, d.InputCurrent); err != nil {
		return nil, errors.Wrap(err, "write InputCurrent")
	}

	if err := writeUInt32(wrtr, d.InputPower); err != nil {
		return nil, errors.Wrap(err, "write InputPower")
	}

	if err := binary.Write(wrtr, binary.BigEndian, d.OutputVoltage); err != nil {
		return nil, errors.Wrap(err, "write OutputVoltage")
	}

	if err := binary.Write(wrtr, binary.BigEndian, d.OutputCurrent); err != nil {
		return nil, errors.Wrap(err, "write OutputCurrent")
	}

	if err := writeUInt32(wrtr, d.OutputPower); err != nil {
		return nil, errors.Wrap(err, "write OutputPower")
	}

	if err := writePadding(wrtr, 8); err != nil {
		return nil, errors.Wrap(err, "write padding")
	}

	if err := binary.Write(wrtr, binary.BigEndian, d.DischargingOutputVoltage); err != nil {
		return nil, errors.Wrap(err, "write DischargingOutputVoltage")
	}

	if err := binary.Write(wrtr, binary.BigEndian, d.DischargingOutputCurrent); err != nil {
		return nil, errors.Wrap(err, "write DischargingOutputCurrent")
	}

	if err := writeUInt32(wrtr, d.DischargingOutputPower); err != nil {
		return nil, errors.Wrap(err, "write DischargingOutputPower")
	}

	if err := binary.Write(wrtr, binary.BigEndian, d.BatteryTemp); err != nil {
		return nil, errors.Wrap(err, "write BatteryTemp")
	}

	if err := binary.Write(wrtr, binary.BigEndian, d.CaseTemp); err != nil {
		return nil, errors.Wrap(err, "write CaseTemp")
	}

	if err := binary.Write(wrtr, binary.BigEndian, d.HeatSinkTemp); err != nil {
		return nil, errors.Wrap(err, "write HeatSinkTemp")
	}

	if err := writePadding(wrtr, 14); err != nil {
		return nil, errors.Wrap(err, "skip bytes")
	}

	if err := binary.Write(wrtr, binary.BigEndian, d.BatteryRemaingPercent); err != nil {
		return nil, errors.Wrap(err, "write BatteryRemaingPercent")
	}

	if err := binary.Write(wrtr, binary.BigEndian, d.BatteryTempRemoteSensor); err != nil {
		return nil, errors.Wrap(err, "write BatteryTempRemoteSensor")
	}

	if err := writePadding(wrtr, 2); err != nil {
		return nil, errors.Wrap(err, "skip bytes")
	}

	if err := binary.Write(wrtr, binary.BigEndian, d.BatteryVoltage); err != nil {
		return nil, errors.Wrap(err, "write BatteryVoltage")
	}

	return wrtr.Bytes(), nil
}

// RTStatus contains realtime status data from input registers at 0x3200
type RTStatus struct {
	// RT Status
	BatteryStatus           int16
	ChargingEquipmentStatus int16
}

var _ data.Data = (*RTStatus)(nil)

// GetNormalizedBatteryStatus ...
func (d *RTStatus) GetNormalizedBatteryStatus() float64 {
	return float64(d.BatteryStatus)
}

// GetNormalizedChargingEquipmentStatus ...
func (d *RTStatus) GetNormalizedChargingEquipmentStatus() float64 {
	return float64(d.ChargingEquipmentStatus)
}

// UnmarshalBinary ...
func (d *RTStatus) UnmarshalBinary(data []byte) error {
	rdr := bytes.NewBuffer(data)
	res := RTStatus{}

	if err := binary.Read(rdr, binary.BigEndian, &res.BatteryStatus); err != nil {
		return helpers.WrapErrWithEOF(err, "read BatteryStatus")
	}

	if err := binary.Read(rdr, binary.BigEndian, &res.ChargingEquipmentStatus); err != nil {
		return helpers.WrapErrWithEOF(err, "read ChargingEquipmentStatus")
	}

	*d = res

	return nil
}

// MarshalBinary ...
func (d *RTStatus) MarshalBinary() ([]byte, error) {
	wrtr := &bytes.Buffer{}

	if err := binary.Write(wrtr, binary.BigEndian, d.BatteryStatus); err != nil {
		return nil, errors.Wrap(err, "write BatteryStatus")
	}

	if err := binary.Write(wrtr, binary.BigEndian, d.ChargingEquipmentStatus); err != nil {
		return nil, errors.Wrap(err, "write ChargingEquipmentStatus")
	}

	return wrtr.Bytes(), nil
}

// RTStats realtime statistic data from input registers at 0x3300
type RTStats struct {
	MaxInputVoltageDay     int16
	MinInputVoltageDay     int16
	MaxBatteryVoltageDay   int16
	MinBatteryVoltageDay   int16
	ConsumedEnergyDay      uint32
	ConsumedEnergyMonth    uint32
	ConsumedEnergyYear     uint32
	ConsumedEnergyTotal    uint32
	GeneratedEnergyDay     uint32
	GeneratedEnergyMonth   uint32
	GeneratedEnergyYear    uint32
	GeneratedEnergyTotal   uint32
	CarbonDioxideReduction uint32
	BatteryCurrent         uint32
	BatteryTemp            int16
	AmbientTemp            int16
}

var _ data.Data = (*RTStats)(nil)

// GetNormalizedMaxInputVoltageDay ...
func (d *RTStats) GetNormalizedMaxInputVoltageDay() float64 {
	return float64(d.MaxInputVoltageDay) / 100
}

// GetNormalizedMinInputVoltageDay ...
func (d *RTStats) GetNormalizedMinInputVoltageDay() float64 {
	return float64(d.MinInputVoltageDay) / 100
}

// GetNormalizedMaxBatteryVoltageDay ...
func (d *RTStats) GetNormalizedMaxBatteryVoltageDay() float64 {
	return float64(d.MaxBatteryVoltageDay) / 100
}

// GetNormalizedMinBatteryVoltageDay ...
func (d *RTStats) GetNormalizedMinBatteryVoltageDay() float64 {
	return float64(d.MinBatteryVoltageDay) / 100
}

// GetNormalizedConsumedEnergyDay ...
func (d *RTStats) GetNormalizedConsumedEnergyDay() float64 {
	return float64(d.ConsumedEnergyDay)
}

// GetNormalizedConsumedEnergyMonth ...
func (d *RTStats) GetNormalizedConsumedEnergyMonth() float64 {
	return float64(d.ConsumedEnergyMonth)
}

// GetNormalizedConsumedEnergyYear ...
func (d *RTStats) GetNormalizedConsumedEnergyYear() float64 {
	return float64(d.ConsumedEnergyYear)
}

// GetNormalizedConsumedEnergyTotal ...
func (d *RTStats) GetNormalizedConsumedEnergyTotal() float64 {
	return float64(d.ConsumedEnergyTotal)
}

// GetNormalizedGeneratedEnergyDay ...
func (d *RTStats) GetNormalizedGeneratedEnergyDay() float64 {
	return float64(d.GeneratedEnergyDay)
}

// GetNormalizedGeneratedEnergyMonth ...
func (d *RTStats) GetNormalizedGeneratedEnergyMonth() float64 {
	return float64(d.GeneratedEnergyMonth)
}

// GetNormalizedGeneratedEnergyYear ...
func (d *RTStats) GetNormalizedGeneratedEnergyYear() float64 {
	return float64(d.GeneratedEnergyYear)
}

// GetNormalizedGeneratedEnergyTotal ...
func (d *RTStats) GetNormalizedGeneratedEnergyTotal() float64 {
	return float64(d.GeneratedEnergyTotal)
}

// GetNormalizedCarbonDioxideReduction ...
func (d *RTStats) GetNormalizedCarbonDioxideReduction() float64 {
	return float64(d.CarbonDioxideReduction)
}

// GetNormalizedBatteryCurrent ...
func (d *RTStats) GetNormalizedBatteryCurrent() float64 {
	return float64(d.BatteryCurrent)
}

// GetNormalizedBatteryTemp ...
func (d *RTStats) GetNormalizedBatteryTemp() float64 {
	return float64(d.BatteryTemp) / 100
}

// GetNormalizedAmbientTemp ...
func (d *RTStats) GetNormalizedAmbientTemp() float64 {
	return float64(d.AmbientTemp) / 100
}

// UnmarshalBinary ...
func (d *RTStats) UnmarshalBinary(data []byte) error {
	rdr := bytes.NewBuffer(data)
	res := RTStats{}

	if err := binary.Read(rdr, binary.BigEndian, &res.MaxInputVoltageDay); err != nil {
		return helpers.WrapErrWithEOF(err, "read MaxInputVoltageDay")
	}

	if err := binary.Read(rdr, binary.BigEndian, &res.MinInputVoltageDay); err != nil {
		return helpers.WrapErrWithEOF(err, "read MinInputVoltageDay")
	}

	if err := binary.Read(rdr, binary.BigEndian, &res.MaxBatteryVoltageDay); err != nil {
		return helpers.WrapErrWithEOF(err, "read MaxBatteryVoltageDay")
	}

	if err := binary.Read(rdr, binary.BigEndian, &res.MinBatteryVoltageDay); err != nil {
		return helpers.WrapErrWithEOF(err, "read MinBatteryVoltageDay")
	}

	if err := readUInt32(rdr, &res.ConsumedEnergyDay); err != nil {
		return helpers.WrapErrWithEOF(err, "read ConsumedEnergyDay")
	}

	if err := readUInt32(rdr, &res.ConsumedEnergyMonth); err != nil {
		return helpers.WrapErrWithEOF(err, "read ConsumedEnergyMonth")
	}

	if err := readUInt32(rdr, &res.ConsumedEnergyYear); err != nil {
		return helpers.WrapErrWithEOF(err, "read ConsumedEnergyYear")
	}

	if err := readUInt32(rdr, &res.ConsumedEnergyTotal); err != nil {
		return helpers.WrapErrWithEOF(err, "read ConsumedEnergyTotal")
	}

	if err := readUInt32(rdr, &res.GeneratedEnergyDay); err != nil {
		return helpers.WrapErrWithEOF(err, "read GeneratedEnergyDay")
	}

	if err := readUInt32(rdr, &res.GeneratedEnergyMonth); err != nil {
		return helpers.WrapErrWithEOF(err, "read GeneratedEnergyMonth")
	}

	if err := readUInt32(rdr, &res.GeneratedEnergyYear); err != nil {
		return helpers.WrapErrWithEOF(err, "read GeneratedEnergyYear")
	}

	if err := readUInt32(rdr, &res.GeneratedEnergyTotal); err != nil {
		return helpers.WrapErrWithEOF(err, "read GeneratedEnergyTotal")
	}

	if err := readUInt32(rdr, &res.CarbonDioxideReduction); err != nil {
		return helpers.WrapErrWithEOF(err, "read CarbonDioxideReduction")
	}

	if err := helpers.SkipBytes(rdr, 10); err != nil {
		return helpers.WrapErrWithEOF(err, "skip bytes")
	}

	if err := readUInt32(rdr, &res.BatteryCurrent); err != nil {
		return helpers.WrapErrWithEOF(err, "read BatteryCurrent")
	}

	if err := binary.Read(rdr, binary.BigEndian, &res.BatteryTemp); err != nil {
		return helpers.WrapErrWithEOF(err, "read BatteryTemp")
	}

	if err := binary.Read(rdr, binary.BigEndian, &res.AmbientTemp); err != nil {
		return helpers.WrapErrWithEOF(err, "read AmbientTemp")
	}

	*d = res

	return nil
}

// MarshalBinary ...
func (d *RTStats) MarshalBinary() ([]byte, error) {
	wrtr := &bytes.Buffer{}

	if err := binary.Write(wrtr, binary.BigEndian, d.MaxInputVoltageDay); err != nil {
		return nil, errors.Wrap(err, "write MaxInputVoltageDay")
	}

	if err := binary.Write(wrtr, binary.BigEndian, d.MinInputVoltageDay); err != nil {
		return nil, errors.Wrap(err, "write MinInputVoltageDay")
	}

	if err := binary.Write(wrtr, binary.BigEndian, d.MaxBatteryVoltageDay); err != nil {
		return nil, errors.Wrap(err, "write MaxBatteryVoltageDay")
	}

	if err := binary.Write(wrtr, binary.BigEndian, d.MinBatteryVoltageDay); err != nil {
		return nil, errors.Wrap(err, "write MinBatteryVoltageDay")
	}

	if err := writeUInt32(wrtr, d.ConsumedEnergyDay); err != nil {
		return nil, errors.Wrap(err, "write ConsumedEnergyDay")
	}

	if err := writeUInt32(wrtr, d.ConsumedEnergyMonth); err != nil {
		return nil, errors.Wrap(err, "write ConsumedEnergyMonth")
	}

	if err := writeUInt32(wrtr, d.ConsumedEnergyYear); err != nil {
		return nil, errors.Wrap(err, "write ConsumedEnergyYear")
	}

	if err := writeUInt32(wrtr, d.ConsumedEnergyTotal); err != nil {
		return nil, errors.Wrap(err, "write ConsumedEnergyTotal")
	}

	if err := writeUInt32(wrtr, d.GeneratedEnergyDay); err != nil {
		return nil, errors.Wrap(err, "write GeneratedEnergyDay")
	}

	if err := writeUInt32(wrtr, d.GeneratedEnergyMonth); err != nil {
		return nil, errors.Wrap(err, "write GeneratedEnergyMonth")
	}

	if err := writeUInt32(wrtr, d.GeneratedEnergyYear); err != nil {
		return nil, errors.Wrap(err, "write GeneratedEnergyYear")
	}

	if err := writeUInt32(wrtr, d.GeneratedEnergyTotal); err != nil {
		return nil, errors.Wrap(err, "write GeneratedEnergyTotal")
	}

	if err := writeUInt32(wrtr, d.CarbonDioxideReduction); err != nil {
		return nil, errors.Wrap(err, "write CarbonDioxideReduction")
	}

	if err := writePadding(wrtr, 10); err != nil {
		return nil, errors.Wrap(err, "write padding")
	}

	if err := writeUInt32(wrtr, d.BatteryCurrent); err != nil {
		return nil, errors.Wrap(err, "write BatteryCurrent")
	}

	if err := binary.Write(wrtr, binary.BigEndian, d.BatteryTemp); err != nil {
		return nil, errors.Wrap(err, "write BatteryTemp")
	}

	if err := binary.Write(wrtr, binary.BigEndian, d.AmbientTemp); err != nil {
		return nil, errors.Wrap(err, "write AmbientTemp")
	}

	return wrtr.Bytes(), nil
}

// Settings contains device settings from holding registers starting at 0x9000.
// Not used at the moment and added for the sake of completeness.
// Marshaling and unmarshaling not implemented.
type Settings struct {
	BatteryType                            int16
	BatteryCapacity                        int16
	TemperatureCompensationCoefficient     int16
	HighVoltageDisconnect                  int16
	ChargingLimitVoltage                   int16
	OverVoltageReconnect                   int16
	EqualizationVoltage                    int16
	BoostVoltage                           int16
	FloatVoltage                           int16
	BoostReconnectVoltage                  int16
	LowVoltageReconnect                    int16
	UnderVoltageRecover                    int16
	UnderVoltageWarning                    int16
	LowVoltageDisconnect                   int16
	DischargingLimitVoltage                int16
	RTCMinSec                              int16
	RTCHourDay                             int16
	RTCMonthYear                           int16
	EqualizationChargingCycle              int16
	BatteryTemperatureWarningUpperLimit    int16
	BatteryTemperatureWarningLowerLimit    int16
	ControllerTemperatureUpperLimit        int16
	ControllerTemperatureUpperLimitRecover int16
	LineImpedance                          int16
	NightTimeThresholdVoltage              int16
	LightSignalStartupDelay                int16
	DayTimeThresholdVoltage                int16
	LoadControllingModes                   int16
	WorkingTimeLength1                     int16
	WorkingTimeLength2                     int16
	TurnOnTiming1Second                    int16
	TurnOnTiming1Minute                    int16
	TurnOnTiming1Hour                      int16
	TurnOffTiming1Second                   int16
	TurnOffTiming1Minute                   int16
	TurnOffTiming1Hour                     int16
	TurnOnTiming2Second                    int16
	TurnOnTiming2Minute                    int16
	TurnOnTiming2Hour                      int16
	TurnOffTiming2Second                   int16
	TurnOffTiming2Minute                   int16
	TurnOffTiming2Hour                     int16
	LengthOfNight                          int16
	BatteryRatedVoltageCode                int16
	LoadTimingControlSelection             int16
	DefaultLoadManualModeSwitch            int16
	EqualizeDuration                       int16
	BoostDuration                          int16
	DischargingPercentage                  int16
	ChargingPercentage                     int16
	BatteryManagementModes                 int16
}

// Switches contains data from coils registers.
// Not used at the moment.
type Switches struct {
	ManualLoadControl bool
	LoadTestMode      bool
	ForceTheLoad      bool
}

// Sensors contains data from descrete input registers.
// Not used at the moment.
type Sensors struct {
	OverTemperatur bool
	DayNight       bool
}
