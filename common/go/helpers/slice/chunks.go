package slice

import "errors"

var (
	// ErrZeroChunkSize reflects the case of chunk size is set to 0
	// which could NOT be used
	ErrZeroChunkSize = errors.New("chunk length must be > 0")
)

// IndexChunks allows to easily implement batch processing over slices
func IndexChunks(totalLen, chuckLen int, fn func(start int, end int) error) error {
	if chuckLen <= 0 {
		return ErrZeroChunkSize
	}

	for i := 0; i < totalLen; i += chuckLen {
		l := minInt(i+chuckLen, totalLen)
		err := fn(i, l)
		if err != nil {
			return err
		}
	}
	return nil
}

// minInt returns the lower int of a and b
func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
