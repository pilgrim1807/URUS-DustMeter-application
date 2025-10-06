package islice

// OfStrings ...
func OfStrings(xs []string) []interface{} {
	res := make([]interface{}, 0, len(xs))
	for _, x := range xs {
		res = append(res, x)
	}
	return res
}

// OfInts ...
func OfInts(xs []int) []interface{} {
	res := make([]interface{}, 0, len(xs))
	for _, x := range xs {
		res = append(res, x)
	}
	return res
}

// OfInt64s ...
func OfInt64s(xs []int64) []interface{} {
	res := make([]interface{}, 0, len(xs))
	for _, x := range xs {
		res = append(res, x)
	}
	return res
}
