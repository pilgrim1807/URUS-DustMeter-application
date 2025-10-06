//go:build linux

package w1

// EnumerateDevices enumerates devices using standard sysfs search path.
func EnumerateDevices() ([]Device, error) {
	return NewDeviceEnumerator(w1sysfsPath).EnumerateDevices()
}
