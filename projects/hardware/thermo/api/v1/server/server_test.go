package server

import (
	"context"
	"net"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/samber/lo"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"
	"google.golang.org/protobuf/encoding/prototext"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/emptypb"

	"urus.city/projects/hardware/thermo/api/v1/pb"
)

func (s *serverTestSuite) TestHeaterState() {
	resp, err := s.client.GetHeaterState(s.ctx, &emptypb.Empty{})
	s.Require().NoError(err)
	requireEqualProto(
		s.Require(),
		&pb.GetHeaterStateResponse{
			Enabled: true,
		},
		resp,
	)
}

type serverTestSuite struct {
	suite.Suite

	mockCtrl *gomock.Controller
	ctx      context.Context

	svcM *MockHeaterService

	client pb.ThermoServiceClient
}

func (s *serverTestSuite) SetupTest() {
	s.mockCtrl, s.ctx = gomock.WithContext(context.Background(), s.T())
	s.svcM = NewMockHeaterService(s.mockCtrl)

	l, conn := initGRPCTestStuff(s.ctx, s.T())

	s.client = pb.NewThermoServiceClient(conn)

	srv := New(s.svcM)
	go srv.Serve(l)
	s.T().Cleanup(srv.GracefulStop)
}

func initGRPCTestStuff(ctx context.Context, t *testing.T) (*bufconn.Listener, *grpc.ClientConn) {
	lis := bufconn.Listen(1024 * 1024)

	cc := lo.Must(grpc.DialContext(
		ctx,
		"bufnet",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
			return lis.DialContext(ctx)
		}),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	))

	t.Cleanup(func() { lo.Must0(lis.Close()) })

	return lis, cc
}

func requireEqualProto[T proto.Message](r *require.Assertions, exp, act T) {
	r.Equal(txt(exp), txt(act))
}

func txt(m proto.Message) string {
	return prototext.Format(m)
}
