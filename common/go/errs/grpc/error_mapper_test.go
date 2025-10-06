package grpc

import (
	"context"
	"errors"
	"testing"
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"urus.city/common/go/errs"
	pb "urus.city/common/go/errs/grpc/proto"
	"urus.city/common/go/testing/grpctest"
)

func (s *interceptorsTestSuite) TestUnaryServerInterceptor() {
	type testCase struct {
		name          string
		returnedError error
		expStatus     codes.Code
	}

	tcs := []testCase{
		{
			name:          "validation error",
			returnedError: validation.Errors{"test": errors.New("blah")},
			expStatus:     codes.InvalidArgument,
		},
		{
			name:          "not found error",
			returnedError: errs.NewNotFoundError(errors.New("not found")),
			expStatus:     codes.NotFound,
		},
		{
			name:          "authentication error",
			returnedError: errs.NewUnauthorizedError(errors.New("not authorized")),
			expStatus:     codes.Unauthenticated,
		},
	}

	for _, tc := range tcs {
		s.T().Run(tc.name, func(*testing.T) {
			s.handlers.On("TestHandler").Return(&pb.TestResponse{}, tc.returnedError).Once()

			_, err := s.client.TestHandler(context.TODO(), &pb.TestRequest{})
			s.Require().Error(err)

			st, ok := status.FromError(err)
			s.Require().True(ok)
			s.Require().Equal(tc.expStatus, st.Code())
		})
	}
}

func (s *interceptorsTestSuite) TestStreamServerInterceptor() {
	type testCase struct {
		name          string
		returnedError error
		expStatus     codes.Code
	}

	tcs := []testCase{
		{
			name:          "validation error",
			returnedError: validation.Errors{"test": errors.New("blah")},
			expStatus:     codes.InvalidArgument,
		},
		{
			name:          "not found error",
			returnedError: errs.NewNotFoundError(errors.New("not found")),
			expStatus:     codes.NotFound,
		},
		{
			name:          "authentication error",
			returnedError: errs.NewUnauthorizedError(errors.New("not authorized")),
			expStatus:     codes.Unauthenticated,
		},
	}

	for _, tc := range tcs {
		s.T().Run(tc.name, func(*testing.T) {
			s.handlers.On("TestStreamHandler").Return(tc.returnedError).Once()

			stream, err := s.client.TestStreamHandler(context.TODO(), &pb.TestRequest{})
			s.Require().NoError(err)

			_, err = stream.Recv()
			s.Require().Error(err)

			st, ok := status.FromError(err)
			s.Require().True(ok)
			s.Require().Equal(tc.expStatus, st.Code())
		})
	}
}

// =================================
// Definitions
// =================================
type interceptorsTestSuite struct {
	suite.Suite

	handlers *handlersMock
	client   pb.TestServiceClient

	srv *grpctest.Server

	ctx    context.Context
	cancel context.CancelFunc
}

func (s *interceptorsTestSuite) SetupTest() {
	s.handlers = &handlersMock{}

	s.srv = grpctest.New(
		grpc.StreamInterceptor(StreamServerInterceptor()),
		grpc.UnaryInterceptor(UnaryServerInterceptor()),
	)
	pb.RegisterTestServiceServer(s.srv.GRPCServer, s.handlers)

	err := s.srv.Run()
	s.Require().NoError(err)

	s.ctx, s.cancel = context.WithTimeout(context.Background(), 10*time.Second)

	dial, err := s.srv.DialContext(s.ctx)
	s.Require().NoError(err)

	s.client = pb.NewTestServiceClient(dial)
}

func (s *interceptorsTestSuite) TearDownTest() {
	s.srv.Close()
	s.cancel()

	s.handlers.AssertExpectations(s.T())
}

func TestInterceptorsTestSuite(t *testing.T) {
	suite.Run(t, &interceptorsTestSuite{})
}

type handlersMock struct {
	mock.Mock
}

func (m *handlersMock) TestHandler(context.Context, *pb.TestRequest) (*pb.TestResponse, error) {
	args := m.Called()
	return args.Get(0).(*pb.TestResponse), args.Error(1)
}

func (m *handlersMock) TestStreamHandler(*pb.TestRequest, pb.TestService_TestStreamHandlerServer) error {
	args := m.Called()
	return args.Error(0)
}
