// This is the test helper application to be run from real test.
// It attach os.Interrupt signal handler.
// Notify calling process that it's ready to receive signal printing message in stdout.
// Then waits for 1 second for test to send the signal.
// If it didn't receive the signal or anything goes wrong it panics.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"time"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	// Tell calling process that we are ready.
	// this thing needed because if calling process sends os.Interrupt to soon
	// it will be intercepted by default signal handler and not us
	// which made the process to terminate with none zero exit status and
	// we don't want that in our tests.
	fmt.Println("READY")

	timeout := time.After(1 * time.Second)
	select {
	case <-ctx.Done():
		return
	case <-timeout:
		os.Exit(1)
	}
}
