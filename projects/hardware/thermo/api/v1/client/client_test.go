package client

import (
	"context"
	"net"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/samber/lo"
	"github.com/stretchr/testify/suite"
	"google.golang.org/grpc/test/bufconn"

	"urus.city/projects/hardware/thermo/api/v1/server"
)

func (s *clientTestSuite) TestHeaterState() {
	s.svcM.EXPECT().IsEnabled().Return(true).Times(1)

	state, err := s.client.IsHeaterEnabled(s.ctx)
	s.Require().NoError(err)
	s.Require().True(state)
}

type clientTestSuite struct {
	suite.Suite

	mockCtrl *gomock.Controller
	ctx      context.Context
	dialer   dialerFn

	svcM   *MockHeaterService
	client *Client
}

func (s *clientTestSuite) SetupTest() {
	s.mockCtrl, s.ctx = gomock.WithContext(context.Background(), s.T())
	s.svcM = NewMockHeaterService(s.mockCtrl)

	l, dialer := initGRPCTestStuff(s.ctx, s.T())
	s.dialer = dialer

	srv := server.New(s.svcM)
	go srv.Serve(l)
	s.T().Cleanup(srv.GracefulStop)

	s.client = lo.Must(newWithDealer(s.ctx, "", s.dialer))
	s.T().Cleanup(func() { lo.Must0(s.client.Close()) })
}

func initGRPCTestStuff(ctx context.Context, t *testing.T) (*bufconn.Listener, dialerFn) {
	lis := bufconn.Listen(1024 * 1024)

	t.Cleanup(func() { lo.Must0(lis.Close()) })

	return lis, func(ctx context.Context, s string) (net.Conn, error) {
		return lis.DialContext(ctx)
	}
}

func TestClientTestSuite(t *testing.T) {
	suite.Run(t, &clientTestSuite{})
}
