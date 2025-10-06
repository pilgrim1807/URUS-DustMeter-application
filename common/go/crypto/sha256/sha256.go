package sha256

import (
	"crypto/sha256"
	"encoding/hex"
)

// SHA256 type
type SHA256 [32]byte

// New creates new SHA256 instance
func New(in string) SHA256 {
	return sha256.Sum256([]byte(in))
}

// String () interface
func (s SHA256) String() string {
	return hex.EncodeToString(s[:])
}
