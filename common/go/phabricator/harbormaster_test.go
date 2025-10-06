package phabricator

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSendMessage(t *testing.T) {
	c, mux, stop := setup()
	defer stop()

	r := require.New(t)
	triggered := false

	mux.HandleFunc("/harbormaster.sendmessage", func(w http.ResponseWriter, req *http.Request) {
		triggered = true
		r.Equal("POST", req.Method)

		r.Equal("testBuildTarget", req.PostFormValue("buildTargetPHID"))
		r.Equal("fail", req.PostFormValue("type"))

		resultToResponse(w, emptyResult)
	})

	err := c.Harbormaster.SendMessage(context.Background(), "testBuildTarget", StatusFailed)
	r.NoError(err)

	r.True(triggered, "request was not triggered")
}
