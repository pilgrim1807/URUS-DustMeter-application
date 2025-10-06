package config

import (
	"fmt"
	"os"
	"testing"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/samber/lo"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"urus.city/projects/hardware/common/go/errctx"
	"urus.city/projects/hardware/engine/config/parsed"
)

type testConfig struct {
	Name  string `yaml:"name" json:"name"`
	Value string `yaml:"value" json:"value"`
}

func (c testConfig) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.Name, validation.Required),
	)
}

type testCfg = []WYN[testConfig]

func TestMParseMapFromList(t *testing.T) {
	r := require.New(t)

	var cfg testCfg

	err := yaml.Unmarshal(lo.Must1(os.ReadFile("testdata/helpers/test_valid.yaml")), &cfg)
	r.NoError(err)

	val := ParseMapFromList(
		cfg,
		"port",
		func(tc testConfig, ec *ErrorContext) (
			parsed.Value[parsed.Unit, string], string,
		) {
			return parsed.Ok(func(parsed.Unit) (string, error) {
				return tc.Value, nil
			}), tc.Name
		},
	)

	out, err := val.Build(parsed.U)
	r.NoError(err)
	r.Equal(map[string]string{
		"first":  "one",
		"second": "two",
	}, out)

	err = yaml.Unmarshal(lo.Must1(os.ReadFile("testdata/helpers/test_dupes.yaml")), &cfg)
	r.NoError(err)

	val = ParseMapFromList(
		cfg,
		"port",
		func(tc testConfig, ec *ErrorContext) (
			parsed.Value[parsed.Unit, string], string,
		) {
			return parsed.Ok(func(parsed.Unit) (string, error) {
				return tc.Value, nil
			}), tc.Name
		},
	)

	err = val.ParseError()
	r.Error(err)
	r.ErrorContains(err, "duplicate name")

	spans := errctx.SpansByContext[*ErrorContext](err)
	span := spans[0]
	r.NotNil(span.Context)
	r.Equal(3, span.Context.Node.Line)
}

func TestParseList(t *testing.T) {
	r := require.New(t)

	var cfg testCfg

	err := yaml.Unmarshal(lo.Must1(os.ReadFile("testdata/helpers/test_valid.yaml")), &cfg)
	r.NoError(err)

	val := ParseList(
		cfg,
		"list",
		func(tc testConfig, ec *ErrorContext) parsed.Value[parsed.Unit, string] {
			return parsed.Ok(func(parsed.Unit) (string, error) {
				return fmt.Sprintf("%s-%s", tc.Name, tc.Value), nil
			})
		},
	)

	out, err := val.Build(parsed.U)
	r.NoError(err)
	r.Equal([]string{
		"first-one",
		"second-two",
	}, out)

	err = yaml.Unmarshal(lo.Must1(os.ReadFile("testdata/helpers/test_invalid.yaml")), &cfg)
	r.NoError(err)

	val = ParseList(
		cfg,
		"list",
		func(tc testConfig, ec *ErrorContext) parsed.Value[parsed.Unit, string] {
			return parsed.Ok(func(parsed.Unit) (string, error) {
				return fmt.Sprintf("%s-%s", tc.Name, tc.Value), nil
			})
		},
	)
	err = val.ParseError()
	r.Error(err)
	r.ErrorContains(err, "validation failed")

	spans := errctx.SpansByContext[*ErrorContext](err)
	span := spans[0]
	r.NotNil(span.Context)
	r.Equal(1, span.Context.Node.Line)
}
