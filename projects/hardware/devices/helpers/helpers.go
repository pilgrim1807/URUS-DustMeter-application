package helpers

import (
	"bytes"
	"encoding/binary"
	"io"
	"math"

	"github.com/pkg/errors"
)

// WrapErrWithEOF ...
func WrapErrWithEOF(err error, format string, args ...interface{}) error {
	if err == nil {
		return nil
	}

	if errors.Is(err, io.EOF) {
		err = io.ErrUnexpectedEOF
	}

	return errors.Wrapf(err, format, args...)
}

// ReadFloat32 reads float32 data from binary in format
// commonly used by modbus devices.
func ReadFloat32(r io.Reader, res *float32) error {
	var bits uint32
	var hi, lo uint16

	if err := binary.Read(r, binary.BigEndian, &hi); err != nil {
		return errors.Wrap(err, "failed to read data")
	}

	if err := binary.Read(r, binary.BigEndian, &lo); err != nil {
		return errors.Wrap(err, "failed to read data")
	}

	bits = uint32(lo) << 16
	bits |= uint32(hi)

	*res = math.Float32frombits(bits)

	return nil
}

// WriteFloat32 write float32 data to binary format
// commonly used by modbus devices.
func WriteFloat32(w io.Writer, f float32) error {
	bits := math.Float32bits(f)

	lo := uint16(bits >> 16)
	hi := uint16(bits)

	if err := binary.Write(w, binary.BigEndian, hi); err != nil {
		return errors.Wrap(err, "failed to write data")
	}

	if err := binary.Write(w, binary.BigEndian, lo); err != nil {
		return errors.Wrap(err, "failed to write data")
	}

	return nil
}

// SkipBytes moves read pointer of bytes.Buffer forward to specified amount
// of bytes.
func SkipBytes(r *bytes.Buffer, count int) error {
	for i := 0; i < count; i++ {
		_, err := r.ReadByte()
		if err != nil {
			return errors.Wrap(err, "skip byte")
		}
	}
	return nil
}
