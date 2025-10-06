package tsdb

// Range is a cenvenient range abstraction.
// It's openness is defined by its `Bound`s.
type Range[T any] struct {
	Start Bound[T]
	End   Bound[T]
}

// Bound is a range bound. Can be either open or closed.
type Bound[T any] struct {
	Value  T
	IsOpen bool
}

// NewClosedRange creates a `[,]` range.
func NewClosedRange[T any](start, end T) Range[T] {
	return Range[T]{
		Start: Bound[T]{
			Value:  start,
			IsOpen: false,
		},
		End: Bound[T]{
			Value:  end,
			IsOpen: false,
		},
	}
}

// NewOpenRange creates a `(,)` range.
func NewOpenRange[T any](start, end T) Range[T] {
	return Range[T]{
		Start: Bound[T]{
			Value:  start,
			IsOpen: true,
		},
		End: Bound[T]{
			Value:  end,
			IsOpen: true,
		},
	}
}

// NewLeftOpenRange creates a `(,]` range.
func NewLeftOpenRange[T any](start, end T) Range[T] {
	return Range[T]{
		Start: Bound[T]{
			Value:  start,
			IsOpen: true,
		},
		End: Bound[T]{
			Value:  end,
			IsOpen: false,
		},
	}
}

// NewRightOpenRange creates a `[,)` range.
func NewRightOpenRange[T any](start, end T) Range[T] {
	return Range[T]{
		Start: Bound[T]{
			Value:  start,
			IsOpen: false,
		},
		End: Bound[T]{
			Value:  end,
			IsOpen: true,
		},
	}
}
