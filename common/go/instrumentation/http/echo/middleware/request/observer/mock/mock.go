package mock

import (
	"time"

	"github.com/stretchr/testify/mock"
)

// Mock Observer
type Mock struct {
	mock.Mock
}

// ObserveHTTPRequestsTotal mock
func (m *Mock) ObserveHTTPRequestsTotal(method, host string, status int) {
	m.Called(method, host, status)
}

// ObserveRequestDurationSeconds mock
func (m *Mock) ObserveRequestDurationSeconds(method, host string, status int, start time.Time) {
	m.Called(method, host, status, start)
}

// ObserveRequestSizeBytes mock
func (m *Mock) ObserveRequestSizeBytes(method, host string, status int, size int) {
	m.Called(method, host, status, size)
}

// ObserveResponseSizeBytes mock
func (m *Mock) ObserveResponseSizeBytes(method, host string, status int, size int) {
	m.Called(method, host, status, size)
}
