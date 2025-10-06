package freeport

import (
	"testing"
)

func TestGetRandomPort(t *testing.T) {
	port, err := GetRandomPort("127.0.0.1")
	if err != nil {
		t.Error(err)
	}
	if port == 0 {
		t.Error("Port should not be 0")
	}

	// RFC 6056
	portRangeMin := uint16(1024)
	portRangeMax := uint16(65535)

	if port < portRangeMin || port > portRangeMax {
		t.Errorf("Port must be in range %v-%v", portRangeMin, portRangeMax)
	}
}
