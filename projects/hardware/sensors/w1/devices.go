package w1

import (
	"bufio"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/pkg/errors"
)

// Known thermometer famaly ids.
const (
	W1ThermDS18S20  uint8 = 0x10
	W1ThermDS1822   uint8 = 0x22
	W1ThermDS18B20  uint8 = 0x28
	W1ThermDS1825   uint8 = 0x3B
	W1ThermDS28EA00 uint8 = 0x42
)

// Known kernel device drivers for w1 devices.
const (
	// Standard w1_therm compatible thermometer.
	W1Therm = "w1_therm"
	// All other devices will have this value.
	// It's not actually a driver name but we don't need
	// any other devices besides thermometer so for now we just gonna dump them all
	// in this category.
	W1Other = "other"
)

const w1sysfsPath = "/sys/bus/w1/devices"

var deviceFamilyMap = map[uint8]string{
	W1ThermDS18S20:  W1Therm,
	W1ThermDS1822:   W1Therm,
	W1ThermDS18B20:  W1Therm,
	W1ThermDS1825:   W1Therm,
	W1ThermDS28EA00: W1Therm,
}

// DeviceEnumerator enumerates devices connected to 1-wire bus.
type DeviceEnumerator interface {
	EnumerateDevices() ([]Device, error)
}

// Device contains the info about connected device.
type Device struct {
	// Name is a device name as set by the driver.
	Name string
	// Device family.
	Family uint8
	// Serial is a device serial number.
	Serial string
	// Driver is a driver name.
	Driver string
	// Path is a path to device directory on sysfs.
	Path string
}

type deviceEnumerator struct {
	searchPath string
}

var _ DeviceEnumerator = (*deviceEnumerator)(nil)

// NewDeviceEnumerator creates new instance of the device enumerator.
func NewDeviceEnumerator(searchPath string) DeviceEnumerator {
	return &deviceEnumerator{
		searchPath: searchPath,
	}
}

// EnumerateDevices enumerate all 1-wire slave devices registered in the system.
func (de *deviceEnumerator) EnumerateDevices() ([]Device, error) {
	masters, err := de.getMasters()
	if err != nil {
		return nil, errors.Wrap(err, "failed to enumerate master devices")
	}

	var devices []Device

	for _, master := range masters {
		slaves, err := de.getSlaves(master)
		if err != nil {
			return nil, errors.Wrapf(err, "failed to enumerate slaves for `%s`", master)
		}

		devices = append(devices, slaves...)
	}

	sort.SliceStable(devices, func(i, j int) bool {
		return devices[i].Path < devices[j].Path
	})

	return devices, nil
}

func (de *deviceEnumerator) getMasters() ([]string, error) {
	fsents, err := os.ReadDir(de.searchPath)
	if err != nil {
		return nil, errors.Wrapf(err, "failed to read directory %s", de.searchPath)
	}

	var masters []string

	for _, fsent := range fsents {
		if strings.HasPrefix(fsent.Name(), "w1_bus_master") {
			masters = append(masters, filepath.Join(de.searchPath, fsent.Name()))
		}
	}

	return masters, nil
}

func (de *deviceEnumerator) getSlaves(master string) ([]Device, error) {
	// NB: have to check slave counter because some idiot
	// decided that it would be fun to put something like "not found" in
	// the device name list if there is no actual devices, instead of returing empty list
	// and we don't want to relay on parsing of this shit.
	countRaw, err := os.ReadFile(filepath.Join(master, "w1_master_slave_count"))
	if err != nil {
		return nil, errors.Wrapf(err, "failed to read slave count for master `%s`", master)
	}

	count, err := strconv.Atoi(strings.TrimSpace(string(countRaw)))
	if err != nil {
		return nil, errors.Wrapf(err, "invalid device count: `%s`", string(countRaw))
	}

	if count == 0 {
		return nil, nil
	}

	fd, err := os.Open(filepath.Join(master, "w1_master_slaves"))
	if err != nil {
		return nil, errors.Wrapf(err, "failed to open slave device list")
	}
	defer fd.Close()

	scanner := bufio.NewScanner(fd)

	var slaves []Device

	for scanner.Scan() {
		device := strings.TrimSpace(scanner.Text())
		parts := strings.Split(device, "-")
		if len(parts) != 2 {
			return nil, errors.Errorf("failed to parse slave device name `%s`", device)
		}

		family, err := strconv.ParseUint(parts[0], 16, 8)
		if err != nil {
			return nil, errors.Wrapf(err, "failed to parse device family `%s`", parts[0])
		}

		driver, ok := deviceFamilyMap[uint8(family)]
		if !ok {
			driver = W1Other
		}

		slaves = append(slaves, Device{
			Name:   device,
			Family: uint8(family),
			Serial: parts[1],
			Driver: driver,
			Path:   filepath.Join(de.searchPath, device),
		})
	}

	if scanner.Err() != nil {
		return nil, errors.Wrap(scanner.Err(), "failed to read slave device list")
	}

	return slaves, nil
}
