package generics

import "github.com/samber/lo"

// CondTuple means "condition tuple". To be used with UseSome().
type CondTuple[T any] struct {
	f    func() T
	cond bool
}

// UseSome is a small DSL for construction of lists of items, some of which
// may or may not be included in the final list. See the tests for examples.
func UseSome[T any](xs ...CondTuple[T]) []T {
	return lo.FilterMap(xs, func(t CondTuple[T], _ int) (T, bool) {
		if t.cond {
			return t.f(), true
		}
		return lo.Empty[T](), false
	})
}

// Use is a part of the UseSome DSL. It wraps a value, which will be included
// in the resulting list by default. To make the inclusion conditional, call
// If() on the returned object.
func Use[T any](a T) CondTuple[T] {
	return CondTuple[T]{func() T { return a }, true}
}

// UseF is a lazy variation of Use(). It wraps a function returing a value
// intead of a plain value. The function is evaluated only if the item gets
// included to the resulting list.
func UseF[T any](f func() T) CondTuple[T] {
	return CondTuple[T]{f, true}
}

// If should be called on an item when you want to make its inclusion in the
// resulting list conditional. If cond=true, the item will be included.
func (ct CondTuple[T]) If(cond bool) CondTuple[T] {
	ct.cond = cond
	return ct
}

// CondTupleE means "condition tuple with error". To be used with
// UseSomeWithError().
type CondTupleE[T any] struct {
	f    func() (T, error)
	cond bool
}

// UseSomeWithError is a small DSL for construction of lists of items, some of
// which may or may not be included in the final list. In contrast to
// UseSome(), it supports functions returning errors in addition to the value.
func UseSomeWithError[T any](xs ...CondTupleE[T]) ([]T, error) {
	return FilterMapWithError(xs, func(t CondTupleE[T], _ int) (T, bool, error) {
		if t.cond {
			res, err := t.f()
			if err != nil {
				return lo.Empty[T](), false, err
			}
			return res, true, nil
		}
		return lo.Empty[T](), false, nil
	})
}

// UseE is the same as Use() but for UseSomeWithError().
func UseE[T any](a T) CondTupleE[T] {
	return CondTupleE[T]{func() (T, error) { return a, nil }, true}
}

// UseEF is the same as UseF() but for UseSomeWithError().
func UseEF[T any](f func() (T, error)) CondTupleE[T] {
	return CondTupleE[T]{f, true}
}

// If should be called on an item when you want to make its inclusion in the
// resulting list conditional. If cond=true, the item will be included.
func (ct CondTupleE[T]) If(cond bool) CondTupleE[T] {
	ct.cond = cond
	return ct
}
