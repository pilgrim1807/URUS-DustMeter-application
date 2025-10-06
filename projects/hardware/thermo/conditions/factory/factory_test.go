package factory

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/engine/config/parsed"
)

func TestMap(t *testing.T) {
	type options struct {
		param int
	}

	r := require.New(t)

	m := MapFactory[options, parsed.Unit, int]{
		"a": func(opts options) parsed.Value[parsed.Unit, int] {
			return parsed.Ok(func(parsed.Unit) (int, error) {
				return opts.param, nil
			})
		},
		"b": nil,
	}

	r.Equal([]string{"a", "b"}, m.ListAvailable())

	res := m.Make("a", options{
		param: 32,
	})
	r.NoError(res.ParseError())
	r.Equal(32, lo.Must(res.Build(parsed.U)))

	// unknown kind
	res = m.Make("nonexist", options{})
	r.Error(res.ParseError())
	r.EqualError(res.ParseError(), "unknown kind 'nonexist'; available: [a b]")
}
