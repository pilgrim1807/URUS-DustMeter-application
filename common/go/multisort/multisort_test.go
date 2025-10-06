package multisort

import (
	"fmt"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/require"
	"golang.org/x/exp/slices"
)

type testStruct struct {
	Name  string
	Count int
}

func TestMultisort(t *testing.T) {
	r := require.New(t)

	cases := []struct {
		name string

		inout []testStruct
		exprs []SortExpr[testStruct]
	}{
		{
			name: "Name ASC, Count ASC",

			inout: []testStruct{
				{
					Name:  "A",
					Count: 30,
				},
				{
					Name:  "B",
					Count: 1,
				},
				{
					Name:  "B",
					Count: 2,
				},
			},
			exprs: []SortExpr[testStruct]{
				By(func(x testStruct) string { return x.Name }),
				By(func(x testStruct) int { return x.Count }),
			},
		},
		{
			name: "Name DESC, Count ASC",

			inout: []testStruct{
				{
					Name:  "B",
					Count: 1,
				},
				{
					Name:  "B",
					Count: 2,
				},
				{
					Name:  "A",
					Count: 30,
				},
			},
			exprs: []SortExpr[testStruct]{
				By(func(x testStruct) string { return x.Name }).Desc(),
				By(func(x testStruct) int { return x.Count }),
			},
		},
		{
			name: "Name ASC, Count DESC",

			inout: []testStruct{
				{
					Name:  "A",
					Count: 30,
				},
				{
					Name:  "B",
					Count: 2,
				},
				{
					Name:  "B",
					Count: 1,
				},
			},
			exprs: []SortExpr[testStruct]{
				By(func(x testStruct) string { return x.Name }),
				By(func(x testStruct) int { return x.Count }).Desc(),
			},
		},
		{
			name: "Name DESC, Count DESC",

			inout: []testStruct{
				{
					Name:  "B",
					Count: 2,
				},
				{
					Name:  "B",
					Count: 1,
				},
				{
					Name:  "A",
					Count: 30,
				},
			},
			exprs: []SortExpr[testStruct]{
				By(func(x testStruct) string { return x.Name }).Desc(),
				By(func(x testStruct) int { return x.Count }).Desc(),
			},
		},
	}

	for _, tc := range cases {
		for i := 0; i < 100; i++ {
			t.Run(fmt.Sprintf("%v-%v", tc.name, i), func(t *testing.T) {
				in := slices.Clone(tc.inout)
				lo.Shuffle(in)

				res := Sort(in, tc.exprs...)

				r.Equal(tc.inout, res)
			})
		}
	}
}
