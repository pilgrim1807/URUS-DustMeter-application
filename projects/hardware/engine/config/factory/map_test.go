package factory

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"urus.city/projects/hardware/engine/config/parsed"
)

func TestMap(t *testing.T) {
	r := require.New(t)

	m := MapFactory[parsed.Unit, int]{
		"a": func(n yaml.Node) parsed.Value[parsed.Unit, int] {
			return parsed.Ok(func(parsed.Unit) (int, error) {
				return 42, nil
			})
		},
		"b": nil,
	}

	r.Equal([]string{"a", "b"}, m.ListAvailable())

	res := m.Make("a", yaml.Node{})
	r.NoError(res.ParseError())
	r.Equal(42, lo.Must(res.Build(parsed.U)))

	// unknown kind
	res = m.Make("nonexist", yaml.Node{})
	r.Error(res.ParseError())
	r.EqualError(res.ParseError(), "unknown kind 'nonexist'; available: [a b]")
}
