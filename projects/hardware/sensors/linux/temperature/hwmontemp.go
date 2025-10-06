package hwmontemp

import (
	"context"
	"os"
	"strconv"
	"strings"

	"github.com/samber/lo"

	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
	"urus.city/projects/hardware/engine/source"
	"urus.city/projects/hardware/sensors"
)

var _ source.PollableSource = (*hwmontemp)(nil)

const channelName = "value"

type hwmontemp struct {
	source string
}

// New ...
func New(source string) source.PollableSource {
	return &hwmontemp{
		source: source,
	}
}

// Poll ...
func (p *hwmontemp) Poll(context.Context) (data.Values, error) {
	rawData, err := os.ReadFile(p.source)
	if err != nil {
		return nil, err
	}

	v, err := parseData(rawData)
	if err != nil {
		return nil, err
	}

	return data.Values{
		channelName: v,
	}, nil
}

// Read ...
func (p *hwmontemp) Read(ctx context.Context) ([]sensors.Reading, error) {
	readings, err := p.Poll(ctx)
	if err != nil {
		return nil, err
	}

	return lo.MapToSlice(readings, func(name string, value float64) sensors.Reading {
		return sensors.Reading{Name: name, Value: value}
	}), nil
}

// OutputChannels ...
func (p *hwmontemp) OutputChannels() []schema.Channel {
	return []schema.Channel{
		channelName,
	}
}

func parseData(data []byte) (float64, error) {
	s := string(data)
	s = strings.Trim(s, "\n")

	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, err
	}

	return f / 1000, nil
}
