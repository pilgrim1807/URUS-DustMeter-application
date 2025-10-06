package buzzer

import (
	"io"
	"os"

	"github.com/pkg/errors"
)

type sysfs interface {
	WriteValue(path string, value string) error
	ReadValue(path string) (string, error)
}

type sysfsImpl struct {
}

func (s *sysfsImpl) WriteValue(path string, value string) error {
	fd, err := os.OpenFile(path, os.O_WRONLY, 0)
	if err != nil {
		return errors.Wrapf(err, "failed to open file `%s` for writing", path)
	}
	defer fd.Close()

	_, err = fd.Write([]byte(value))
	return errors.Wrap(err, "write failed")
}

func (s *sysfsImpl) ReadValue(path string) (string, error) {
	fd, err := os.OpenFile(path, os.O_RDONLY, 0)
	if err != nil {
		return "", errors.Wrapf(err, "failed to open file `%s` for reading", path)
	}
	defer fd.Close()

	buff := make([]byte, 32)
	value := ""

	for {
		n, err := fd.Read(buff)
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return "", errors.Wrap(err, "read faied")
		}
		value += string(buff[:n])
	}

	return value, nil
}

func newSysfs() sysfs {
	return &sysfsImpl{}
}
