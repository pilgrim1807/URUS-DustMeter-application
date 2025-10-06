package dummy

import (
	"context"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/sensors/dummy/generators/mock"
)

func TestDummy(t *testing.T) {
	r := require.New(t)

	m := mock.New()
	defer m.AssertExpectations(t)
	m.On("Generate").Return(1234.0, nil).Once()

	d := New("test", m)

	v, err := d.Poll(context.Background())
	r.NoError(err)
	r.Equal(data.Values{
		"test": 1234,
	}, v)
	r.Equal(d.OutputChannels(), lo.Keys(v))
}
