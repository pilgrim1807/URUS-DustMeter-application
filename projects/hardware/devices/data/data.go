package data

// Data is the common interface for all device data decoders used to marshal and unmarshal raw device data package
type Data interface {
	MarshalBinary() ([]byte, error)
	UnmarshalBinary(data []byte) error
}
