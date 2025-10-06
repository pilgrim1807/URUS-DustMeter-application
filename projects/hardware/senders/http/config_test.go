package http

import (
	"io/ioutil"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	vtu "urus.city/projects/hardware/common/go/validationx/test_utils"
)

func TestConfigValidation(t *testing.T) {
	type testCase struct {
		name     string
		in       Config
		expError vtu.ErrorMatcher
	}

	tcs := []testCase{
		{
			name: "empty config",
			in:   Config{},
			expError: vtu.ExpectFieldValidationErrors().
				PresentWithCode("device_ext_id", "validation_required").
				PresentWithCode("endpoint", "validation_required").
				PresentWithCode("method", "validation_required").
				PresentWithCode("schema", "validation_required").
				PresentWithCode("http_timeout_ns", "validation_required"),
		},
		{
			name: "invalid parameters",
			in: Config{
				DeviceExtID:     "test device",
				Endpoint:        "invalid-value",
				HTTPTimeout:     60 * time.Second,
				Schema:          "invalid-value",
				Method:          "PUT",
				SensorWhitelist: StringSet{"sensor1": struct{}{}},
			},
			expError: vtu.ExpectFieldValidationErrors().
				PresentWithCode("endpoint", "validation_is_url").
				PresentWithCode("schema", "validation_in_invalid").
				PresentWithCode("http_timeout_ns", "validation_max_less_equal_than_required"),
		},
		{
			name: "missing get_parameter_name",
			in: Config{
				DeviceExtID:     "test device",
				Endpoint:        "http://example.com/ingest",
				Method:          "GET",
				HTTPTimeout:     30 * time.Second,
				Schema:          "mosreg_v1_json",
				SensorWhitelist: StringSet{"sensor1": struct{}{}},
			},
			expError: vtu.ExpectFieldValidationErrors().
				PresentWithCode("get_parameter_name", "validation_required"),
		},
		{
			name: "valid config",
			in: Config{
				DeviceExtID: "test-device",
				Method:      "POST",
				Schema:      "mosreg_v1_json",
				Endpoint:    "https://example.com",
				HTTPTimeout: 10 * time.Second,
				HTTPRequestHeaders: map[string]string{
					"Content-Type": "application/json",
				},
				SensorWhitelist: StringSet{"sensor1": struct{}{}, "sensor2": struct{}{}},
			},
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)

			err := tc.in.Validate()
			if tc.expError == nil {
				r.NoError(err)
			} else {
				r.Error(err)
				tc.expError.Match(t, err)
			}
		})
	}
}

func TestStringSet(t *testing.T) {
	r := require.New(t)

	v := `["a","b","c"]`

	ss := StringSet{}
	err := ss.UnmarshalJSON([]byte(v))
	r.NoError(err)
	r.Equal(StringSet{
		"a": struct{}{},
		"b": struct{}{},
		"c": struct{}{},
	}, ss)
}

func TestNewConfigFromJSON(t *testing.T) {
	r := require.New(t)

	in, err := ioutil.ReadFile("testdata/config.json")
	r.NoError(err)

	cfg, err := NewConfigFromJSON(in)
	r.NoError(err)
	r.Equal(Config{
		DeviceExtID: "urustestdevice1",
		Endpoint:    "http://testhost.example.com/ingest",
		Method:      "POST",
		HTTPTimeout: 30 * time.Second,
		Schema:      "mosreg_v1_json",
		SensorWhitelist: StringSet{
			"gas1_pressure":    struct{}{},
			"gas1_temperature": struct{}{},
		},
	}, cfg)
}
