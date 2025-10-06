package serde

import (
	"encoding/binary"
	"fmt"
	"math"

	"urus.city/projects/hardware/kv"
)

// Bytes is a SedDe for `[]byte`.
type Bytes struct{}

var _ SerDe[[]byte] = (*Bytes)(nil)

// Serialize implements `SerDe`.
func (*Bytes) Serialize(bs []byte) (kv.Value, error) {
	return bs, nil
}

// Deserialize implements `SerDe`.
func (*Bytes) Deserialize(bs kv.Value) ([]byte, error) {
	return bs, nil
}

// String is a SedDe for `string`.
type String struct{}

var _ SerDe[string] = (*String)(nil)

// Serialize implements `SerDe`.
func (*String) Serialize(s string) (kv.Value, error) {
	return []byte(s), nil
}

// Deserialize implements `SerDe`.
func (*String) Deserialize(bs kv.Value) (string, error) {
	return string(bs), nil
}

// Float64 is a SedDe for `float64`.
type Float64 struct{}

var _ SerDe[float64] = (*Float64)(nil)

// Serialize implements `SerDe`.
func (*Float64) Serialize(f float64) (kv.Value, error) {
	res := make([]byte, 8)
	binary.BigEndian.PutUint64(res, math.Float64bits(f))
	return res, nil
}

// Deserialize implements `SerDe`.
func (*Float64) Deserialize(bs kv.Value) (float64, error) {
	if len(bs) != 8 {
		return 0, fmt.Errorf("float64 should be represented with 8 bytes, got %d", len(bs))
	}
	bits := binary.BigEndian.Uint64(bs)
	float := math.Float64frombits(bits)
	return float, nil
}
