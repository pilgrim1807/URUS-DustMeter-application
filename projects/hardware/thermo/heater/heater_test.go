package heater

import (
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/require"
)

func TestHeater(t *testing.T) {
	r := require.New(t)
	mockCtrl := gomock.NewController(t)

	outputM := NewMockGPIOOutput(mockCtrl)
	outputM.EXPECT().
		Write(true).
		Return(nil).
		Times(1)

	heater, err := New(outputM, true)
	r.NoError(err)
	r.Equal(true, heater.IsEnabled())

	outputM.EXPECT().
		Write(false).
		Return(nil).
		Times(1)

	err = heater.Switch(false)
	r.NoError(err)
	r.Equal(false, heater.IsEnabled())
}
