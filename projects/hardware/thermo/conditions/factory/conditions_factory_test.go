package factory

import (
	"testing"

	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/engine/config/parsed"
	"urus.city/projects/hardware/engine/data"
)

func TestMake(t *testing.T) {
	cases := []struct {
		name        string
		inputOutput map[float64]bool
		condition   string
	}{
		{
			name: "eq",
			inputOutput: map[float64]bool{
				0: true,
				1: false,
			},
			condition: "eq",
		},
		{
			name: "neq",
			inputOutput: map[float64]bool{
				0: false,
				1: true,
			},
			condition: "neq",
		},
		{
			name: "lt",
			inputOutput: map[float64]bool{
				-1: true,
				0:  false,
				1:  false,
			},
			condition: "lt",
		},
		{
			name: "lte",
			inputOutput: map[float64]bool{
				-1: true,
				0:  true,
				1:  false,
			},
			condition: "lte",
		},
		{
			name: "gt",
			inputOutput: map[float64]bool{
				1:  true,
				0:  false,
				-1: false,
			},
			condition: "gt",
		},
		{
			name: "gte",
			inputOutput: map[float64]bool{
				0:  true,
				1:  true,
				-1: false,
			},
			condition: "gte",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)

			fact := NewConditionFactory()

			for inputVal, expRes := range tc.inputOutput {
				pCond := fact.Make(tc.condition, ConditionParams{
					Threshold: 0,
					Channel:   "test",
					Required:  true,
				})
				r.NoError(pCond.ParseError())

				cond, err := pCond.Build(parsed.U)
				r.NoError(err)

				val := data.Values{
					"test": inputVal,
				}

				res := cond.Check(val.ToImmutable())
				r.Equal(expRes, res)
			}
		})
	}
}

func TestListAvailable(t *testing.T) {
	r := require.New(t)

	fact := NewConditionFactory()
	r.ElementsMatch([]string{
		"lt",
		"lte",
		"gt",
		"gte",
		"eq",
		"neq",
	}, fact.ListAvailable())
}
