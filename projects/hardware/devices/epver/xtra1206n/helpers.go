package xtra1206n

import (
	"encoding/binary"
	"io"

	"github.com/pkg/errors"
)

func readUInt32(r io.Reader, res *uint32) error {
	var bits uint32
	var hi, lo uint16

	if err := binary.Read(r, binary.BigEndian, &lo); err != nil {
		return errors.Wrap(err, "read data")
	}

	if err := binary.Read(r, binary.BigEndian, &hi); err != nil {
		return errors.Wrap(err, "read data")
	}

	bits = uint32(hi) << 16
	bits |= uint32(lo)

	*res = bits

	return nil
}

func writeUInt32(w io.Writer, val uint32) error {
	if err := binary.Write(w, binary.BigEndian, uint16(val)); err != nil {
		return errors.Wrap(err, "write data")
	}

	if err := binary.Write(w, binary.BigEndian, uint16(val>>16)); err != nil {
		return errors.Wrap(err, "write data")
	}

	return nil
}

func writePadding(w io.Writer, count int) error {
	padding := make([]byte, count)
	err := binary.Write(w, binary.BigEndian, padding)
	return errors.Wrap(err, "write padding")
}
