package memoryfs

import (
	"bytes"
	"compress/gzip"
	"crypto/md5"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// MinimumSize2Compress is a constant specifies the minimal size of file to be compressed
// for memory storage since there's no reason to store files smaller 24 bytes to compress
// and real value achieved(including network trasfer at about 1.4k)
const MinimumSize2Compress = 1400

// MemoryFS object
type MemoryFS struct {
	index map[string]File
}

// LoadOptions specifies options to pass to any Load* function to strip filename prefix
type LoadOptions struct {
	StripPrefix string
}

// LoadOption type
type LoadOption func(*LoadOptions)

// StripPrefix implements StripPrefix = "/dir" argument
func StripPrefix(StripPrefix string) LoadOption {
	return func(args *LoadOptions) {
		args.StripPrefix = StripPrefix
	}
}

// NewMemoryFS constructor returns MemoryDir object(and error if any)
func NewMemoryFS() (*MemoryFS, error) {
	return &MemoryFS{
		index: make(map[string]File),
	}, nil
}

// LoadFile serves to load files into in-memory FS index
func (md *MemoryFS) LoadFile(filename string, opts ...LoadOption) error {
	args := &LoadOptions{}
	for _, setter := range opts {
		setter(args)
	}

	fp, err := os.Open(filename)
	if err != nil {
		return err
	}

	buf, err := ioutil.ReadAll(fp)
	if err != nil {
		return err
	}

	filename = strings.TrimPrefix(filename, args.StripPrefix)

	return md.LoadBytes(filename, buf)
}

// LoadDir serves to load directory into in-memory FS index
func (md *MemoryFS) LoadDir(dirname string, opts ...LoadOption) error {
	err := filepath.Walk(dirname, func(filename string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() {
			return nil
		}

		loadErr := md.LoadFile(filename, opts...)
		return loadErr
	})
	return err
}

// LoadBytes serves to name and load byte slice into in-memory FS index
func (md *MemoryFS) LoadBytes(filename string, data []byte) error {
	if len(data) >= MinimumSize2Compress {
		return md.LoadBytesCompressed(filename, data)
	}
	return md.LoadBytesPlain(filename, data)
}

// LoadBytesCompressed load bytes array and compress it via GZip
func (md *MemoryFS) LoadBytesCompressed(filename string, data []byte) error {
	var buf bytes.Buffer

	gz, err := gzip.NewWriterLevel(&buf, gzip.BestCompression)
	if err != nil {
		return err
	}
	if _, err = gz.Write(data); err != nil {
		return err
	}
	if err := gz.Flush(); err != nil {
		return err
	}
	if err := gz.Close(); err != nil {
		return err
	}

	contentLength := buf.Len()
	mimeType := DetectContentType(filename, data)
	md5Value := fmt.Sprintf("%x", md5.Sum(data))

	log.Printf("Loading compressed file: filename=%s length=%d md5=%s mime_type=%s", filename, contentLength, md5Value, mimeType)

	md.index[filename] = &CompressedFile{
		filename: filename,
		length:   int64(contentLength),
		data:     buf.Bytes(),
		mimeType: mimeType,
		md5:      md5Value,
	}

	return nil
}

// LoadBytesPlain load bytes array and place it as is
func (md *MemoryFS) LoadBytesPlain(filename string, data []byte) error {
	contentLength := len(data)
	mimeType := DetectContentType(filename, data)
	md5Value := fmt.Sprintf("%x", md5.Sum(data))

	log.Printf("Loading plain file: filename=%s length=%d md5=%s mime_type=%s", filename, contentLength, md5Value, mimeType)

	md.index[filename] = &PlainFile{
		filename: filename,
		length:   int64(contentLength),
		data:     data,
		mimeType: mimeType,
		md5:      md5Value,
	}

	return nil
}

// Stat returns os.FileInfo or error for given filename
func (md *MemoryFS) Stat(filename string) (os.FileInfo, error) {
	f, ok := md.index[filename]
	if !ok {
		return nil, fmt.Errorf("%s: No such file or directory", filename)
	}

	return &Stat{
		FileName:    f.FileName(),
		FileSize:    f.FileSize(),
		FileMode:    0444,
		FileModTime: time.Time{},
	}, nil
}

// ServeHTTP contnet serving handler
func (md *MemoryFS) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if strings.HasSuffix(r.URL.Path, "/") {
		r.URL.Path = filepath.Join(r.URL.Path, "index.html")
	}

	if file, ok := md.index[r.URL.Path]; ok {
		file.ServeHTTP(w, r)
		return
	}

	http.Error(w, http.StatusText(http.StatusNotFound), http.StatusNotFound)
}

// ListFiles returns the slice of filenames loaded into MemoryFS
// NOTE: It's not thread safe!
func (md *MemoryFS) ListFiles() (fs []string) {
	for f := range md.index {
		fs = append(fs, f)
	}
	return
}
