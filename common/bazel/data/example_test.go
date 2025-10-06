package data_test

import (
	"fmt"
	"os"
	"strings"

	"urus.city/common/bazel/data"
)

func ExamplePath() {
	path := data.Path("common/bazel/data/testdata/testfile")

	// HasSuffix is used to exclude machine-specific path part from the output and keep the example testable and clean
	fmt.Println(strings.HasSuffix(path, "common/bazel/data/testdata/testfile"))

	// Let's check if file is exists on the path ...
	info, err := os.Stat(path)
	fmt.Println(err == nil)
	fmt.Println(info.Name())
	// Output: true
	// true
	// testfile
}
