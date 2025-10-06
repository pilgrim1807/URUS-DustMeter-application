package parser

import (
	"errors"
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/common/go/types/paramsmap"
	"urus.city/projects/hardware/controller/updater/actions"
	"urus.city/projects/hardware/controller/updater/actions/mock"
)

func TestParseYAML(t *testing.T) {
	r := require.New(t)

	actionM1 := mock.New()
	actionM2 := mock.New()

	factory1 := func(name string, opts paramsmap.ParamsMap) (actions.Action, error) {
		r.Equal("action1", name)
		r.Equal(paramsmap.ParamsMap{
			"option1": 123,
			"option2": "abc",
		}, opts)
		return actionM1, nil
	}

	factory2 := func(name string, opts paramsmap.ParamsMap) (actions.Action, error) {
		r.Equal("action2", name)
		r.Equal(paramsmap.ParamsMap(nil), opts)
		return actionM2, nil
	}

	factory3 := func(name string, opts paramsmap.ParamsMap) (actions.Action, error) {
		return nil, errors.New("thou shalt not pass")
	}

	data, err := os.ReadFile("testdata/config.yaml")
	r.NoError(err)

	type testCase struct {
		name   string
		in     map[string]actions.ActionFactoryFn
		expOut []actions.Action
		expErr string
	}

	tcs := []testCase{
		{
			name: "valid config",
			in: map[string]actions.ActionFactoryFn{
				"action1": factory1,
				"action2": factory2,
			},
			expOut: []actions.Action{
				actionM1,
				actionM2,
			},
		},
		{
			name:   "unknown action in config",
			expErr: "unknown action `action1`",
		},
		{
			name: "factory returns the error",
			in: map[string]actions.ActionFactoryFn{
				"action1": factory3,
				"action2": factory2,
			},
			expErr: "failed to create action `action1` with options: map[option1:123 option2:abc]: thou shalt not pass",
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)

			parser := New(tc.in)
			out, err := parser.ParseYAML(data)
			if len(tc.expErr) > 0 {
				r.ErrorContains(err, tc.expErr)
			} else {
				r.NoError(err)
				r.Equal(tc.expOut, out)
			}
		})
	}
}

func TestParseYAMLFile(t *testing.T) {
	r := require.New(t)

	actionM1 := mock.New()
	actionM2 := mock.New()

	factory1 := func(name string, opts paramsmap.ParamsMap) (actions.Action, error) {
		r.Equal("action1", name)
		r.Equal(paramsmap.ParamsMap{
			"option1": 123,
			"option2": "abc",
		}, opts)
		return actionM1, nil
	}

	factory2 := func(name string, opts paramsmap.ParamsMap) (actions.Action, error) {
		r.Equal("action2", name)
		r.Equal(paramsmap.ParamsMap(nil), opts)
		return actionM2, nil
	}

	factory3 := func(name string, opts paramsmap.ParamsMap) (actions.Action, error) {
		return nil, errors.New("thou shalt not pass")
	}

	type testCase struct {
		name     string
		in       map[string]actions.ActionFactoryFn
		filename string
		expOut   []actions.Action
		expErr   string
	}

	tcs := []testCase{
		{
			name: "valid config",
			in: map[string]actions.ActionFactoryFn{
				"action1": factory1,
				"action2": factory2,
			},
			filename: "testdata/config.yaml",
			expOut: []actions.Action{
				actionM1,
				actionM2,
			},
		},
		{
			name:     "file not found",
			filename: "testdata/noexists.yaml",
			expErr:   "no such file or directory",
		},
		{
			name:     "invalid yaml",
			filename: "testdata/invalid.yaml",
			expErr:   "yaml: unmarshal errors",
		},
		{
			name:     "unknown action in config",
			filename: "testdata/config.yaml",
			expErr:   "unknown action `action1`",
		},
		{
			name: "factory returns the error",
			in: map[string]actions.ActionFactoryFn{
				"action1": factory3,
				"action2": factory2,
			},
			filename: "testdata/config.yaml",
			expErr:   "failed to create action `action1` with options: map[option1:123 option2:abc]: thou shalt not pass",
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)

			parser := New(tc.in)
			out, err := parser.ParseYAMLFromFile(tc.filename)
			if len(tc.expErr) > 0 {
				r.ErrorContains(err, tc.expErr)
			} else {
				r.NoError(err)
				r.Equal(tc.expOut, out)
			}
		})
	}
}
