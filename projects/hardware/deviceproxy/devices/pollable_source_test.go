package devices

import (
	"context"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
)

func TestPoll(t *testing.T) {
	var (
		r        = require.New(t)
		mockCtrl = gomock.NewController(t)
	)

	srcM := NewMockPollableSource(mockCtrl)

	srcM.
		EXPECT().
		Poll(gomock.Any()).
		Return(data.Values{"a": 1}, nil)

	dev := NewPollableSourceDevice(srcM)

	vals, err := dev.Poll(context.Background())
	r.NoError(err)
	r.Equal(data.Values{"a": 1}, vals)
}

func TestOutputChannels(t *testing.T) {
	var (
		r        = require.New(t)
		mockCtrl = gomock.NewController(t)
	)

	srcM := NewMockPollableSource(mockCtrl)

	srcM.
		EXPECT().
		OutputChannels().
		Return([]schema.Channel{"ch1"})

	dev := NewPollableSourceDevice(srcM)

	chans, err := dev.OutputChannels(context.Background())
	r.NoError(err)
	r.Equal([]schema.Channel{"ch1"}, chans)
}
