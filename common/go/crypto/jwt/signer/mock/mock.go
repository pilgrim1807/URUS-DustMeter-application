package mock

import (
	jwt "github.com/dgrijalva/jwt-go"
	"github.com/stretchr/testify/mock"

	"urus.city/common/go/crypto/jwt/signer"
)

var _ signer.Signer = (*Mock)(nil)

// Mock ...
type Mock struct {
	mock.Mock
}

// New ...
func New() *Mock {
	return &Mock{}
}

// Sign ...
func (s *Mock) Sign(token *jwt.Token) (string, error) {
	args := s.Called(token)
	return args.Get(0).(string), args.Error(1)
}

// Verify ...
func (s *Mock) Verify(tokenString string, claims jwt.Claims) (jwt.Claims, error) {
	args := s.Called(tokenString, claims)
	return args.Get(0).(jwt.Claims), args.Error(1)
}
