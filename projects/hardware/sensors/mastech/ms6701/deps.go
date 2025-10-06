package ms6701

// Input ...
type Input interface {
	Value() (float64, error)
}
