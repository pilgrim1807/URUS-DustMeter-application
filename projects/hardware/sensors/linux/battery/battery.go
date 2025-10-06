package battery

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/pkg/errors"

	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
	"urus.city/projects/hardware/engine/source"
)

// Possible status values from linux kernel docs [https://www.kernel.org/doc/Documentation/ABI/testing/sysfs-class-power]
const (
	// StatusInvalid status parsing resulted in unknown value or error.
	// This value is the internal value to determine parse error and not defined in linux kernel.
	StatusInvalid     = 0
	StatusUnknown     = 1
	StatusCharging    = 2
	StatusDischarging = 3
	StatusNotCharging = 4
	StatusFull        = 5
)

// Possible health values from linux kernel docs.
const (
	// HealthInvalid health parsing resulted in unknown value or error.
	// This is the internal value to determina parse error and not defined in linux kernel.
	HealthInvalid             = 0
	HealthUnknown             = 1
	HealthGood                = 2
	HealthOverheat            = 3
	HealthDead                = 4
	HealthOvervoltage         = 5
	HealthFailure             = 6
	HealthCold                = 7
	HealthWatchdogTimeExpire  = 8
	HealthSafetyTimerExpire   = 9
	HealthOverCurrent         = 10
	HealthCalibrationRequired = 11
	HealthWarm                = 12
	HealhCool                 = 13
	HealthHot                 = 14
	HealthNoBattery           = 15
)

const (
	capacityFilename = "capacity"
	currentFilename  = "current_now"
	healthFilename   = "health"
	statusFilename   = "status"
	voltageFilename  = "voltage_now"
)

var statusMap = map[string]int{
	"Unknown":      StatusUnknown,
	"Charging":     StatusCharging,
	"Discharging":  StatusDischarging,
	"Not charging": StatusNotCharging,
	"Full":         StatusFull,
}

var healthMap = map[string]int{
	"Unknown":               HealthUnknown,
	"Good":                  HealthGood,
	"Overheat":              HealthOverheat,
	"Dead":                  HealthDead,
	"Over voltage":          HealthOvervoltage,
	"Unspecified failure":   HealthFailure,
	"Cold":                  HealthCold,
	"Watchdog timer expire": HealthWatchdogTimeExpire,
	"Safety timer expire":   HealthSafetyTimerExpire,
	"Over current":          HealthOverCurrent,
	"Calibration required":  HealthCalibrationRequired,
	"Warm":                  HealthWarm,
	"Cool":                  HealthCold,
	"Hot":                   HealthHot,
	"No battery":            HealthNoBattery,
}

type batterySource struct {
	source string
}

var _ source.PollableSource = (*batterySource)(nil)

// New creates new source reading battery status from linux sysfs.
func New(source string) source.PollableSource {
	return &batterySource{
		source: source,
	}
}

// Poll ...
func (s *batterySource) Poll(context.Context) (data.Values, error) {
	capacity, err := s.readCapacity()
	if err != nil {
		return nil, errors.Wrap(err, "failed to read capacity")
	}

	current, err := s.readCurrent()
	if err != nil {
		return nil, errors.Wrap(err, "failed to read current")
	}

	health, err := s.readHealth()
	if err != nil {
		return nil, errors.Wrap(err, "failed to read health")
	}

	status, err := s.readStatus()
	if err != nil {
		return nil, errors.Wrap(err, "failed to read status")
	}

	voltage, err := s.readVotage()
	if err != nil {
		return nil, errors.Wrap(err, "failed to read voltage")
	}

	return data.Values{
		ChannelCapacity: capacity,
		ChannelCurrent:  current,
		ChannelHealth:   health,
		ChannelStatus:   status,
		ChannelVoltage:  voltage,
	}, nil
}

// OutputChannels ...
func (s *batterySource) OutputChannels() []schema.Channel {
	return []schema.Channel{
		ChannelCapacity,
		ChannelCurrent,
		ChannelHealth,
		ChannelStatus,
		ChannelVoltage,
	}
}

func (s *batterySource) readFile(filename string) (string, error) {
	data, err := os.ReadFile(filepath.Join(s.source, filename))
	if err != nil {
		return "", errors.Wrapf(err, "failed to read %s", filename)
	}

	return strings.TrimSpace(string(data)), nil
}

func (s *batterySource) parseNumber(filename string) (float64, error) {
	raw, err := s.readFile(filename)
	if err != nil {
		return 0, errors.Wrap(err, "failed to read source file")
	}

	val, err := strconv.ParseFloat(string(raw), 64)
	if err != nil {
		return 0, errors.Wrapf(err, "invalid float value `%s`", string(raw))
	}

	return val, nil
}

func (s *batterySource) parseString(filename string, searchMap map[string]int) (float64, error) {
	raw, err := s.readFile(filename)
	if err != nil {
		return 0, errors.Wrap(err, "failed to read source file")
	}

	val, found := searchMap[raw]
	if !found {
		return 0, nil
	}

	return float64(val), nil
}

func (s *batterySource) readCapacity() (float64, error) {
	return s.parseNumber(capacityFilename)
}

func (s *batterySource) readCurrent() (float64, error) {
	val, err := s.parseNumber(currentFilename)
	if err != nil {
		return 0, errors.Wrap(err, "failed to parse current")
	}

	return val / 100000, nil
}

func (s *batterySource) readHealth() (float64, error) {
	val, err := s.parseString(healthFilename, healthMap)
	if err != nil {
		return 0, errors.Wrap(err, "failed to parse health")
	}

	return val, err
}

func (s *batterySource) readStatus() (float64, error) {
	val, err := s.parseString(statusFilename, statusMap)
	if err != nil {
		return 0, errors.Wrap(err, "failed to parse status")
	}
	return val, nil
}

func (s *batterySource) readVotage() (float64, error) {
	val, err := s.parseNumber(voltageFilename)
	if err != nil {
		return 0, errors.Wrap(err, "failed to parse voltage")
	}

	return val / 1000000, nil
}
