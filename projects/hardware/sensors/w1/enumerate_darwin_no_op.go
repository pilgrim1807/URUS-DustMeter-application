//go:build darwin

package w1

// EnumerateDevices is a no-op on macos.
func EnumerateDevices() ([]Device, error) {
	return nil, nil
}
