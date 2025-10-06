package yamlconfig

import (
	"testing"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/pkg/errors"
	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/common/go/validationx/test_utils"
)

type testConfig struct {
	Hello string `yaml:"hello" json:"hello"`
}

func (c testConfig) Validate() error {
	return validation.ValidateStruct(
		&c,
		validation.Field(&c.Hello, validation.Required),
	)
}

func TestFromYAMLFile(t *testing.T) {
	r := require.New(t)

	cfg, err := FromYAMLFile[testConfig]("testdata/config.yaml")
	r.NoError(err)
	r.Equal(testConfig{
		Hello: "lala",
	}, cfg)

	_, err = FromYAMLFile[testConfig]("testdata/config_invalid.yaml")
	r.ErrorContains(err, "parse: decode yaml node")

	_, err = FromYAMLFile[testConfig]("testdata/config_empty.yaml")
	r.Error(err)
	test_utils.ExpectFieldValidationErrors().
		PresentWithCode("hello", "validation_required").
		Match(t, errors.Cause(err))
}
