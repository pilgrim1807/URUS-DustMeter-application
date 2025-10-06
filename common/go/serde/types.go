package serde

// SerDe is a serializer+deserializer interface. It's commonized because
// this pattern has started to repeat itself (kv/tsdb, kv/queue, etc).
//
// It's expected that `x = Deserialize(Serialize(x))`.
type SerDe[T any] interface {
	Serialize(T) ([]byte, error)
	Deserialize([]byte) (T, error)
}
