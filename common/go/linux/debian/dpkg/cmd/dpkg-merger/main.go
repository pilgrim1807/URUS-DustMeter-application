package main

import (
	"io/ioutil"
	"os"

	"urus.city/common/go/linux/debian/dpkg"
)

func main() {
	var ins [][]byte
	for _, arg := range os.Args[1:] {
		in, err := ioutil.ReadFile(arg)
		if err != nil {
			panic(err)
		}
		ins = append(ins, in)
	}

	res, err := dpkg.Merge(ins...)
	if err != nil {
		panic(err)
	}

	_, err = os.Stdout.Write(res)
	if err != nil {
		panic(err)
	}
}
