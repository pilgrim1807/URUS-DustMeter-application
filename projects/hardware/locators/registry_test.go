package locators

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

type dummyLocator struct{}

func (l *dummyLocator) Locate(context.Context) (*LocationInfo, error) {
	return nil, nil
}

func TestRegistry(t *testing.T) {
	r := require.New(t)

	r.NotPanics(func() {
		Register("dummy_locator", func(json.RawMessage) (Locator, error) {
			return &dummyLocator{}, nil
		})
	})

	initFn, err := GetLocatorByName("dummy_locator")
	r.NoError(err)

	loc, err := initFn(nil)
	r.NoError(err)

	r.Equal(&dummyLocator{}, loc.(*dummyLocator))
}
