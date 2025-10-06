package images

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestReadManifest(t *testing.T) {
	type TestCase struct {
		name   string
		in     string
		expOut []byte
		expErr string
	}

	tcs := []TestCase{
		{
			name:   "read manifest from valid image",
			in:     "testdata/valid-image.tar",
			expOut: []byte("[{\"Config\":\"2c189e6f83313a2feea837e0268b1bffbd23b5ea0181d9d0e1431bcb04d4069a.json\",\"RepoTags\":null,\"Layers\":[\"a256c49494ccfb9c10349a14def1e1f9b5642b15930d2ab17737f1f122241880/layer.tar\"]}]\n"),
			expErr: "",
		},
		{
			name:   "return error on invalid image",
			in:     "testdata/invalid-image.tar",
			expOut: nil,
			expErr: "manifest.json not found in testdata/invalid-image",
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)

			out, err := readImageManifest(tc.in)
			if tc.expErr == "" {
				r.NoError(err)
				r.Equal(tc.expOut, out)
			} else {
				r.Error(err, tc.expErr)
			}
		})
	}
}

func TestExtractID(t *testing.T) {
	type TestCase struct {
		name   string
		in     string
		expOut string
		expErr bool
	}

	tcs := []TestCase{
		{
			name:   "get image id from valid image",
			in:     "testdata/valid-image.tar",
			expOut: "2c189e6f83313a2feea837e0268b1bffbd23b5ea0181d9d0e1431bcb04d4069a",
			expErr: false,
		},
		{
			name:   "return error on invalid image",
			in:     "testdata/invalid-image.tar",
			expOut: "",
			expErr: true,
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)

			out, err := ExtractID(tc.in)
			if tc.expErr {
				r.Error(err)
			} else {
				r.NoError(err)
				r.Equal(tc.expOut, out)
			}
		})
	}
}
