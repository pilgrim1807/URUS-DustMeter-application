// This is the test helper application to be run from real test.
// It reads stdin. Checks that input is what it should be. Then sends reply via stdout.
// And it panics if anything goes wrong.
package main

import (
	"fmt"
	"os"
)

func main() {
	buf := make([]byte, 2)
	n, err := os.Stdin.Read(buf)
	if err != nil {
		panic(err)
	}

	if string(buf[:n]) != "hi" {
		panic(fmt.Sprintf("wrong input: got `%s` instead of `hi`", string(buf[:n])))
	}

	n, err = os.Stdout.Write([]byte("hoi"))
	if err != nil {
		panic(err)
	}
	if n != 3 {
		panic("not all stdout message was written")
	}

	n, err = os.Stderr.Write([]byte("hola"))
	if err != nil {
		panic(err)
	}
	if n != 4 {
		panic("no all stderr message was written")
	}
}
