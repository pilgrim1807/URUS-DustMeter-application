package deviceproxy

import (
	"fmt"
	"strings"

	"github.com/samber/lo"

	"urus.city/projects/hardware/deviceproxy/models"
)

type noSuchDeviceError struct {
	missingDeviceName string
	availableDevices  []string
}

func newNoSuchDeviceError(missingDevName string, availDevs []models.Device) noSuchDeviceError {
	return noSuchDeviceError{
		missingDeviceName: missingDevName,
		availableDevices: lo.Map(availDevs, func(d models.Device, _ int) string {
			return d.Name
		}),
	}
}

func (e noSuchDeviceError) Error() string {
	availDevs := strings.Join(lo.Map(e.availableDevices, func(dName string, _ int) string {
		return "'" + dName + "'"
	}), ", ")

	return fmt.Sprintf(
		"device `%s` is not configured on the device proxy; available devices: [%v]",
		e.missingDeviceName,
		availDevs,
	)
}
