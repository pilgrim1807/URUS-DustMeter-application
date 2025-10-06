package observer

import "time"

// Observer interface
type Observer interface {
	ObserveHTTPRequestsTotal(method, host string, status int)
	ObserveRequestDurationSeconds(method, host string, status int, start time.Time)
	ObserveRequestSizeBytes(method, host string, status int, size int)
	ObserveResponseSizeBytes(method, host string, status int, size int)
}
