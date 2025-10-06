package phabricator

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCreateComment(t *testing.T) {
	c, mux, stop := setup()
	defer stop()

	r := require.New(t)
	triggered := false

	mux.HandleFunc("/differential.revision.edit", func(w http.ResponseWriter, req *http.Request) {
		triggered = true
		r.Equal("POST", req.Method)

		r.Equal("comment", req.PostFormValue("transactions[0][type]"))
		r.Equal("hello", req.PostFormValue("transactions[0][value]"))

		resultToResponse(w, transResult("revid", "commid"))
	})

	rev, err := c.Differential.CreateRevisionComment(context.Background(), "someid", "hello")
	r.NoError(err)
	r.Equal("commid", rev.PHID)

	r.True(triggered, "request was not triggered")
}

func TestGetRawDiff(t *testing.T) {
	c, mux, stop := setup()
	defer stop()

	r := require.New(t)
	triggered := false

	mux.HandleFunc("/differential.getrawdiff", func(w http.ResponseWriter, req *http.Request) {
		triggered = true
		r.Equal("POST", req.Method)

		r.Equal("4321", req.PostFormValue("diffID"))

		resultToResponse(w, &result{Result: "good result"})
	})

	diff, err := c.Differential.GetRawDiff(context.Background(), 4321)
	r.NoError(err)
	r.Equal("good result", diff)

	r.True(triggered, "request was not triggered")
}

func TestGetCommitMessage(t *testing.T) {
	c, mux, stop := setup()
	defer stop()

	r := require.New(t)
	triggered := false

	mux.HandleFunc("/differential.getcommitmessage", func(w http.ResponseWriter, req *http.Request) {
		triggered = true
		r.Equal("POST", req.Method)

		r.Equal("4321", req.PostFormValue("revision_id"))

		resultToResponse(w, &result{Result: "got commit message"})
	})

	diff, err := c.Differential.GetCommitMessage(context.Background(), 4321)
	r.NoError(err)
	r.Equal("got commit message", diff)

	r.True(triggered, "request was not triggered")
}
