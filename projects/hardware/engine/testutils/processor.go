package testutils

import (
	"context"
	"fmt"

	"urus.city/projects/hardware/common/go/types/hashable"
	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/processor"
	"urus.city/projects/hardware/engine/schema"
)

// TestProcessorProvider is needed for test cases when you just need to check
// equality of two objects.
type TestProcessorProvider struct {
	SomeParam string
}

var _ processor.Provider = (*TestProcessorProvider)(nil)

// NewTestProcessorProvider ...
func NewTestProcessorProvider(param string) *TestProcessorProvider {
	return &TestProcessorProvider{SomeParam: param}
}

// NewProcessor ...
func (p *TestProcessorProvider) NewProcessor(ktx processor.Context) (processor.Processor, []schema.ChannelWithSyncGroups, error) {
	return newTestProcessor(p.SomeParam), ktx.CurrentSchema(), nil
}

// HashableParams ...
func (p *TestProcessorProvider) HashableParams() hashable.Hashable {
	return hashable.Map{
		"some_param": hashable.String(p.SomeParam),
	}
}

// Name ...
func (p *TestProcessorProvider) Name() string {
	return fmt.Sprintf("TestProcessorProvider:%v", p.SomeParam)
}

type testProcessor struct {
	SomeParam string
}

var _ processor.Processor = (*testProcessor)(nil)

func newTestProcessor(param string) *testProcessor {
	return &testProcessor{
		SomeParam: param,
	}
}

func (*testProcessor) Process(_ context.Context, d *data.ImmutableData) ([]*data.ImmutableData, error) {
	return []*data.ImmutableData{d}, nil
}
