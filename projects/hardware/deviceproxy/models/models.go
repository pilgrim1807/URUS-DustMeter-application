package models

// Device represents the information about a device managed by the device
// proxy.
type Device struct {
	// Name is the device name. Unique among the devices. It's like an ID.
	Name string
	// Channels is the device's output channels.
	Channels []string
}
