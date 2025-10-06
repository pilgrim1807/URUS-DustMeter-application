package http

import "net/http"

// ResponseWriterWithStatus implements adding status code to ResponseWriter object
type ResponseWriterWithStatus struct {
	http.ResponseWriter
	Status                 int
	Written                int64
	ObserveWriteHeaderFunc func(int)
}

// WriteHeader reimplements WriteHeader() to fill status automatically
func (rw *ResponseWriterWithStatus) WriteHeader(status int) {
	rw.Status = status
	rw.ResponseWriter.WriteHeader(status)
	if rw.ObserveWriteHeaderFunc != nil {
		rw.ObserveWriteHeaderFunc(status)
	}
}

func (rw *ResponseWriterWithStatus) Write(b []byte) (int, error) {
	n, err := rw.ResponseWriter.Write(b)
	rw.Written += int64(n)
	return n, err
}
