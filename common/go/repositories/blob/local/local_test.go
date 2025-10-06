package local

import (
	"context"
	"io/ioutil"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestAll(t *testing.T) {
	r := require.New(t)

	ctx := context.Background()

	dir, err := ioutil.TempDir("", "local-blob-storage")
	r.NoError(err)

	defer os.RemoveAll(dir)

	l := New(dir, "http://blah.example.com/%s")
	err = l.Put(ctx, "test/file", strings.NewReader("test data"), int64(len("test data")))
	r.NoError(err)

	rd, err := l.Get(ctx, "test/file")
	r.NoError(err)

	data, err := ioutil.ReadAll(rd)
	r.NoError(err)
	r.Equal("test data", string(data))

	url, err := l.GetPublicURL(ctx, "test/file")
	r.NoError(err)
	r.Equal("http://blah.example.com/test/file", url)

	url, err = l.GetSignedURL(ctx, "test/file", time.Time{})
	r.Error(err)
	r.Equal("not implemented", err.Error())
	r.Empty(url)
}
