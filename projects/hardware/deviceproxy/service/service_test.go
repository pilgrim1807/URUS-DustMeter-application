package service

import (
	"context"
	"errors"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/samber/lo"
	"github.com/stretchr/testify/suite"

	"urus.city/projects/hardware/deviceproxy/devices"
	"urus.city/projects/hardware/deviceproxy/models"
	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
)

func (s *serviceTestSuite) TestGetConfigRevision() {
	s.Require().Equal("CONFIG_HASH", s.svc.GetConfigRevision())
}

func (s *serviceTestSuite) TestListDevices() {
	// a-ok
	s.devicesM["device1"].
		EXPECT().
		OutputChannels(gomock.Any()).
		Return([]schema.Channel{"device1_ch0", "device1_ch1"}, nil)

	s.devicesM["device2"].
		EXPECT().
		OutputChannels(gomock.Any()).
		Return([]schema.Channel{"device2_ch0", "device2_ch1"}, nil)

	devices, err := s.svc.ListDevices(s.ctx)
	s.Require().NoError(err)

	s.Require().ElementsMatch([]models.Device{
		{
			Name: "device1",
			Channels: []string{
				"device1_ch0",
				"device1_ch1",
			},
		},
		{
			Name: "device2",
			Channels: []string{
				"device2_ch0",
				"device2_ch1",
			},
		},
	}, devices)

	// one device failed
	s.devicesM["device1"].
		EXPECT().
		OutputChannels(gomock.Any()).
		Return([]schema.Channel{"device1_ch0", "device1_ch1"}, nil)

	s.devicesM["device2"].
		EXPECT().
		OutputChannels(gomock.Any()).
		Return(nil, errors.New("failure"))

	devices, err = s.svc.ListDevices(s.ctx)
	s.Require().NoError(err)

	s.Require().ElementsMatch([]models.Device{
		{
			Name: "device1",
			Channels: []string{
				"device1_ch0",
				"device1_ch1",
			},
		},
	}, devices)
}

func (s *serviceTestSuite) TestPollDevice() {
	s.devicesM["device1"].
		EXPECT().
		Poll(gomock.Any()).
		Return(data.Values{
			"device1_ch0": 9.99,
		}, nil)

	// a-ok
	res, err := s.svc.PollDevice(s.ctx, "device1")
	s.Require().NoError(err)
	s.Require().Equal(data.Values{
		"device1_ch0": 9.99,
	}, res)

	// device not found
	_, err = s.svc.PollDevice(s.ctx, "whatever")
	s.Require().ErrorContains(err, "device `whatever` not found")

	// device failed
	s.devicesM["device1"].
		EXPECT().
		Poll(gomock.Any()).
		Return(nil, errors.New("device failure"))

	_, err = s.svc.PollDevice(s.ctx, "device1")
	s.Require().ErrorContains(err, "device failure")
}

type serviceTestSuite struct {
	suite.Suite

	mockCtrl *gomock.Controller
	ctx      context.Context

	svc      *DeviceProxyService
	devicesM map[string]*MockPollableDevice
}

func (s *serviceTestSuite) SetupTest() {
	s.mockCtrl, s.ctx = gomock.WithContext(context.Background(), s.T())

	s.devicesM = map[string]*MockPollableDevice{
		"device1": NewMockPollableDevice(s.mockCtrl),
		"device2": NewMockPollableDevice(s.mockCtrl),
	}

	s.svc = New(
		lo.MapValues(s.devicesM, func(dM *MockPollableDevice, name string) devices.PollableDevice {
			return dM
		}),
		func() string {
			return "CONFIG_HASH"
		})
}

func TestServiceTestSuite(t *testing.T) {
	suite.Run(t, &serviceTestSuite{})
}
