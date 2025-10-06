package phabricator

import (
	"context"
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestEditorToken(t *testing.T) {
	c, mux, stop := setup()
	defer stop()

	r := require.New(t)
	triggered := false

	mux.HandleFunc("/tok", func(w http.ResponseWriter, req *http.Request) {
		triggered = true
		r.Equal("POST", req.Method)
		r.Equal("mytoken", req.PostFormValue("api.token"))

		resultToResponse(w, emptyResult)
	})

	c.Token = "mytoken"

	req, err := c.newEditorRequest("tok", &editorRequest{})
	r.NoError(err)

	err = c.Do(context.Background(), req, nil)
	r.NoError(err)

	r.True(triggered)
}

func TestToken(t *testing.T) {
	c, mux, stop := setup()
	defer stop()

	r := require.New(t)
	triggered := false

	mux.HandleFunc("/tok", func(w http.ResponseWriter, req *http.Request) {
		triggered = true
		r.Equal("POST", req.Method)

		r.Equal("mytoken", req.PostFormValue("api.token"))

		resultToResponse(w, emptyResult)
	})

	c.Token = "mytoken"

	req, err := c.newRequest("POST", "tok", url.Values{})
	r.NoError(err)

	err = c.Do(context.Background(), req, nil)
	r.NoError(err)

	r.True(triggered)
}
