package paging

// LimitOffset is the params for limit/offset based pagination.
type LimitOffset struct {
	Limit  uint32
	Offset uint32
}

// Result is a wrapper for a paginated list, consisting of the current page
// items and some additional info about the records (like total count).
type Result[T any] struct {
	PageItems  []T
	TotalItems uint32
}

// NewResult ...
func NewResult[T any](pageItems []T, totalItems uint32) Result[T] {
	return Result[T]{
		PageItems:  pageItems,
		TotalItems: totalItems,
	}
}
