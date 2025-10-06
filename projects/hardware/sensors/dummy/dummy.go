package dummy

import (
	"context"

	"github.com/pkg/errors"

	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
	"urus.city/projects/hardware/engine/source"
	"urus.city/projects/hardware/sensors"
	"urus.city/projects/hardware/sensors/dummy/generators"
)

var _ source.PollableSource = (*dummy)(nil)

type dummy struct {
	name      string
	generator generators.Generator
}

// New ...
func New(name string, g generators.Generator) source.PollableSource {
	return &dummy{
		name:      name,
		generator: g,
	}
}

// Poll ...
func (d *dummy) Poll(ctx context.Context) (data.Values, error) {
	v, err := d.generator.Generate(ctx)
	if err != nil {
		return nil, err
	}

	return data.Values{
		d.name: v,
	}, nil
}

// OutputChannels ...
func (d *dummy) OutputChannels() []schema.Channel {
	return []schema.Channel{d.name}
}

// Read ...
func (d *dummy) Read(ctx context.Context) ([]sensors.Reading, error) {
	return nil, errors.New("legacy interface not supported")
}
