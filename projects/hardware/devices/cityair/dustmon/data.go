package dustmon

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/mitchellh/mapstructure"
	"github.com/pkg/errors"
)

// Data  used to decode raw data from CityAir dust monitor.
type Data struct {
	DeviceID                     string  `mapstructure:"ID"`
	DeviceUptime                 float64 `mapstructure:"WT"`
	MainSensorUptime             float64 `mapstructure:"PmMH"`
	ReserveSensorUptime          float64 `mapstructure:"PrMH"`
	Voltage                      float64 `mapstructure:"DevV"`
	MainSensorCurrent            float64 `mapstructure:"PmCur"`
	ReserveSensorCurrent         float64 `mapstructure:"PrCur"`
	HeaterCurrent                float64 `mapstructure:"HeaterCur"`
	PM1Primary                   float64 `mapstructure:"PM1"`
	PM1Reserve                   float64 `mapstructure:"PR1"`
	PM25Primary                  float64 `mapstructure:"PM2"`
	PM25Reserve                  float64 `mapstructure:"PR2"`
	PM10Primary                  float64 `mapstructure:"PM9"`
	PM10Reserve                  float64 `mapstructure:"PR9"`
	PMTotalPrimary               float64 `mapstructure:"TSPM"`
	PMTotalReserve               float64 `mapstructure:"TSPR"`
	SensorTemperature0           float64 `mapstructure:"T0"`
	SensorTemperature1           float64 `mapstructure:"T1"`
	SensorTemperature2           float64 `mapstructure:"T2"`
	SensorTemperature3           float64 `mapstructure:"T3"`
	SensorTemperature4           float64 `mapstructure:"T4"`
	CPUTemperature               float64 `mapstructure:"DevT"`
	TemperatureErrorFlagsPrimary float64 `mapstructure:"PmTempOut"`
	TemperatureErrorFlagsReserve float64 `mapstructure:"PrTempOut"`
	HeaterFlags                  float64 `mapstructure:"ForceHeat"`
	FanErrorFlags                float64 `mapstructure:"check_Fan"`
}

// MarshalBinary ...
func (d *Data) MarshalBinary() ([]byte, error) {
	var mapper map[string]any

	err := mapstructure.Decode(d, &mapper)
	if err != nil {
		return nil, errors.Wrap(err, "decode data to map")
	}

	parts := make([]string, 0, len(mapper))

	for key, val := range mapper {
		parts = append(parts, d.unparseValue(key, val))
	}

	sort.Strings(parts)

	return []byte(strings.Join(parts, " ")), nil
}

// UnmarshalBinary ...
func (d *Data) UnmarshalBinary(data []byte) error {
	fields := strings.Fields(string(data))

	mapper := make(map[string]any)

	for _, f := range fields {
		parts := strings.Split(f, "=")
		if len(parts) != 2 {
			return errors.New("invalid data")
		}

		key := parts[0]
		val, err := d.parseValue(key, parts[1])
		if err != nil {
			return errors.Wrap(err, "parse value")
		}
		mapper[key] = val
	}

	var res Data

	decoder, err := mapstructure.NewDecoder(&mapstructure.DecoderConfig{
		ErrorUnused: true,
		Result:      &res,
	})
	if err != nil {
		return errors.Wrap(err, "create decoder")
	}

	err = decoder.Decode(mapper)
	if err != nil {
		return errors.Wrap(err, "decode data")
	}

	*d = res

	return nil
}

func (d *Data) parseValue(key, val string) (any, error) {
	var procFn func(val string) (any, error)

	switch key {
	case "ID":
		procFn = toString
	default:
		procFn = toFloat64
	}

	return procFn(val)
}

func (d *Data) unparseValue(key, val any) string {
	switch key {
	case "ID":
		return fmt.Sprintf("%s=%s", key, val)
	default:
		return fmt.Sprintf("%s=%s", key, strconv.FormatFloat(val.(float64), 'f', -1, 64))
	}
}

func toString(val string) (any, error) {
	return val, nil
}

func toFloat64(val string) (any, error) {
	return strconv.ParseFloat(val, 64)
}
