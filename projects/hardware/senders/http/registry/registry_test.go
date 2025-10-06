package registry

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/locators"
	"urus.city/projects/hardware/sensors"
)

func TestRegistry(t *testing.T) {
	r := require.New(t)

	Register("test-name", func(string, time.Time, *locators.LocationInfo, []sensors.Reading) ([]byte, error) {
		return nil, errors.New("blah")
	})

	_, err := New("unexpected-scheme")
	r.Error(err)
	r.Equal("unexpected schema name: `unexpected-scheme`", err.Error())

	fn, err := New("test-name")
	r.NoError(err)
	r.NotNil(fn)

	res, err := fn("test-name", time.Time{}, nil, nil)
	r.Error(err)
	r.Equal("blah", err.Error())
	r.Nil(res)
}
