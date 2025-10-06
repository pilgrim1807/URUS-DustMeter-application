package gpio

import (
	"context"
	"errors"
	"testing"

	gomock "github.com/golang/mock/gomock"
	"github.com/stretchr/testify/require"
	"urus.city/projects/hardware/engine/data"
)

func TestPoll(t *testing.T) {
	cases := []struct {
		name          string
		configureMock func(m *MockInput)
		inverted      bool
		expOut        data.Values
		expErr        error
	}{
		{
			name: "normal value",
			configureMock: func(inputM *MockInput) {
				inputM.EXPECT().
					Read().
					Return(true, nil)
			},
			expOut: data.Values{"value": 1},
		},
		{
			name: "inverted value",
			configureMock: func(inputM *MockInput) {
				inputM.EXPECT().
					Read().
					Return(true, nil)
			},
			inverted: true,
			expOut:   data.Values{"value": 0},
		},
		{
			name: "input error",
			configureMock: func(inputM *MockInput) {
				inputM.EXPECT().
					Read().
					Return(false, errors.New("oops"))
			},
			expErr: errors.New("failed to read gpio input"),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)
			ctx := context.Background()

			ctrl := gomock.NewController(t)
			inputM := NewMockInput(ctrl)
			tc.configureMock(inputM)

			drv, err := New(inputM, tc.inverted)
			r.NoError(err)

			out, err := drv.Poll(ctx)
			if tc.expErr == nil {
				r.NoError(err)
				r.Equal(tc.expOut, out)
			}
		})
	}
}
