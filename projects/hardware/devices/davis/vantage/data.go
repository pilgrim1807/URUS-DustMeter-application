package vantage

import (
	"bytes"
	"encoding/binary"

	"github.com/pkg/errors"
	"urus.city/projects/hardware/devices/data"
	"urus.city/projects/hardware/devices/helpers"
)

// Data used to decode raw reading from LOOP data format used in Vantage Pro weather stations
type Data struct {
	BarTrend                 int8
	NextRecord               uint16
	Barometer                uint16
	InsideTemperatue         int16
	InsideHumidity           uint8
	OutsideTemperature       int16
	WindSpeed                uint8
	AvgWindSpeed10Min        uint8
	WindDirection            uint16
	ExtraTemperatures        [7]uint8
	SoilTemperatures         [4]uint8
	LeafTemperatures         [4]uint8
	OutsideHumidity          uint8
	ExtraHumidities          [7]uint8
	RainRate                 uint16
	UV                       uint8
	SolarRadiation           uint16
	StormRain                uint16
	StartDateOfCurrentStorm  uint16
	DayRain                  uint16
	MonthRain                uint16
	YearRain                 uint16
	DayET                    uint16
	MonthET                  uint16
	YearET                   uint16
	SoilMoistures            [4]uint8
	LeafWetness              [4]uint8
	InsideAlarms             uint8
	RainAlarms               uint8
	OutsideAlarms            uint16
	ExtraTempHumidityAlarms  [8]uint8
	SoilAndLeafAlarms        [4]uint8
	TransmitterBatteryStatus uint8
	ConsoleBatteryVoltage    uint16
	ForecastIcons            uint8
	ForecastRuleNumber       uint8
	TimeOfSunrise            uint16
	TimeOfSunset             uint16
}

var _ data.Data = (*Data)(nil)

// GetBarometerNormalized ...
func (d *Data) GetBarometerNormalized() float64 {
	return hgToPa(float64(d.Barometer) / 1000)
}

// GetInsideTemperatureNormalized ...
func (d *Data) GetInsideTemperatureNormalized() float64 {
	return fToC(float64(d.InsideTemperatue) / 10)
}

// GetInsideHumidityNormalized ...
func (d *Data) GetInsideHumidityNormalized() float64 {
	return float64(d.InsideHumidity)
}

// GetOutsideTemperatureNormalized ...
func (d *Data) GetOutsideTemperatureNormalized() float64 {
	return fToC(float64(d.OutsideTemperature) / 10)
}

// GetOutsideHumidityNormalized ...
func (d *Data) GetOutsideHumidityNormalized() float64 {
	return float64(d.OutsideHumidity)
}

// GetWindDirectionNormalized ...
func (d *Data) GetWindDirectionNormalized() float64 {
	return float64(d.WindDirection)
}

// GetWindSpeedNormalized ...
func (d *Data) GetWindSpeedNormalized() float64 {
	return mph2ms(float64(d.WindSpeed))
}

// GetAvgWindSpeed10MinNormalized ...
func (d *Data) GetAvgWindSpeed10MinNormalized() float64 {
	return mph2ms(float64(d.AvgWindSpeed10Min))
}

// GetRainRateNormalized ...
func (d *Data) GetRainRateNormalized() float64 {
	return float64(d.RainRate) * 0.2
}

// UnmarshalBinary ...
func (d *Data) UnmarshalBinary(data []byte) error {
	rdr := bytes.NewBuffer(data)

	res := Data{}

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

	if packetType != PacketTypeLoop {
		return errors.Errorf("invalid packet type: %#x", packetType)
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.NextRecord); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read NextRecord")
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

	if err := binary.Read(rdr, binary.LittleEndian, &res.AvgWindSpeed10Min); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read AvgWindSpeedTenMin")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.WindDirection); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read WindDirection")
	}

	for i := range res.ExtraTemperatures {
		if err := binary.Read(rdr, binary.LittleEndian, &res.ExtraTemperatures[i]); err != nil {
			return helpers.WrapErrWithEOF(err, "failed to read ExtraTemperatures[%v]", i)
		}
	}

	for i := range res.SoilTemperatures {
		if err := binary.Read(rdr, binary.LittleEndian, &res.SoilTemperatures[i]); err != nil {
			return helpers.WrapErrWithEOF(err, "failed to read SoilTemperatures[%v]", i)
		}
	}

	for i := range res.LeafTemperatures {
		if err := binary.Read(rdr, binary.LittleEndian, &res.LeafTemperatures[i]); err != nil {
			return helpers.WrapErrWithEOF(err, "failed to read LeafTemperatures[%v]", i)
		}
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.OutsideHumidity); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read OutsideHumidity")
	}

	for i := range res.ExtraHumidities {
		if err := binary.Read(rdr, binary.LittleEndian, &res.ExtraHumidities[i]); err != nil {
			return helpers.WrapErrWithEOF(err, "failed to read ExtraHumidities[%v]", i)
		}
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

	if err := binary.Read(rdr, binary.LittleEndian, &res.DayRain); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read DayRain")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.MonthRain); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read MonthRain")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.YearRain); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read YearRain")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.DayET); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read DayET")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.MonthET); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read MonthET")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.YearET); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read YearET")
	}

	for i := range res.SoilMoistures {
		if err := binary.Read(rdr, binary.LittleEndian, &res.SoilMoistures[i]); err != nil {
			return helpers.WrapErrWithEOF(err, "failed to read SoilMoistures[%v]", i)
		}
	}

	for i := range res.LeafWetness {
		if err := binary.Read(rdr, binary.LittleEndian, &res.LeafWetness[i]); err != nil {
			return helpers.WrapErrWithEOF(err, "failed to read LeafTemperatures[%v]", i)
		}
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.InsideAlarms); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read InsideAlarms")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.RainAlarms); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read RainAlarms")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.OutsideAlarms); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read OutsideAlarms")
	}

	for i := range res.ExtraTempHumidityAlarms {
		if err := binary.Read(rdr, binary.LittleEndian, &res.ExtraTempHumidityAlarms[i]); err != nil {
			return helpers.WrapErrWithEOF(err, "failed to read ExtraTempHumidityAlarms[%v]", i)
		}
	}

	for i := range res.SoilAndLeafAlarms {
		if err := binary.Read(rdr, binary.LittleEndian, &res.SoilAndLeafAlarms[i]); err != nil {
			return helpers.WrapErrWithEOF(err, "failed to read SoilAndLeafAlarms[%v]", i)
		}
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.TransmitterBatteryStatus); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read TransmitterBatteryStatus")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.ConsoleBatteryVoltage); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read ConsoleBatteryVoltage")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.ForecastIcons); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read ForecastIcons")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.ForecastRuleNumber); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read ForecastRuleNumber")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.TimeOfSunrise); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read TimeOfSunrise")
	}

	if err := binary.Read(rdr, binary.LittleEndian, &res.TimeOfSunset); err != nil {
		return helpers.WrapErrWithEOF(err, "failed to read TimeOfSunset")
	}

	*d = res

	return nil
}

// MarshalBinary ...
func (d *Data) MarshalBinary() ([]byte, error) {
	wrtr := &bytes.Buffer{}

	if err := binary.Write(wrtr, binary.LittleEndian, []byte("LOO")); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write magic")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.BarTrend); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write BarTrend")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, PacketTypeLoop); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write PacketType")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.NextRecord); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write NextRecord")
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

	if err := binary.Write(wrtr, binary.LittleEndian, d.AvgWindSpeed10Min); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write AvgWindSpeedTenMin")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.WindDirection); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write WindDirection")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.ExtraTemperatures); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write ExtraTemperatures")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.SoilTemperatures); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write SoilTemperatures")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.LeafTemperatures); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write LeafTemperatures")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.OutsideHumidity); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write OutsideHumidity")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.ExtraHumidities); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write ExtraHumidities")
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

	if err := binary.Write(wrtr, binary.LittleEndian, d.DayRain); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write DayRain")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.MonthRain); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write MonthRain")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.YearRain); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write YearRain")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.DayET); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write DayET")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.MonthET); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write MonthET")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.YearET); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write YearET")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.SoilMoistures); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write SoilMoistures")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.LeafWetness); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write LeafTemperatures")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.InsideAlarms); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write InsideAlarms")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.RainAlarms); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write RainAlarms")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.OutsideAlarms); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write OutsideAlarms")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.ExtraTempHumidityAlarms); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write ExtraTempHumidityAlarms")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.SoilAndLeafAlarms); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write SoilAndLeafAlarms")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.TransmitterBatteryStatus); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write TransmitterBatteryStatus")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.ConsoleBatteryVoltage); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write ConsoleBatteryVoltage")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.ForecastIcons); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write ForecastIcons")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.ForecastRuleNumber); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write ForecastRuleNumber")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.TimeOfSunrise); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write TimeOfSunrise")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, d.TimeOfSunset); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write TimeOfSunset")
	}

	if err := binary.Write(wrtr, binary.LittleEndian, []byte("\n\r")); err != nil {
		return nil, helpers.WrapErrWithEOF(err, "failed to write EOL marker")
	}

	return wrtr.Bytes(), nil
}
