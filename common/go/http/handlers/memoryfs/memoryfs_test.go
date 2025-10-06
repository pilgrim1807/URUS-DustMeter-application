package memoryfs

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/suite"
)

type MemoryFSTestSuite struct {
	suite.Suite
}

func (s *MemoryFSTestSuite) TestLoader() {
	// Create MemoryFS instance
	md, err := NewMemoryFS()
	s.NoError(err)

	// Load file to be a plain one
	err = md.LoadFile("testdata/files/index.html", StripPrefix("testdata"))
	s.NoError(err)

	// Load dir
	err = md.LoadDir("testdata/dir", StripPrefix("testdata"))
	s.NoError(err)

	// Load huge file to be compressed one
	err = md.LoadFile("testdata/files/static1800b.html", StripPrefix("testdata"))
	s.NoError(err)

	// Load not-existent file
	err = md.LoadFile("blah", StripPrefix("/static"))
	s.Error(err)

	// Load bytes
	err = md.LoadBytes("blah/test.txt", []byte(`test content`))
	s.NoError(err)
}

// Test compressed file serving
func (s *MemoryFSTestSuite) TestCompressedFile() {
	md, err := NewMemoryFS()
	s.NoError(err)

	err = md.LoadFile("testdata/files/static1800b.html")
	s.NoError(err)

	w := httptest.NewRecorder()
	r, err := http.NewRequest("GET", "testdata/files/static1800b.html", nil)
	r.Header.Add("Accept-Encoding", "gzip")
	s.NoError(err)

	md.ServeHTTP(w, r)

	resp := w.Result()

	// Requested file should...

	// be served with 200 OK status code
	s.Equal(http.StatusOK, resp.StatusCode)

	// since it's some strange stuff be served with application/octet-stream Content-Type
	s.Equal("text/html", resp.Header.Get("Content-Type"))

	// be served with Content-Encoding gzip
	s.Equal("gzip", resp.Header.Get("Content-Encoding"))
}

// Test compressed file serving with no Accept-Encoding: gzip header
func (s *MemoryFSTestSuite) TestCompressedFileWithDecompression() {
	md, err := NewMemoryFS()
	s.NoError(err)

	err = md.LoadFile("testdata/files/static1800b.html")
	s.NoError(err)

	w := httptest.NewRecorder()
	r, err := http.NewRequest("GET", "testdata/files/static1800b.html", nil)
	s.NoError(err)

	md.ServeHTTP(w, r)

	resp := w.Result()

	// Requested file should...

	// be served with 200 OK status code
	s.Equal(http.StatusOK, resp.StatusCode)

	// since it's some strange stuff be served with application/octet-stream Content-Type
	s.Equal("text/html", resp.Header.Get("Content-Type"))

	// be served with Content-Encoding gzip
	s.Equal("", resp.Header.Get("Content-Encoding"))
}

// Test plain file serving
func (s *MemoryFSTestSuite) TestPlainFile() {
	md, err := NewMemoryFS()
	s.NoError(err)

	err = md.LoadFile("testdata/files/static.js")
	s.NoError(err)

	w := httptest.NewRecorder()
	r, err := http.NewRequest("GET", "testdata/files/static.js", nil)
	s.NoError(err)

	md.ServeHTTP(w, r)

	resp := w.Result()

	// Requested file should...

	// be served with 200 OK status code
	s.Equal(http.StatusOK, resp.StatusCode)

	// since it's some strange stuff be served with application/octet-stream Content-Type
	s.Equal("application/javascript", resp.Header.Get("Content-Type"))

	// be served with Content-Encoding gzip
	s.Equal("", resp.Header.Get("Content-Encoding"))

	s.Equal("35", resp.Header.Get("Content-Length"))
}

func (s *MemoryFSTestSuite) TestEtagHandling() {
	md, err := NewMemoryFS()
	s.NoError(err)

	err = md.LoadFile("testdata/files/static.js")
	s.NoError(err)

	w := httptest.NewRecorder()
	r, err := http.NewRequest("GET", "testdata/files/static.js", nil)
	s.NoError(err)

	md.ServeHTTP(w, r)

	resp := w.Result()

	// Requested file should...

	// be served with 200 OK status code
	s.Equal(http.StatusOK, resp.StatusCode)

	// Then getting etag header
	etag := resp.Header.Get("Etag")
	s.NotEmpty(etag)

	// Preparing request with If-None-Match header set to etag we got recently
	w = httptest.NewRecorder()
	r, err = http.NewRequest("GET", "testdata/files/static.js", nil)
	s.NoError(err)
	r.Header.Set("If-None-Match", etag)

	// Sending...
	md.ServeHTTP(w, r)
	resp = w.Result()

	// Bam! Response should be with 304 code meaning there's no changes
	s.Equal(http.StatusNotModified, resp.StatusCode)
}

func (s *MemoryFSTestSuite) TestStat() {
	md, err := NewMemoryFS()
	s.NoError(err)

	err = md.LoadFile("testdata/files/static.js")
	s.NoError(err)

	finfo, err := md.Stat("testdata/files/static.js")
	s.NotNil(finfo)
	s.NoError(err)

	finfo, err = md.Stat("not/existent/file")
	s.Nil(finfo)
	s.Error(err)
}

func (s *MemoryFSTestSuite) TestFileListing() {
	md, err := NewMemoryFS()
	s.NoError(err)

	err = md.LoadDir("testdata/dir", StripPrefix("testdata"))
	s.NoError(err)

	err = md.LoadFile("testdata/files/static.js")
	s.NoError(err)

	err = md.LoadFile("testdata/files/index.html")
	s.NoError(err)

	err = md.LoadFile("testdata/files/static1800b.html")
	s.NoError(err)

	s.Require().ElementsMatch([]string{
		"/dir/static.base64",
		"testdata/files/static.js",
		"testdata/files/index.html",
		"testdata/files/static1800b.html",
	}, md.ListFiles())
}

func TestMemoryFSTestSuite(t *testing.T) {
	suite.Run(t, new(MemoryFSTestSuite))
}

func BenchmarkStaticServingWithDecompressing(b *testing.B) {
	md, _ := NewMemoryFS()

	md.LoadFile("testdata/files/static1800b.html")
	for i := 0; i < b.N; i++ {
		w := httptest.NewRecorder()
		r, _ := http.NewRequest("GET", "testdata/files/static1800b.html", nil)
		md.ServeHTTP(w, r)
	}
}

func BenchmarkStaticServing(b *testing.B) {
	md, _ := NewMemoryFS()

	md.LoadFile("testdata/files/static1800b.html")
	for i := 0; i < b.N; i++ {
		w := httptest.NewRecorder()
		r, _ := http.NewRequest("GET", "testdata/files/static1800b.html", nil)
		r.Header.Set("Accept-Encoding", "gzip")
		md.ServeHTTP(w, r)
	}
}

func BenchmarkStaticServingHttpDir(b *testing.B) {
	f := http.FileServer(http.Dir("testdata/files/"))
	for i := 0; i < b.N; i++ {
		w := httptest.NewRecorder()
		r, _ := http.NewRequest("GET", "testdata/files/static1800b.html", nil)
		f.ServeHTTP(w, r)
	}
}
