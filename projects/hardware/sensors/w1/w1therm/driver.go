package w1therm

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/pkg/errors"

	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
	"urus.city/projects/hardware/engine/source"
)

const channel = "value"
const dataFilename = "w1_slave"

type driver struct {
	device string
}

var _ source.PollableSource = (*driver)(nil)

// New creates new pollable source reading data from w1_term compatible thermometer.
func New(device string) (source.PollableSource, error) {
	return &driver{
		device: filepath.Join(device, dataFilename),
	}, nil
}

// Poll ...
func (d *driver) Poll(ctx context.Context) (data.Values, error) {
	rawData, err := os.ReadFile(d.device)
	if err != nil {
		return nil, errors.Wrapf(err, "failed to read device data from %s", d.device)
	}

	lines := strings.Split(string(rawData), "\n")
	if len(lines) < 2 {
		return nil, errors.Errorf("got invalid data from %s", d.device)
	}

	if !strings.Contains(lines[0], "crc=") {
		return nil, errors.New("error parsing crc")
	}

	if !strings.Contains(lines[0], "YES") {
		return nil, errors.New("invalid crc")
	}

	parts := strings.Split(lines[1], "t=")
	if len(parts) != 2 {
		return nil, errors.Errorf("error parsing temperature")
	}

	tempRaw, err := strconv.Atoi(strings.TrimSpace(parts[1]))
	if err != nil {
		return nil, errors.Wrap(err, "failed to convert temperature value")
	}

	return data.Values{
		channel: float64(tempRaw) / 1000,
	}, nil
}

// OutputChannels ...
func (d *driver) OutputChannels() []schema.Channel {
	return []schema.Channel{
		channel,
	}
}
