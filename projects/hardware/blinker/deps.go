package blinker

import "context"

// StatusPoller is a type Blink() uses to poll the current status which will be
// represented with a sequence of blinks.
type StatusPoller[T any] interface {
	PollStatus(context.Context) (T, error)
}

// StatusPollerFn ...
func StatusPollerFn[T any](f func(context.Context) (T, error)) StatusPoller[T] {
	return statusPollerFn[T](f)
}

type statusPollerFn[T any] func(context.Context) (T, error)

func (f statusPollerFn[T]) PollStatus(ctx context.Context) (T, error) {
	return f(ctx)
}
