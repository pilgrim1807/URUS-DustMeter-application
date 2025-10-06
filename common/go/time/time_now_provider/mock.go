package time_now_provider

import (
	"time"

	"github.com/stretchr/testify/mock"
)

var _ TimeNowProvider = (*Mock)(nil)

// Mock ...
type Mock struct {
	mock.Mock
}

// NewMock ...
func NewMock() *Mock {
	return &Mock{}
}

// Now is a kinda tricky stuff allowing to define returning values as RFC3339 strings
func (m *Mock) Now() time.Time {
	args := m.Called()

	retv := args.Get(0)

	switch v := retv.(type) {
	case time.Time:
		return v
	case string:
		t, err := time.Parse(time.RFC3339, v)
		if err != nil {
			panic(err)
		}
		return t
	default:
		panic("TimeNowProvider Mock expects either time.Time or string (with RFC3339 formatted timestamp) for return!")
	}
}
