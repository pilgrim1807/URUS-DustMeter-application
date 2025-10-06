package gpio

// Input used to read the state from gpio pin.
type Input interface {
	Read() (bool, error)
}

// Output used to write the state to gpio pin.
type Output interface {
	Write(bool) error
}

// IO is a combined interface to read and write to/from gpio pin.
type IO interface {
	Input
	Output
}
