package generics

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/exp/constraints"
)

func TestNilOrCallback(t *testing.T) {
	r := require.New(t)

	type (
		A struct{ s string }
		B struct{ sLen int }
	)

	giveX := &A{s: "fox"}

	giveCallback := func(a *A) *B { return &B{len((*a).s)} }

	exp := &B{sLen: 3}

	got := NilOrCallback(giveX, giveCallback)
	r.Equal(exp, got)

	got = NilOrCallback(nil, giveCallback)
	r.Nil(got)
}

func TestNilOrCallbackWithValue(t *testing.T) {
	r := require.New(t)

	type (
		A struct{ s string }
		B struct{ sLen int }
	)

	giveX := &A{s: "fox"}

	giveCallback := func(a A) *B { return &B{len(a.s)} }

	exp := &B{sLen: 3}

	got := NilOrCallbackWithValue(giveX, giveCallback)
	r.Equal(exp, got)

	got = NilOrCallbackWithValue(nil, giveCallback)
	r.Nil(got)
}

func TestPipe2(t *testing.T) {
	r := require.New(t)

	give := 10
	exp := 12
	got := Pipe2(
		add1[int, float64],
		add1[float64, int],
	)(give)
	r.Equal(exp, got)
}

func TestPipe3(t *testing.T) {
	r := require.New(t)

	give := 10
	exp := 13.0
	got := Pipe3(
		add1[int, float64],
		add1[float64, int],
		add1[int, float64],
	)(give)
	r.Equal(exp, got)
}

func TestPipe2WithError(t *testing.T) {
	var (
		err1 = errors.New("errOne")
		err2 = errors.New("errTwo")
	)

	tcs := []struct {
		name               string
		give               int
		giveErr1, giveErr2 error
		exp                int
		expErr             error
	}{
		{
			name: "no error",
			give: 10,
			exp:  12,
		},
		{
			name:     "error on call last function",
			give:     10,
			giveErr1: nil,
			giveErr2: err2,
			exp:      12,
			expErr:   err2,
		},
		{
			name:     "error on call first function",
			give:     10,
			giveErr1: err1,
			giveErr2: err2,
			exp:      0,
			expErr:   err1,
		},
		{
			name:     "double check, error only on call first function",
			give:     10,
			giveErr1: err1,
			giveErr2: nil,
			exp:      0,
			expErr:   err1,
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)
			got, err := Pipe2WithError(
				callFuncAndThrowError(add1[int, float64], tc.giveErr1),
				callFuncAndThrowError(add1[float64, int], tc.giveErr2),
			)(tc.give)
			r.ErrorIs(err, tc.expErr)
			r.Equal(tc.exp, got)
		})
	}
}

func TestPipe3WithError(t *testing.T) {
	var (
		err1 = errors.New("errOne")
		err2 = errors.New("errTwo")
		err3 = errors.New("errThree")
	)

	tcs := []struct {
		name                         string
		give                         int
		giveErr1, giveErr2, giveErr3 error
		exp                          float64
		expErr                       error
	}{
		{
			name: "no error",
			give: 10,
			exp:  13.0,
		},
		{
			name:     "error on call last function",
			give:     10,
			giveErr1: nil,
			giveErr2: nil,
			giveErr3: err3,
			exp:      13.0,
			expErr:   err3,
		},
		{
			name:     "error on call second function",
			give:     10,
			giveErr1: nil,
			giveErr2: err2,
			giveErr3: err3,
			exp:      0.0,
			expErr:   err2,
		},
		{
			name:     "double check, error only on call second function",
			give:     10,
			giveErr1: nil,
			giveErr2: err2,
			giveErr3: nil,
			exp:      0.0,
			expErr:   err2,
		},
		{
			name:     "error on call first function",
			give:     10,
			giveErr1: err1,
			giveErr2: err2,
			giveErr3: err3,
			exp:      0.0,
			expErr:   err1,
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)
			got, err := Pipe3WithError(
				callFuncAndThrowError(add1[int, float64], tc.giveErr1),
				callFuncAndThrowError(add1[float64, int], tc.giveErr2),
				callFuncAndThrowError(add1[int, float64], tc.giveErr3),
			)(tc.give)
			r.Equal(tc.exp, got)
			r.ErrorIs(err, tc.expErr)
		})
	}
}

func add1[T, R constraints.Integer | constraints.Float](t T) R {
	return R(t + 1)
}

func callFuncAndThrowError[T, R any](fn func(T) R, err error) func(T) (R, error) {
	return func(t T) (R, error) {
		return fn(t), err
	}
}
