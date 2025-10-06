package tx8005

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestReadWriteString(t *testing.T) {
	r := require.New(t)

	expOut := []byte{0x77, 0x68, 0x61, 0x74, 0x65, 0x76, 0x65, 0x72}

	buf := &bytes.Buffer{}
	err := writeString(buf, "whatever")
	r.NoError(err)
	r.Equal(expOut, buf.Bytes())

	var out string
	err = readString(buf, 8, &out)
	r.NoError(err)
	r.Equal("whatever", out)
}

func TestReadWriteFloat32(t *testing.T) {
	r := require.New(t)

	expOut := []byte{0x40, 0x48, 0xf5, 0xc3}

	buf := &bytes.Buffer{}
	err := writeFloat32(buf, 3.14)
	r.NoError(err)
	r.Equal(expOut, buf.Bytes())

	var res float32
	err = readFloat32(buf, &res)
	r.NoError(err)
	r.Equal(float32(3.14), res)
}
