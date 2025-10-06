package gpio

import (
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/require"
)

func TestSwitcher(t *testing.T) {
	var (
		r        = require.New(t)
		mockCtrl = gomock.NewController(t)
	)

	gpiooM := NewMockOutput(mockCtrl)

	sw := NewSwitcher(gpiooM)

	c1 := gpiooM.EXPECT().Write(true)
	gpiooM.EXPECT().Write(false).After(c1)

	err := sw.Switch(true)
	r.NoError(err)

	err = sw.Switch(false)
	r.NoError(err)
}
