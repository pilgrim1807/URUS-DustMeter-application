package healthchecks

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCombine(t *testing.T) {
	r := require.New(t)

	var (
		ctl1, ctl2 int
		fn1        = func() bool { ctl1++; return true }
		fn2        = func() bool { ctl2++; return true }
	)

	fn := Combine(fn1, fn2)
	ok := fn()
	r.True(ok)
	r.Equal(1, ctl1)
	r.Equal(1, ctl2)
}

func TestCombinePartialFailure(t *testing.T) {
	r := require.New(t)

	var (
		ctl1, ctl2 int
		fn1        = func() bool { ctl1++; return false }
		fn2        = func() bool { ctl2++; return true }
	)

	fn := Combine(fn1, fn2)
	ok := fn()
	r.False(ok)
	r.Equal(1, ctl1)
	r.Equal(0, ctl2)
}
