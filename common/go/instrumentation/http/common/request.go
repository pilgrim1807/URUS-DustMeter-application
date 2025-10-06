package http

import "net/http"

// CalculateRequestSize Calculates (approximately) request size
func CalculateRequestSize(r *http.Request) int {
	size := 0

	size += len(r.Method)
	size += len(r.URL.Path)
	size += len(r.Proto)

	// Add 6 bytes for "Host: "
	size += 6
	size += len(r.Host)

	for header, values := range r.Header {
		size += len(header)
		for _, value := range values {
			// Add 2 bytes for semicolon and space usually present between
			// header name and it's value
			size += 2
			size += len(value)
		}
	}

	if r.ContentLength != -1 {
		size += int(r.ContentLength)
	}

	return size
}
