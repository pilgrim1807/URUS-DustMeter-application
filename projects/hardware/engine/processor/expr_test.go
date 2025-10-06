package processor

import (
	"testing"

	"github.com/antonmedv/expr"
	"github.com/antonmedv/expr/vm"
	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
)

func TestCompileExpr(t *testing.T) {
	cases := []struct {
		name string

		exprStr        string
		compileEnv     ExprEnv
		runEnv         ExprEnv
		compileOptions []expr.Option

		expDataRefs []schema.Channel
		expRes      any
		expErr      []string
	}{
		{
			name: "a-ok",

			exprStr:    "ch['x'] + ch['y']",
			compileEnv: ExprEnv{"ch": data.Values{}},
			runEnv: ExprEnv{
				"ch": data.Values{
					"x": 1,
					"y": 2,
				},
			},

			expDataRefs: []schema.Channel{"x", "y"},
			expRes:      3.0,
		},
		{
			name: "non-float64",

			exprStr:    "ch['x'] == ch['y']",
			compileEnv: ExprEnv{"ch": data.Values{}},
			runEnv: ExprEnv{
				"ch": data.Values{
					"x": 1.2,
					"y": 1.2,
				},
			},

			expDataRefs: []schema.Channel{"x", "y"},
			expRes:      true,
		},
		{
			name: "compile options",

			exprStr:    "ch['x'] == ch['y']",
			compileEnv: ExprEnv{"ch": data.Values{}},
			runEnv: ExprEnv{
				"ch": data.Values{
					"x": 1,
					"y": 2,
				},
			},
			compileOptions: []expr.Option{
				expr.AsFloat64(),
			},

			expErr: []string{
				"expected float64, but got bool",
			},
		},
		{
			name: "no data channel references",

			exprStr:    "1 + 2",
			compileEnv: ExprEnv{"ch": data.Values{}},

			expRes: 3,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)

			prog, dataRefs, err := CompileExpr(tc.exprStr, tc.compileEnv, tc.compileOptions...)
			if len(tc.expErr) > 0 {
				r.Error(err)
				for _, expErr := range tc.expErr {
					r.ErrorContains(err, expErr)
				}
				return
			}
			r.NoError(err)
			r.ElementsMatch(tc.expDataRefs, dataRefs)

			res, err := vm.Run(prog, tc.runEnv)
			r.NoError(err)
			r.Equal(tc.expRes, res)
		})
	}
}
