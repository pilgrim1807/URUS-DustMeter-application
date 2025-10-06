package memoryfs

import (
	"fmt"
	"log"
	"net/http"
)

// PlainFile object
type PlainFile struct {
	filename string
	data     []byte
	length   int64
	mimeType string
	md5      string
}

// FileName returns file name
func (pf *PlainFile) FileName() string {
	return pf.filename
}

// FileSize returns file size
func (pf *PlainFile) FileSize() int64 {
	return pf.length
}

func (pf *PlainFile) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if rEtag := r.Header.Get("If-None-Match"); rEtag != "" {
		if rEtag == pf.md5 {
			w.WriteHeader(http.StatusNotModified)
			return
		}
	}

	w.Header().Set("Content-Type", pf.mimeType)
	w.Header().Set("Content-Length", fmt.Sprintf("%d", pf.length))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Vary", "Accept-Encoding")
	w.Header().Set("Cache-Control", "public, must-revalidate, max-age=7776000")
	w.Header().Set("Etag", pf.md5)

	w.WriteHeader(http.StatusOK)
	_, err := w.Write(pf.data)
	if err != nil {
		log.Printf("Error writing response body: %s", err)
	}
}
