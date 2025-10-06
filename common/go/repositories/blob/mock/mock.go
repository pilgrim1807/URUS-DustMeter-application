package mock

import (
	"context"
	"io"
	"io/ioutil"
	"time"

	"github.com/stretchr/testify/mock"

	"urus.city/common/go/repositories/blob"
)

var _ blob.Repository = (*Mock)(nil)

// Mock ...
type Mock struct {
	mock.Mock
}

// New ...
func New() *Mock {
	return &Mock{}
}

// Put ...
func (m *Mock) Put(_ context.Context, path string, rd io.Reader, length int64) error {
	data, err := ioutil.ReadAll(rd)
	if err != nil {
		panic(err)
	}

	args := m.Called(path, data, length)
	return args.Error(0)
}

// Get ...
func (m *Mock) Get(_ context.Context, path string) (io.Reader, error) {
	args := m.Called(path)
	return args.Get(0).(io.Reader), args.Error(1)
}

// GetSignedURL ...
func (m *Mock) GetSignedURL(_ context.Context, path string, expAt time.Time) (string, error) {
	args := m.Called(path, expAt)
	return args.Get(0).(string), args.Error(1)
}

// GetPublicURL ...
func (m *Mock) GetPublicURL(_ context.Context, path string) (string, error) {
	args := m.Called(path)
	return args.Get(0).(string), args.Error(1)
}
