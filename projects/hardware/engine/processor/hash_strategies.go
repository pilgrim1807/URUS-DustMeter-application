package processor

import (
	"crypto/sha256"
	"hash"
)

type hashStrategySHA256 struct{}

var _ hashStrategy = (*hashStrategySHA256)(nil)

func newSHA256HashStrategy() hashStrategy {
	return &hashStrategySHA256{}
}

func (*hashStrategySHA256) NewHash() hash.Hash {
	return sha256.New()
}
