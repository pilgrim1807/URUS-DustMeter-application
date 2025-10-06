// This is the test helper application to be run from real test.
// It just print two messages. One in stdout and other in stderr.
package main

import "os"

func main() {
	os.Stdout.Write([]byte("this is stdout\n"))
	os.Stderr.Write([]byte("and this is stderr\n"))
}
