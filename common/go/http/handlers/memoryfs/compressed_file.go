package memoryfs

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
)

// CompressedFile object
type CompressedFile struct {
	filename string
	data     []byte
	length   int64
	mimeType string
	md5      string
}

// FileName returns file name
func (cf *CompressedFile) FileName() string {
	return cf.filename
}

// FileSize returns file size
func (cf *CompressedFile) FileSize() int64 {
	return cf.length
}

func (cf *CompressedFile) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if rEtag := r.Header.Get("If-None-Match"); rEtag != "" {
		if rEtag == cf.md5 {
			w.WriteHeader(http.StatusNotModified)
			return
		}
	}

	if !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
		cf.ServeUncompressed(w, r)
		return
	}

	w.Header().Set("Content-Type", cf.mimeType)
	w.Header().Set("Content-Length", fmt.Sprintf("%d", cf.length))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Vary", "Accept-Encoding")
	w.Header().Set("Cache-Control", "public, must-revalidate, max-age=7776000")
	w.Header().Set("Content-Encoding", "gzip")
	w.Header().Set("Etag", cf.md5)
	w.WriteHeader(http.StatusOK)

	_, err := w.Write(cf.data)
	if err != nil {
		log.Printf("Error writing response body: %s", err)
	}
}

// ServeUncompressed serves static from memory if client doesn't accept Content-Encoding=gzip
func (cf *CompressedFile) ServeUncompressed(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", cf.mimeType)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "public, must-revalidate, max-age=7776000")
	w.Header().Set("Etag", cf.md5)

	rd := bytes.NewReader(cf.data)
	gzr, err := gzip.NewReader(rd)
	if err != nil {
		log.Printf("Error creating reader from data: %s", err)
	}
	defer gzr.Close()

	w.WriteHeader(http.StatusOK)
	_, err = io.Copy(w, gzr)
	if err != nil {
		log.Printf("Error writing response body: %s", err)
	}
}
