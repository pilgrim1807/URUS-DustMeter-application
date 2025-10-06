package pkg

import (
	"bytes"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha512"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestValidate(t *testing.T) {
	r := require.New(t)

	msg := "test message"

	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	r.NoError(err)

	publicKey := &privateKey.PublicKey

	hash := sha512.New()
	_, err = hash.Write([]byte(msg))
	r.NoError(err)

	digest := hash.Sum(nil)

	signature, err := rsa.SignPSS(rand.Reader, privateKey, crypto.SHA512, digest, nil)
	r.NoError(err)

	validator := NewSignatureValidator(publicKey)
	err = validator.Validate(bytes.NewReader([]byte(msg)), bytes.NewReader(signature))
	r.NoError(err)

	msg = "tampered message"
	err = validator.Validate(bytes.NewReader([]byte(msg)), bytes.NewReader(signature))
	r.ErrorContains(err, "verification error")
}
