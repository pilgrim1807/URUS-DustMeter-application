package freeport

import (
	"net"
	"strconv"
)

// GetRandomPort returns free (relatively) random port
// It's not ideal since there's a time gap between
// Listen() and the caller's bind() so it has a small
// chance to fail because someone is allocated the port
// within the gap.
func GetRandomPort(host string) (uint16, error) {
	ln, err := net.Listen("tcp", host+":0")
	if err != nil {
		return 0, err
	}
	defer func() {
		err := ln.Close()
		if err != nil {
			panic(err)
		}
	}()

	_, portStr, err := net.SplitHostPort(ln.Addr().String())
	if err != nil {
		return 0, err
	}

	port, err := strconv.ParseUint(portStr, 10, 16)
	if err != nil {
		return 0, err
	}

	return uint16(port), nil
}
