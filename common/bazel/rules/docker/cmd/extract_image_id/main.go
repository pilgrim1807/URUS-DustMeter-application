package main

import (
	"fmt"
	"os"

	"urus.city/common/bazel/rules/docker/images"
)

func main() {
	if len(os.Args) < 2 {
		panic(fmt.Sprintf("usage: %s image.tar", os.Args[0]))
	}

	image := os.Args[1]

	id, err := images.ExtractID(image)
	if err != nil {
		panic(err)
	}

	fmt.Println(id)
}
