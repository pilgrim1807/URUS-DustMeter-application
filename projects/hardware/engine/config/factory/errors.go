package factory

import "fmt"

// UnknownKindError should be returned by Factory implemetors in their Make()
// method if a requested kind is not found.
type UnknownKindError struct {
	NotFound  string
	Available []string
}

// Error ...
func (e *UnknownKindError) Error() string {
	return fmt.Sprintf("unknown kind '%v'; available: %+v", e.NotFound, e.Available)
}
