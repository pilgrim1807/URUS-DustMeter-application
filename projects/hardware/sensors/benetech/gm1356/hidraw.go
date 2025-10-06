package gm1356

import (
	"io"
	"os"

	"github.com/pkg/errors"
)

// ReadWriter ...
type ReadWriter interface {
	Read(p []byte) (n int, err error)
	Write(p []byte) (n int, err error)
}

// HIDRawDevice ...
type HIDRawDevice interface {
	ReadWriter
	Transaction(func(io.ReadWriter) error) error
}

type device struct {
	path string
}

var _ HIDRawDevice = (*device)(nil)

// NewDevice ...
func NewDevice(path string) HIDRawDevice {
	return &device{
		path: path,
	}
}

func (d *device) Read(p []byte) (n int, err error) {
	return n, d.Transaction(func(rw io.ReadWriter) error {
		n, err = rw.Read(p)
		return err
	})
}

func (d *device) Write(p []byte) (n int, err error) {
	return n, d.Transaction(func(rw io.ReadWriter) error {
		n, err = rw.Write(p)
		return err
	})
}

func (d *device) Transaction(txFn func(io.ReadWriter) error) error {
	fd, err := os.OpenFile(d.path, os.O_RDWR, 0)
	if err != nil {
		return errors.Wrap(err, "open device file")
	}
	defer fd.Close()

	return txFn(fd)
}
