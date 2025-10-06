package parsed

import (
	"fmt"
	"testing"

	"github.com/pkg/errors"
	"github.com/stretchr/testify/require"
)

func TestParsedOk(t *testing.T) {
	r := require.New(t)

	p := Ok(func(x int) (int, error) {
		return x + 42, nil
	})

	res, err := p.Build(10)
	r.NoError(err)
	r.Equal(52, res)
	r.NoError(p.ParseError())

	// map parse error does nothing
	p.MapParseErr(func(err error) error {
		return errors.Wrap(err, "wrap")
	})
	r.NoError(p.ParseError())
}

func TestParsedErr(t *testing.T) {
	r := require.New(t)

	parseErr := fmt.Errorf("parse-err")

	p := Err[Unit, int](parseErr)
	r.Error(p.ParseError())
	r.Equal(parseErr, p.ParseError())

	// map parse error
	p1 := p.MapParseErr(func(err error) error {
		return fmt.Errorf("wrap: %v", err)
	})
	r.Error(p.ParseError())
	r.Equal(fmt.Errorf("wrap: %v", parseErr), p1.ParseError())

	// attempt building with a parse error
	_, err := p.Build(U)
	r.Error(err)
	r.ErrorContains(err, "attempt to call build with a parse error present")
}

func TestParsedBuildError(t *testing.T) {
	r := require.New(t)

	buildErr := fmt.Errorf("build-err")

	p := Ok(func(Unit) (int, error) {
		return 0, buildErr
	})
	r.NoError(p.ParseError())

	_, err := p.Build(U)
	r.Error(err)
	r.Equal(buildErr, err)

	// map build error
	p1 := p.MapBuildErr(func(err error) error {
		return fmt.Errorf("wrap: %v", err)
	})

	_, err = p1.Build(U)
	r.Error(err)
	r.Equal(fmt.Errorf("wrap: %v", buildErr), err)
}

func TestMap(t *testing.T) {
	testValueCases(t, []valueTestCase[Unit, string]{
		{
			name: "no errors",

			act: Map(
				Ok(func(Unit) (int, error) {
					return 42, nil
				}),
				func(res int) (string, error) {
					return fmt.Sprintf("answer is %v", res), nil
				},
			),

			exp: Ok(func(Unit) (string, error) {
				return "answer is 42", nil
			}),
		},
		{
			name: "parse error",

			act: Map(
				Err[Unit, int](fmt.Errorf("parse-err")),
				func(res int) (string, error) {
					return fmt.Sprintf("answer is %v", res), nil
				},
			),

			exp: Err[Unit, string](fmt.Errorf("parse-err")),
		},
		{
			name: "build error",

			act: Map(
				Ok(func(Unit) (int, error) {
					return 0, fmt.Errorf("build-err")
				}),
				func(res int) (string, error) {
					return fmt.Sprintf("answer is %v", res), nil
				},
			),

			exp: Ok(func(Unit) (string, error) {
				return "", fmt.Errorf("build-err")
			}),
		},
	})
}

func TestTranspose(t *testing.T) {
	testValueCases(t, []valueTestCase[Unit, []int]{
		{
			name: "no errors",

			act: Transpose([]Value[Unit, int]{
				Ok(func(Unit) (int, error) {
					return 42, nil
				}),

				Ok(func(Unit) (int, error) {
					return 43, nil
				}),
			}),

			exp: Ok(func(Unit) ([]int, error) {
				return []int{42, 43}, nil
			}),
		},
		{
			name: "parse error",

			act: Transpose([]Value[Unit, int]{
				Ok(func(Unit) (int, error) {
					return 42, nil
				}),

				Err[Unit, int](fmt.Errorf("parse-err")),
			}),

			exp: Err[Unit, []int](fmt.Errorf("parse-err")),
		},
		{
			name: "build error",

			act: Transpose([]Value[Unit, int]{
				Ok(func(Unit) (int, error) {
					return 42, nil
				}),

				Ok(func(Unit) (int, error) {
					return 0, fmt.Errorf("build err")
				}),
			}),

			exp: Ok(func(Unit) ([]int, error) {
				return nil, fmt.Errorf("build err")
			}),
		},
	})
}

func TestTransposeMap(t *testing.T) {
	testValueCases(t, []valueTestCase[Unit, map[string]int]{
		{
			name: "no errors",

			act: TransposeMap(map[string]Value[Unit, int]{
				"a": Ok(func(Unit) (int, error) {
					return 42, nil
				}),

				"b": Ok(func(Unit) (int, error) {
					return 43, nil
				}),
			}),

			exp: Ok(func(Unit) (map[string]int, error) {
				return map[string]int{"a": 42, "b": 43}, nil
			}),
		},
		{
			name: "parse error",

			act: TransposeMap(map[string]Value[Unit, int]{
				"a": Ok(func(Unit) (int, error) {
					return 42, nil
				}),

				"b": Err[Unit, int](fmt.Errorf("parse-err")),
			}),

			exp: Err[Unit, map[string]int](fmt.Errorf("parse-err")),
		},
		{
			name: "build error",

			act: TransposeMap(map[string]Value[Unit, int]{
				"a": Ok(func(Unit) (int, error) {
					return 42, nil
				}),

				"b": Ok(func(Unit) (int, error) {
					return 0, fmt.Errorf("build err")
				}),
			}),

			exp: Ok(func(Unit) (map[string]int, error) {
				return nil, fmt.Errorf("build err")
			}),
		},
	})
}

type valueTestCase[I, R any] struct {
	name string

	act Value[I, R]
	in  I
	exp Value[I, R]
}

func testValueCases[I, R any](t *testing.T, cases []valueTestCase[I, R]) {
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			requireEqual(t, tc.exp, tc.act, tc.in)
		})
	}
}

func requireEqual[I, R any](t *testing.T, exp, act Value[I, R], in I) {
	r := require.New(t)

	r.Equal(exp.ParseError(), act.ParseError(), "parse errors differ")

	expRes, expErr := exp.Build(in)
	actRes, actErr := act.Build(in)
	r.Equal(expRes, actRes, "build results differ")
	r.Equal(expErr, actErr, "build errors differ")
}
