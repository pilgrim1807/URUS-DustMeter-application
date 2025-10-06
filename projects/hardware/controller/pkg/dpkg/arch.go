package dpkg

import (
	"archive/tar"

	"github.com/blakesmith/ar"
)

var _ Header = (*ArHeader)(nil)
var _ Header = (*TarHeader)(nil)

// Header is a common interface to access file header data from tar and ar
type Header interface {
	Name() string
	Size() int64
}

type knownHeader interface {
	ar.Header | tar.Header
}

// ArchiveReader is a common interface to iterate through tar and ar archives
type ArchiveReader interface {
	Next() (Header, error)
	Read([]byte) (int, error)
}

type knownReader interface {
	ar.Reader | tar.Reader
}

// ArHeader implements Header interface around ar.Header
type ArHeader struct {
	hdr *ar.Header
}

// Name returns file name in archive
func (h *ArHeader) Name() string {
	return h.hdr.Name
}

// Size return file size in bytes
func (h *ArHeader) Size() int64 {
	return h.hdr.Size
}

// TarHeader implements Header interface around tar.Header
type TarHeader struct {
	hdr *tar.Header
}

// Name returns file name in archive
func (h *TarHeader) Name() string {
	return h.hdr.Name
}

// Size return file size in bytes
func (h *TarHeader) Size() int64 {
	return h.hdr.Size
}

// ArReader implements ArchiveReader interface around ar.Reader
type ArReader struct {
	reader *ar.Reader
}

// Next reads next header entry from archive
func (r *ArReader) Next() (Header, error) {
	hdr, err := r.reader.Next()
	return &ArHeader{hdr: hdr}, err
}

// Read ...
func (r *ArReader) Read(b []byte) (int, error) {
	return r.reader.Read(b)
}

// TarReader implements ArchiveReader interface around tar.Reader
type TarReader struct {
	reader *tar.Reader
}

// Next reads next header entry from archive
func (r *TarReader) Next() (Header, error) {
	hdr, err := r.reader.Next()
	return &TarHeader{hdr: hdr}, err
}

// Read ...
func (r *TarReader) Read(b []byte) (int, error) {
	return r.reader.Read(b)
}

// NewHeader creates new Header wrapper for *ar.Header or *tar.Header
func NewHeader[T knownHeader](hdr *T) Header {
	switch h := any(hdr).(type) {
	case *ar.Header:
		return &ArHeader{h}
	case *tar.Header:
		return &TarHeader{h}
	default:
		panic("invalid header type")
	}
}

// NewReader creates new ArchiveReader wrapper for *ar.Reader or *tar.Reader
func NewReader[T knownReader](r *T) ArchiveReader {
	switch reader := any(r).(type) {
	case *ar.Reader:
		return &ArReader{reader: reader}
	case *tar.Reader:
		return &TarReader{reader: reader}
	default:
		panic("invalid reader type")
	}
}
