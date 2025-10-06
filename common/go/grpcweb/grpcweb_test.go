package grpcweb

import (
	"bytes"
	"context"
	"encoding/binary"
	"io"
	"io/ioutil"
	"net/http/httptest"
	"testing"

	"github.com/improbable-eng/grpc-web/go/grpcweb"
	"github.com/stretchr/testify/suite"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/proto"

	pb "urus.city/common/go/grpcweb/proto"
	"urus.city/common/go/http/client"
	"urus.city/common/go/http/middlewares/logging"
)

func (s *grpcWebTestSuite) TestNormalRequest() {
	payload := encodeProto([]proto.Message{
		&pb.TestRequest{
			Message: "test message",
		},
	})

	resp, err := s.cli.Post("/urus.common.go.grpcweb.TestService/TestMessage").DoResponse(mkGRPCRequest(payload))
	s.Require().NoError(err)
	s.Require().Equal("https://test-frontend.example.com", resp.Header.Get("Access-Control-Allow-Origin"))
	s.Require().Equal("POST, OPTIONS", resp.Header.Get("Access-Control-Allow-Methods"))
	s.Require().Equal("x-user-agent, x-grpc-web", resp.Header.Get("Access-Control-Allow-Headers"))
	s.Require().Equal("0", resp.Header.Get("grpc-status"))
	s.Require().Equal("", resp.Header.Get("grpc-message"))

	defer resp.Body.Close()

	data, err := ioutil.ReadAll(resp.Body)
	s.Require().NoError(err)

	respPayload := [][]byte{data[5 : len(data)-5]}
	s.Require().Equal(payload, respPayload)

	t := &pb.TestResponse{}
	err = proto.Unmarshal(respPayload[0], t)
	s.Require().NoError(err)
	s.Require().Equal("test message", t.GetMessage())
}

// =================================
// Definitions
// =================================
type grpcWebTestSuite struct {
	suite.Suite

	srv *httptest.Server
	cli client.Client
}

func (s *grpcWebTestSuite) SetupTest() {
	gsrv := grpc.NewServer()
	pb.RegisterTestServiceServer(gsrv, &testGRPCService{})

	wsrv := WrapHandler(
		grpcweb.WrapServer(gsrv),
		[]string{"*"},
		[]string{"POST", "OPTIONS"},
		[]string{"x-user-agent", "x-grpc-web"},
	)
	s.srv = httptest.NewServer(
		logging.Middleware(wsrv),
	)

	s.cli = client.New().
		Base(s.srv.URL).
		Binary().
		SetHeader("Content-Type", "application/grpc-web").
		SetHeader("Origin", "https://test-frontend.example.com")
}

func (s *grpcWebTestSuite) TearDownTest() {

}

func TestGRPCWebTestSuite(t *testing.T) {
	suite.Run(t, &grpcWebTestSuite{})
}

var _ (pb.TestServiceServer) = (*testGRPCService)(nil)

type testGRPCService struct{}

func (s testGRPCService) TestMessage(ctx context.Context, in *pb.TestRequest) (*pb.TestResponse, error) {
	return &pb.TestResponse{
		Message: in.GetMessage(),
	}, nil
}

func mkGRPCRequest(payload [][]byte) io.Reader {
	buf := new(bytes.Buffer)
	for _, msgBytes := range payload {
		grpcPreamble := []byte{0, 0, 0, 0, 0}
		binary.BigEndian.PutUint32(grpcPreamble[1:], uint32(len(msgBytes)))
		buf.Write(grpcPreamble)
		buf.Write(msgBytes)
	}

	return buf
}

func encodeProto(payload []proto.Message) [][]byte {
	out := [][]byte{}
	for _, m := range payload {
		b, err := proto.Marshal(m)
		if err != nil {
			panic(err)
		}
		out = append(out, b)
	}
	return out
}
