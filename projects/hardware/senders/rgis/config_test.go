package rgis

import (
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
				PresentWithCode("endpoint", "validation_required").
				PresentWithCode("http_timeout_ns", "validation_required").
				PresentWithCode("post_id", "validation_required").
				PresentWithCode("sensors", "validation_required"),
		},
		{
			name: "invalid endpoint",
			in: Config{
				Endpoint:    "blah",
				HTTPTimeout: 10 * time.Second,
				PostID:      "test-id",
				Sensors: map[string]SensorInfo{
					"h2s": SensorInfo{
						AgentName: "Сероводород",
						Formula:   "H₂S",
						PDK:       1.2,
						UnitName:  "мг/м³",
					},
				},
			},
			expError: vtu.ExpectFieldValidationErrors().
				PresentWithCode("endpoint", "validation_is_url"),
		},
		{
			name: "valid config",
			in: Config{
				Endpoint:    "https://example.com",
				HTTPTimeout: 10 * time.Second,
				PostID:      "test-id",
				Sensors: map[string]SensorInfo{
					"h2s": SensorInfo{
						AgentName: "Сероводород",
						Formula:   "H₂S",
						PDK:       1.2,
						UnitName:  "мг/м³",
					},
				},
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
