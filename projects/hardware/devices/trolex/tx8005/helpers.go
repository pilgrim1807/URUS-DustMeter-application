package tx8005

import (
	"encoding/binary"
	"io"
	"math"

	"github.com/pkg/errors"
)

func readString(r io.Reader, length int, res *string) error {
	var (
		str  []byte
		data uint16
	)

	if length%2 != 0 {
		return errors.New("invalid string length")
	}

	for i := 0; i < length; i += 2 {
		if err := binary.Read(r, binary.BigEndian, &data); err != nil {
			return errors.Wrap(err, "failed to read data")
		}

		str = append(str, byte(data>>8), byte(data))
	}

	*res = string(str)

	return nil
}

func writeString(w io.Writer, s string) error {
	if len(s)%2 != 0 {
		return errors.New("invalid string length")
	}

	for i := 0; i < len(s); i += 2 {
		hi := uint16(byte(s[i])) << 8
		lo := uint16(byte(s[i+1]))
		data := hi | lo

		err := binary.Write(w, binary.BigEndian, data)
		if err != nil {
			return errors.Wrap(err, "failed to write data")
		}
	}

	return nil
}

func readFloat32(r io.Reader, res *float32) error {
	var bits uint32
	var hi, lo uint16

	if err := binary.Read(r, binary.BigEndian, &lo); err != nil {
		return errors.Wrap(err, "failed to read data")
	}

	if err := binary.Read(r, binary.BigEndian, &hi); err != nil {
		return errors.Wrap(err, "failed to read data")
	}

	bits = uint32(lo) << 16
	bits |= uint32(hi)

	*res = math.Float32frombits(bits)

	return nil
}

func writeFloat32(w io.Writer, f float32) error {
	bits := math.Float32bits(f)

	lo := uint16(bits >> 16)
	hi := uint16(bits)

	if err := binary.Write(w, binary.BigEndian, lo); err != nil {
		return errors.Wrap(err, "failed to write data")
	}

	if err := binary.Write(w, binary.BigEndian, hi); err != nil {
		return errors.Wrap(err, "failed to write data")
	}

	return nil
}
