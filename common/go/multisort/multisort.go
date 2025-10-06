package multisort

import (
	"golang.org/x/exp/constraints"
	"golang.org/x/exp/slices"
)

// Sort clones and sorts the given slice by the given sort exprs.
func Sort[T any](xs []T, exprs ...SortExpr[T]) []T {
	xs = slices.Clone(xs)

	SortInplace(xs, exprs...)

	return xs
}

// SortInplace sorts the given slice in-place by the given sort exprs.
func SortInplace[T any](xs []T, exprs ...SortExpr[T]) {
	slices.SortFunc(xs, ToLessFn(exprs...))
}

// SortExpr is not intended to be used outside of this package directly.
type SortExpr[T any] struct {
	desc bool
	cmp  func(T, T) int
}

// Desc switch the sorting mode from ASC to DESC.
func (s SortExpr[T]) Desc() SortExpr[T] {
	return SortExpr[T]{
		desc: true,
		cmp:  s.cmp,
	}
}

// By is a convenience sort expression constructor.
func By[T any, U constraints.Ordered](f func(T) U) SortExpr[T] {
	return SortExpr[T]{
		desc: false,
		cmp: func(t1, t2 T) int {
			x1 := f(t1)
			x2 := f(t2)

			switch {
			case x1 == x2:
				return 0
			case x1 < x2:
				return -1
			default:
				return 1
			}
		},
	}
}

// ToLessFn converts a list of sort exprs to a standard less func which can
// be used with the std sorts.
func ToLessFn[T any](sortrs ...SortExpr[T]) func(a, b T) bool {
	if len(sortrs) == 0 {
		panic("no sort exprs")
	}

	return func(a, b T) bool {
		for _, s := range sortrs {
			cmpRes := s.cmp(a, b)
			switch cmpRes {
			case 0:
				// eq, move next
				continue
			case -1:
				// less
				return !s.desc
			case 1:
				return s.desc
			}
		}

		return false
	}
}
