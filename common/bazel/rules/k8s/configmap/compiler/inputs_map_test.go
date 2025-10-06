package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestInputsMap(t *testing.T) {
	r := require.New(t)

	im := inputsMap{}

	err := im.Set("k:v")
	r.NoError(err)
	r.Equal(inputsMap{"k": "v"}, im)

	err = im.Set("k:x")
	r.Error(err)
	r.ErrorContains(err, "duplicate")

	err = im.Set("hz")
	r.Error(err)
	r.ErrorContains(err, "input item must consist of NAME_IN_YAML:INPUT_PATH")
}
