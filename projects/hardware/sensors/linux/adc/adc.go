package adc

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/pkg/errors"
)

const sysfsRoot = "/sys/bus/iio/devices/"

// Input used to get access to linux adc inputs.
type Input struct {
	dataSource string
	scale      float64
}

// New creates a new input source
func New(name string, channel int) (*Input, error) {
	return newWithSysfsRoot(sysfsRoot, name, channel)
}

func newWithSysfsRoot(root string, name string, channel int) (*Input, error) {
	deviceRoot, err := findDevice(root, name)
	if err != nil {
		return nil, errors.Wrap(err, "find device")
	}

	rawDataSource, err := getRawDataSource(deviceRoot, channel)
	if err != nil {
		return nil, errors.Wrap(err, "get raw data source")
	}

	scale, err := getScale(deviceRoot, channel)
	if err != nil {
		return nil, errors.Wrap(err, "get scale")
	}

	return &Input{
		dataSource: rawDataSource,
		scale:      scale,
	}, nil
}

// Value returns input voltage in millivolts
func (i *Input) Value() (float64, error) {
	rawVal, err := os.ReadFile(i.dataSource)
	if err != nil {
		return 0, errors.Wrap(err, "read raw data")
	}

	val, err := strconv.ParseFloat(
		strings.TrimSpace(string(rawVal)),
		64,
	)
	if err != nil {
		return 0, errors.Wrap(err, "parse raw data")
	}

	return val * i.scale, nil
}

func findDevice(root string, name string) (string, error) {
	devs, err := os.ReadDir(root)
	if err != nil {
		return "", errors.Wrap(err, "read dir")
	}

	availableInputs := []string{}

	for _, dev := range devs {
		devNameRaw, err := os.ReadFile(filepath.Join(root, dev.Name(), "name"))
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return "", errors.Wrap(err, "read name file")
		}

		devName := strings.TrimSpace(string(devNameRaw))

		if devName == name {
			return filepath.Join(root, dev.Name()), nil
		}

		availableInputs = append(availableInputs, devName)
	}
	return "", errors.Errorf("input `%s` not found, available inputs are: %v", name, availableInputs)
}

func getRawDataSource(deviceRoot string, channel int) (string, error) {
	source := filepath.Join(deviceRoot, fmt.Sprintf("in_voltage%d_raw", channel))
	if _, err := os.Stat(source); err != nil {
		if os.IsNotExist(err) {
			return "", errors.New("invalid channel")
		}
		return "", errors.Wrap(err, "get file stat for raw data source")
	}

	return source, nil
}

func getScale(deviceRoot string, channel int) (float64, error) {
	scaleRaw, err := os.ReadFile(filepath.Join(deviceRoot, fmt.Sprintf("in_voltage%d_scale", channel)))
	if err != nil {
		return 0, errors.Wrap(err, "read data scale")
	}

	scale, err := strconv.ParseFloat(strings.TrimSpace(string(scaleRaw)), 64)
	if err != nil {
		return 0, errors.Wrap(err, "parse data scale")
	}
	return scale, nil
}
