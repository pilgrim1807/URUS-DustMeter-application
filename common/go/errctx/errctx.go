// Package errctx provides utilities for attaching context to errors
// so the resulting error chains can be dissected with respect to a desired context type.
package errctx

// ErrorSpan contains an error and a context attached to it by AddContext().
type ErrorSpan[C any] struct {
	Error   error
	Context C
}

// AddContext adds a typed context object to a given error.
// If the error is nil, AddContext() returns nil.
func AddContext[C any](err error, c C) error {
	if err == nil {
		return nil
	}

	return &errorWithContext[C]{
		context:    c,
		innerError: err,
	}
}

// SpansByContext dissects an error chain (an error wrapped with errors.Wrap() or alike)
// and returns a list of ErrorSpan's.
// The span's start is at the first occurence of a context of a given type C in the chain.
// The span's end is at the next occurence of a context of a given type.
//
// If there's no contexts of a given type in the chain, there will be only one item
// in the resulting list, and it will have empty Context field.
//
// The first span in the list can also have empty context, if the first occurence of
// a context is somewhere down the chain.
func SpansByContext[C any](err error) []ErrorSpan[C] {
	errs := errorChain(err)

	spans := []ErrorSpan[C]{}

	for i, e := range errs {
		if ec, ok := e.(*errorWithContext[C]); ok {
			spans = append(spans, ErrorSpan[C]{
				Error:   e,
				Context: ec.context,
			})
		} else if i == 0 {
			spans = append(spans, ErrorSpan[C]{
				Error: e,
			})
		}
	}

	return spans
}

type errorWithContext[C any] struct {
	context    C
	innerError error
}

func (e *errorWithContext[C]) Error() string {
	return e.innerError.Error()
}

func (e *errorWithContext[C]) Cause() error {
	return e.innerError
}

func (e *errorWithContext[C]) Unwrap() error {
	return e.innerError
}

func errorChain(err error) []error {
	chain := []error{}

	type causer interface {
		Cause() error
	}

	type unwrappable interface {
		Unwrap() error
	}

outer:
	for err != nil {
		chain = append(chain, err)

		switch e := err.(type) {
		case causer:
			err = e.Cause()
		case unwrappable:
			err = e.Unwrap()
		default:
			break outer
		}
	}

	return chain
}
