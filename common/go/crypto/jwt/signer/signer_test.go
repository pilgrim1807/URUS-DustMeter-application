package signer

import (
	"testing"
	"time"

	"github.com/pkg/errors"

	jwt "github.com/dgrijalva/jwt-go"
	"github.com/stretchr/testify/suite"
)

var (
	testECDSAPrivateKey = []byte(`-----BEGIN EC PRIVATE KEY-----
MIHbAgEBBEFJTigEWX52gQa1Z85tYVXkIV+PamtJoVEjeprv7OE0xg3PxXfxl+Uv
5gg32yPHSLSk/HsCbezrGpOvG73PIPyJV6AHBgUrgQQAI6GBiQOBhgAEAbJJmuhK
wab8mHXvrAFDaAWb47oALum8xlBlJ3SBKptLwYB7DYs6m4zn4KCyWhsr70vvorts
cFQOgucNIBNqT+LlAFnrTCS7rvwlqVibdx8LIvKW8/XsyfdfeNVQWu0M9iEjISla
uD4TGpVDzEbCIfPy2XIYOhlatubYcgYwP8WfH4I8
-----END EC PRIVATE KEY-----`)
	testECDSAPublicKey = []byte(`-----BEGIN PUBLIC KEY-----
MIGbMBAGByqGSM49AgEGBSuBBAAjA4GGAAQBskma6ErBpvyYde+sAUNoBZvjugAu
6bzGUGUndIEqm0vBgHsNizqbjOfgoLJaGyvvS++iu2xwVA6C5w0gE2pP4uUAWetM
JLuu/CWpWJt3Hwsi8pbz9ezJ91941VBa7Qz2ISMhKVq4PhMalUPMRsIh8/LZchg6
GVq25thyBjA/xZ8fgjw=
-----END PUBLIC KEY-----`)
)

type SignerTestSuite struct {
	suite.Suite
}

func (s *SignerTestSuite) TestSignAndVerify() {
	sgnr, err := New(testECDSAPublicKey, testECDSAPrivateKey)
	s.Require().NoError(err)

	sClaims := &jwt.StandardClaims{
		ExpiresAt: time.Now().Add(24 * 90 * time.Hour).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodES512, sClaims)

	tokenString, err := sgnr.Sign(token)
	s.Require().NoError(err)

	claims, err := sgnr.Verify(tokenString, &jwt.StandardClaims{})
	s.Require().NoError(err)
	s.Require().Equal(sClaims, claims)
}

func (s *SignerTestSuite) TestExpiredToken() {
	sgnr, err := New(testECDSAPublicKey, testECDSAPrivateKey)
	s.Require().NoError(err)

	sClaims := &jwt.StandardClaims{
		ExpiresAt: time.Now().Add(-1 * time.Hour).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodES512, sClaims)

	tokenString, err := sgnr.Sign(token)
	s.Require().NoError(err)

	claims, err := sgnr.Verify(tokenString, &jwt.StandardClaims{})
	s.Require().Error(err)
	s.Require().Equal(ErrVerificationFailed, errors.Cause(err))
	s.Require().Nil(claims)
}

func (s *SignerTestSuite) TestNotATokenAtAll() {
	token := "some text strange stuff but a token"

	sgnr, err := New(testECDSAPublicKey, testECDSAPrivateKey)
	s.Require().NoError(err)

	claims, err := sgnr.Verify(token, &jwt.StandardClaims{})
	s.Require().Error(err)
	s.Require().Equal(ErrVerificationFailed, errors.Cause(err))
	s.Require().Nil(claims)
}

func TestSignerTestSuite(t *testing.T) {
	suite.Run(t, &SignerTestSuite{})
}
