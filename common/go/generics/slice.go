package generics

// ToSlice returns a slice from the elements.
func ToSlice[T any](x ...T) []T {
	return x
}

// Prepend returns a slice from the fist element and the elements in slice.
func Prepend[T any](x T, ys []T) []T {
	return append([]T{x}, ys...)
}

// MapWithError takes a slice and transforms it to a slice of another type with a given function.
// If the function returns an error, the iteration stops and that error is returned to the caller.
func MapWithError[T any, R any](xs []T, fn func(T, int) (R, error)) ([]R, error) {
	result := make([]R, 0, len(xs))

	for i, x := range xs {
		r, err := fn(x, i)
		if err != nil {
			return nil, err
		}
		result = append(result, r)
	}

	return result, nil
}

// FilterMapWithError returns a slice which obtained after both filtering and
// mapping using the given callback function.
// The callback function should return three values:
//   - the result of the mapping operation
//   - whether the result element should be included or not
//   - an error, if there's something wrong (in this case the iteration stops
//     right away end the error is returner to the caller as is)
func FilterMapWithError[T any, R any](collection []T, fn func(item T, index int) (R, bool, error)) ([]R, error) {
	result := []R{}

	for i, item := range collection {
		r, take, err := fn(item, i)
		if err != nil {
			return nil, err
		}
		if take {
			result = append(result, r)
		}
	}

	return result, nil
}

// FlatMapWithError manipulates a slice and transforms and flattens it to a slice of another type.
// The transform function can either return a slice or a `nil`, and in the `nil` case
// no value is added to the final slice.
func FlatMapWithError[T any, R any](collection []T, fn func(item T, index int) ([]R, error)) ([]R, error) {
	result := make([]R, 0, len(collection))

	for i, item := range collection {
		r, err := fn(item, i)
		if err != nil {
			return nil, err
		}
		result = append(result, r...)
	}

	return result, nil
}

// SliceToSlicePtr returns a slice of pointers to the same elements of
// the original slice.
func SliceToSlicePtr[T any](xs []T) []*T {
	if xs == nil {
		return nil
	}

	res := make([]*T, len(xs))
	for i := range xs {
		res[i] = &xs[i]
	}

	return res
}

// SliceToSlicePtr2 returns a slice of pointers to the same elements of
// the original slice, passing the error along.
func SliceToSlicePtr2[T any](xs []T, err error) ([]*T, error) {
	return SliceToSlicePtr(xs), err
}
