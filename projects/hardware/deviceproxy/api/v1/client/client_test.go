package client

import (
	"context"
	"net"
	"sync/atomic"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/samber/lo"
	"github.com/stretchr/testify/suite"
	"google.golang.org/grpc/test/bufconn"

	"urus.city/projects/hardware/deviceproxy/api/v1/server"
	"urus.city/projects/hardware/deviceproxy/models"
	"urus.city/projects/hardware/engine/data"
)

func (s *Suite) TestListDevices() {
	s.svcM.EXPECT().GetConfigRevision().Return("ADSASD").AnyTimes()
	s.svcM.
		EXPECT().
		ListDevices(gomock.Any()).
		Return(
			[]models.Device{
				{Name: "d1", Channels: []string{"ch1", "ch2"}},
			},
			nil,
		)

	devs, err := s.client.ListDevices(s.ctx)
	s.Require().NoError(err)

	s.Require().Equal(
		[]models.Device{
			{Name: "d1", Channels: []string{"ch1", "ch2"}},
		},
		devs,
	)
}

func (s *Suite) TestPollDevice() {
	s.svcM.EXPECT().GetConfigRevision().Return("ADSASD").AnyTimes()
	s.svcM.
		EXPECT().
		PollDevice(gomock.Any(), "dev1").
		Return(
			data.Values{
				"ch1": 1.0,
				"ch2": 2.0,
			},
			nil,
		)

	vals, err := s.client.PollDevice(s.ctx, "dev1")
	s.Require().NoError(err)

	s.Require().Equal(
		data.Values{
			"ch1": 1.0,
			"ch2": 2.0,
		},
		vals,
	)
}

func (s *Suite) TestConfigChangeDetection() {
	var handlerInvocations uint64

	client := lo.Must(newWithDialer(
		s.ctx,
		"",
		s.dialer,
		ServerConfigChangeHandlerFn(func(scce ServerConfigChangeEvent) {
			atomic.AddUint64(&handlerInvocations, 1)
		}),
	))
	s.T().Cleanup(func() { lo.Must0(client.Close()) })

	requireConfigChangedError := func(err error) {
		var typedErr ServerConfigChangedError
		s.Require().Error(err)
		s.Require().ErrorAs(err, &typedErr)
		s.Require().Equal(
			ServerConfigChangedError{
				Old: "INIT_REV",
				New: "CHANGED_REV",
			},
			typedErr,
		)
	}

	s.svcM.EXPECT().GetConfigRevision().Return("INIT_REV").Times(1)
	s.svcM.EXPECT().ListDevices(gomock.Any()).Return(nil, nil).Times(1)
	_, err := client.ListDevices(s.ctx)
	s.Require().NoError(err)

	s.svcM.EXPECT().GetConfigRevision().Return("INIT_REV").Times(1)
	s.svcM.EXPECT().ListDevices(gomock.Any()).Return(nil, nil).Times(1)
	_, err = client.ListDevices(s.ctx)
	s.Require().NoError(err)

	// now only errors are expected
	for i := 0; i < 10; i++ {
		s.svcM.EXPECT().GetConfigRevision().Return("CHANGED_REV").Times(1)
		s.svcM.EXPECT().ListDevices(gomock.Any()).Return(nil, nil).Times(1)
		_, err = client.ListDevices(s.ctx)
		requireConfigChangedError(err)
	}

	// handler gets called only once
	s.Require().Equal(1, int(handlerInvocations))
}

func TestSuite(t *testing.T) {
	suite.Run(t, &Suite{})
}

type Suite struct {
	suite.Suite
	mockCtrl *gomock.Controller
	ctx      context.Context
	dialer   dialerFn

	svcM *MockDeviceProxyService

	client *Client
}

func (s *Suite) SetupTest() {
	s.mockCtrl, s.ctx = gomock.WithContext(context.Background(), s.T())
	s.svcM = NewMockDeviceProxyService(s.mockCtrl)

	lis, dialer := initGRPCTestStuff(s.ctx, s.T())
	s.dialer = dialer

	srv := server.New(s.svcM)
	go srv.Serve(lis)
	s.T().Cleanup(srv.GracefulStop)

	s.client = lo.Must(newWithDialer(s.ctx, "", s.dialer, nil))
	s.T().Cleanup(func() { lo.Must0(s.client.Close()) })
}

func initGRPCTestStuff(ctx context.Context, t *testing.T) (*bufconn.Listener, dialerFn) {
	lis := bufconn.Listen(1024 * 1024)

	t.Cleanup(func() { lo.Must0(lis.Close()) })

	return lis, func(ctx context.Context, s string) (net.Conn, error) {
		return lis.DialContext(ctx)
	}
}
