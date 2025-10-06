package main

import (
	"fmt"
	"os"

	"github.com/pkg/errors"

	log "github.com/sirupsen/logrus"
	bd "urus.city/common/bazel/data"
)

const dataPath = "common/bazel/data/testdata/testfile"

func main() {
	log.SetLevel(log.TraceLevel)

	path := bd.Path(dataPath)
	info, err := os.Stat(path)
	if err != nil {
		panic(err)
	}

	if info.IsDir() {
		panic(errors.Errorf("%s must be a plain file!", dataPath))
	}

	fmt.Println("The file is in place!")
}
