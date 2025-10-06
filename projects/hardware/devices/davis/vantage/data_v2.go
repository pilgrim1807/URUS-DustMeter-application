package vantage

import (
	"bytes"
	"encoding/binary"

	"github.com/pkg/errors"
	"urus.city/projects/hardware/devices/data"
	"urus.city/projects/hardware/devices/helpers"
)

const (
	uint8padding  uint8  = 0xff
	uint16padding uint16 = 0x7fff
)

// DataV2 used to decode raw reading from LOOP2 data format used in Vantage Pro2 and Vantage Vue weather stations
type DataV2 struct {
	BarTrend                        int8
	Barometer                       uint16
	InsideTemperatue                int16
	InsideHumidity                  uint8
	OutsideTemperature              int16
	WindSpeed                       uint8
	WindDirection                   uint16
	AvgWindSpeed10Min               uint16
	AvgWindSpeed2Min                uint16
	WindGust10Min                   uint16
	WindGustDirection10Min          uint16
	DewPoint                        int16
	OutsideHumidity                 uint8
	HeatIndex                       int16
	WindChill                       int16
	THSWIndex                       int16
	RainRate                        uint16
	UV                              uint8
	SolarRadiation                  uint16
	StormRain                       uint16
	StartDateOfCurrentStorm         uint16
	DailyRain                       uint16
	Last15MinRain                   uint16
	LastHourRain                    uint16
	DaylyET                         uint16
	Last24HourRain                  uint16
	BarometricReductionMethod       uint8
	BarometricOffset                uint16
	BarometrictCalibrationNumber    uint16
	BarometricSensorRawReading      uint16
	AbsBarometricPressure           uint16
	AltimeterSetting                uint16
	Next10MinWindSpeedGraphPointer  uint8
	Next15MinWindSpeedGraphPointer  uint8
	NextHourlyWindSpeedGraphPointer uint8
	NextDailyWindSpeedGraphPointer  uint8
	NextMinuteRainGraphPointer      uint8
	NextRainGraphPointer            uint8
	RainMinute                      uint8
	NextMonthlyRain                 uint8
	NextYearlyRain                  uint8
	NextSeasonalRain                uint8
}

var _ data.Data = (*DataV2)(nil)

// GetBarometerNormalized ...
func (d *DataV2) GetBarometerNormalized() float64 {
	return hgToPa(float64(d.Barometer) / 1000)
}

// GetInsideTemperatureNormalized ...
func (d *DataV2) GetInsideTemperatureNormalized() float64 {
	return fToC(float64(d.InsideTemperatue) / 10)
}

// GetInsideHumidityNormalized ...
func (d *DataV2) GetInsideHumidityNormalized() float64 {
	return float64(d.InsideHumidity)
}

// GetOutsideTemperatureNormalized ...
func (d *DataV2) GetOutsideTemperatureNormalized() float64 {
	return fToC(float64(d.OutsideTemperature) / 10)
}

// GetOutsideHumidityNormalized ...
func (d *DataV2) GetOutsideHumidityNormalized() float64 {
	return float64(d.OutsideHumidity)
}

// GetWindDirectionNormalized ...
func (d *DataV2) GetWindDirectionNormalized() float64 {
	return float64(d.WindDirection)
}

// GetWindSpeedNormalized ...
func (d *DataV2) GetWindSpeedNormalized() float64 {
	return mph2ms(float64(d.WindSpeed))
}

// GetAvgWindSpeed10MinNormalized ...
func (d *DataV2) GetAvgWindSpeed10MinNormalized() float64 {
	return mph2ms(float64(d.AvgWindSpeed10Min))
}

// GetRainRateNormalized ...
func (d *DataV2) GetRainRateNormalized() float64 {
	return float64(d.RainRate) * 0.2
}

// GetAvgWindSpeed2MinNormalized ...
func (d *DataV2) GetAvgWindSpeed2MinNormalized() float64 {
	return mph2ms(float64(d.AvgWindSpeed2Min))
}

// GetWindGust10MinNormalized ...
func (d *DataV2) GetWindGust10MinNormalized() float64 {
	return mph2ms(float64(d.WindGust10Min))
}

// GetWindGustDirection10MinNormalized ...
func (d *DataV2) GetWindGustDirection10MinNormalized() float64 {
	return float64(d.WindGustDirection10Min)
}

// UnmarshalBinary ...
func (d *DataV2) UnmarshalBinary(data []byte) error {
	rdr := bytes.NewBuffer(data)

	res := DataV2{}

	magic := make([]byte, 3)
	if err := binary.Read(rdr, binary.LittleEndian, magic); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read magic")
	}

	if string(magic) != "LOO" {
		return errors.New("invalid magic")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.BarTrend); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read BarTrend")
	}

	var packetType PacketType

	if err := binary.Read(rdr, binary.LittleEndian, &packetType); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read PacketType")
	}

	if packetType != PacketTypeLoop2 {
		return errors.Errorf("invalid packet type: %#x", packetType)
	}

	if err := skipBytes(rdr, 2); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read data")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.Barometer); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read Barometer")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.InsideTemperatue); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read InsideTemperatue")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.InsideHumidity); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read InsideHumidity")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.OutsideTemperature); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read OutsideTemperature")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.WindSpeed); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read WindSpeed")
	}

	if err := skipBytes(rdr, 1); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read data")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.WindDirection); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read WindDirection")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.AvgWindSpeed10Min); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read AvgWindSpeed10Min")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.AvgWindSpeed2Min); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read AvgWindSpeed2Min")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.WindGust10Min); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read WindGust10Min")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.WindGustDirection10Min); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read WindGustDirection10Min")
	}

	if err := skipBytes(rdr, 4); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read data")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.DewPoint); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read DewPoint")
	}

	if err := skipBytes(rdr, 1); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read data")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.OutsideHumidity); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read OutsideHumidity")
	}

	if err := skipBytes(rdr, 1); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read data")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.HeatIndex); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read HeatIndex")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.WindChill); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read WindChill")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.THSWIndex); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read THSWIndex")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.RainRate); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read RainRate")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.UV); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read UV")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.SolarRadiation); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read SolarRadiation")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.StormRain); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read StormRain")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.StartDateOfCurrentStorm); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read StartDateOfCurrentStorm")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.DailyRain); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read DayRain")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.Last15MinRain); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read Last15MinRain")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.LastHourRain); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read LastHourRain")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.DaylyET); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read DayET")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.Last24HourRain); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read Last24HourRain")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.BarometricReductionMethod); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read BarometricReductionMethod")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.BarometricOffset); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read BarometricOffset")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.BarometrictCalibrationNumber); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read BarometrictCalibrationNumber")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.BarometricSensorRawReading); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read BarometricSensorRawReading")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.AbsBarometricPressure); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read AbsBarometricPressure")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.AltimeterSetting); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read AltimeterSetting")
	}

	if err := skipBytes(rdr, 2); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read data")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.Next10MinWindSpeedGraphPointer); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read Next10MinWindSpeedGraphPointer")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.Next15MinWindSpeedGraphPointer); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read AvgWindSpeed10Min")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.NextHourlyWindSpeedGraphPointer); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read NextHourlyWindSpeedGraphPointer")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.NextDailyWindSpeedGraphPointer); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read NextDailyWindSpeedGraphPointer")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.NextMinuteRainGraphPointer); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read AvgWindSpeed10Min")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.NextRainGraphPointer); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read NextRainStormGraphPointer")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.RainMinute); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read RainMinute")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.NextMonthlyRain); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read NextMonthlyRain")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.NextYearlyRain); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read NextYearlyRain")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.NextSeasonalRain); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read NextSeasonalRain")
	}

	*d = res

	return nil
}

// MarshalBinary ...
func (d *DataV2) MarshalBinary() ([]byte, error) {
	wrtr := &bytes.Buffer{}

	if err := binary.Write(wrtr, binary.LittleEndian, []byte("LOO")); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write magic")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.BarTrend); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write BarTrend")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, PacketTypeLoop2); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write PacketType")
	}

	if err := writePadding(wrtr, uint16padding, 1); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write data")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.Barometer); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write Barometer")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.InsideTemperatue); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write InsideTemperatue")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.InsideHumidity); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write InsideHumidity")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.OutsideTemperature); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write OutsideTemperature")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.WindSpeed); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write WindSpeed")
	}

	if err := writePadding(wrtr, uint8padding, 1); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write data")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.WindDirection); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write WindDirection")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.AvgWindSpeed10Min); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write AvgWindSpeed10Min")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.AvgWindSpeed2Min); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write AvgWindSpeed2Min")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.WindGust10Min); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write WindGust10Min")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.WindGustDirection10Min); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write WindGustDirection10Min")
	}

	if err := writePadding(wrtr, uint16padding, 2); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write data")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.DewPoint); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write DewPoint")
	}

	if err := writePadding(wrtr, uint8padding, 1); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write data")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.OutsideHumidity); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write OutsideHumidity")
	}

	if err := writePadding(wrtr, uint8padding, 1); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write data")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.HeatIndex); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write HeatIndex")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.WindChill); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write WindChill")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.THSWIndex); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write THSWIndex")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.RainRate); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write RainRate")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.UV); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write UV")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.SolarRadiation); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write SolarRadiation")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.StormRain); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write StormRain")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.StartDateOfCurrentStorm); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write StartDateOfCurrentStorm")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.DailyRain); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write DayRain")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.Last15MinRain); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write Last15MinRain")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.LastHourRain); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write LastHourRain")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.DaylyET); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write DayET")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.Last24HourRain); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write Last24HourRain")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.BarometricReductionMethod); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write BarometricReductionMethod")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.BarometricOffset); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write BarometricOffset")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.BarometrictCalibrationNumber); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write BarometrictCalibrationNumber")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.BarometricSensorRawReading); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write BarometricSensorRawReading")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.AbsBarometricPressure); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write AbsBarometricPressure")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.AltimeterSetting); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write AltimeterSetting")
	}

	if err := writePadding(wrtr, uint8padding, 2); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write data")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.Next10MinWindSpeedGraphPointer); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write Next10MinWindSpeedGraphPointer")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.Next15MinWindSpeedGraphPointer); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write AvgWindSpeed10Min")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.NextHourlyWindSpeedGraphPointer); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write NextHourlyWindSpeedGraphPointer")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.NextDailyWindSpeedGraphPointer); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write NextDailyWindSpeedGraphPointer")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.NextMinuteRainGraphPointer); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write AvgWindSpeed10Min")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.NextRainGraphPointer); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write NextRainStormGraphPointer")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.RainMinute); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write RainMinute")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.NextMonthlyRain); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write NextMonthlyRain")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.NextYearlyRain); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write NextYearlyRain")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.NextSeasonalRain); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write NextSeasonalRain")
	}

	if err := writePadding(wrtr, uint16padding, 6); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write data")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, []byte("\n\r")); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write EOL marker")
	}

	return wrtr.Bytes(), nil
}
