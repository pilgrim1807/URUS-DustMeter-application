package yamlconfig

import (
	"testing"

	"github.com/stretchr/testify/require"
)

type cfg struct {
	Hello string `yaml:"hello"`
}

func TestParser(t *testing.T) {
	r := require.New(t)

	p := NewParser(func(c cfg) (string, error) {
		return c.Hello, nil
	})

	res, err := p.ParseYAMLFromFile("testdata/config.yaml")
	r.NoError(err)
	r.Equal("lala", res)

	_, err = p.ParseYAMLFromFile("testdata/config_invalid.yaml")
	r.Error(err)
	r.ErrorContains(err, "unmarshal errors")

	// test strict parsing
	_, err = p.ParseYAMLFromFile("testdata/config_unknown_fields.yaml")
	r.Error(err)
	r.ErrorContains(err, "field goodbye not found in type")
}
