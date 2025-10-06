package grpcweb

import (
	"io/ioutil"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"

	"google.golang.org/protobuf/proto"
	pb "urus.city/common/go/grpcweb/proto"
	"urus.city/common/go/http/client"
	"urus.city/common/go/http/middlewares/logging"
)

func TestGRPCWithMux(t *testing.T) {
	gsrv := grpc.NewServer()
	pb.RegisterTestServiceServer(gsrv, &testGRPCService{})

	wsrv := WrapIntoHandlerWithMuxFunc(
		gsrv,
		[]string{"*"},
		[]string{"POST", "OPTIONS"},
		[]string{"x-user-agent", "x-grpc-web"},
		func(grpcWeb http.Handler) http.Handler {
			mux := http.NewServeMux()

			e := echo.New()
			e.GET("/blah/:id", func(c echo.Context) error {
				require.Equal(t, "123", c.Param("id"))
				return c.String(http.StatusOK, "blah")
			})

			mux.Handle("/blah/", e)
			mux.Handle("/", grpcWeb)
			return mux
		},
	)

	srv := httptest.NewServer(
		logging.Middleware(wsrv),
	)

	cli := client.New().Base(srv.URL)

	// check http part
	resp, err := cli.Get("/blah/123").DoResponse([]byte{})
	require.NoError(t, err)
	defer resp.Body.Close()

	data, err := ioutil.ReadAll(resp.Body)
	require.NoError(t, err)
	require.Equal(t, "blah", string(data))

	// grpc
	payload := encodeProto([]proto.Message{
		&pb.TestRequest{
			Message: "test grpc message",
		},
	})

	resp, err = cli.
		Post("/urus.common.go.grpcweb.TestService/TestMessage").
		Binary().
		SetHeader("Content-Type", "application/grpc-web").
		SetHeader("Origin", "https://test-frontend.example.com").
		SetHeader("x-user-agent", "x-grpc-web").
		DoResponse(mkGRPCRequest(payload))

	require.NoError(t, err)
	defer resp.Body.Close()

	data, err = ioutil.ReadAll(resp.Body)
	require.NoError(t, err)

	respPayload := [][]byte{data[5 : len(data)-5]}
	require.Equal(t, payload, respPayload)

	tpb := &pb.TestResponse{}
	err = proto.Unmarshal(respPayload[0], tpb)
	require.NoError(t, err)
	require.Equal(t, "test grpc message", tpb.GetMessage())
}
