package deviceproxy

import (
	"fmt"

	"urus.city/projects/hardware/engine/source"
)

// SourceProviderNA is the device proxy source provider used when the device
// proxy is configured, but the connection to it is not available.
type SourceProviderNA struct{}

// NewSourceProviderNA ...
func NewSourceProviderNA() *SourceProviderNA {
	return &SourceProviderNA{}
}

// NewSource always returns an error saying that the device proxy is not
// available.
func (sp *SourceProviderNA) NewSource(string) (source.PollableSource, error) {
	return nil, fmt.Errorf("[SourceProviderNA] device proxy is not available")
}
