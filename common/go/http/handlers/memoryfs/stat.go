package memoryfs

import (
	"os"
	"time"
)

var _ os.FileInfo = &Stat{}

// Stat type
type Stat struct {
	FileName    string
	FileSize    int64
	FileMode    uint32
	FileModTime time.Time
}

// Name returns file name
func (ms *Stat) Name() string {
	return ms.FileName
}

// Size returns file size
func (ms *Stat) Size() int64 {
	return ms.FileSize
}

// Mode returns file mode
func (ms *Stat) Mode() os.FileMode {
	return os.FileMode(ms.FileMode)
}

// ModTime returns file modification time
func (ms *Stat) ModTime() time.Time {
	return ms.FileModTime
}

// IsDir returns true if file is directory
// Always false for memoryfs
func (ms *Stat) IsDir() bool {
	return false
}

// Sys is not implemented and always returns nil
func (ms *Stat) Sys() interface{} {
	return nil
}
