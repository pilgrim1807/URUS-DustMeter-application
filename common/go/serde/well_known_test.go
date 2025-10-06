package serde

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestWellKnownSerDes(t *testing.T) {
	cases := []struct {
		name string

		in    any
		serde SerDe[any]
	}{
		{
			name: "bytes",

			in:    []byte("123"),
			serde: mkAnySerDe[[]byte](&Bytes{}),
		},
		{
			name: "string",

			in:    "123",
			serde: mkAnySerDe[string](&String{}),
		},
		{
			name: "float64",

			in:    -0.147,
			serde: mkAnySerDe[float64](&Float64{}),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)

			bs, err := tc.serde.Serialize(tc.in)
			r.NoError(err)

			val, err := tc.serde.Deserialize(bs)
			r.NoError(err)

			r.Equal(tc.in, val)
		})
	}
}

func mkAnySerDe[T any](serde SerDe[T]) SerDe[any] {
	return &anySerDe[T]{
		inner: serde,
	}
}

type anySerDe[T any] struct {
	inner SerDe[T]
}

var _ SerDe[any] = (*anySerDe[string])(nil)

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
