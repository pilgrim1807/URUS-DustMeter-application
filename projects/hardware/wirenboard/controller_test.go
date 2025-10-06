package wirenboard

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"urus.city/projects/hardware/wirenboard/gpio"
)

func TestRevision(t *testing.T) {
	r := require.New(t)

	wb, err := newWithPath("./testdata/board-revision-7")
	r.NoError(err)

	rev := wb.Revision()
	r.Equal(Revision{
		Major: 7,
		Minor: 2,
		Patch: 1,
	}, rev)
}

func TestBuzzerPort(t *testing.T) {
	tcs := []struct {
		name     string
		revision string
		expPort  int
		expErr   error
	}{
		{
			name:     "wb6",
			revision: "board-revision-6",
			expPort:  WB6PWMBuzzer,
		},
		{
			name:     "wb7",
			revision: "board-revision-7",
			expPort:  WB7PWMBuzzer,
		},
		{
			name:     "unsupported",
			revision: "board-revision-5",
			expErr:   ErrUnsupportedRevision,
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)

			wb, err := newWithPath(filepath.Join("./testdata", tc.revision))
			r.NoError(err)

			port, err := wb.BuzzerPort()
			if tc.expErr == nil {
				r.NoError(err)
				r.Equal(tc.expPort, port)
				return
			}

			r.ErrorIs(err, tc.expErr)
		})
	}
}

func TestFWButton(t *testing.T) {
	tcs := []struct {
		name     string
		revision string
		expPin   int
		expErr   error
	}{
		{
			name:     "wb6",
			revision: "board-revision-6",
			expPin:   WB6FWButton,
		},
		{
			name:     "wb7",
			revision: "board-revision-7",
			expPin:   WB7FWButton,
		},
		{
			name:     "unsupported",
			revision: "board-revision-5",
			expErr:   ErrUnsupportedRevision,
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)

			wb, err := newWithPath(filepath.Join("./testdata", tc.revision))
			r.NoError(err)

			port, err := wb.FWButton()
			if tc.expErr == nil {
				r.NoError(err)
				r.Equal(tc.expPin, port)
				return
			}

			r.ErrorIs(err, tc.expErr)
		})
	}
}

func TestGPIOEventHandler(t *testing.T) {
	tcs := []struct {
		name     string
		revision string
		expErr   error
	}{
		{
			name:     "wb6",
			revision: "board-revision-6",
		},
		{
			name:     "wb7",
			revision: "board-revision-7",
		},
		{
			name:     "unsupported",
			revision: "board-revision-5",
			expErr:   ErrUnsupportedRevision,
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)
			ctx := context.Background()

			providerM := gpio.NewProviderMock()

			wb, err := newWithPath(filepath.Join("./testdata", tc.revision))
			r.NoError(err)

			h, err := wb.GPIOEventHandler(ctx, providerM, 123)
			if tc.expErr == nil {
				r.NoError(err)
				r.NotNil(h)
				return
			}

			r.ErrorIs(err, tc.expErr)
		})
	}
}
