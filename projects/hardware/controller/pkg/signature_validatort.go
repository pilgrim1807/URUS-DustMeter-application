package pkg

import (
	"crypto"
	"crypto/rsa"
	"crypto/sha512"
	"io"
	"io/ioutil"

	"github.com/pkg/errors"
)

// SignatureValidator used to validate package signature
type SignatureValidator interface {
	Validate(data io.Reader, signature io.Reader) error
}

type validator struct {
	pubKey *rsa.PublicKey
}

// NewSignatureValidator creates new instance of signature validator
func NewSignatureValidator(publicKey *rsa.PublicKey) SignatureValidator {
	return &validator{
		pubKey: publicKey,
	}
}

// Validate validates data signature
func (v *validator) Validate(data io.Reader, signature io.Reader) error {
	hash := sha512.New()
	_, err := io.Copy(hash, data)
	if err != nil {
		return errors.Wrap(err, "failed to calculate data hash")
	}

	sign, err := ioutil.ReadAll(signature)
	if err != nil {
		return errors.Wrap(err, "failed to read signature")
	}

	err = rsa.VerifyPSS(v.pubKey, crypto.SHA512, hash.Sum(nil), sign, nil)
	if err != nil {
		return errors.Wrap(err, "invalid signature")
	}

	return nil
}
