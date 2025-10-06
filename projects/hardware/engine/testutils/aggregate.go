package testutils

import (
	"fmt"

	"urus.city/projects/hardware/common/go/types/hashable"
	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/processor"
	"urus.city/projects/hardware/engine/schema"
)

// TestAggregateProvider is needed for test cases when you just need to check
// equality of two objects.
type TestAggregateProvider struct {
	SomeParam string
}

var _ processor.AggregateProvider = (*TestAggregateProvider)(nil)

// NewTestAggregateProvider ...
func NewTestAggregateProvider(param string) *TestAggregateProvider {
	return &TestAggregateProvider{SomeParam: param}
}

// NewAggregate ...
func (p *TestAggregateProvider) NewAggregate() processor.Aggregate {
	return newTestAggregate(p.SomeParam)
}

// CheckSchema ...
func (p *TestAggregateProvider) CheckSchema(inputSchema []schema.ChannelWithSyncGroups) (outputSchema []schema.ChannelWithSyncGroups, err error) {
	return nil, nil
}

// HashableParams ...
func (p *TestAggregateProvider) HashableParams() hashable.Hashable {
	return hashable.Map{
		"some_param": hashable.String(p.SomeParam),
	}
}

// Name ...
func (p *TestAggregateProvider) Name() string {
	return fmt.Sprintf("TestAggregateProvider:%v", p.SomeParam)
}

type testAggregate struct {
	SomeParam string
}

var _ processor.Aggregate = (*testAggregate)(nil)

func newTestAggregate(param string) *testAggregate {
	return &testAggregate{
		SomeParam: param,
	}
}

func (*testAggregate) CurrentValues() data.Values {
	panic("unimplemented")
}

func (*testAggregate) MarshalState() ([]byte, error) {
	panic("unimplemented")
}

func (*testAggregate) UnmarshalState([]byte) error {
	panic("unimplemented")
}

func (*testAggregate) Update(data.Values) {
	panic("unimplemented")
}
