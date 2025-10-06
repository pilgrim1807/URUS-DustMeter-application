package timezone

import (
	"errors"
	"fmt"
	"testing"
	"time"

	log "github.com/sirupsen/logrus"
	"github.com/stretchr/testify/suite"
)

func (s *ParsersTestSuite) TestParseInt64OrZeroFromString() {
	type testCase struct {
		in        string
		expResult int64
		expError  error
	}

	tcs := []testCase{
		{
			in:        "123",
			expResult: 123,
		},
		{
			in:        "",
			expResult: 0,
		},
		{
			in:       "123.23",
			expError: errors.New(`strconv.ParseInt: parsing "123.23": invalid syntax`),
		},
		{
			in:       "blah",
			expError: errors.New(`strconv.ParseInt: parsing "blah": invalid syntax`),
		},
	}

	for _, tc := range tcs {
		s.T().Run(tc.in, func(t *testing.T) {
			result, err := parseInt64OrZeroFromString(tc.in)
			if tc.expError == nil {
				s.Require().NoError(err)
				s.Require().Equal(tc.expResult, result)
			} else {
				s.Require().Error(err)
				s.Require().Equal(tc.expError.Error(), err.Error())
			}
		})
	}
}

func (s *ParsersTestSuite) TestParseTimezoneName() {
	type testCase struct {
		in        string
		expBase   string
		expOffset time.Duration
	}

	// Timezone list with various lengths
	sampleBases := []string{"K", "CT", "MSK", "NOVT", "CHADT"}

	// List of various offset formats
	sampleOffsets := map[string]time.Duration{
		"":       0,
		"+4":     4 * time.Hour,
		"+0400":  4 * time.Hour,
		"+09:00": 9 * time.Hour,
		"+06:33": 6*time.Hour + 33*time.Minute,
		"-5":     -5 * time.Hour,
		"-0200":  -2 * time.Hour,
		"-05:00": -5 * time.Hour,
		"-08:53": -8*time.Hour - 53*time.Minute,
	}

	for _, tzSample := range sampleBases {
		for offsetSample, expOffsetValue := range sampleOffsets {
			tc := testCase{
				in:        fmt.Sprintf("%s%s", tzSample, offsetSample),
				expBase:   tzSample,
				expOffset: expOffsetValue,
			}

			s.T().Run(tc.in, func(t *testing.T) {
				base, offset, err := parseTimezoneName(tc.in)
				s.Require().NoError(err)
				s.Require().Equal(tc.expBase, base)
				s.Require().Equal(tc.expOffset, offset)
			})
		}
	}
}

func (s *ParsersTestSuite) TestParseTimezoneNameNegative() {
	type testCase struct {
		name     string
		in       string
		expError error
	}

	tcs := []testCase{
		{
			name:     "empty string",
			in:       "",
			expError: errors.New("malformed timezone definition: "),
		},
		{
			name:     "lower case",
			in:       "utc",
			expError: errors.New("malformed timezone definition: utc"),
		},
		{
			name:     "something with spaces",
			in:       "K V",
			expError: errors.New("malformed timezone definition: K V"),
		},
		{
			name:     "something which doesn't look like a timezone at all",
			in:       "lorem ipsum dolor sit amet",
			expError: errors.New("malformed timezone definition: lorem ipsum dolor sit amet"),
		},
		{
			name:     "something longer than 5 chars",
			in:       "abcdef",
			expError: errors.New("malformed timezone definition: abcdef"),
		},
	}

	for _, tc := range tcs {
		s.T().Run(tc.name, func(t *testing.T) {
			_, _, err := parseTimezoneName(tc.in)
			s.Require().Error(err)
			s.Require().Equal(tc.expError.Error(), err.Error())
		})
	}
}

// =================================
// Definitions
// =================================
type ParsersTestSuite struct {
	suite.Suite
}

func (s *ParsersTestSuite) SetupSuite() {
	log.SetLevel(log.TraceLevel)
}

func TestParsersTestSuite(t *testing.T) {
	suite.Run(t, &ParsersTestSuite{})
}
