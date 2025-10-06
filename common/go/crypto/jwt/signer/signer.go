package signer

import (
	"crypto/ecdsa"

	jwt "github.com/dgrijalva/jwt-go"
	"github.com/pkg/errors"
)

var (
	_ Signer = (*signer)(nil)

	// ErrVerificationFailed is returned on failed token verification
	ErrVerificationFailed = errors.New("token verification error")
)

// Signer interface
type Signer interface {
	Sign(token *jwt.Token) (string, error)
	Verify(tokenString string, claims jwt.Claims) (jwt.Claims, error)
}

type signer struct {
	publicKey  *ecdsa.PublicKey
	privateKey *ecdsa.PrivateKey
}

// New returns new Signer instance
func New(publicKey, privateKey []byte) (Signer, error) {
	s := &signer{}

	var err error
	s.privateKey, err = jwt.ParseECPrivateKeyFromPEM(privateKey)
	if err != nil {
		return nil, err
	}

	s.publicKey, err = jwt.ParseECPublicKeyFromPEM(publicKey)
	if err != nil {
		return nil, err
	}

	return s, nil
}

// Sign method serves to sign *jwt.Token object and return signed JWT token string
func (s *signer) Sign(token *jwt.Token) (string, error) {
	return token.SignedString(s.privateKey)
}

// Verify method serves to verify JWT token string's signature and parse it to jwt.Claims
func (s *signer) Verify(tokenString string, claims jwt.Claims) (jwt.Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		return s.publicKey, nil
	})
	if err != nil {
		return nil, errors.WithMessage(ErrVerificationFailed, err.Error())
	}

	if token.Method != jwt.SigningMethodES512 {
		return nil, errors.WithMessage(ErrVerificationFailed, "wrong SigningMethod defined for token")
	}

	if !token.Valid {
		return nil, errors.WithMessage(ErrVerificationFailed, "token is not valid")
	}

	return token.Claims, nil
}
