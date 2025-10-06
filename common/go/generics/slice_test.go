package generics

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestToSlice(t *testing.T) {
	r := require.New(t)

	r.Equal(([]int)(nil), ToSlice[int](), "nothing")
	r.Equal(([]int)(nil), ToSlice[int](nil...), "nil-slice")
	r.Equal([]int{}, ToSlice([]int{}...), "empty-slice")
	r.Equal([]int{1}, ToSlice(1), "one")
	r.Equal([]int{1, 2}, ToSlice(1, 2), "two")
}

func TestPrepend(t *testing.T) {
	r := require.New(t)

	r.Equal([]int{1}, Prepend(1, nil), "nil")
	r.Equal([]int{1}, Prepend(1, []int(nil)), "nil-slice")
	r.Equal([]int{1}, Prepend(1, []int{}), "empty")
	r.Equal([]int{1, 2, 3}, Prepend(1, []int{2, 3}), "add two")
}

func TestMapWithError(t *testing.T) {
	cases := []struct {
		name string

		xs []int
		fn func(int, int) (string, error)

		expRes []string
		expErr error
	}{
		{
			name: "no error: empty slice",

			xs: []int{},
			fn: func(x int, i int) (string, error) {
				return fmt.Sprintf("%v:%v", i, x), nil
			},

			expRes: []string{},
			expErr: nil,
		},
		{
			name: "no error: regular map",

			xs: []int{10, 20, 30},
			fn: func(x int, i int) (string, error) {
				return fmt.Sprintf("%v:%v", i, x), nil
			},

			expRes: []string{"0:10", "1:20", "2:30"},
			expErr: nil,
		},
		{
			name: "error: stops on first callback error",

			xs: []int{10, 20, 30},
			fn: func(x int, i int) (string, error) {
				if i == 1 {
					return "", fmt.Errorf("stop pls")
				}
				return "abc", nil
			},

			expRes: nil,
			expErr: fmt.Errorf("stop pls"),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)

			res, err := MapWithError(tc.xs, tc.fn)

			if tc.expErr != nil {
				r.Error(err)
				r.Equal(tc.expErr, err)
				return
			}

			r.Equal(tc.expRes, res)
		})
	}
}

func TestFilterMapWithError(t *testing.T) {
	cases := []struct {
		name string

		xs []int
		fn func(int, int) (string, bool, error)

		expRes []string
		expErr error
	}{
		{
			name: "no error: empty slice",

			xs: []int{},
			fn: func(x int, i int) (string, bool, error) {
				return fmt.Sprintf("%v:%v", i, x), true, nil
			},

			expRes: []string{},
			expErr: nil,
		},
		{
			name: "no error: regular map",

			xs: []int{10, 20, 30},
			fn: func(x int, i int) (string, bool, error) {
				return fmt.Sprintf("%v:%v", i, x), x >= 20, nil
			},

			expRes: []string{"1:20", "2:30"},
			expErr: nil,
		},
		{
			name: "error: stops on first callback error",

			xs: []int{10, 20, 30},
			fn: func(x int, i int) (string, bool, error) {
				if i == 1 {
					return "", true, fmt.Errorf("stop pls")
				}
				return "abc", true, nil
			},

			expRes: nil,
			expErr: fmt.Errorf("stop pls"),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)

			res, err := FilterMapWithError(tc.xs, tc.fn)

			if tc.expErr != nil {
				r.Error(err)
				r.Equal(tc.expErr, err)
				return
			}

			r.Equal(tc.expRes, res)
		})
	}
}

func TestFlatMapWithError(t *testing.T) {
	cases := []struct {
		name string

		xs []int
		fn func(int, int) ([]string, error)

		expRes []string
		expErr error
	}{
		{
			name: "no error: empty slice",

			xs: []int{},
			fn: func(x int, i int) ([]string, error) {
				return []string{
					fmt.Sprintf("%v:%v", i, x),
				}, nil
			},

			expRes: []string{},
			expErr: nil,
		},
		{
			name: "no error: regular flatmap",

			xs: []int{10, 20},
			fn: func(x int, i int) ([]string, error) {
				return []string{
						fmt.Sprintf("%v:%v-1", i, x),
						fmt.Sprintf("%v:%v-2", i, x),
					},
					nil
			},

			expRes: []string{
				"0:10-1",
				"0:10-2",
				"1:20-1",
				"1:20-2",
			},
			expErr: nil,
		},
		{
			name: "error: stops on first callback error",

			xs: []int{10, 20, 30},
			fn: func(x int, i int) ([]string, error) {
				if i == 1 {
					return nil, fmt.Errorf("stop pls")
				}
				return []string{"abc"}, nil
			},

			expRes: nil,
			expErr: fmt.Errorf("stop pls"),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)

			res, err := FlatMapWithError(tc.xs, tc.fn)

			if tc.expErr != nil {
				r.Error(err)
				r.Equal(tc.expErr, err)
				return
			}

			r.Equal(tc.expRes, res)
		})
	}
}

func TestSliceToSlicePtr(t *testing.T) {
	tcs := []struct {
		name string
		give []int
		exp  []*int
	}{
		{
			name: "nil",
			give: nil,
			exp:  nil,
		},
		{
			name: "empty",
			give: []int{},
			exp:  []*int{},
		},
		{
			name: "values",
			give: []int{111, 121},
			exp:  []*int{nil, nil}, // This will be filled in the test case.
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)

			got := SliceToSlicePtr(tc.give)

			for j := range tc.exp {
				tc.exp[j] = &tc.give[j]
				r.Same(tc.exp[j], got[j])
			}

			r.Exactly(tc.exp, got)
		})
	}
}
