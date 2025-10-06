package time_now_provider

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestMockImplementationTimeTime(t *testing.T) {
	r := require.New(t)

	expTs := time.Date(2020, 3, 4, 5, 6, 7, 0, time.UTC)

	m := NewMock()
	defer m.AssertExpectations(t)

	m.On("Now").Return(expTs).Once()

	ts := m.Now()
	r.Equal(expTs, ts)
}

func TestMockImplementationString(t *testing.T) {
	r := require.New(t)

	expTs := time.Date(2020, 3, 13, 4, 5, 6, 0, time.UTC)

	m := NewMock()
	defer m.AssertExpectations(t)

	m.On("Now").Return("2020-03-13T04:05:06Z").Once()

	ts := m.Now()
	r.Equal(expTs, ts)
}
