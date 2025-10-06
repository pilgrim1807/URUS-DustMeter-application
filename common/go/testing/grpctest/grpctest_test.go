package grpctest

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	pb "urus.city/common/go/testing/grpctest/proto"
)

func (s *HandlersTestSuite) TestSomething() {
	s.handlers.On("TestMessage", "blah").Return("blah", nil).Once()

	resp, err := s.client.TestMessage(s.ctx, &pb.TestRequest{Message: "blah"})
	s.Require().NoError(err)
	s.Require().Equal("blah", resp.GetMessage())
}

// =================================
// Definitions
// =================================
type HandlersTestSuite struct {
	suite.Suite

	handlers *handlersMock
	client   pb.TestServiceClient

	srv *Server

	ctx    context.Context
	cancel context.CancelFunc
}

func (s *HandlersTestSuite) SetupTest() {
	s.handlers = &handlersMock{}
	s.srv = New()
	pb.RegisterTestServiceServer(s.srv.GRPCServer, s.handlers)

	err := s.srv.Run()
	s.Require().NoError(err)

	s.ctx, s.cancel = context.WithTimeout(context.Background(), 10*time.Second)

	dial, err := s.srv.DialContext(s.ctx)
	s.Require().NoError(err)

	s.client = pb.NewTestServiceClient(dial)
}

func (s *HandlersTestSuite) TearDownTest() {
	s.srv.Close()
	s.cancel()

	s.handlers.AssertExpectations(s.T())
}

func TestHandlersTestSuite(t *testing.T) {
	suite.Run(t, &HandlersTestSuite{})
}

type handlersMock struct {
	mock.Mock
}

func (m *handlersMock) TestMessage(_ context.Context, tr *pb.TestRequest) (*pb.TestResponse, error) {
	args := m.Called(tr.GetMessage())
	return &pb.TestResponse{
		Message: args.Get(0).(string),
	}, args.Error(1)
}
