package testing_with_gomock

import (
	"errors"
	"testing"

	gomock "github.com/golang/mock/gomock"
	"github.com/stretchr/testify/require"
)

func TestStuff(t *testing.T) {
	r := require.New(t)

	ctrl := gomock.NewController(t)
	// If you are using a Go version of 1.14+, a mockgen version of 1.5.0+, and are passing a *testing.T
	// into gomock.NewController(t) you no longer need to call ctrl.Finish() explicitly.
	// It will be called for you automatically from a self registered Cleanup function.
	// defer ctrl.Finish()

	m := NewMockSomeDependency(ctrl)

	expRes := 42
	expErr := errors.New("abc")
	m.
		EXPECT().
		DoStuff("stuff!").
		Return(expRes, expErr)

	res, err := someConsumer(m)

	r.Equal(expRes, res)
	r.Equal(expErr, err)
}
