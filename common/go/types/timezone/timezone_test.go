package timezone

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"strings"
	"testing"
	"time"

	log "github.com/sirupsen/logrus"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	"urus.city/projects/ecomon2/common/testing/m"
)

type M = m.M

func (s *TimezoneTestSuite) TestTimezoneParse() {
	type testCase struct {
		in              string
		expStringResult string
		expOffset       time.Duration
		expError        error
	}

	tcs := []testCase{
		{
			in:              "UTC",
			expStringResult: "UTC",
			expOffset:       0,
		},
		{
			in:              "UTC+3",
			expStringResult: "UTC+3",
			expOffset:       3 * time.Hour,
		},
		{
			in:              "UTC+0300",
			expStringResult: "UTC+0300",
			expOffset:       3 * time.Hour,
		},
		{
			in:              "UTC+03:00",
			expStringResult: "UTC+03:00",
			expOffset:       3 * time.Hour,
		},
		{
			in:              "UTC-3",
			expStringResult: "UTC-3",
			expOffset:       -3 * time.Hour,
		},
		{
			in:              "UTC-0300",
			expStringResult: "UTC-0300",
			expOffset:       -3 * time.Hour,
		},
		{
			in:              "UTC-03:00",
			expStringResult: "UTC-03:00",
			expOffset:       -3 * time.Hour,
		},
	}

	for _, tc := range tcs {
		s.T().Run(tc.in, func(t *testing.T) {

			tz, err := NewFromString(tc.in)
			if tc.expError == nil {
				s.Require().NoError(err)
				s.Require().Equal(tc.expStringResult, tz.String())
				s.Require().Equal(tc.expOffset, tz.Offset())
			} else {
				s.Require().Error(err)
				s.Require().Equal(tc.expError.Error(), err.Error())
			}
		})
	}
}

func (s *TimezoneTestSuite) TestMarshalJSON() {
	type t struct {
		F1 Timezone `json:"f1"`
		F2 Timezone `json:"f2"`
	}

	tt := t{
		F1: Timezone{name: "MSK+0400", offset: 4 * time.Hour, base: "MSK"},
		F2: Timezone{name: "YEKT-0400", offset: 4 * time.Hour, base: "YEKT"},
	}

	j, err := json.Marshal(tt)
	s.Require().NoError(err)
	s.Require().JSONEq(
		`{"f1": "MSK+0400", "f2": "YEKT-0400"}`,
		string(j),
	)
}

func (s *TimezoneTestSuite) TestUnmarshalJSONAsField() {
	in := M{
		"f1": "UTC",
		"f2": "MSK+13:30",
		"f3": "MSK-11:29",
	}

	type t struct {
		F1 Timezone `json:"f1"`
		F2 Timezone `json:"f2"`
		F3 Timezone `json:"f3"`
	}

	var proxy t
	err := json.Unmarshal(in.JSON(), &proxy)
	s.Require().NoError(err)
	s.Require().Equal(t{
		F1: Timezone{name: "UTC", offset: 0, base: "UTC"},
		F2: Timezone{name: "MSK+13:30", offset: 13*time.Hour + 30*time.Minute, base: "MSK"},
		F3: Timezone{name: "MSK-11:29", offset: -11*time.Hour - 29*time.Minute, base: "MSK"},
	}, proxy)
}

func (s *TimezoneTestSuite) TestUnmarshalJSONPlainValue() {
	var t Timezone
	err := json.Unmarshal([]byte(`"MSK-12"`), &t)
	s.Require().NoError(err)
	s.Require().Equal(Timezone{name: "MSK-12", offset: -12 * time.Hour, base: "MSK"}, t)
}

func (s *TimezoneTestSuite) TestTimeIn() {
	type testCase struct {
		tz        string
		in        string
		expOutput string
	}

	tcs := []testCase{
		{
			tz:        "MSK",
			in:        "2020-12-11T10:13:14Z",
			expOutput: "2020-12-11T13:13:14+03:00",
		},
		{
			tz:        "GMT",
			in:        "2020-12-11T10:13:14Z",
			expOutput: "2020-12-11T10:13:14Z",
		},
		{
			tz:        "PDT",
			in:        "2020-12-11T03:13:14Z",
			expOutput: "2020-12-10T20:13:14-07:00",
		},
		{
			tz:        "PDT+0300",
			in:        "2020-12-11T03:13:14+03:00",
			expOutput: "2020-12-10T20:13:14-04:00",
		},
	}

	for _, tc := range tcs {
		s.T().Run(fmt.Sprintf("%s in %s", tc.in, tc.tz), func(t *testing.T) {
			ts, err := time.Parse(time.RFC3339, tc.in)
			s.Require().NoError(err)

			tz, err := NewFromString(tc.tz)
			s.Require().NoError(err)
			s.Require().Equal(tc.expOutput, tz.TimeIn(ts).Format(time.RFC3339))
		})
	}
}

func (s *TimezoneTestSuite) TestUnixTimeIn() {
	type testCase struct {
		tz        string
		in        int64
		expOutput string
	}

	tcs := []testCase{
		{
			tz:        "UTC",
			in:        1616153282,
			expOutput: "2021-03-19 11:28:02 +0000 UTC",
		},
		{
			tz:        "YEKT",
			in:        1616153282,
			expOutput: "2021-03-19 16:28:02 +0500 YEKT",
		},
		{
			tz:        "YEKT+7",
			in:        1616153282,
			expOutput: "2021-03-19 23:28:02 +1200 YEKT+7",
		},
		{
			tz:        "MSK+0230",
			in:        1616153282,
			expOutput: "2021-03-19 16:58:02 +0530 MSK+0230",
		},
		{
			tz:        "MSK-0200",
			in:        1616153282,
			expOutput: "2021-03-19 12:28:02 +0100 MSK-0200",
		},
	}

	for _, tc := range tcs {
		s.T().Run(fmt.Sprintf("%d in %s", tc.in, tc.tz), func(t *testing.T) {
			tz, err := NewFromString(tc.tz)
			s.Require().NoError(err)
			s.Require().Equal(tc.expOutput, tz.UnixTimeIn(tc.in).String())
		})
	}
}

func (s *TimezoneTestSuite) TestFlagSetter() {
	type testconf struct {
		tz1 Timezone
		tz2 Timezone
		tz3 Timezone
		tz4 Timezone
	}

	args := []string{
		"-tz1=PDT",
		"-tz2=MSK+0500",
		"-tz3=UTC+3",
		"-tz4=blah",
	}

	flags := flag.NewFlagSet("testapp", flag.ContinueOnError)
	var buf bytes.Buffer
	flags.SetOutput(&buf)

	var conf testconf

	flags.Var(&conf.tz1, "tz1", "should be PDT")
	flags.Var(&conf.tz2, "tz2", "should be MSK+0500")
	flags.Var(&conf.tz3, "tz3", "should be MSK+0500")
	flags.Var(&conf.tz4, "tz4", "should fail")

	err := flags.Parse(args)
	s.Require().Error(err)
	s.Require().Equal(`invalid value "blah" for flag -tz4: malformed timezone definition: blah`, err.Error())

	s.Require().Equal(strings.Join([]string{
		`invalid value "blah" for flag -tz4: malformed timezone definition: blah`,
		"Usage of testapp:",
		"  -tz1 value",
		"    	should be PDT",
		"  -tz2 value",
		"    	should be MSK+0500",
		"  -tz3 value",
		"    	should be MSK+0500",
		"  -tz4 value",
		"    	should fail",
		"",
	}, "\n"), buf.String())
	s.Require().Equal(testconf{
		tz1: Timezone{name: "PDT", base: "PDT", offset: 0},
		tz2: Timezone{name: "MSK+0500", base: "MSK", offset: 5 * time.Hour},
		tz3: Timezone{name: "UTC+3", base: "UTC", offset: 3 * time.Hour},
	}, conf)
}

func (s *TimezoneTestSuite) TestNewFromTime() {
	type testCase struct {
		in          func() time.Time
		expTimezone string
	}

	tcs := []testCase{
		{
			in: func() time.Time {
				return time.Date(2020, 12, 11, 0, 12, 33, 12, time.FixedZone("MSK", 3600*3))
			},
			expTimezone: "MSK",
		},
		{
			in: func() time.Time {
				return time.Date(2020, 12, 11, 0, 12, 33, 12, time.FixedZone("MSK+0300", 3600*6))
			},
			expTimezone: "MSK+0300",
		},
		{
			in: func() time.Time {
				return time.Date(2020, 12, 11, 0, 12, 33, 12, time.FixedZone("UTC-0300", -3600*3))
			},
			expTimezone: "UTC-0300",
		},
		{
			in: func() time.Time {
				return time.Date(2020, 12, 11, 0, 12, 33, 12, time.FixedZone("UTC", 0))
			},
			expTimezone: "UTC",
		},
	}

	for _, tc := range tcs {
		s.T().Run(tc.in().String(), func(t *testing.T) {
			r := require.New(t)

			tz, err := NewFromTime(tc.in())
			r.NoError(err)
			r.Equal(tc.expTimezone, tz.String())
		})
	}
}

// =================================
// Definitions
// =================================
type TimezoneTestSuite struct {
	suite.Suite
}

func (s *TimezoneTestSuite) SetupSuite() {
	log.SetLevel(log.TraceLevel)
}

func TestTimezoneTestSuite(t *testing.T) {
	suite.Run(t, &TimezoneTestSuite{})
}
