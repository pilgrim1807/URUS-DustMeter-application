package rfc1342

import (
	"encoding/base64"
	"errors"
	"strings"
)

// Encode encodes string as described in RFC 1342
// Practical usage for that could cyrillic subject field for instance
func Encode(s string) string {
	r := []string{
		"=",
		"utf-8",
		"B",
		base64.StdEncoding.EncodeToString([]byte(s)),
		"=",
	}
	return strings.Join(r, "?")
}

// Decode decodes RFC 1342 encoded string
func Decode(v string) (string, error) {
	r := strings.Split(v, "?")
	if len(r) != 5 {
		return "", errors.New("malformed string")
	}

	if r[1] != "utf-8" {
		return "", errors.New("utf-8 only strings are supported")
	}

	decoded, err := base64.StdEncoding.DecodeString(r[3])
	return string(decoded), err
}
