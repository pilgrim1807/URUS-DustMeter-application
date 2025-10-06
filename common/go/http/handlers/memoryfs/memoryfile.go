package memoryfs

import (
	"net/http"
)

// File interface for file types
type File interface {
	http.Handler
	FileName() string
	FileSize() int64
}
