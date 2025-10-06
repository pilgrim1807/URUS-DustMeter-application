package pkg

import (
	"io"

	"github.com/stretchr/testify/mock"
)

var _ SignatureValidator = (*SignatureValidatorMock)(nil)

// SignatureValidatorMock ...
type SignatureValidatorMock struct {
	mock.Mock
}

// NewSignatureValidatorMock ...
func NewSignatureValidatorMock() *SignatureValidatorMock {
	return &SignatureValidatorMock{}
}

// Validate ...
func (m *SignatureValidatorMock) Validate(data io.Reader, signature io.Reader) error {
	args := m.Called(data, signature)
	return args.Error(0)
}
