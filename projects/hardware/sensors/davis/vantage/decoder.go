package vantage

// Decoder interface used to decode data received from weather station
type Decoder interface {
	Decode([]byte) (map[string]float64, error)
	Channels() []string
}
