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
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/test/bufconn"
	"google.golang.org/protobuf/encoding/prototext"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/emptypb"

	"urus.city/projects/hardware/deviceproxy/api/v1/pb"
	"urus.city/projects/hardware/deviceproxy/models"
	"urus.city/projects/hardware/engine/data"
)

const testConfigRevID = "abcdef3.14"

func (s *Suite) TestListDevices() {
	s.svcM.
		EXPECT().
		ListDevices(gomock.Any()).
		Return(
			[]models.Device{
				{Name: "d1", Channels: []string{"ch1", "ch2"}},
			},
			nil,
		)

	header := metadata.MD{}
	resp, err := s.client.ListDevices(s.ctx, &emptypb.Empty{}, grpc.Header(&header))
	s.Require().NoError(err)

	requireEqualProto(
		s.Require(),
		&pb.ListDevicesResponse{
			Devices: []*pb.Device{
				{Name: "d1", Channels: []string{"ch1", "ch2"}},
			},
		},
		resp,
	)

	requireValidConfigRevHeader(s.Require(), header)
}

func (s *Suite) TestPollDevice() {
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

	header := metadata.MD{}
	resp, err := s.client.PollDevice(
		s.ctx,
		&pb.PollDeviceRequest{DeviceName: "dev1"},
		grpc.Header(&header),
	)
	s.Require().NoError(err)

	requireEqualProto(
		s.Require(),
		&pb.PollDeviceResponse{
			Values: map[string]float64{
				"ch1": 1.0,
				"ch2": 2.0,
			},
		},
		resp,
	)

	requireValidConfigRevHeader(s.Require(), header)
}

func TestSuite(t *testing.T) {
	suite.Run(t, &Suite{})
}

type Suite struct {
	suite.Suite
	mockCtrl *gomock.Controller
	ctx      context.Context

	svcM *MockDeviceProxyService

	client pb.DeviceProxyServiceClient
}

func (s *Suite) SetupTest() {
	s.mockCtrl, s.ctx = gomock.WithContext(context.Background(), s.T())
	s.svcM = NewMockDeviceProxyService(s.mockCtrl)

	lis, cc := initGRPCTestStuff(s.ctx, s.T())

	s.client = pb.NewDeviceProxyServiceClient(cc)

	srv := New(s.svcM)
	go srv.Serve(lis)
	s.T().Cleanup(srv.GracefulStop)

	s.svcM.EXPECT().GetConfigRevision().Return(testConfigRevID)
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

func requireValidConfigRevHeader(r *require.Assertions, md metadata.MD) {
	rev := md.Get(ConfigRevisionHeaderKey)
	r.Len(rev, 1)
	r.Equal(testConfigRevID, rev[0])
}
