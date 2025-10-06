package gpio

// Input used only to generate mock for gpio.Input in tests
type Input interface {
	Read() (bool, error)
}
