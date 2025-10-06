package gpio

import (
	"os"
	"strconv"
	"strings"

	"github.com/pkg/errors"
	log "github.com/sirupsen/logrus"
)

type fakeIO struct {
	chip              string
	offset            int
	readValueFilename string

	log *log.Entry
}

var _ IO = (*fakeIO)(nil)

// NewFakeIO creates a new fake GPIO input/output.
// It logs all writes and reads values from the specified file.
func NewFakeIO(chip string, offset int, readValueFilename string) IO {
	return &fakeIO{
		chip:              chip,
		offset:            offset,
		readValueFilename: readValueFilename,

		log: log.WithFields(log.Fields{
			"sys":         "fake-gpio",
			"gpio-chip":   chip,
			"gpio-offset": strconv.Itoa(offset),
		}),
	}
}

// Read reads a value from the file specified with readValueFilename.
// The file must contain a single base10 int value.
func (i *fakeIO) Read() (bool, error) {
	valBs, err := os.ReadFile(i.readValueFilename)
	if err != nil {
		return false, errors.Wrapf(err, "read fake value file")
	}

	valStr := strings.TrimSpace(string(valBs))

	val, err := strconv.Atoi(string(valStr))
	if err != nil {
		return false, errors.Wrapf(err, "parse fake value (%v)", string(valStr))
	}

	res := val != 0

	i.log.
		WithField("file", i.readValueFilename).
		Debugf("read: %v => %v", valStr, res)

	return res, nil
}

// Write logs the value being written.
func (i *fakeIO) Write(x bool) error {
	i.log.Warnf("write: %v", x)

	return nil
}
