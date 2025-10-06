package thermo

import (
	"context"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/require"
	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
)

func TestThermoSource(t *testing.T) {
	r := require.New(t)
	mockCtrl := gomock.NewController(t)
	ctx := context.Background()

	clientM := NewMockClient(mockCtrl)
	clientM.EXPECT().
		IsHeaterEnabled(ctx).
		Return(
			true,
			nil,
		)

	src, err := New(clientM)
	r.NoError(err)

	res, err := src.Poll(ctx)
	r.NoError(err)
	r.Equal(data.Values{
		"heater_on": 1,
	}, res)

	channels := src.OutputChannels()
	r.Equal([]schema.Channel{
		"heater_on",
	}, channels)
}
