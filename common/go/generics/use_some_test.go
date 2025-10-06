package generics

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestUseSome(t *testing.T) {
	r := require.New(t)

	res := UseSome(
		Use(1),
		Use(2).If(true),
		Use(3).If(false),
		Use(4),
		UseF(func() int { panic("lol") }).If(false),
		UseF(func() int { return 42 }),
	)

	r.Equal([]int{1, 2, 4, 42}, res)
}

func TestUseSomeWithError(t *testing.T) {
	r := require.New(t)

	// no error
	res, err := UseSomeWithError(
		UseE(1),
		UseE(2).If(true),
		UseE(3).If(false),
		UseE(4),
		UseEF(func() (int, error) { panic("lol") }).If(false),
		UseEF(func() (int, error) { return 42, nil }),
	)
	r.NoError(err)
	r.Equal([]int{1, 2, 4, 42}, res)

	// with error
	res, err = UseSomeWithError(
		UseE(1),
		UseE(2).If(true),
		UseE(3).If(false),
		UseE(4),
		UseEF(func() (int, error) { panic("lol") }).If(false),
		UseEF(func() (int, error) { return 42, fmt.Errorf("hello") }),
	)
	r.Error(err)
	r.Empty(res)
}
