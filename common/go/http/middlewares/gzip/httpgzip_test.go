package gzip

import (
	"compress/gzip"
	"fmt"
	"io/ioutil"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

var _ http.Handler = &testHandler{}

var handlerContent = "this is a default handler content"

type testHandler struct{}

func (t *testHandler) ServeHTTP(w http.ResponseWriter, _ *http.Request) {
	fmt.Fprint(w, handlerContent)
}

func TestGZipMiddleware(t *testing.T) {
	r := require.New(t)

	w := httptest.NewRecorder()
	req, err := http.NewRequest("GET", "/", nil)
	r.NoError(err)

	req.Header.Set("Accept-Encoding", "gzip")

	testsrv := &testHandler{}
	Middleware(testsrv).ServeHTTP(w, req)

	result := w.Result()
	r.Equal("gzip", result.Header.Get("Content-Encoding"))

	gzreader, err := gzip.NewReader(result.Body)
	r.NoError(err)
	defer result.Body.Close()

	uncompressedBody, err := ioutil.ReadAll(gzreader)
	r.NoError(err)
	r.Equal(handlerContent, string(uncompressedBody))
}

func TestGZipMiddlewareNoEncoding(t *testing.T) {
	r := require.New(t)

	w := httptest.NewRecorder()
	req, err := http.NewRequest("GET", "/", nil)
	r.NoError(err)

	testsrv := &testHandler{}
	Middleware(testsrv).ServeHTTP(w, req)

	result := w.Result()
	r.Equal("", result.Header.Get("Content-Encoding"))

	uncompressedBody, err := ioutil.ReadAll(result.Body)
	r.NoError(err)
	defer result.Body.Close()
	r.Equal(handlerContent, string(uncompressedBody))
}
