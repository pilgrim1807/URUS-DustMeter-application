package at

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParseATResponseOK(t *testing.T) {
	r := require.New(t)

	cmd := []byte("AT+CSQ\r\n")
	in := []byte("AT+CSQ\r\n+CSQ: 21,99\r\n\r\nOK\r\n")
	out, err := ParseATResponse(cmd, in)
	r.NoError(err)
	r.Equal("+CSQ: 21,99", out)
}

func TestParseATResponseERROR(t *testing.T) {
	r := require.New(t)

	cmd := []byte("AT+CSQ\r\n")
	in := []byte("AT+CSQ\r\nERROR\r\n")
	_, err := ParseATResponse(cmd, in)
	r.Error(err)
	r.Equal(`error received from AT compatible device: "AT+CSQ\r\nERROR"`, err.Error())
}

func TestParseATResponseUnexpectedEcho(t *testing.T) {
	r := require.New(t)

	cmd := []byte("AT+CSQ\r\n")
	in := []byte("BLAH\r\nERROR\r\n")
	_, err := ParseATResponse(cmd, in)
	r.Error(err)
	r.Equal(`unexpected echo in response: "BLAH\r\nERROR"`, err.Error())
}
