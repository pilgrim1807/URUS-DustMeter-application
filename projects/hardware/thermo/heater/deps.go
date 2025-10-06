package heater

// GPIOOutput ...
type GPIOOutput interface {
	Write(bool) error
}
