//go:build darwin

package gpio

import "fmt"

type io struct{}

var _ IO = (*io)(nil)

// NewIO creates new Input instance.
func NewIO(chip string, offset int) IO {
	return &io{}
}

func (i *io) Read() (bool, error) {
	return false, fmt.Errorf("Read() is no-op on macos")
}

func (i *io) Write(bool) error {
	return fmt.Errorf("Write() is no-op on macos")
}
