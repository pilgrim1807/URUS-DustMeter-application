package at

import (
	"strings"

	"github.com/pkg/errors"
)

// ParseATResponse verifies the response, validates its status and returns the payload
func ParseATResponse(cmd, in []byte) (string, error) {
	cmdString := strings.TrimSpace(string(cmd))
	inString := strings.TrimSpace(string(in))

	if !strings.HasPrefix(inString, cmdString) {
		return "", errors.Errorf("unexpected echo in response: %#v", inString)
	}

	if !strings.HasSuffix(inString, "OK") {
		return "", errors.Errorf("error received from AT compatible device: %#v", inString)
	}

	return strings.TrimSpace(inString[len(cmd) : len(inString)-2]), nil
}
