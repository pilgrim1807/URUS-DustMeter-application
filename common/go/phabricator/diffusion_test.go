package phabricator

import (
	"context"
	"io/ioutil"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestValidGetAllActiveRepos(t *testing.T) {
	valid := RepoSearchResult{
		[]RepoData{
			{ID: 0, Fields: RepoFields{Name: "FirstRepo"}},
			{ID: 1, Fields: RepoFields{Name: "SecondRepo"}},
		},
	}

	c, mux, stop := setup()
	defer stop()

	r := require.New(t)
	triggered := false

	mux.HandleFunc("/diffusion.repository.search", func(w http.ResponseWriter, req *http.Request) {
		triggered = true
		r.Equal("POST", req.Method)
		r.Equal("application/x-www-form-urlencoded", req.Header.Get("Content-Type"))
		r.Equal("gzip", req.Header.Get("Accept-Encoding"))
		body, _ := ioutil.ReadAll(req.Body)
		r.Equal("api.token=testtoken&queryKey=active", string(body))
		resultToResponse(w, &result{nil, valid})
	})

	data, err := c.Diffusion.GetAllActiveRepos(context.Background())
	r.NoError(err)
	r.Equal("FirstRepo", data.Data[0].Fields.Name)
	r.Equal("SecondRepo", data.Data[1].Fields.Name)

	r.True(triggered, "request was not triggered")
}

func TestInvalidResponseGetAllRepos(t *testing.T) {
	c, _, stop := setup()
	defer stop()
	r := require.New(t)
	_, err := c.Diffusion.GetAllActiveRepos(context.Background())
	r.Error(err)
}
