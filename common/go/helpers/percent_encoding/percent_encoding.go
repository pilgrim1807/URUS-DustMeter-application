package percent_encoding

import (
	"net/url"
	"strings"
)

// Encode does true percent encoding for string
// unlike Go's url.QueryEscape it uses %20 for spaces
// the format allows to handle space by both of + and %20 btw *facepalm*
func Encode(s string) string {
	s = url.QueryEscape(s)
	return strings.ReplaceAll(s, "+", "%20")
}

// Decode simply uses url.QueryUnescape
func Decode(s string) (string, error) {
	return url.QueryUnescape(s)
}
