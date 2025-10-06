package generic_lib

// Map ...
func Map[T, U any](xs []T, f func(T) U) []U {
	res := make([]U, 0, len(xs))
	for _, x := range xs {
		res = append(res, f(x))
	}
	return res
}
