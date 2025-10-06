package main

import (
	"fmt"

	lib "urus.city/common/go/examples/generics/generic_lib"
)

func maaap[T, U any](xs []T, f func(T) U) []U {
	res := make([]U, 0, len(xs))
	for _, x := range xs {
		res = append(res, f(x))
	}
	return res
}

func main() {
	res1 := maaap([]int{1, 2, 3}, func(x int) string {
		return fmt.Sprintf("X: >>%v<<", x)
	})
	fmt.Printf("%+v\n", res1)

	res2 := lib.Map([]int{1, 2, 3}, func(x int) string {
		return fmt.Sprintf("X: >>%v<<", x)
	})
	fmt.Printf("%+v\n", res2)
}
