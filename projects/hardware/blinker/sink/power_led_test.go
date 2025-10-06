package sink

import (
	"context"
	"fmt"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/blinker"
	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
)

func TestPowerLED(t *testing.T) {
	var (
		r             = require.New(t)
		mockCtrl, ctx = gomock.WithContext(context.Background(), t)
	)

	blinkerM := NewMockBlinker[blinker.PowerStatus](mockCtrl)

	s, err := NewPowerLED(PowerLEDParams{
		Blinker:           blinkerM,
		ExpPowerChannel:   "ext_p",
		LowBatteryChannel: "low_b",
	})
	r.NoError(err)

	err = s.CheckSchema([]schema.ChannelWithSyncGroups{
		{Channel: "ext_p", Groups: []schema.SyncGroup{"a"}},
		{Channel: "low_b", Groups: []schema.SyncGroup{"a"}},
		{Channel: "xyz", Groups: []schema.SyncGroup{"a"}},
	})
	r.NoError(err)

	type ps = blinker.PowerStatus

	c1 := blinkerM.EXPECT().
		HandleNewStatus(gomock.Any(), ps{ExtPower: false, LowBatt: true}).
		Return(nil).
		Times(1)

	c2 := blinkerM.EXPECT().
		HandleNewStatus(gomock.Any(), ps{ExtPower: true, LowBatt: false}).
		Return(nil).
		Times(1).
		After(c1)

	c3 := blinkerM.EXPECT().
		HandleNewStatus(gomock.Any(), ps{ExtPower: true, LowBatt: true}).
		Return(nil).
		Times(1).
		After(c2)

	blinkerM.EXPECT().
		HandleNewStatus(gomock.Any(), ps{ExtPower: false, LowBatt: false}).
		Return(nil).
		Times(1).
		After(c3)

	cases := []struct {
		values data.Values
	}{
		{values: data.Values{"ext_p": 0, "low_b": 11}},
		{values: data.Values{"ext_p": 11, "low_b": 0}},
		{values: data.Values{"ext_p": 1, "low_b": -1}},
		{values: data.Values{"ext_p": 0, "low_b": 0}},
		{values: data.Values{"low_b": 1}},
		{values: data.Values{"ext_p": 1}},
		{values: data.Values{}},
		{values: data.Values{"f_me": -1}},
	}

	for _, tc := range cases {
		err = s.Process(
			ctx,
			data.Data{
				TimestampMS: 123,
				Values:      tc.values,
			}.ToImmutable(),
		)
		r.NoError(err)
	}
}

func TestPowerLEDSchemaCases(t *testing.T) {
	r := require.New(t)

	s, err := NewPowerLED(PowerLEDParams{
		Blinker:           NewMockBlinker[blinker.PowerStatus](nil),
		ExpPowerChannel:   "ep",
		LowBatteryChannel: "lb",
	})
	r.NoError(err)

	cases := []struct {
		name string

		params PowerLEDParams
		schema []schema.ChannelWithSyncGroups

		expErr string
	}{
		{
			name: "a-ok",

			schema: []schema.ChannelWithSyncGroups{
				{Channel: "ep", Groups: []schema.SyncGroup{"g1"}},
				{Channel: "lb", Groups: []schema.SyncGroup{"g1"}},
			},
		},
		{
			name: "unsync channels",

			schema: []schema.ChannelWithSyncGroups{
				{Channel: "ep", Groups: []schema.SyncGroup{"g1"}},
				{Channel: "lb", Groups: []schema.SyncGroup{"g2"}},
			},

			expErr: "channels don't have groups in common: [ep@{g1}, lb@{g2}]",
		},
		{
			name: "missing channels",

			schema: []schema.ChannelWithSyncGroups{
				{Channel: "xxx", Groups: []schema.SyncGroup{"g1"}},
				{Channel: "uuu", Groups: []schema.SyncGroup{"g1"}},
			},

			expErr: "missing channels: [ep,lb]",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)

			err := s.CheckSchema(tc.schema)

			if tc.expErr == "" {
				r.NoError(err)
				return
			}

			r.Error(err)
			r.ErrorContains(err, tc.expErr)
		})
	}
}

type testStatus int

func (s testStatus) Equal(other testStatus) bool {
	return s == other
}

func (s testStatus) String() string {
	return fmt.Sprintf("{testStatus=%v}", int(s))
}
