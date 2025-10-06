package config

import (
	"fmt"

	"github.com/pkg/errors"
	"gopkg.in/yaml.v3"

	"urus.city/projects/hardware/common/yamlconfig"
	"urus.city/projects/hardware/engine/config/parsed"
)

// WYN stands for "With YAML Node". It's used to keep the original YAML piece
// along with the parsed structure.
type WYN[V any] struct {
	Val V
	N   yaml.Node
}

var _ yaml.Unmarshaler = (*WYN[any])(nil)

// UnmarshalYAML ...
func (s *WYN[V]) UnmarshalYAML(node *yaml.Node) error {
	res := WYN[V]{}

	res.N = *node

	var err error
	res.Val, err = yamlconfig.DecodeStrict[V](*node)
	if err != nil {
		return err
	}

	*s = res

	return nil
}

type named[V any] struct {
	Name string
	Val  V
}

func withName[V any](name string, v V) named[V] {
	return named[V]{
		Name: name,
		Val:  v,
	}
}

func namedListToMap[T any](xs []named[T]) map[string]T {
	res := map[string]T{}

	for _, x := range xs {
		res[x.Name] = x.Val
	}

	return res
}

func addName[T any](name string) func(T) (named[T], error) {
	return func(x T) (named[T], error) {
		return withName(name, x), nil
	}
}

type validatable interface {
	Validate() error
}

// ParseMapFromList is a helper function used to parse config.
func ParseMapFromList[T validatable, I, R any](
	xs []WYN[T],
	itemType string,
	f func(T, *ErrorContext) (parsed.Value[I, R], string),
) parsed.Value[I, map[string]R] {
	plist := []parsed.Value[I, named[R]]{}

	dc := newDupeChecker[I, R]()
	for _, x := range xs {
		var (
			p    parsed.Value[I, R]
			name string
		)

		errCtx := ErrorContextFromNode(itemType, x.N)

		if err := x.Val.Validate(); err != nil {
			p = parsed.Err[I, R](
				errors.Wrapf(err, "validation failed"),
			)
		} else {
			p, name = f(x.Val, errCtx)
			p = dc.checkDupe(name, p)

		}

		p = p.MapErrs(AddErrorContext(errCtx))

		plist = append(plist, parsed.Map(p, addName[R](name)))
	}

	return parsed.Map(
		parsed.Transpose(plist),
		func(xs []named[R]) (map[string]R, error) {
			return namedListToMap(xs), nil
		},
	)
}

// ParseList is a helper function used to parse config.
func ParseList[T validatable, I, R any](
	xs []WYN[T],
	itemType string,
	f func(T, *ErrorContext) parsed.Value[I, R],
) parsed.Value[I, []R] {
	plist := []parsed.Value[I, R]{}

	for _, x := range xs {
		var p parsed.Value[I, R]

		errCtx := ErrorContextFromNode(itemType, x.N)

		if err := x.Val.Validate(); err != nil {
			p = parsed.Err[I, R](
				errors.Wrapf(err, "validation failed"),
			)
		} else {
			p = f(x.Val, errCtx)
		}

		p = p.MapErrs(AddErrorContext(errCtx))

		plist = append(plist, p)
	}

	return parsed.Transpose(plist)
}

type dupeChecker[I, R any] map[string]bool

func newDupeChecker[I, R any]() dupeChecker[I, R] {
	return dupeChecker[I, R]{}
}

func (dc dupeChecker[I, R]) checkDupe(name string, x parsed.Value[I, R]) parsed.Value[I, R] {
	if dc[name] {
		return parsed.Err[I, R](fmt.Errorf("duplicate name '%v'", name))
	}
	dc[name] = true

	return x
}

func ifNoError[I, R any](err error, f func() parsed.Value[I, R]) parsed.Value[I, R] {
	if err != nil {
		return parsed.Err[I, R](err)
	}

	return f()
}

func validate(v validatable) error {
	return errors.Wrapf(v.Validate(), "validation failed")
}
