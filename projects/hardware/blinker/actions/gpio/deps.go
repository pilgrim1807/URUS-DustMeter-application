package gpio

// Output is used to write the state to a gpio pin.
type Output interface {
	Write(bool) error
}
