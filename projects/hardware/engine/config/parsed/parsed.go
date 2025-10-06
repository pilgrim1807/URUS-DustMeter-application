package parsed

import (
	"fmt"

	"github.com/samber/lo"
)

// Value expresses an idea of two-step construction of some object.
// It's like a Result (as seen in Rust) but with a closure as the Ok value.
// It's convenient to use when you want to construct multiple things from some
// parseable/validatable config-like sources. It allows to detect all "parsing"
// related errors (actual parsing of YAML, validation of the fields) in the
// first pass, and then, only if all the items are parsed without errors, move
// to the second pass and start calling the parsed constructors to produce the
// final values.
//
// The type parameters are:
// R – the type of value being created.
// I – the type if input (kinda environment), which needs to be passed to create
// the final value. It's a way to express the following idea: "The parsing is Ok,
// but to construct the result I need a little more, so pass it to me, please,
// when you call Build(some I) and you'll get the final value in return".
//
// NB: It's supposed to be constructed with Ok() or Err() functions.
type Value[I, R any] struct {
	get func(I) (R, error)
	err error
}

// Unit is a unit type, conveniet to use when your build closure
// doesn't need any input.
type Unit struct{}

// U is a shortcut to instantiate Unit.
var U = Unit{}

// Ok constructs a Value which is considered to be parsed successfully.
func Ok[I, R any](f func(I) (R, error)) Value[I, R] {
	return Value[I, R]{
		get: f,
	}
}

// Err constructs a Value which is considered to have a parse error.
func Err[I, R any](err error) Value[I, R] {
	return Value[I, R]{
		err: err,
	}
}

// Build evaluates the construction closure if there Value is Ok and returns
// the result.
func (v Value[I, R]) Build(in I) (R, error) {
	if v.err != nil {
		return lo.Empty[R](), fmt.Errorf("attempt to call build with a parse error present: %v", v.err)
	}
	return v.get(in)
}

// ParseError returns the parse error if it's present.
func (v Value[I, R]) ParseError() error {
	return v.err
}

// MapParseErr returns a new Value with a mapped parse error.
// Is the Values is Ok, nothing happens.
func (v Value[I, R]) MapParseErr(f func(error) error) Value[I, R] {
	if v.err != nil {
		v.err = f(v.err)
	}

	return v
}

// MapBuildErr returns a new Value with added build error mapper.
// The mapper will be applied to an error returned by the construction closure
// when Build() is called.
func (v Value[I, R]) MapBuildErr(f func(error) error) Value[I, R] {
	vClone := v

	vClone.get = func(in I) (R, error) {
		res, err := v.get(in)
		if err != nil {
			return lo.Empty[R](), f(err)
		}
		return res, nil
	}

	return vClone
}

// MapErrs does both: MapParseErr and MapBuildErr.
func (v Value[I, R]) MapErrs(f func(error) error) Value[I, R] {
	return v.MapBuildErr(f).MapParseErr(f)
}

// Map returns a new Value with added resulting value mapper
// The mapper will be applied to a result returned by the construction closure
// when Build() is called.
// It's implemented as a separate function because in go mathods can't have
// their own type parameters.
func Map[I, R1, R2 any](x Value[I, R1], f func(R1) (R2, error)) Value[I, R2] {
	if x.err != nil {
		return Err[I, R2](x.err)
	}

	return Value[I, R2]{
		get: func(in I) (R2, error) {
			res, err := x.get(in)
			if err != nil {
				return lo.Empty[R2](), err
			}

			return f(res)
		},
	}
}

// Transpose transforms a list of Value[_, T] into a value which result []T.
// It stop on the first error.
func Transpose[I, R any](xs []Value[I, R]) Value[I, []R] {
	fns := []func(I) (R, error){}

	for _, x := range xs {
		if x.err != nil {
			return Err[I, []R](x.err)
		}

		fns = append(fns, x.get)
	}

	return Ok(func(in I) ([]R, error) {
		resXS := []R{}
		for _, f := range fns {
			resX, err := f(in)
			if err != nil {
				return nil, err
			}
			resXS = append(resXS, resX)
		}
		return resXS, nil
	})
}

// TransposeMap transforms map[_]Value[_, T] into Value[_, map[_]T]
// It stop on the first error.
func TransposeMap[K comparable, I, R any](xs map[K]Value[I, R]) Value[I, map[K]R] {
	fns := map[K]func(I) (R, error){}

	for k, v := range xs {
		if v.err != nil {
			return Err[I, map[K]R](v.err)
		}

		fns[k] = v.get
	}

	return Ok(func(in I) (map[K]R, error) {
		resXS := map[K]R{}
		for k, f := range fns {
			resX, err := f(in)
			if err != nil {
				return nil, err
			}
			resXS[k] = resX
		}
		return resXS, nil
	})
}
