package decoders

import "urus.city/projects/hardware/engine/data"

// Decoder is a generic decoder interface to decode data from thingenix devices.
type Decoder interface {
	Decode(raw []byte) (data.Values, error)
	RawResponseLength() int
}
