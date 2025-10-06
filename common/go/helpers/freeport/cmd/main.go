package main

import (
	"fmt"
	"os"

	fp "urus.city/common/go/helpers/freeport"
)

func main() {
	if len(os.Args) < 2 {
		panic("Please set host, example: " + os.Args[0] + " 127.0.0.1")
	}

	host := os.Args[1]
	port, err := fp.GetRandomPort(host)
	if err != nil {
		panic(err)
	}

	fmt.Println(port)
}
