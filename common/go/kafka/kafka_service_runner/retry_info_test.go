package kafka_service_runner

import (
	"testing"

	"github.com/Shopify/sarama"
	"github.com/stretchr/testify/require"
)

func TestRetryInfo(t *testing.T) {
	r := require.New(t)

	ri := NewRetryInfo(ServiceError{})
	r.Equal(1, ri.Attempts)
	r.Len(ri.LastErrors, 1)

	ri = ri.AppendError(ServiceError{}, 2)
	r.Equal(2, ri.Attempts)
	r.Len(ri.LastErrors, 2)

	ri = ri.AppendError(ServiceError{Message: "should be last"}, 2)
	r.Equal(3, ri.Attempts)
	r.Len(ri.LastErrors, 2)
	r.Equal("should be last", ri.LastErrors[1].Message)
}
func TestUpdateRetryInfoHeader(t *testing.T) {
	r := require.New(t)

	cases := []struct {
		in     []*sarama.RecordHeader
		expOut []*sarama.RecordHeader
		svcErr ServiceError
	}{
		{
			// no ksr-retry-info header
			in: []*sarama.RecordHeader{
				{
					Key:   []byte("unrelated-header"),
					Value: []byte("nothing to see here"),
				},
			},
			expOut: []*sarama.RecordHeader{
				{
					Key:   []byte("unrelated-header"),
					Value: []byte("nothing to see here"),
				},
				{
					Key:   []byte("ksr-retry-info"),
					Value: []byte(`{"attempts": 1, "last_errors": [ { "code": 1001, "message": "e1"} ]}`),
				},
			},
			svcErr: ServiceError{Code: 1001, Message: "e1"},
		},
		{
			// existing ksr-retry-info header
			in: []*sarama.RecordHeader{
				{
					Key:   []byte("unrelated-header"),
					Value: []byte("nothing to see here"),
				},
				{
					Key:   []byte("ksr-retry-info"),
					Value: []byte(`{"attempts": 1, "last_errors": [ { "code": 1001, "message": "e1"} ]}`),
				},
			},
			expOut: []*sarama.RecordHeader{
				{
					Key:   []byte("unrelated-header"),
					Value: []byte("nothing to see here"),
				},
				{
					Key:   []byte("ksr-retry-info"),
					Value: []byte(`{"attempts": 2, "last_errors": [ { "code": 1001, "message": "e1"}, { "code": 1002, "message": "e2"} ]}`),
				},
			},
			svcErr: ServiceError{Code: 1002, Message: "e2"},
		},

		{
			// unparsable ksr-retry-info header
			in: []*sarama.RecordHeader{
				{
					Key:   []byte("unrelated-header"),
					Value: []byte("nothing to see here"),
				},
				{
					Key:   []byte("ksr-retry-info"),
					Value: []byte(`crappy json`),
				},
			},
			expOut: []*sarama.RecordHeader{
				{
					Key:   []byte("unrelated-header"),
					Value: []byte("nothing to see here"),
				},
				{
					Key:   []byte("ksr-retry-info"),
					Value: []byte(`{"attempts": 1, "last_errors": [ { "code": 1001, "message": "e1"} ]}`),
				},
			},
			svcErr: ServiceError{Code: 1001, Message: "e1"},
		},
	}

	for _, tc := range cases {
		res := updateRetryInfoHeader(tc.in, tc.svcErr)

		r.Equal(len(tc.expOut), len(res))

		for i, expH := range tc.expOut {
			resH := res[i]

			r.Equal(string(expH.Key), string(resH.Key))

			if string(resH.Key) == "ksr-retry-info" {
				r.JSONEq(string(expH.Value), string(resH.Value))
			} else {
				r.Equal(string(expH.Value), string(resH.Value))
			}
		}
	}
}
