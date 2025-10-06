package serde

import (
	"testing"

	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/common/go/serde"
	"urus.city/projects/hardware/engine/data"
)

func TestSerDes(t *testing.T) {
	cases := []struct {
		name string

		in       any
		serde    serde.SerDe[any]
		customEq func(r *require.Assertions, res any)
	}{
		{
			name: "immutable data prot",

			in: data.Data{
				TimestampMS: 123,
				Values: data.Values{
					"a": 1,
					"b": 2,
				},
			}.ToImmutable(),
			serde: mkAnySerDe[*data.ImmutableData](&ImmutableDataProtobuf{}),

			customEq: func(r *require.Assertions, res any) {
				r.Equal(
					data.Data{
						TimestampMS: 123,
						Values: data.Values{
							"a": 1,
							"b": 2,
						},
					},
					res.(*data.ImmutableData).ToMutable(),
				)
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)

			bs, err := tc.serde.Serialize(tc.in)
			r.NoError(err)

			val, err := tc.serde.Deserialize(bs)
			r.NoError(err)

			if tc.customEq != nil {
				tc.customEq(r, val)
				return
			}

			r.Equal(tc.in, val)
		})
	}
}

func mkAnySerDe[T any](serde serde.SerDe[T]) serde.SerDe[any] {
	return &anySerDe[T]{
		inner: serde,
	}
}

type anySerDe[T any] struct {
	inner serde.SerDe[T]
}

var _ serde.SerDe[any] = (*anySerDe[string])(nil)

func (serde *anySerDe[T]) Serialize(x any) ([]byte, error) {
	return serde.inner.Serialize(x.(T))
}

func (serde *anySerDe[T]) Deserialize(bs []byte) (any, error) {
	res, err := serde.inner.Deserialize(bs)
	if err != nil {
		return nil, err
	}
	return any(res).(T), nil
}
