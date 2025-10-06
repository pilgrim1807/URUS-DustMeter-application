package rfc1342

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestEncode(t *testing.T) {
	r := require.New(t)

	v := Encode("тестовая строка")
	r.Equal("=?utf-8?B?0YLQtdGB0YLQvtCy0LDRjyDRgdGC0YDQvtC60LA=?=", v)
}

func TestDecode(t *testing.T) {
	r := require.New(t)

	d, err := Decode("=?utf-8?B?0YLQtdGB0YLQvtCy0LDRjyDRgdGC0YDQvtC60LA=?=")
	r.NoError(err)
	r.Equal("тестовая строка", d)
}

func TestDecodeMalformedString(t *testing.T) {
	r := require.New(t)

	_, err := Decode("blah")
	r.Error(err)
	r.Equal("malformed string", err.Error())
}
func TestDecodeNonUTF8(t *testing.T) {
	r := require.New(t)

	_, err := Decode("=?koi-8r?B?asdd?=")
	r.Error(err)
	r.Equal("utf-8 only strings are supported", err.Error())
}
