package generics

// NilOrCallback returns nil if the first argument is nil, otherwise
// calls the callback function with the first argument and returns its
// result.
func NilOrCallback[T, R any](t *T, callback func(*T) *R) *R {
	if t == nil {
		return nil
	}

	return callback(t)
}

// NilOrCallbackWithValue returns nil if the first argument is nil,
// otherwise calls the callback function with the first argument's
// pointer value and returns its result.
func NilOrCallbackWithValue[T, R any](t *T, callback func(T) *R) *R {
	if t == nil {
		return nil
	}

	return callback(*t)
}

// Pipe2 performs left-to-right function composition of two functions.
func Pipe2[T1, T2, R any](fn1 func(T1) T2, fn2 func(T2) R) func(T1) R {
	return func(t1 T1) R {
		return fn2(fn1(t1))
	}
}

// Pipe3 performs left-to-right function composition of three functions.
func Pipe3[T1, T2, T3, R any](fn1 func(T1) T2, fn2 func(T2) T3, fn3 func(T3) R) func(T1) R {
	return func(t1 T1) R {
		return fn3(fn2(fn1(t1)))
	}
}

// Pipe2WithError performs left-to-right function composition of two
// functions. If error occurs not in the last function, it returns empty
// result and the occurred error.
func Pipe2WithError[T1, T2, R any](fn1 func(T1) (T2, error), fn2 func(T2) (R, error)) func(T1) (R, error) {
	return func(t1 T1) (R, error) {
		var r R

		t2, err := fn1(t1)
		if err != nil {
			return r, err
		}

		return fn2(t2)
	}
}

// Pipe3WithError performs left-to-right function composition of three
// functions. If error occurs not in the last function, it returns empty
// result and the occurred error.
func Pipe3WithError[T1, T2, T3, R any](fn1 func(T1) (T2, error), fn2 func(T2) (T3, error), fn3 func(T3) (R, error)) func(T1) (R, error) {
	return func(t1 T1) (R, error) {
		var r R

		t2, err := fn1(t1)
		if err != nil {
			return r, err
		}

		t3, err := fn2(t2)
		if err != nil {
			return r, err
		}

		return fn3(t3)
	}
}

// SkipIndex wraps a function with 1 parameter and returns a function with
// an additional integer parameter (whose value is ignored).
// This is useful when you have, for example, a mapper (T -> U) and you want to
// map a list of Ts, so you pass it to smth like lo.Map(ts, ?). But lo.Map() expects
// a function with 2 parameters (the second one is the index of an item in the collection).
func SkipIndex[T, U any](f func(T) U) func(T, int) U {
	return func(x T, _ int) U {
		return f(x)
	}
}

// SkipIndexWithError is the same as SkipIndex but for functions additionally
// returning an error.
func SkipIndexWithError[T, U any](f func(T) (U, error)) func(T, int) (U, error) {
	return func(x T, _ int) (U, error) {
		return f(x)
	}
}
