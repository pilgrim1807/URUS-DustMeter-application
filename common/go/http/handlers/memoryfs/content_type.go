package memoryfs

import (
	"net/http"
	"path/filepath"
	"strings"
)

var mimeTypes = map[string]string{
	".7z":      "application/x-7z-compressed",
	".ai":      "application/postscript",
	".bmp":     "image/bmp",
	".bz":      "application/x-bzip",
	".bz2":     "application/x-bzip2",
	".cer":     "application/x-x509-ca-cert",
	".crl":     "application/pkcs-crl",
	".crt":     "application/x-x509-ca-cert",
	".css":     "text/css",
	".csv":     "text/csv",
	".cur":     "image/x-icon",
	".der":     "application/x-x509-ca-cert",
	".doc":     "application/msword",
	".docx":    "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
	".eot":     "application/vnd.ms-fontobject",
	".gif":     "image/gif",
	".gz":      "application/x-gzip",
	".html":    "text/html",
	".htm":     "text/html",
	".ico":     "image/x-icon",
	".jpeg":    "image/jpeg",
	".jpg":     "image/jpeg",
	".js":      "application/javascript",
	".md":      "text/markdown",
	".otf":     "font/opentype",
	".pdf":     "application/pdf",
	".pem":     "application/x-x509-ca-cert",
	".png":     "image/png",
	".ppt":     "application/vnd.ms-powerpoint",
	".pptx":    "application/vnd.openxmlformats-officedocument.presentationml.presentation",
	".rar":     "application/x-rar-compressed",
	".rtf":     "application/rtf",
	".svg":     "image/svg+xml",
	".svgz":    "image/svg+xml",
	".tif":     "image/tiff",
	".tiff":    "image/tiff",
	".torrent": "application/x-bittorrent",
	".ttc":     "application/x-font-ttf",
	".ttf":     "application/x-font-ttf",
	".txt":     "text/plain",
	".vcf":     "text/vcard",
	".vcard":   "text/vcard",
	".woff":    "application/font-woff",
	".woff2":   "application/font-woff2",
	".xhtml":   "application/xhtml+xml",
	".xls":     "application/vnd.ms-excel",
	".xlsx":    "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
	".xml":     "text/xml",
	".xsl":     "application/xslt+xml",
	".zip":     "application/zip",
}

// DetectContentType detecs file MIME type to pass to Content-Type header
func DetectContentType(filename string, data []byte) string {
	if m, ok := mimeTypes[strings.ToLower(filepath.Ext(filename))]; ok {
		return m
	}

	mime := http.DetectContentType(data)
	return mime
}
