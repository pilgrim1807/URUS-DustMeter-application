package gpio

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFakeIO(t *testing.T) {
	r := require.New(t)

	io := NewFakeIO("gpiochip3", 155, "testdata/fake_io_input_true.txt")

	x, err := io.Read()
	r.NoError(err)
	r.Equal(true, x)

	err = io.Write(true)
	r.NoError(err)

	io = NewFakeIO("gpiochip3", 155, "testdata/fake_io_input_false.txt")

	x, err = io.Read()
	r.NoError(err)
	r.Equal(false, x)
}
