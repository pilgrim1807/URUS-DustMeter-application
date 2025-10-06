//go:build linux

package wb7

import (
	"context"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/wirenboard/gpio"
)

func TestWait(t *testing.T) {
	r := require.New(t)

	gpioM := gpio.NewProviderMock()
	defer gpioM.AssertExpectations(t)

	lineM := gpio.NewLineMock()
	defer lineM.AssertExpectations(t)

	gpioM.On("RequestLine", "gpiochip0", 110, mock.Anything).Return(lineM, nil).Once()
	lineM.On("Value").Return(1, nil).Once()
	lineM.On("Value").Return(1, nil).Once()
	lineM.On("Value").Return(0, nil).Once()
	lineM.On("Close").Return(nil)

	h, err := NewEventHandler(context.Background(), gpioM, 110)
	r.NoError(err)

	res, err := h.Wait(context.Background())
	r.NoError(err)
	r.Equal(0, res)
}
