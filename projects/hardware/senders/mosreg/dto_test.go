package mosreg

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/sensors"
)

func TestNewMosregMessageV1(t *testing.T) {
	r := require.New(t)

	mm, err := newMosregMessageV1("test-device", mkTime("2020-10-11T12:13:14Z"), []sensors.Reading{
		{
			Name:  "test_rd",
			Value: 123.34,
		},
		{
			Name:  "another_test_rd",
			Value: 123.34,
		},
	})
	r.NoError(err)
	r.JSONEq(
		`{"jsonrpc":"2.0","method":"IOT.DSDATA.INSERTDATA","params":{"another_test_rd":123.34,"id":"test-device","test_rd":123.34,"timestamp":"2020-10-11T12:13:14Z"},"id":1}`,
		string(mm),
	)
}

func TestNewMosregMessageV2(t *testing.T) {
	r := require.New(t)

	mm, err := newMosregMessageV2("test-device", mkTime("2020-10-11T12:13:14Z"), []sensors.Reading{
		{
			Name:  "test_rd",
			Value: 123.34,
		},
		{
			Name:  "another_test_rd",
			Value: 123.34,
		},
	})
	r.NoError(err)
	r.JSONEq(
		`{"id":"test-device","timestamp":"2020-10-11T12:13:14Z","items":{"another_test_rd":123.34,"test_rd":123.34}}`,
		string(mm),
	)
}

func TestNewMessage(t *testing.T) {
	type testCase struct {
		inSchema    string
		inDeviceID  string
		inTimestamp time.Time
		inRds       []sensors.Reading
		expOut      string
		expError    error
	}

	tcs := []testCase{
		{
			inSchema:    "v1",
			inDeviceID:  "test-device-id#1",
			inTimestamp: mkTime("2020-10-11T12:13:14Z"),
			inRds: []sensors.Reading{
				{
					Name:  "test_rd",
					Value: 123.34,
				},
				{
					Name:  "another_test_rd",
					Value: 123.34,
				},
			},
			expOut: `{"jsonrpc":"2.0","method":"IOT.DSDATA.INSERTDATA","params":{"another_test_rd":123.34,"id":"test-device-id#1","test_rd":123.34,"timestamp":"2020-10-11T12:13:14Z"},"id":1}`,
		},
		{
			inSchema:    "v2",
			inDeviceID:  "test-device-id#2",
			inTimestamp: mkTime("2020-10-11T12:13:14Z"),
			inRds: []sensors.Reading{
				{
					Name:  "test_rd",
					Value: 123.34,
				},
				{
					Name:  "another_test_rd",
					Value: 123.34,
				},
			},
			expOut: `{"id":"test-device-id#2","timestamp":"2020-10-11T12:13:14Z","items":{"another_test_rd":123.34,"test_rd":123.34}}`,
		},
		{
			inSchema: "unknown-schema",
			expError: errors.New("unexpected schema: unknown-schema"),
		},
	}

	for _, tc := range tcs {
		t.Run(tc.inSchema, func(t *testing.T) {
			r := require.New(t)

			out, err := newMessage(tc.inSchema, tc.inDeviceID, tc.inTimestamp, tc.inRds)
			if tc.expError == nil {
				r.NoError(err)
				r.JSONEq(tc.expOut, string(out))
			} else {
				r.Error(err)
				r.Equal(tc.expError.Error(), err.Error())
			}
		})
	}
}

func mkTime(s string) time.Time {
	ts, err := time.Parse(time.RFC3339, s)
	if err != nil {
		panic(err)
	}
	return ts
}
