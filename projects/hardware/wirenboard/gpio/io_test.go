//go:build linux

package gpio

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"github.com/warthog618/gpiod"
)

func TestInput(t *testing.T) {
	r := require.New(t)

	provM := NewProviderMock()
	defer provM.AssertExpectations(t)

	lineM := NewLineMock()
	defer lineM.AssertExpectations(t)

	provM.On("RequestLine", "chip0", 123, mock.MatchedBy(func(opts []gpiod.LineReqOption) bool {
		return opts[0] == gpiod.AsInput
	})).Return(lineM, nil).Once()
	lineM.On("Value").Return(1, nil).Once()
	lineM.On("Close").Return(nil).Once()

	in := newIOWithProvider(provM, "chip0", 123)
	val, err := in.Read()
	r.NoError(err)
	r.Equal(true, val)
}

func TestOutputValue(t *testing.T) {
	r := require.New(t)

	provM := NewProviderMock()
	defer provM.AssertExpectations(t)

	lineM := NewLineMock()
	defer lineM.AssertExpectations(t)

	provM.On(
		"RequestLine",
		"gpiochip0",
		10,
		mock.MatchedBy(
			func(opts []gpiod.LineReqOption) bool {
				return assert.Equal(t, []gpiod.LineReqOption{gpiod.AsOutput(1)}, opts)
			},
		),
	).Return(lineM, nil)

	lineM.On("Close").Return(nil).Once()

	out := newIOWithProvider(provM, "gpiochip0", 10)
	err := out.Write(true)
	r.NoError(err)
}
