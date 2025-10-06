package deviceproxy

import (
	"context"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/deviceproxy/models"
	"urus.city/projects/hardware/engine/data"
)

func TestSourceProvider(t *testing.T) {
	var (
		r        = require.New(t)
		mockCtrl = gomock.NewController(t)
	)

	clientM := NewMockClient(mockCtrl)
	clientM.
		EXPECT().
		ListDevices(gomock.Any()).
		Return(
			[]models.Device{
				{Name: "dev147", Channels: []string{"ch1", "ch3"}},
				{Name: "dev148", Channels: []string{"ch3123"}},
			},
			nil,
		)

	prov, err := NewSourceProvider(context.Background(), clientM)
	r.NoError(err)

	src, err := prov.NewSource("dev147")
	r.NoError(err)

	r.Equal([]string{"ch1", "ch3"}, src.OutputChannels())

	clientM.
		EXPECT().
		PollDevice(gomock.Any(), "dev147").
		Return(
			data.Values{"x": 1, "y": 5},
			nil,
		)

	vals, err := src.Poll(context.Background())
	r.NoError(err)
	r.Equal(data.Values{"x": 1, "y": 5}, vals)

	// nonexistent device
	_, err = prov.NewSource("WTF")
	r.Error(err)
	r.ErrorContains(err, "device `WTF` is not configured on the device proxy")
	r.ErrorContains(err, "available devices: ['dev147', 'dev148']")
}
