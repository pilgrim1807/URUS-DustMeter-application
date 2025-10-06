package sink

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
)

func TestSinkProcess(t *testing.T) {
	r := require.New(t)

	ctrl, ctx := gomock.WithContext(context.Background(), t)

	heaterM := NewMockHeater(ctrl)
	conditionM := NewMockCondition(ctrl)

	input := data.Values{
		"wtf": 123,
		"ch1": 1,
		"ch2": 2,
	}.ToImmutable()

	expInput := data.Values{
		"ch1": 1,
		"ch2": 2,
	}.ToImmutable()

	conditionM.EXPECT().
		Channels().
		Return([]schema.Channel([]schema.Channel{"ch1", "ch2"})).
		AnyTimes()

	conditionM.EXPECT().
		Check(matchImmutableValues(t, expInput)).
		Return(true).
		Times(1)

	heaterM.EXPECT().
		Switch(true).
		Return(nil).
		Times(1)

	sink := NewSink(heaterM, conditionM, "tick", 100*time.Millisecond)

	err := sink.Process(ctx, data.NewImmutableData(0, input))
	r.NoError(err)

	// no data
	input = data.Values{
		"tick": 1,
	}.ToImmutable()

	err = sink.Process(ctx, data.NewImmutableData(0, input))
	r.NoError(err)

	time.Sleep(150 * time.Millisecond)

	heaterM.EXPECT().
		Switch(false).
		Return(nil).
		Times(1)

	err = sink.Process(ctx, data.NewImmutableData(0, input))
	r.NoError(err)
}

func TestSinkSchemaCheck(t *testing.T) {
	cases := []struct {
		name   string
		schema []schema.ChannelWithSyncGroups
		expErr string
	}{
		{
			name: "a-ok",
			schema: []schema.ChannelWithSyncGroups{
				{Channel: "ticker", Groups: []schema.SyncGroup{"g1"}},
				{Channel: "ch1", Groups: []schema.SyncGroup{"g2"}},
				{Channel: "ch2", Groups: []schema.SyncGroup{"g2"}},
			},
		},
		{
			name: "unsync groups",
			schema: []schema.ChannelWithSyncGroups{
				{Channel: "ticker", Groups: []schema.SyncGroup{"g1"}},
				{Channel: "ch1", Groups: []schema.SyncGroup{"g2"}},
				{Channel: "ch2", Groups: []schema.SyncGroup{"g3"}},
			},
			expErr: "channels don't have groups in common: [ch1@{g2}, ch2@{g3}]",
		},
		{
			name: "missing channels",
			schema: []schema.ChannelWithSyncGroups{
				{Channel: "zzz", Groups: []schema.SyncGroup{"g1"}},
				{Channel: "xxx", Groups: []schema.SyncGroup{"g2"}},
			},
			expErr: "missing channels: [ch1,ch2,ticker]",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)

			mockCtrl := gomock.NewController(t)

			conditionMock := NewMockCondition(mockCtrl)
			conditionMock.EXPECT().
				Channels().
				Return([]schema.Channel{"ch1", "ch2"}).
				AnyTimes()

			sink := NewSink(NewMockHeater(nil), conditionMock, "ticker", time.Second)
			err := sink.CheckSchema(tc.schema)
			if tc.expErr == "" {
				r.NoError(err)
			} else {
				r.Error(err)
				r.ErrorContains(err, tc.expErr)
			}
		})
	}
}

type matcher struct {
	t *testing.T

	val *data.ImmutableValues

	gomock.Matcher
}

func (m *matcher) Matches(x any) bool {
	return assert.Equal(
		m.t,
		m.val.ToMutable(),
		x.(*data.ImmutableValues).ToMutable(),
	)
}

func (m *matcher) String() string {
	return fmt.Sprint(m.val)
}

func matchImmutableValues(t *testing.T, val *data.ImmutableValues) gomock.Matcher {
	return &matcher{
		t:   t,
		val: val,
	}
}
